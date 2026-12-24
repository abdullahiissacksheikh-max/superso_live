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
	for _, r := range []string{role, leak} {
		exec(`CREATE ROLE ` + r + ` LOGIN`)
		stmts, e := observer.GrantStatements(r)
		if e != nil {
			t.Fatal(e)
		}
		for _, s := range stmts { // the same generated SQL the package runs
			exec(s)
		}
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
	defer ro.Close()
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
	defer l.Close()
	if observer.CheckReadOnlyRole(ctx, l) == nil {
		t.Fatal("role that can read api_keys.key_hash accepted")
	}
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
}
