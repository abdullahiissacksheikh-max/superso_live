package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
)

func stagePreflightPG(t *testing.T) *database.DB {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace MGMT_CORE_TEST_DSN required")
	}
	u, err := url.Parse(raw)
	socket := filepath.Join("/Users/abdullahi/Desktop/superso_live", ".run/p10/socket")
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Query().Get("host") != socket || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" {
		t.Fatal("refusing nonfixture stage preflight database")
	}
	for key := range u.Query() {
		if key != "host" && key != "port" && key != "user" && key != "sslmode" {
			t.Fatal("unexpected fixture option")
		}
	}
	master, err := database.Connect(raw)
	if err != nil {
		t.Fatal("fixture unavailable")
	}
	schema := "preflight_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = master.Exec("CREATE SCHEMA " + schema); err != nil {
		master.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { master.Exec("DROP SCHEMA " + schema + " CASCADE"); master.Close() })
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(u.String())
	if err != nil {
		t.Fatal("fixture schema unavailable")
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func preflightCatalog() []migrations.Migration {
	return []migrations.Migration{{Name: "database_001", SQL: "CREATE TABLE must_not_run(secret text)"}, {Name: "database_005_rule_revisions", SQL: "invalid migration must never run"}}
}
func TestStagePreflightRejectsUnsafeStageBeforeDatabase(t *testing.T) {
	for _, stage := range []string{"production", "", "test", "Development", "staging ", "unknown"} {
		if _, err := runStagePreflight(context.Background(), nil, stage, preflightCatalog()); err == nil || err.Error() != "stage preflight requires development or staging" {
			t.Fatal("unsafe stage reached database")
		}
	}
	for _, catalog := range [][]migrations.Migration{{{Name: "private://invalid"}}, {{Name: "database_001"}, {Name: "database_001"}}} {
		if _, err := runStagePreflight(context.Background(), nil, "development", catalog); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("invalid canonical catalog accepted or disclosed")
		}
	}
}
func TestStagePreflightAcceptsActualCanonicalCatalogBeforeDatabase(t *testing.T) {
	if _, err := runStagePreflight(context.Background(), nil, "development", applicationMigrations()); err == nil || err.Error() != "stage preflight database unavailable" {
		t.Fatal("actual application migration catalog rejected")
	}
}

