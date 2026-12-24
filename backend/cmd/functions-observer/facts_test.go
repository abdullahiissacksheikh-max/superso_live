package main

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	apikeymigrations "superso.io/core/internal/modules/apikey/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/observer"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

// TestFactsAgainstMigratedSchema runs every observer fact query, as a role
// holding EXACTLY observer.ReadColumns, against the real migrated schema.
// A missing column, a wrong join or an insufficient grant fails here.
// It SKIPS (never passes) without Linux testutil or OBSERVER_PG_ADMIN_DSN.
func TestFactsAgainstMigratedSchema(t *testing.T) {
	ctx := context.Background()
	adminDSN := os.Getenv("OBSERVER_PG_ADMIN_DSN")
	if adminDSN == "" {
		if runtime.GOOS != "linux" {
			t.Skip("SKIP, NOT A PASS: needs Linux testutil or OBSERVER_PG_ADMIN_DSN (disposable superuser DSN)")
		}
		_, adminDSN = testutil.New(t)
	}
	server, e := sql.Open("pgx", adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	dbname, role, leak := "obs_facts_"+suffix, "obs_facts_ro_"+suffix, "obs_facts_leak_"+suffix
	if _, e := server.ExecContext(ctx, `CREATE DATABASE `+dbname); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		server.ExecContext(ctx, `DROP DATABASE IF EXISTS `+dbname+` WITH (FORCE)`)
		server.ExecContext(ctx, `DROP ROLE IF EXISTS `+role)
		server.ExecContext(ctx, `DROP ROLE IF EXISTS `+leak)
	})
	u, _ := url.Parse(adminDSN)
	u.Path = "/" + dbname
	raw, e := sql.Open("pgx", u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	db := &database.DB{DB: raw}
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, apikeymigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(db).Run(ctx, all); e != nil {
			t.Fatal("migrate:", e)
		}
	}
	exec := func(q string) {
		if _, e := raw.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	exec(`REVOKE CREATE ON SCHEMA public FROM PUBLIC`)
	exec(`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC`)
	exec(`CREATE VIEW pg_stat_like AS SELECT 1 AS n`) // postgres-owned view in public, as live
	exec(`REVOKE CONNECT ON DATABASE ` + dbname + ` FROM PUBLIC`)
	other := "obs_other_" + suffix
	if _, e := server.ExecContext(ctx, `CREATE DATABASE `+other); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { server.ExecContext(ctx, `DROP DATABASE IF EXISTS `+other+` WITH (FORCE)`) })
	if _, e := server.ExecContext(ctx, `REVOKE CONNECT ON DATABASE `+other+` FROM PUBLIC`); e != nil {
		t.Fatal(e)
	}
	apply := func(stmts []string) {
		tx, e := raw.BeginTx(ctx, nil) // one transaction, as the psql wrapper does
		if e != nil {
			t.Fatal(e)
		}
		for _, s := range stmts {
			if _, e := tx.ExecContext(ctx, s); e != nil {
				tx.Rollback()
				t.Fatal(s, e)
			}
		}
		if e := tx.Commit(); e != nil {
			t.Fatal(e)
		}
	}
	var rollbacks [][]string
	for _, r := range []string{role, leak} {
		setup, rb, e := observer.RoleScript(r, dbname) // the same generated SQL the package runs, as postgres
		if e != nil {
			t.Fatal(e)
		}
		apply(setup)
		rollbacks = append(rollbacks, rb)
	}
	if script, _ := observer.PSQLScript([]string{"SELECT 1"}, role, ""); !strings.Contains(script, "\\set ON_ERROR_STOP on\nBEGIN;") {
		t.Fatal("psql wrapper is not one ON_ERROR_STOP transaction")
	}
	exec(`GRANT SELECT(key_hash) ON api_keys TO ` + leak)
	open := func(r string) *sql.DB {
		ru := *u
		q := ru.Query()
		q.Set("user", r)
		ru.RawQuery = q.Encode()
		ru.User = nil
		d, e := sql.Open("pgx", ru.String())
		if e != nil {
			t.Fatal(e)
		}
		return d
	}
	ro := open(role)
	if e := observer.CheckReadOnlyRole(ctx, ro); e != nil {
		t.Fatal("allowlist role refused on the migrated schema:", e)
	}
	exec(`CREATE VIEW stats_like AS SELECT 1 AS n`) // like pg_stat_statements with its default PUBLIC grant
	exec(`GRANT SELECT ON stats_like TO PUBLIC`)
	if observer.CheckReadOnlyRole(ctx, ro) == nil {
		t.Fatal("PUBLIC-readable view outside the allowlist accepted")
	}
	exec(`REVOKE SELECT ON stats_like FROM PUBLIC`)
	if e := observer.CheckReadOnlyRole(ctx, ro); e != nil {
		t.Fatal("role refused after revoking PUBLIC SELECT:", e)
	}
	l := open(leak)
	if observer.CheckReadOnlyRole(ctx, l) == nil {
		t.Fatal("role that can read api_keys.key_hash accepted")
	}
	// The role cannot connect to another stage's database.
	ou := *u
	ou.Path = "/" + other
	oq := ou.Query()
	oq.Set("user", role)
	ou.RawQuery = oq.Encode()
	ou.User = nil
	if od, e := sql.Open("pgx", ou.String()); e == nil {
		if od.PingContext(ctx) == nil {
			t.Fatal("observer role connected to another stage's database")
		}
		od.Close()
	}
	defer func() { // rollback removes grants and the role
		ro.Close()
		l.Close()
		for _, rb := range rollbacks {
			apply(rb)
		}
		var n int
		raw.QueryRowContext(ctx, `SELECT count(*) FROM pg_roles WHERE rolname IN ($1,$2)`, role, leak).Scan(&n)
		if n != 0 {
			t.Fatal("rollback left roles behind")
		}
	}()
	f := facts{ro}
	id := uuid.New()
	noRows := func(name string, e error) {
		if !errors.Is(e, sql.ErrNoRows) {
			t.Fatalf("%s: want no rows (query valid, grants sufficient), got %v", name, e)
		}
	}
	_, e = f.WorkerActive(ctx, id, "execution", strings.Repeat("a", 64))
	noRows("WorkerActive", e)
	_, e = f.RuntimeQualified(ctx, "python-v1")
	noRows("RuntimeQualified", e)
	_, e = f.ProjectOwner(ctx, id)
	noRows("ProjectOwner", e)
	_, e = f.ActiveExecution(ctx, id, "development", id, id)
	noRows("ActiveExecution", e)
	_, e = f.WorkerCapabilities(ctx, id)
	noRows("WorkerCapabilities", e)
	_, e = f.ApplicationKeyActive(ctx, id, id)
	noRows("ApplicationKeyActive", e)
	_, e = f.ArtifactSigningKey(ctx, id)
	noRows("ArtifactSigningKey", e)
	_, e = f.Version(ctx, id, "development", id, id)
	noRows("Version", e)
	_, e = f.PreparingProfiles(ctx, id, "development", id, id, id)
	noRows("PreparingProfiles", e)
	_, e = f.Build(ctx, id, "development", id, id, id)
	noRows("Build", e)
}
