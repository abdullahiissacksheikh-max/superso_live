package migrations_test

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"testing"

	"superso.io/core/internal/database"
	m "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/schemacatalog"
)

func TestDisposableRestrictedRelease(t *testing.T) {
	admin, socket := testutil.New(t)
	ctx := context.Background()
	exec := func(db *database.DB, q string) {
		t.Helper()
		if _, e := db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	exec(admin, "CREATE ROLE superso_staging_ddl LOGIN; CREATE ROLE superso_stage_local LOGIN; CREATE ROLE superso_stage_media LOGIN")
	exec(admin, "CREATE DATABASE superso_staging OWNER superso_staging_ddl")
	connect := func(role string) *database.DB {
		dsn := "postgresql:///superso_staging?" + url.Values{"host": {socket}, "port": {"5432"}, "user": {role}, "password": {"fixture"}, "sslmode": {"disable"}}.Encode()
		db, e := database.Connect(dsn)
		if e != nil {
			t.Fatal("private fixture")
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	ddl, api, media := connect("superso_staging_ddl"), connect("superso_stage_local"), connect("superso_stage_media")
	all := schemacatalog.For(true)
	r := m.Release{Stage: "staging", Revision: strings.Repeat("a", 40), BinarySHA256: strings.Repeat("b", 64), Functions: true, Target: func(ctx context.Context, c *sql.Conn) error {
		var ok bool
		if c.QueryRowContext(ctx, `SELECT inet_server_addr() IS NULL AND current_database()='superso_staging' AND current_user='superso_staging_ddl'`).Scan(&ok) != nil || !ok {
			return m.ErrLedger
		}
		return nil
	}}
	check := func(db *database.DB, worker, want bool) {
		t.Helper()
		if e := m.CheckRuntime(ctx, db.DB, "staging", worker, all); (e == nil) != want {
			t.Fatal("readiness", worker, want, e)
		}
	}
	plan, e := m.Migrate(ctx, ddl.DB, all, r)
	if e != nil || len(plan.Pending) != len(all) {
		t.Fatal("fresh plan", e)
	}
	check(api, false, false)
	var ok bool
	if ddl.QueryRow("SELECT to_regclass('public.schema_migrations') IS NULL").Scan(&ok) != nil || !ok {
		t.Fatal("plan or runtime created ledger")
	}
	r.Approve = func(m.Plan) error { return m.ErrLedger }
	if _, e = m.Migrate(ctx, ddl.DB, all, r); e == nil {
		t.Fatal("no approval")
	}
	r.Approve = func(m.Plan) error { return nil }
	// Bootstrap a known historical fixture through the old, name-only runner.
	if e = m.NewRunner(ddl).Run(ctx, all[:2]); e != nil {
		t.Fatal(e)
	}
	r.Approve = func(p m.Plan) error {
		if !p.Legacy || len(p.Pending) != len(all)-2 {
			return m.ErrLedger
		}
		_, e := m.Migrate(ctx, ddl.DB, all, m.Release{Stage: r.Stage, Revision: r.Revision, BinarySHA256: r.BinarySHA256, Target: r.Target})
		if !errors.Is(e, m.ErrBusy) {
			return m.ErrLedger
		}
		return nil
	}
	if _, e = m.Migrate(ctx, ddl.DB, all, r); e != nil {
		t.Fatal("migration", e)
	}
	check(api, false, false)
	exec(ddl, `GRANT USAGE ON SCHEMA public TO superso_stage_local,superso_stage_media;
 GRANT SELECT ON schema_migrations TO superso_stage_local,superso_stage_media;
 GRANT SELECT,UPDATE ON admins,projects,api_keys,db_documents TO superso_stage_local;
 GRANT SELECT,UPDATE ON live_processing_jobs TO superso_stage_media;
 GRANT SELECT,INSERT ON media_worker_events TO superso_stage_media;
 GRANT USAGE ON SEQUENCE media_worker_events_seq_seq TO superso_stage_media;`)
	check(api, false, true)
	check(media, true, true)
	check(api, true, false)
	check(media, false, false)
	check(ddl, false, false)
	for _, db := range []*database.DB{api, media} {
		for _, stmt := range []string{"CREATE TABLE public.forbidden(id int)", "ALTER TABLE schema_migrations ADD COLUMN fake text", "DELETE FROM schema_migrations", "UPDATE schema_migration_attempts SET outcome='failed'", "SELECT nextval('schema_migrations_id_seq')"} {
			if _, e = db.Exec(stmt); e == nil {
				t.Fatal("runtime privilege", stmt)
			}
		}
	}
	exec(ddl, "GRANT UPDATE(outcome) ON schema_migration_attempts TO superso_stage_local")
	check(api, false, false)
	exec(ddl, "REVOKE UPDATE(outcome) ON schema_migration_attempts FROM superso_stage_local")
	check(api, false, true)
	exec(ddl, "GRANT USAGE ON SEQUENCE schema_migration_attempts_id_seq TO superso_stage_local")
	check(api, false, false)
	exec(ddl, "REVOKE USAGE ON SEQUENCE schema_migration_attempts_id_seq FROM superso_stage_local")
	check(api, false, true)
	exec(ddl, "GRANT SELECT ON admins TO superso_stage_media")
	check(media, true, false)
	exec(ddl, "REVOKE SELECT ON admins FROM superso_stage_media")
	check(media, true, true)
	exec(ddl, "REVOKE UPDATE ON db_documents FROM superso_stage_local")
	check(api, false, false)
	exec(ddl, "GRANT UPDATE ON db_documents TO superso_stage_local")
	r.Approve = func(p m.Plan) error { check(api, false, false); return nil }
	if p, e := m.Migrate(ctx, ddl.DB, all, r); e != nil || p.Legacy || len(p.Pending) > 0 {
		t.Fatal("replay", e)
	}
	check(api, false, true)
	if m.CheckRuntime(ctx, api.DB, "staging", false, all[:len(all)-1]) == nil {
		t.Fatal("unknown newer migration")
	}
	bad := append([]m.Migration(nil), all...)
	bad[0].SQL += " "
	if m.CheckRuntime(ctx, api.DB, "staging", false, bad) == nil {
		t.Fatal("checksum mismatch")
	}
	if _, e = m.Migrate(ctx, ddl.DB, bad, r); e == nil {
		t.Fatal("reapplied changed migration")
	}
	bad = append(all, m.Migration{Name: "failure", SQL: "CREATE TABLE public.rollback_probe(v int); SELECT 1/0"})
	if m.CheckRuntime(ctx, api.DB, "staging", false, bad) == nil {
		t.Fatal("pending migration")
	}
	if _, e = m.Migrate(ctx, ddl.DB, bad, r); e == nil {
		t.Fatal("migration should fail")
	}
	if ddl.QueryRow(`SELECT to_regclass('public.rollback_probe') IS NULL AND EXISTS(SELECT FROM schema_migration_attempts WHERE name='failure' AND outcome='failed' AND finished_at>=started_at) AND (SELECT count(*) FROM schema_migrations WHERE adopted)=2`).Scan(&ok) != nil || !ok {
		t.Fatal("missing rollback evidence")
	}
	// A release with the original catalog can still read the unmodified schema.
	check(api, false, true)
	bad = append(all, m.Migration{Name: "lock_loss", SQL: "SELECT pg_advisory_unlock(74321051); CREATE TABLE public.rollback_probe(v int)"})
	if _, e = m.Migrate(ctx, ddl.DB, bad, r); e == nil {
		t.Fatal("lock loss")
	}
	if ddl.QueryRow(`SELECT to_regclass('public.rollback_probe') IS NULL`).Scan(&ok) != nil || !ok {
		t.Fatal("DDL after lock loss")
	}
	exec(ddl, "DELETE FROM schema_migrations WHERE id=(SELECT max(id) FROM schema_migrations)")
	check(api, false, false)
	if _, e = m.Migrate(ctx, ddl.DB, all, r); e == nil {
		t.Fatal("missing historical row")
	}
	t.Log("verified", len(all), "registered migrations, adoption, contention, rollback, lock loss and restricted runtime roles")
}