func TestStagePreflightMissingSchemaDoesNotCreateLedger(t *testing.T) {
	db := stagePreflightPG(t)
	report, err := runStagePreflight(context.Background(), db, "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if report.LedgerPresent || report.LedgerCompatible || len(report.PendingNames) != 2 || len(report.AppliedNames) != 0 {
		t.Fatal("missing ledger was treated as applied")
	}
	for _, present := range report.RequiredTables {
		if present {
			t.Fatal("preflight manufactured schema")
		}
	}
	for _, count := range report.Counts {
		if count.Status != "missing_table" || count.Count != nil {
			t.Fatal("missing count falsely reported zero")
		}
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM pg_tables WHERE schemaname=current_schema()`).Scan(&n); err != nil || n != 0 {
		t.Fatal("preflight executed DDL")
	}
}
func TestStagePreflightKnownSchemaCountsAndRedacts(t *testing.T) {
	db := stagePreflightPG(t)
	_, err := db.Exec(`
 CREATE TABLE schema_migrations(name varchar(255));
 INSERT INTO schema_migrations VALUES('database_001'),('future_999_extra'),('synthetic-private://not-a-migration');
 CREATE TABLE projects(id uuid,status text);
 INSERT INTO projects VALUES('00000000-0000-0000-0000-000000000001','active'),('00000000-0000-0000-0000-000000000002','inactive');
 CREATE TABLE db_rules(project_id uuid,collection text,rules jsonb);
 INSERT INTO db_rules SELECT '00000000-0000-0000-0000-000000000001',p,'{"private":"synthetic-rule-body"}' FROM unnest(ARRAY[NULL,NULL,'','notes','users/u1/posts','users/{id}/posts','found'])p;
 CREATE TABLE db_collections(project_id uuid,path text);
 INSERT INTO db_collections VALUES('00000000-0000-0000-0000-000000000001','found'),('00000000-0000-0000-0000-000000000002','notes');
 CREATE TABLE management_operations(state text);
 INSERT INTO management_operations VALUES('queued'),('running'),('recovery_required'),('succeeded');
 CREATE TABLE db_index_jobs(state text);
 INSERT INTO db_index_jobs VALUES('queued'),('building'),('prepared'),('activated'),('recovery_required'),('completed');
 CREATE TABLE db_indexes(project_id uuid,state text,physical_verified bool,index_type text,ttl jsonb);
 INSERT INTO db_indexes VALUES('00000000-0000-0000-0000-000000000001','ready',true,'ttl','{"state":"active"}'),('00000000-0000-0000-0000-000000000002','ready',true,'ttl','{"state":"active"}'),('00000000-0000-0000-0000-000000000001','ready',false,'ttl','{"state":"active"}');
 CREATE TABLE notification_queue(status varchar(32),next_attempt_at timestamptz,attempts int,max_attempts int);
 INSERT INTO notification_queue VALUES('pending',NOW()-INTERVAL '1 hour',0,3),('pending',NOW()+INTERVAL '1 hour',0,3),('pending',NOW()-INTERVAL '1 hour',3,3),('processing',NOW()-INTERVAL '1 hour',0,3);
 CREATE TABLE notification_schedules(status varchar(32),next_run_at timestamptz);
 INSERT INTO notification_schedules VALUES('active',NOW()-INTERVAL '1 hour'),('active',NOW()+INTERVAL '1 hour'),('paused',NOW()-INTERVAL '1 hour');
 CREATE TABLE live_sessions(status text);
 INSERT INTO live_sessions VALUES('scheduled'),('live'),('waiting'),('ended');
 CREATE TABLE db_document_realtime_outbox(delivered_at timestamptz);
 INSERT INTO db_document_realtime_outbox VALUES(NULL),(NOW());`)
	if err != nil {
		t.Fatal(err)
	}
	report, err := runStagePreflight(context.Background(), db, "staging", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !report.LedgerPresent || !report.LedgerCompatible || len(report.AppliedNames) != 1 || report.AppliedNames[0] != "database_001" || len(report.PendingNames) != 1 || report.PendingNames[0] != "database_005_rule_revisions" || len(report.UnexpectedLedgerNames) != 1 || report.UnexpectedLedgerNames[0] != "future_999_extra" || report.OmittedUnexpectedLedgerNames != 1 {
		t.Fatal("ledger diff incorrect")
	}
	expected := map[string]int64{"duplicate_default_rule_groups": 1, "duplicate_normalized_rule_groups": 1, "empty_rule_scopes": 1, "nonconcrete_rule_scopes": 2, "orphan_concrete_rule_scopes": 2, "management_active_operations": 3, "index_active_jobs": 5, "active_verified_ttl_indexes": 1, "notification_due_queue": 1, "notification_due_schedules": 1, "media_active_sessions": 3, "realtime_pending_outbox": 1}
	for name, want := range expected {
		got := report.Counts[name]
		if got.Status != "available" || got.Count == nil || *got.Count != want {
			t.Fatalf("incorrect aggregate %s", name)
		}
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"synthetic-private", "synthetic-rule-body", "00000000-0000-0000-0000-000000000001", "users/u1/posts"} {
		if strings.Contains(string(encoded), private) {
			t.Fatal("report exposed row/invalid ledger content")
		}
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&n); err != nil || n != 3 {
		t.Fatal("ledger was modified")
	}
	var exists bool
	if err = db.QueryRow(`SELECT to_regclass('must_not_run') IS NOT NULL`).Scan(&exists); err != nil || exists {
		t.Fatal("canonical SQL was executed")
	}
}
func TestStagePreflightUnsupportedSchemaIsExplicit(t *testing.T) {
	db := stagePreflightPG(t)
	if _, err := db.Exec(`CREATE TABLE schema_migrations(name int);CREATE TABLE management_operations(state int);CREATE VIEW live_sessions AS SELECT 'live'::text AS status;CREATE TABLE db_rules(collection text)`); err != nil {
		t.Fatal(err)
	}
	report, err := runStagePreflight(context.Background(), db, "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !report.LedgerPresent || report.LedgerCompatible {
		t.Fatal("unsupported ledger was accepted")
	}
	for _, name := range []string{"management_active_operations", "media_active_sessions", "duplicate_default_rule_groups"} {
		count := report.Counts[name]
		if count.Status != "unsupported_schema" || count.Count != nil {
			t.Fatal("unsupported inventory falsely reported zero")
		}
	}
}
func TestStagePreflightLockAndContextFailuresAreBoundedAndSafe(t *testing.T) {
	db := stagePreflightPG(t)
	if _, err := db.Exec(`CREATE TABLE db_rules(project_id uuid,collection text)`); err != nil {
		t.Fatal(err)
	}
	lock, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Rollback()
	if _, err = lock.Exec(`LOCK TABLE db_rules IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = runStagePreflight(context.Background(), db, "development", preflightCatalog())
	// Relations are locked before anything is read, so a held lock stops the
	// run at that step (see the relation-lock cases in stage_rule_baseline_test).
	var step *stagePreflightStepError
	if err == nil || time.Since(start) > 4*time.Second || err.Error() != "stage preflight schema inventory failed" ||
		!errors.As(err, &step) || step.diagnostic.Step != "relation_lock" || step.diagnostic.SQLState != "55P03" {
		t.Fatalf("locked snapshot did not fail bounded and safely: %v after %s", err, time.Since(start))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = runStagePreflight(ctx, db, "staging", preflightCatalog())
	if err == nil || strings.Contains(err.Error(), "db_rules") || strings.Contains(err.Error(), "SQLSTATE") {
		t.Fatal("cancelled snapshot leaked database diagnostic")
	}
}

func ruleRevisionBaseline(t *testing.T, db *database.DB) {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE projects(id uuid PRIMARY KEY);CREATE TABLE schema_migrations(name varchar(255));INSERT INTO schema_migrations VALUES('database_005')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(dbmigrations.All[0].SQL); err != nil {
		t.Fatal(err)
	}
}
func applyRuleRevisionFixture(t *testing.T, db *database.DB) {
	t.Helper()
	for _, migration := range dbmigrations.All {
		if migration.Name == "database_005_rule_revisions" {
			if _, err := db.Exec(migration.SQL); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("canonical005 fixture unavailable")
}
func TestStagePreflightRuleRevisionUnknownOldLedgerNeverAliases(t *testing.T) {
	db := stagePreflightPG(t)
	ruleRevisionBaseline(t, db)
	report, err := runStagePreflight(context.Background(), db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	state := report.RuleRevisionMigration
	if state.Status != "no_name_collisions_detected" || state.PrerequisitesStatus != "available" || state.LedgerRecorded {
		t.Fatal("unknown old ledger treated as canonical migration")
	}
	if len(report.UnexpectedLedgerNames) != 1 || report.UnexpectedLedgerNames[0] != "database_005" {
		t.Fatal("unknown ledger name removed or remapped")
	}
	for _, present := range state.Objects {
		if present {
			t.Fatal("invented005 object presence")
		}
	}
	var retained string
	if err = db.QueryRow(`SELECT name FROM schema_migrations`).Scan(&retained); err != nil || retained != "database_005" {
		t.Fatal("ledger inventory modified alias")
	}
}
func TestStagePreflightRuleRevisionPartialAndFullObjectsAreCollisions(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "partial", true: "full"}[full], func(t *testing.T) {
			db := stagePreflightPG(t)
			ruleRevisionBaseline(t, db)
			if full {
				applyRuleRevisionFixture(t, db)
			} else {
				if _, err := db.Exec(`ALTER TABLE db_rules ADD COLUMN head_revision text`); err != nil {
					t.Fatal(err)
				}
			}
			report, err := runStagePreflight(context.Background(), db, "staging", applicationMigrations())
			if err != nil {
				t.Fatal(err)
			}
			state := report.RuleRevisionMigration
			if state.Status != "name_collision_detected" || state.LedgerRecorded || !state.Objects["column:db_rules.head_revision"] {
				t.Fatal("pending schema collision missed")
			}
			if full {
				for name, present := range state.Objects {
					if !present {
						t.Fatalf("canonical005 presence missing %s", name)
					}
				}
			}
			if len(report.UnexpectedLedgerNames) != 1 || report.UnexpectedLedgerNames[0] != "database_005" {
				t.Fatal("full object presence inferred ledger alias")
			}
		})
	}
}
func TestStagePreflightRuleRevisionRecordedPresenceRemainsUnverified(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "recorded_missing", true: "recorded_present"}[full], func(t *testing.T) {
			db := stagePreflightPG(t)
			ruleRevisionBaseline(t, db)
			if _, err := db.Exec(`INSERT INTO schema_migrations VALUES('database_005_rule_revisions')`); err != nil {
				t.Fatal(err)
			}
			if full {
				applyRuleRevisionFixture(t, db)
			}
			report, err := runStagePreflight(context.Background(), db, "development", applicationMigrations())
			if err != nil {
				t.Fatal(err)
			}
			want := "recorded_objects_missing"
			if full {
				want = "recorded_objects_present_unverified"
			}
			if !report.RuleRevisionMigration.LedgerRecorded || report.RuleRevisionMigration.Status != want {
				t.Fatal("recorded presence distinction lost")
			}
		})
	}
}
func TestStagePreflightRuleRevisionPrerequisitesAreExplicit(t *testing.T) {
	db := stagePreflightPG(t)
	report, err := runStagePreflight(context.Background(), db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if report.RuleRevisionMigration.Status != "prerequisites_missing" || report.RuleRevisionMigration.PrerequisitesStatus != "missing_table" {
		t.Fatal("missing005 prerequisites assumed ready")
	}
	if _, err = db.Exec(`CREATE TABLE projects(id uuid);CREATE TABLE db_rules(id uuid,project_id uuid,collection text,rules jsonb,version int,is_deployed bool,updated_at timestamptz)`); err != nil {
		t.Fatal(err)
	}
	report, err = runStagePreflight(context.Background(), db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	state := report.RuleRevisionMigration
	if state.Status != "prerequisites_unsupported" || state.PrerequisitesStatus != "unsupported_schema" || !state.Prerequisites["projects_id_column"] || state.Prerequisites["projects_id_reference_key"] {
		t.Fatal("missingFK target key assumed compatible")
	}
	if _, err = db.Exec(`ALTER TABLE projects ADD PRIMARY KEY(id);ALTER TABLE db_rules ALTER COLUMN version TYPE bigint`); err != nil {
		t.Fatal(err)
	}
	report, err = runStagePreflight(context.Background(), db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if report.RuleRevisionMigration.Prerequisites["db_rules_columns"] {
		t.Fatal("noncanonical prerequisite column type assumed compatible")
	}
}
func TestStagePreflightRuleRevisionNamesAreRelationAndNamespaceScoped(t *testing.T) {
	db := stagePreflightPG(t)
	ruleRevisionBaseline(t, db)
	other := "preflight_other_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := db.Exec("CREATE SCHEMA " + other); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Exec("DROP SCHEMA " + other + " CASCADE") })
	setup := fmt.Sprintf(`CREATE TABLE shadow_revisions(id int CONSTRAINT db_rules_nonempty_collection CHECK(id>0));CREATE TABLE shadow_events(id int CONSTRAINT db_rules_normalized_scope_unique CHECK(id>0));CREATE FUNCTION shadow_history_hook() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;CREATE TRIGGER db_rule_revisions_immutable BEFORE UPDATE ON shadow_revisions FOR EACH ROW EXECUTE FUNCTION shadow_history_hook();CREATE TRIGGER db_rule_events_immutable BEFORE UPDATE ON shadow_events FOR EACH ROW EXECUTE FUNCTION shadow_history_hook();CREATE TABLE %s.db_rule_events(id int);CREATE FUNCTION %s.db_rule_history_immutable() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;`, other, other)
	if _, err := db.Exec(setup); err != nil {
		t.Fatal(err)
	}
	report, err := runStagePreflight(context.Background(), db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if report.RuleRevisionMigration.Status != "no_name_collisions_detected" {
		t.Fatal("unrelated relation or namespace produced collision")
	}
	for name, present := range report.RuleRevisionMigration.Objects {
		if present {
			t.Fatalf("wrong relation/namespace qualified fixed object %s", name)
		}
	}
	// A UNIQUE constraint creates a schema-wide index name. That relation name
	// really does collide even when attached to a different table.
	if _, err := db.Exec(`CREATE INDEX db_rules_normalized_scope_unique ON shadow_events(id)`); err != nil {
		t.Fatal(err)
	}
	report, err = runStagePreflight(context.Background(), db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	state := report.RuleRevisionMigration
	if state.Status != "name_collision_detected" || !state.Objects["relation:db_rules_normalized_scope_unique"] || state.Objects["constraint:db_rules.db_rules_normalized_scope_unique"] {
		t.Fatal("constraint/index namespace distinctions lost")
	}
}
