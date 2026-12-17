package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/repository"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/testsupport"
)

// This is a known canonical 001–004 fixture with an unknown-name ledger marker.
// It does not reconstruct the SQL or actual schema of historical database_005.
func legacyMigrationFixture(t *testing.T) *database.DB {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit disposable workspace migration fixture required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture legacy migration database")
	}
	for key, values := range u.Query() {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			t.Fatal("refusing legacy migration fixture options")
		}
	}
	master, e := database.Connect(raw)
	if e != nil {
		t.Fatal("legacy migration fixture unavailable")
	}
	if e = testsupport.EnsurePublicUUIDExtension(context.Background(), master); e != nil {
		master.Close()
		t.Fatal(e)
	}
	schema := "legacy_migration_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = master.Exec("CREATE SCHEMA " + schema); e != nil {
		master.Close()
		t.Fatal("legacy migration schema unavailable")
	}
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		master.Exec("DROP SCHEMA " + schema + " CASCADE")
		master.Close()
		t.Fatal("legacy migration schema connection unavailable")
	}
	t.Cleanup(func() { db.Close(); master.Exec("DROP SCHEMA " + schema + " CASCADE"); master.Close() })
	return db
}

func TestLegacyMigrationRunnerPreservesKnownLegacyStateAndUnknownLedger(t *testing.T) {
	db := legacyMigrationFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	runner := migrations.NewRunner(db)
	baseline := append([]migrations.Migration{}, adminmigrations.All...)
	baseline = append(baseline, projectmigrations.All...)
	for _, m := range dbmigrations.All {
		if m.Name == "database_001" || m.Name == "database_002" || m.Name == "database_003" || m.Name == "database_004" {
			baseline = append(baseline, m)
		}
	}
	if e := runner.Run(ctx, baseline); e != nil {
		t.Fatal("canonical old-schema baseline failed", e)
	}
	owner, project, collection := uuid.New(), uuid.New(), uuid.New()
	if _, e := db.ExecContext(ctx, `INSERT INTO admins(id,username,email,password_hash,full_name,role,created_at,updated_at)VALUES($1,'legacy_fixture','legacy@example.invalid','synthetic-not-a-password','Legacy fixture','developer','2020-01-01Z','2020-01-02Z')`, owner); e != nil {
		t.Fatal("legacy owner fixture failed", e)
	}
	if _, e := db.ExecContext(ctx, `INSERT INTO projects(id,developer_id,name,slug,description,created_at,updated_at)VALUES($1,$2,'Legacy fixture','legacy-fixture','retained ownership','2020-01-03Z','2020-01-04Z')`, project, owner); e != nil {
		t.Fatal(e)
	}
	if _, e := db.ExecContext(ctx, `INSERT INTO db_collections(id,project_id,path,name,document_count,size_bytes,created_at,updated_at)VALUES($1,$2,'notes','notes',1,23,'2020-01-05Z','2020-01-06Z')`, collection, project); e != nil {
		t.Fatal(e)
	}
	for _, scope := range []string{"notes", "orphan_live", "orphan_draft"} {
		id := uuid.New()
		if _, e := db.ExecContext(ctx, `INSERT INTO db_documents(id,project_id,collection,doc_id,path,data,version,size_bytes,created_by,updated_by,created_at,updated_at)VALUES($1,$2,$3,'retained',$3||'/retained','{"title":"synthetic retained","n":9007199254740993}',7,23,'fixture-user','fixture-editor','2020-02-01Z','2020-02-02Z')`, id, project, scope); e != nil {
			t.Fatal(e)
		}
		if _, e := db.ExecContext(ctx, `INSERT INTO db_document_history(id,project_id,document_id,document_path,version,operation,data,changed_by,changed_by_type,created_at)VALUES($1,$2,$3,$4,6,'update','{"title":"previous"}','fixture-editor','dashboard','2020-02-02Z')`, uuid.New(), project, id, scope+"/retained"); e != nil {
			t.Fatal(e)
		}
	}
	for _, r := range []struct {
		scope    any
		body     string
		version  int
		deployed bool
	}{{nil, `{"read":false,"write":false}`, 2, true}, {"orphan_live", `{"read":"auth","write":"auth","create":false}`, 7, true}, {"orphan_draft", `{"read":true,"write":true}`, 4, false}} {
		if _, e := db.ExecContext(ctx, `INSERT INTO db_rules(id,project_id,collection,rules,version,is_deployed,deployed_at,deployed_by,created_at,updated_at)VALUES($1,$2,$3,$4,$5,$6,CASE WHEN $6 THEN '2020-03-03Z'::timestamptz ELSE NULL END,CASE WHEN $6 THEN 'fixture-deployer' ELSE NULL END,'2020-03-01Z','2020-03-02Z')`, uuid.New(), project, r.scope, r.body, r.version, r.deployed); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := db.ExecContext(ctx, `INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields,status,pg_index_name,query_count,last_used_at,created_at,updated_at)VALUES($1,$2,'notes','legacy_ready','single_field','[{"field":"title","type":"string","order":"ASC"}]','ready','legacy_fixture_not_built',19,'2020-04-03Z','2020-04-01Z','2020-04-02Z')`, uuid.New(), project); e != nil {
		t.Fatal(e)
	}
	// Deliberately record only an unknown historical identifier, never guess its SQL.
	if _, e := db.ExecContext(ctx, `INSERT INTO schema_migrations(name,applied_at)VALUES('database_005','2020-05-01Z')`); e != nil {
		t.Fatal(e)
	}
	queries := map[string]string{
		"owner":     `SELECT to_jsonb(a)::text FROM admins a WHERE id=$1`,
		"project":   `SELECT to_jsonb(p)::text FROM projects p WHERE id=$1`,
		"documents": `SELECT jsonb_agg(to_jsonb(d) ORDER BY id)::text FROM db_documents d WHERE project_id=$1`,
		"history":   `SELECT jsonb_agg(to_jsonb(h) ORDER BY id)::text FROM db_document_history h WHERE project_id=$1`,
		// These are exactly the additive columns in canonical006/005/007. No
		// existing field, timestamp, identifier or data value is normalized away.
		"collections": `SELECT jsonb_agg(to_jsonb(c)-ARRAY['is_managed','managed_revision','managed_tombstone','managed_delete_root'] ORDER BY id)::text FROM db_collections c WHERE project_id=$1`,
		"rules":       `SELECT jsonb_agg(to_jsonb(r)-ARRAY['scope_key','head_revision','live_rules','live_revision','is_deleted'] ORDER BY id)::text FROM db_rules r WHERE project_id=$1`,
		"indexes":     `SELECT jsonb_agg(to_jsonb(i)-ARRAY['revision','state','implementation_state','definition_fingerprint','generation','physical_verified','constraint_enforced','physical_names','supported_query_signatures','expire_after_seconds','ttl'] ORDER BY id)::text FROM db_indexes i WHERE project_id=$1`,
	}
	before := map[string]string{}
	for name, query := range queries {
		id := project
		if name == "owner" {
			id = owner
		}
		before[name] = legacyMigrationRecord(t, db, query, id)
	}
	oldLedger := legacyMigrationRecord(t, db, `SELECT jsonb_agg(to_jsonb(m) ORDER BY id)::text FROM schema_migrations m`)
	unknown := legacyMigrationRecord(t, db, `SELECT to_jsonb(m)::text FROM schema_migrations m WHERE name='database_005'`)
	catalog := applicationMigrations()
	if e := runner.Run(ctx, catalog); e != nil {
		t.Fatal("pending canonical catalog failed over supported legacy fixture", e)
	}
	fullLedger := legacyMigrationRecord(t, db, `SELECT jsonb_agg(to_jsonb(m) ORDER BY id)::text FROM schema_migrations m`)
	imported := legacyMigrationRecord(t, db, `SELECT jsonb_build_object('revisions',(SELECT jsonb_agg(to_jsonb(r) ORDER BY project_id,scope_key,revision) FROM db_rule_revisions r),'events',(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM db_rule_events e))::text`)
	if e := runner.Run(ctx, catalog); e != nil {
		t.Fatal("second canonical runner pass did not skip recorded migrations", e)
	}
	if legacyMigrationRecord(t, db, `SELECT jsonb_agg(to_jsonb(m) ORDER BY id)::text FROM schema_migrations m`) != fullLedger || legacyMigrationRecord(t, db, `SELECT to_jsonb(m)::text FROM schema_migrations m WHERE name='database_005'`) != unknown {
		t.Fatal("canonical runner rewrote or aliased ledger records")
	}
	if legacyMigrationRecord(t, db, `SELECT jsonb_agg(to_jsonb(m) ORDER BY id)::text FROM schema_migrations m WHERE name='database_005' OR name IN ('admin_001_create_admins_table','admin_002_developer_access','admin_003_developer_login_policy','admin_004_website_login_settings','project_001_create_projects_table','database_001','database_002','database_003','database_004')`) != oldLedger {
		t.Fatal("pre-existing canonical migration ledger changed")
	}
	legacyMigrationCount(t, db, `SELECT count(*) FROM schema_migrations`, len(catalog)+1)
	legacyMigrationCount(t, db, `SELECT count(*) FROM schema_migrations WHERE name='database_005_rule_revisions'`, 1)
	for name, query := range queries {
		id := project
		if name == "owner" {
			id = owner
		}
		if legacyMigrationRecord(t, db, query, id) != before[name] {
			t.Fatalf("migration changed original %s fields", name)
		}
	}
	legacyMigrationCount(t, db, `SELECT count(*) FROM db_rule_revisions v JOIN db_rules r ON r.project_id=v.project_id AND r.scope_key=v.scope_key AND r.version=v.revision WHERE v.rules=r.rules AND v.source='migration' AND v.actor_id='migration:unknown' AND v.created_at=r.updated_at`, 3)
	legacyMigrationCount(t, db, `SELECT count(*) FROM db_rule_events e JOIN db_rules r ON r.project_id=e.project_id AND r.scope_key=e.scope_key WHERE e.head_revision=1 AND e.revision IS NOT DISTINCT FROM (CASE WHEN r.is_deployed THEN r.version ELSE NULL END) AND e.event='migration' AND e.actor_id='migration:unknown' AND e.created_at=r.updated_at`, 3)
	if legacyMigrationRecord(t, db, `SELECT jsonb_build_object('revisions',(SELECT jsonb_agg(to_jsonb(r) ORDER BY project_id,scope_key,revision) FROM db_rule_revisions r),'events',(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM db_rule_events e))::text`) != imported {
		t.Fatal("idempotent migration pass changed imported rule history")
	}
	rules := repository.NewRulesRepository(db).(repository.TransactionalRulesRepository)
	liveScope, draftScope := "orphan_live", "orphan_draft"
	live, e := rules.GetLive(ctx, project, &liveScope)
	if e != nil || !live.IsDeployed || live.HeadRevision != 1 || live.LiveRevision == nil || *live.LiveRevision != 7 || live.Rules.Read != "auth" || live.Rules.Write != "auth" {
		t.Fatal("deployed orphan expression changed", e)
	}
	draft, e := rules.Get(ctx, project, &draftScope)
	if e != nil || draft.Version != 4 || draft.IsDeployed || draft.Rules.Read != true || draft.Rules.Write != true || draft.LiveRules != nil || draft.LiveRevision != nil {
		t.Fatal("undeployed orphan draft changed or activated", e)
	}
	effectiveDraft, e := rules.GetLive(ctx, project, &draftScope)
	if e != nil || effectiveDraft.IsDeployed || effectiveDraft.Rules.Read != false || effectiveDraft.Rules.Write != false {
		t.Fatal("undeployed draft gained effective authority", e)
	}
	defaultRule, e := rules.GetLive(ctx, project, nil)
	if e != nil || !defaultRule.IsDeployed || defaultRule.Rules.Read != false || defaultRule.Rules.Write != false {
		t.Fatal("default deny changed", e)
	}
	legacyMigrationCount(t, db, `SELECT count(*) FROM db_collections WHERE path IN ('orphan_live','orphan_draft')`, 0)
	legacyMigrationCount(t, db, `SELECT count(*) FROM db_collections WHERE is_managed OR managed_tombstone`, 0)
	legacyMigrationCount(t, db, `SELECT count(*) FROM db_indexes WHERE status='ready' AND state='declared' AND implementation_state='legacy_definition' AND revision=1 AND generation=0 AND NOT physical_verified AND NOT constraint_enforced AND physical_names='[]'::jsonb AND supported_query_signatures='[]'::jsonb AND definition_fingerprint=''`, 1)
	legacyMigrationCount(t, db, `SELECT count(*) FROM db_index_jobs`, 0)
	legacyMigrationCount(t, db, `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND (left(c.relname,4)='sxi_' OR c.relname='legacy_fixture_not_built')`, 0)
	legacyMigrationCount(t, db, `SELECT count(*) FROM management_operations`, 0)
	legacyMigrationCount(t, db, `SELECT count(*) FROM management_dashboard_intents`, 0)
	for _, table := range []string{"db_rule_revisions", "db_rule_events"} {
		if _, e := db.ExecContext(ctx, "UPDATE "+table+" SET actor_id=actor_id"); e == nil {
			t.Fatal("imported rule history accepted rewrite")
		}
	}
}

func legacyMigrationRecord(t *testing.T, db *database.DB, query string, args ...any) string {
	t.Helper()
	var record string
	if e := db.QueryRow(query, args...).Scan(&record); e != nil {
		t.Fatal("legacy migration observation failed", e)
	}
	return record
}

func legacyMigrationCount(t *testing.T, db *database.DB, query string, expected int) {
	t.Helper()
	var count int
	if e := db.QueryRow(query).Scan(&count); e != nil || count != expected {
		t.Fatalf("legacy migration invariant count=%d expected=%d error=%v", count, expected, e)
	}
}
