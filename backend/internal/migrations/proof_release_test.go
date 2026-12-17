package migrations_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"superso.io/core/internal/database"
	m "superso.io/core/internal/migrations"
	proof "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/schemacatalog"
)

func TestHeldProofReleaseLedger(t *testing.T) {
	admin, socket := testutil.New(t)
	ctx := context.Background()
	mustExec := func(db *database.DB, q string) {
		t.Helper()
		if _, e := db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	mustExec(admin, "CREATE ROLE superso_staging_ddl LOGIN; CREATE ROLE superso_stage_local LOGIN; CREATE ROLE superso_stage_media LOGIN")
	mustExec(admin, "CREATE DATABASE superso_staging OWNER superso_staging_ddl")
	connect := func(name, role string) *database.DB {
		dsn := "postgresql:///" + name + "?" + url.Values{"host": {socket}, "port": {"5432"}, "user": {role}, "password": {"fixture"}, "sslmode": {"disable"}}.Encode()
		db, e := database.Connect(dsn)
		if e != nil {
			t.Fatal("private fixture")
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	ddl, api, media := connect("superso_staging", "superso_staging_ddl"), connect("superso_staging", "superso_stage_local"), connect("superso_staging", "superso_stage_media")
	all := schemacatalog.For(true)
	r := m.Release{Stage: "staging", Revision: strings.Repeat("a", 40), BinarySHA256: strings.Repeat("b", 64), Functions: true, Target: func(ctx context.Context, c *sql.Conn) error {
		var ok bool
		if c.QueryRowContext(ctx, `SELECT inet_server_addr() IS NULL AND current_database()='superso_staging' AND current_user='superso_staging_ddl' AND NOT (SELECT rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls FROM pg_roles WHERE rolname=current_user)`).Scan(&ok) != nil || !ok {
			return m.ErrLedger
		}
		return nil
	}}
	// Exercise the dedicated Release ledger on a fresh private socket only.
	// Never mutate the product registry, enable proof intake or change historical SQL.
	base := schemacatalog.For(false)
	t.Logf("catalog core=%d registered=%d disposable=%d", len(base), len(all), len(all)+3)
	if len(all) != len(base)+10 || !reflect.DeepEqual(base, all[:len(base)]) || all[len(all)-1].Name != "functions_010_version_signed_identity" {
		t.Fatal("review incoming registry")
	}
	var version string
	if ddl.QueryRow("SHOW server_version_num").Scan(&version) != nil {
		t.Fatal("version")
	}
	t.Log("PostgreSQL", version)
	type held struct{ name, file, hash, collision, column string }
	proofs := []held{
		{proof.TriggerName, "011_trigger_admission_proof.sql", proof.TriggerDigest, "functions_impl011_known_execution", "admission_proof"},
		{proof.HTTPName, "012_http_admission_proof.sql", proof.HTTPDigest, "functions_impl012_http_execution", "http_execution_id"},
		{proof.DocumentName, "013_document_admission_proof.sql", proof.DocumentDigest, "functions_impl013_document_execution", "document_execution_id"},
	}
	catalog := append([]m.Migration(nil), all...)
	for _, h := range proofs {
		raw, e := os.ReadFile(filepath.Join("..", "modules", "functions", "migrations", h.file))
		sum := sha256.Sum256(raw)
		if e != nil || hex.EncodeToString(sum[:]) != h.hash {
			t.Fatal("digest", h.name)
		}
		catalog = append(catalog, m.Migration{Name: h.name, SQL: string(raw)})
	}
	plan := func(list []m.Migration) m.Plan {
		t.Helper()
		p, e := m.Migrate(ctx, ddl.DB, list, r)
		if e != nil || p.Legacy {
			t.Fatal("plan", e)
		}
		return p
	}
	apply := func(list []m.Migration, p m.Plan) error {
		rr := r
		rr.Approve = func(current m.Plan) error {
			if !reflect.DeepEqual(current, p) {
				return m.ErrLedger
			}
			return nil
		}
		_, e := m.Migrate(ctx, ddl.DB, list, rr)
		return e
	}
	p := plan(all)
	if len(p.Pending) != len(all) || apply(all, p) != nil || len(plan(all).Pending) != 0 {
		t.Fatal("registered catalog")
	}
	mustExec(ddl, `GRANT USAGE ON SCHEMA public TO superso_stage_local,superso_stage_media;
 GRANT SELECT ON schema_migrations TO superso_stage_local,superso_stage_media;
 GRANT SELECT,UPDATE ON admins,projects,api_keys,db_documents TO superso_stage_local;
 GRANT SELECT ON functions_deliveries,functions_outbox,functions_executions TO superso_stage_local;
 GRANT SELECT,UPDATE ON live_processing_jobs TO superso_stage_media;
 GRANT SELECT,INSERT ON media_worker_events TO superso_stage_media;
 GRANT USAGE ON SEQUENCE media_worker_events_seq_seq TO superso_stage_media;`)
	ready := func(runtime, worker *database.DB, list []m.Migration, want bool) {
		t.Helper()
		if (m.CheckRuntime(ctx, runtime.DB, "staging", false, list) == nil) != want || (m.CheckRuntime(ctx, worker.DB, "staging", true, list) == nil) != want {
			t.Fatal("role readiness mismatch", want)
		}
	}
	ready(api, media, all, true)
	ready(api, media, catalog, false)
	t.Log("registered catalog", p.CatalogSHA256)
	// Both archive and restore use the non-superuser schema owner. The
	// temporary cluster administrator owns only fixture provisioning.
	tool := func(name string, args ...string) {
		t.Helper()
		c := exec.CommandContext(ctx, name, append([]string{"--host=" + socket, "--port=5432", "--username=superso_staging_ddl", "--no-password"}, args...)...)
		c.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "LC_ALL=C"}
		if c.Run() != nil {
			t.Fatal("private backup step", name)
		}
	}
	dump := func() string {
		path := filepath.Join(t.TempDir(), "schema.dump")
		tool("pg_dump", "--format=custom", "--file="+path, "--dbname=superso_staging")
		return path
	}
	restore := func(target, path string) {
		mustExec(admin, "CREATE DATABASE "+target+" OWNER superso_staging_ddl")
		tool("pg_restore", "--single-transaction", "--exit-on-error", "--dbname="+target, path)
	}
	baseline := dump()
	for i, h := range proofs {
		list := catalog[:len(all)+i+1]
		p := plan(list)
		if !reflect.DeepEqual(p.Pending, []string{h.name}) {
			t.Fatal("pending", h.name)
		}
		mustExec(ddl, "CREATE TABLE "+h.collision+"(id int)")
		if apply(list, p) == nil {
			t.Fatal("collision accepted", h.name)
		}
		var ok bool
		if ddl.QueryRow(`SELECT NOT EXISTS(SELECT FROM schema_migrations WHERE name=$1)
 AND NOT EXISTS (SELECT FROM information_schema.columns WHERE table_schema='public'
 AND ((table_name='functions_deliveries' AND column_name=$2) OR
 (table_name='functions_outbox' AND column_name='document_creation_verified')))
 AND to_regprocedure('public.functions_impl013_source()') IS NULL
 AND (SELECT count(*) FROM schema_migration_attempts WHERE name=$1 AND outcome='failed' AND finished_at IS NOT NULL)=1`, h.name, h.column).Scan(&ok) != nil || !ok {
			t.Fatal("partial rollback", h.name)
		}
		mustExec(ddl, "DROP TABLE "+h.collision)
		if apply(list, p) == nil {
			t.Fatal("stale history approval")
		}
		q := plan(list)
		if q.HistorySHA256 == p.HistorySHA256 || apply(list, q) != nil {
			t.Fatal("retry", h.name)
		}
		replay := plan(list)
		if len(replay.Pending) != 0 || apply(list, replay) != nil || !reflect.DeepEqual(plan(list), replay) {
			t.Fatal("replay", h.name)
		}
		ready(api, media, list, true)
		ready(api, media, all, false)
		if proof.CheckTriggerStage(ctx, api.DB) != proof.ErrTriggerHeld || proof.CheckHTTPStage(ctx, api.DB) != proof.ErrTriggerHeld || proof.CheckDocumentStage(ctx, api.DB) != proof.ErrTriggerHeld {
			t.Fatal("registration hold lost")
		}
		t.Log(h.name, h.hash, "rollback, stale approval rejection, retry, replay, prior catalog refusal, activation held")
	}
	restore("ops_staging_restored", dump())
	restored := connect("ops_staging_restored", "superso_staging_ddl")
	ready(connect("ops_staging_restored", "superso_stage_local"), connect("ops_staging_restored", "superso_stage_media"), catalog, true)
	var ok bool
	if restored.QueryRow(`SELECT (SELECT count(*) FROM schema_migrations)=$1 AND
(SELECT count(*) FROM schema_migration_attempts WHERE outcome='failed')=3 AND
(SELECT count(*) FROM schema_migration_attempts WHERE outcome='applied')=$1
AND to_regprocedure('public.functions_impl013_source()') IS NOT NULL`, len(catalog)).Scan(&ok) != nil || !ok {
		t.Fatal("restore ledger")
	}
	t.Log("restored catalog", plan(catalog).CatalogSHA256, "restricted API and Media ready")

	restore("ops_staging", baseline)
	oldAPI, oldMedia := connect("ops_staging", "superso_stage_local"), connect("ops_staging", "superso_stage_media")
	ready(oldAPI, oldMedia, all, true)
	ready(oldAPI, oldMedia, catalog, false)
	if oldAPI.QueryRow("SELECT to_regprocedure('public.functions_impl011_shape(jsonb)') IS NULL AND (SELECT count(*) FROM schema_migrations)=$1", len(all)).Scan(&ok) != nil || !ok {
		t.Fatal("prior image")
	}
	t.Log("restored pre-upgrade baseline accepts registered catalog only")
}
