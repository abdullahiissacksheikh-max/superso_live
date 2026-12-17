package main

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"testing"

	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

// Separate SQL identities and a real policy-authority process on a Unix-only
// disposable cluster. No shared-stage access, guest or externally issued approval.
func TestRestrictedNativeProfile(t *testing.T) {
	if len(migrations.All) != 10 {
		t.Fatal("recheck reviewed Functions catalog")
	}
	admin, socket := testutil.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var version string
	if err := admin.QueryRow("SHOW server_version_num").Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Log("disposable PostgreSQL version", version)
	exec := func(db *database.DB, q string) {
		t.Helper()
		if _, e := db.ExecContext(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	exec(admin, "CREATE ROLE superso_staging_ddl LOGIN; CREATE ROLE superso_stage_local LOGIN")
	exec(admin, "CREATE DATABASE superso_staging OWNER superso_staging_ddl")
	connect := func(role string) *database.DB {
		dsn := "postgresql:///superso_staging?" + url.Values{"host": {socket}, "port": {"5432"}, "user": {role}, "password": {"fixture"}, "sslmode": {"disable"}}.Encode()
		db, e := database.Connect(dsn)
		if e != nil {
			t.Fatal("private cluster unavailable")
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	ddl, api := connect("superso_staging_ddl"), connect("superso_stage_local")
	catalog := startupMigrations(true)
	release := core.Release{
		Stage: "staging", Revision: strings.Repeat("a", 40), BinarySHA256: strings.Repeat("b", 64), Functions: true,
		Target: func(ctx context.Context, c *sql.Conn) error {
			var ok bool
			if c.QueryRowContext(ctx, "SELECT inet_server_addr() IS NULL AND current_database()='superso_staging' AND current_user='superso_staging_ddl'").Scan(&ok) != nil || !ok {
				return core.ErrLedger
			}
			return nil
		},
		Approve: func(p core.Plan) error {
			if p.Legacy || len(p.Pending) != len(catalog) {
				return core.ErrLedger
			}
			return nil
		},
	}
	if _, e := core.Migrate(ctx, ddl.DB, catalog, release); e != nil {
		t.Fatal("disposable schema", e)
	}
	release.Approve = nil
	if plan, e := core.Migrate(ctx, ddl.DB, catalog, release); e != nil || len(plan.Pending) > 0 {
		t.Fatal("pending migration after apply", e)
	}
	exec(ddl, `REVOKE CREATE ON SCHEMA public FROM PUBLIC;
 GRANT USAGE ON SCHEMA public TO superso_stage_local;
 GRANT SELECT ON schema_migrations TO superso_stage_local;
 GRANT SELECT,UPDATE ON admins,projects,api_keys,db_documents TO superso_stage_local;
 GRANT INSERT ON admins,projects TO superso_stage_local;
 GRANT SELECT ON functions_jobs,functions_job_leases,functions_executions,functions_operations,
 functions_functions,functions_triggers TO superso_stage_local;
 GRANT SELECT,INSERT,UPDATE ON functions_outbox TO superso_stage_local;`)
	if e := core.CheckRuntime(ctx, api.DB, "staging", false, catalog); e == nil {
		t.Fatal("project trigger privilege missing")
	}
	exec(ddl, "GRANT INSERT(project_id) ON public.db_collection_project_fences TO superso_stage_local")
	if e := core.CheckRuntime(ctx, api.DB, "staging", false, catalog); e != nil {
		t.Fatal("runtime incompatible", e)
	}
	for _, q := range []string{"CREATE TABLE public.unexpected(i int)", "DELETE FROM schema_migrations", "SELECT * FROM schema_migration_attempts"} {
		if _, e := api.ExecContext(ctx, q); e == nil {
			t.Fatal("runtime privilege", q)
		}
	}
	exerciseProfileOnDB(t, api, ctx, true, false, func() {
		exec(ddl, "GRANT UPDATE(updated_at) ON public.functions_functions,public.functions_triggers TO superso_stage_local")
	})
}
