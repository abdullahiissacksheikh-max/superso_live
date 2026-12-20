package migrations_test

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"

	"superso.io/core/internal/database"
	m "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/schemacatalog"
)

func TestOwnerRuntimeGrants(t *testing.T) {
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
	all := schemacatalog.For(false)
	r := m.Release{Stage: "staging", Revision: strings.Repeat("a", 40), BinarySHA256: strings.Repeat("b", 64), Target: func(ctx context.Context, c *sql.Conn) error {
		var ok bool
		if c.QueryRowContext(ctx, `SELECT inet_server_addr() IS NULL AND current_database()='superso_staging' AND current_user='superso_staging_ddl'`).Scan(&ok) != nil || !ok {
			return m.ErrLedger
		}
		return nil
	}}
	r.Approve = func(m.Plan) error { return nil }
	if _, err := m.Migrate(ctx, ddl.DB, all, r); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../../acceptance/owner-stage/restrict.sql")
	if err != nil {
		t.Fatal(err)
	}
	reset := func() { t.Helper(); exec(ddl, string(raw)) }
	check := func(setup, ready bool) {
		t.Helper()
		if e := m.CheckOwnerRuntime(ctx, api.DB, "staging", all, setup); (e == nil) != ready {
			t.Fatalf("setup=%v want ready=%v: %v", setup, ready, e)
		}
	}
	reset()
	check(true, true)
	check(false, false)
	if m.CheckRuntime(ctx, api.DB, "staging", false, all) == nil {
		t.Fatal("ordinary API accepted owner grants")
	}
	for _, wrong := range []*database.DB{ddl, media} {
		if m.CheckOwnerRuntime(ctx, wrong.DB, "staging", all, true) == nil {
			t.Fatal("wrong role")
		}
	}
	if m.CheckOwnerRuntime(ctx, api.DB, "production", all, true) == nil || m.CheckOwnerRuntime(ctx, api.DB, "staging", schemacatalog.For(true), true) == nil {
		t.Fatal("wrong stage or graph")
	}
	for _, q := range []string{
		"REVOKE INSERT(action) ON admin_access_audit FROM superso_stage_local",
		"REVOKE UPDATE(last_login_at) ON admins FROM superso_stage_local",
		"REVOKE UPDATE(session_version) ON admins FROM superso_stage_local",
		"REVOKE SELECT(url) ON website_login_assets FROM superso_stage_local",
		"REVOKE SELECT(developer_id) ON projects FROM superso_stage_local",
		"GRANT UPDATE(password_hash) ON admins TO superso_stage_local",
		"GRANT SELECT ON admins TO superso_stage_local",
		"GRANT UPDATE ON projects TO superso_stage_local",
		"GRANT SELECT ON api_keys TO superso_stage_local",
		"GRANT SELECT(id) ON db_documents TO superso_stage_local",
		"GRANT DELETE ON admin_access_audit TO superso_stage_local",
		"GRANT UPDATE(outcome) ON schema_migration_attempts TO superso_stage_local",
		"GRANT USAGE ON SEQUENCE schema_migration_attempts_id_seq TO superso_stage_local",
		"GRANT SELECT(email) ON admins TO superso_stage_local WITH GRANT OPTION",
	} {
		t.Run(q, func(t *testing.T) { exec(ddl, q); check(true, false); reset(); check(true, true) })
	}
	exec(ddl, "GRANT SELECT ON api_keys TO PUBLIC")
	check(true, false)
	exec(ddl, "REVOKE SELECT ON api_keys FROM PUBLIC")
	exec(ddl, "REVOKE INSERT ON admins,admin_access_audit FROM superso_stage_local")
	check(true, false)
	check(false, false) // Empty database with correct grants.
	exec(ddl, `INSERT INTO admins(username,email,full_name,password_hash,role,status)
 VALUES ('owner','owner@example.invalid','Fixture Owner','unused','super_admin','active')`)
	check(false, false) // Missing bootstrap receipt.
	exec(ddl, `INSERT INTO admin_access_audit(actor_id,target_id,action)
 SELECT id,id,'super_admin_bootstrapped' FROM admins WHERE username='owner'`)
	check(false, true)
	for _, change := range []string{
		"status='inactive'", "status='banned'", "role='developer'",
		"deactivated_at=now()", "must_change_password=true",
	} {
		exec(ddl, "UPDATE admins SET "+change+" WHERE username='owner'")
		check(false, false)
		exec(ddl, `UPDATE admins SET role='super_admin',status='active',
 deactivated_at=NULL,must_change_password=false WHERE username='owner'`)
		check(false, true)
	}

	projects := func(ok bool) {
		t.Helper()
		if err := m.CheckOwnerProjectsRuntime(ctx, api.DB, "staging", all); (err == nil) != ok {
			t.Fatalf("owner projects ready=%v: %v", ok, err)
		}
	}
	projects(false)
	exec(ddl, `GRANT INSERT(id,developer_id,name,slug,description,environment,status,logo_url,color,region,timezone,is_archived,last_activity_at,created_at,updated_at), UPDATE(name,description,environment,region,timezone,color,logo_url,status,is_archived,updated_at,last_activity_at), DELETE ON public.projects TO superso_stage_local;
GRANT SELECT(project_id,version), INSERT(project_id), UPDATE(version) ON public.db_collection_project_fences TO superso_stage_local;
GRANT SELECT ON public.project_security_settings, public.project_security_revisions, public.project_policies TO superso_stage_local;
GRANT SELECT, INSERT, UPDATE ON public.project_policy_would_deny TO superso_stage_local;
GRANT SELECT ON public.db_collections, public.db_rules TO superso_stage_local;
GRANT SELECT, INSERT, UPDATE ON public.db_project_index_maintenance TO superso_stage_local;
GRANT SELECT, UPDATE ON public.db_indexes, public.db_index_jobs TO superso_stage_local;
GRANT SELECT(project_id), DELETE ON public.permission_audit_log TO superso_stage_local;
GRANT SELECT(id,project_id,status) ON public.live_sessions TO superso_stage_local;
GRANT SELECT(project_id) ON public.storage_files,public.storage_uploads,public.storage_upload_intents TO superso_stage_local;
`)
	projects(true)
	check(false, false)
	for _, negative := range [][2]string{
		{"GRANT UPDATE(role) ON admins TO superso_stage_local", "REVOKE UPDATE(role) ON admins FROM superso_stage_local"},
		{"GRANT SELECT ON api_keys TO PUBLIC", "REVOKE SELECT ON api_keys FROM PUBLIC"},
		{"GRANT UPDATE(developer_id) ON projects TO superso_stage_local", "REVOKE UPDATE(developer_id) ON projects FROM superso_stage_local"},
		{"REVOKE DELETE ON projects FROM superso_stage_local", "GRANT DELETE ON projects TO superso_stage_local"},
		{"GRANT INSERT ON admins TO superso_stage_local", "REVOKE INSERT ON admins FROM superso_stage_local"},
	} {
		exec(ddl, negative[0])
		projects(false)
		exec(ddl, negative[1])
		projects(true)
	}
}
