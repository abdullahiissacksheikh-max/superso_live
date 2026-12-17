package service_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

type plannerCaptureKey struct{}
type plannerStatement struct {
	sql        string
	args       []any
	rawArgs    []any
	exec       bool
	protocolOK bool
}
type plannerCapture struct {
	mu         sync.Mutex
	statements []plannerStatement
}
type plannerTracer struct{}

func (plannerTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if capture, ok := ctx.Value(plannerCaptureKey{}).(*plannerCapture); ok {
		upper := strings.ToUpper(strings.TrimSpace(data.SQL))
		if (strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, `WITH "SUPERSO_FILTERED" AS MATERIALIZED (`)) && strings.Contains(upper, "FROM DB_DOCUMENTS") {
			capture.mu.Lock()
			capture.statements = append(capture.statements, plannerNormalizeStatement(data.SQL, data.Args))
			capture.mu.Unlock()
		}
	}
	return ctx
}

// TraceQueryStart runs before pgx removes driver protocol options. Keep SQL
// bindings separate, recognize only the verified stdlib formats and optional Exec.
func plannerNormalizeStatement(query string, raw []any) plannerStatement {
	s := plannerStatement{sql: query, rawArgs: append([]any(nil), raw...)}
	if len(raw) == 0 {
		return s
	}
	if _, ok := raw[0].(pgx.QueryResultFormatsByOID); !ok {
		return s
	}
	s.protocolOK = true
	bindings := raw[1:]
	if len(bindings) > 0 {
		if mode, ok := bindings[0].(pgx.QueryExecMode); ok {
			if mode != pgx.QueryExecModeExec {
				s.protocolOK = false
				return s
			}
			s.exec = true
			bindings = bindings[1:]
		}
	}
	// Every captured canonical document query begins with the scoped UUID and
	// collection bindings. A second protocol option is not a SQL binding.
	if len(bindings) < 2 {
		s.protocolOK = false
		return s
	}
	if _, ok := bindings[0].(uuid.UUID); !ok {
		s.protocolOK = false
		return s
	}
	if _, ok := bindings[1].(string); !ok {
		s.protocolOK = false
		return s
	}
	s.args = append([]any(nil), bindings...)
	return s
}
func plannerDriverArgs(s plannerStatement) []any {
	if s.exec {
		return append([]any{pgx.QueryExecModeExec}, s.args...)
	}
	return s.args
}
func (plannerTracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func plannerFixtureDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid planner fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/prog_qa_query_plan_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("refusing nonfixture planner database")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid planner fixture options")
		}
	}
	return u, nil
}

func TestPROG14PlannerFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///prog_qa_query_plan_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if _, err := plannerFixtureDSN(valid); err != nil {
		t.Fatal("canonical owned planner fixture rejected")
	}
	for _, raw := range []string{"", strings.Replace(valid, "postgres:///", "postgres://localhost/", 1), strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1), strings.Replace(valid, "prog_qa_query_plan_", "prog12_core_", 1), strings.Replace(valid, strings.Repeat("a", 32), "short", 1), strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1), strings.Replace(valid, "55510", "5432", 1), strings.Replace(valid, "user=postgres", "user=other", 1), strings.Replace(valid, "sslmode=disable", "sslmode=require", 1), valid + "&host=%2Ftmp", valid + "&search_path=public", valid + "&bad=%ZZ", valid + "#fragment"} {
		if _, err := plannerFixtureDSN(raw); err == nil {
			t.Fatal("unsafe planner fixture accepted")
		}
	}
}

func plannerFixture(t *testing.T) (*database.DB, uuid.UUID, service.ManagedIndexService) {
	t.Helper()
	raw := os.Getenv("PROG14_QUERY_PLAN_TEST_DSN")
	if raw == "" {
		t.Skip("explicit newly allocated PROG14_QUERY_PLAN_TEST_DSN required")
	}
	if application := os.Getenv("DATABASE_URL"); application != "" && application == raw {
		t.Fatal("refusing application database as planner fixture")
	}
	u, err := plannerFixtureDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	master, err := database.Connect(raw)
	if err != nil {
		t.Fatal("planner fixture connection unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var name, user, port, sockets string
	var unix, empty bool
	metadata, err := master.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		master.Close()
		t.Fatal("planner metadata observation unavailable")
	}
	err = metadata.QueryRowContext(ctx, `SELECT current_database(),current_user,inet_server_addr() IS NULL,current_setting('port'),current_setting('unix_socket_directories'),NOT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname !~ '^pg_' AND n.nspname<>'information_schema' AND c.relkind IN ('r','p','m','f','v','S'))`).Scan(&name, &user, &unix, &port, &sockets, &empty)
	metadata.Rollback()
	if err != nil || name != strings.TrimPrefix(u.Path, "/") || user != "postgres" || !unix || port != "55510" || sockets != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || !empty {
		master.Close()
		t.Fatal("planner server must be exact and freshly empty")
	}
	schema := "planner_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = master.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		master.Close()
		t.Fatal("owned planner schema unavailable")
	}
	var db *database.DB
	t.Cleanup(func() {
		if db != nil {
			db.Close()
		}
		if t.Failed() {
			t.Logf("preserved failed owned planner schema %s for diagnosis", schema)
			master.Close()
			return
		}
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := master.ExecContext(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("owned planner schema retained after cleanup failure: %s", schema)
		}
		var exists bool
		if err := master.QueryRowContext(cleanup, `SELECT EXISTS(SELECT 1 FROM pg_namespace WHERE nspname=$1)`, schema).Scan(&exists); err != nil || exists {
			t.Errorf("owned planner schema removal unverified: %s", schema)
		}
		master.Close()
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	config, err := pgx.ParseConfig(u.String())
	if err != nil {
		t.Fatal("planner traced fixture configuration invalid")
	}
	config.Tracer = plannerTracer{}
	db = &database.DB{DB: stdlib.OpenDB(*config)}
	setup, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	if _, err = db.ExecContext(setup, `CREATE TABLE projects(id uuid PRIMARY KEY,status text NOT NULL DEFAULT 'active');CREATE TABLE project_policies(project_id uuid,name text,expression jsonb)`); err != nil {
		t.Fatal(err)
	}
	if err = migrations.NewRunner(db).Run(setup, dbmigrations.All); err != nil {
		t.Fatal(err)
	}
	project, other := uuid.New(), uuid.New()
	if _, err = db.ExecContext(setup, `INSERT INTO projects(id)VALUES($1),($2)`, project, other); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(setup, `INSERT INTO db_collections(project_id,path,name)VALUES($1,'planner_items','planner_items'),($1,'other_items','other_items'),($2,'planner_items','planner_items')`, project, other); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(setup, `INSERT INTO db_documents(project_id,collection,doc_id,path,data,created_at,updated_at) SELECT $1,'planner_items',lpad(i::text,6,'0'),'planner_items/'||lpad(i::text,6,'0'),jsonb_build_object('n',i,'body',CASE WHEN i=40000 THEN 'rare needle token' ELSE 'common content' END,'pad',repeat('x',96)),'2020-01-01Z'::timestamptz+i*interval '1 microsecond','2020-01-01Z'::timestamptz+i*interval '1 microsecond' FROM generate_series(1,40000)i`, project); err != nil {
		t.Fatal(err)
	}
	for _, pair := range []struct {
		project    uuid.UUID
		collection string
	}{{other, "planner_items"}, {project, "other_items"}} {
		if _, err = db.ExecContext(setup, `INSERT INTO db_documents(project_id,collection,doc_id,path,data) SELECT $1,$2,'noise-'||i::text,$2||'/noise-'||i::text,'{"n":40000,"body":"rare needle token"}'::jsonb FROM generate_series(1,1000)i`, pair.project, pair.collection); err != nil {
			t.Fatal(err)
		}
	}
	svc := service.NewDatabaseServices(db).Index.(service.ManagedIndexService)
	return db, project, svc
}

type plannerNode struct {
	NodeType      string        `json:"Node Type"`
	IndexName     string        `json:"Index Name,omitempty"`
	RelationName  string        `json:"Relation Name,omitempty"`
	EstimatedRows float64       `json:"Plan Rows"`
	TotalCost     float64       `json:"Total Cost"`
	ActualRows    float64       `json:"Actual Rows"`
	ActualLoops   float64       `json:"Actual Loops"`
	FilteredRows  float64       `json:"Rows Removed by Filter"`
	SharedHit     int64         `json:"Shared Hit Blocks"`
	SharedRead    int64         `json:"Shared Read Blocks"`
	Plans         []plannerNode `json:"Plans,omitempty"`
}
type plannerObservation struct {
	Plan        plannerNode `json:"Plan"`
	PlanningMS  float64     `json:"Planning Time"`
	ExecutionMS float64     `json:"Execution Time"`
}

func plannerUses(node plannerNode, names []string) bool {
	for _, name := range names {
		if node.IndexName == name {
			return true
		}
	}
	for _, child := range node.Plans {
		if plannerUses(child, names) {
			return true
		}
	}
	return false
}

func plannerObserve(t *testing.T, db *database.DB, label, phase string, statements []plannerStatement, expected []string) {
	t.Helper()
	for _, statement := range statements {
		kind := "data"
		if strings.HasPrefix(strings.TrimSpace(statement.sql), "SELECT COUNT(*)") {
			kind = "count"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		var raw []byte
		err := db.QueryRowContext(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+statement.sql, plannerDriverArgs(statement)...).Scan(&raw)
		cancel()
		if err != nil {
			t.Fatal("exact compiled statement explain failed", err)
		}
		var plans []plannerObservation
		if json.Unmarshal(raw, &plans) != nil || len(plans) != 1 {
			t.Fatal("invalid native planner response")
		}
		hash := sha256.Sum256([]byte(statement.sql))
		// Fixed synthetic labels, SQL fingerprint and aggregate node metrics only.
		// No SQL text/arguments/document data, summed buffer counts or SLO claim.
		evidence, _ := json.Marshal(map[string]any{"query": label, "phase": phase, "statement": kind, "sql_sha256": hex.EncodeToString(hash[:]), "qualified_exec": statement.exec, "observation": plans[0]})
		t.Logf("planner_observation %s", evidence)
		if phase == "managed" && !plannerUses(plans[0].Plan, expected) {
			t.Errorf("natural %s/%s planner did not choose agreed managed artifact; observation retained, report before changing gate", label, kind)
		}
	}
}

func plannerExecute(t *testing.T, db *database.DB, project uuid.UUID, query model.Query, expectedIDs []string) ([]byte, []plannerStatement) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	capture := &plannerCapture{}
	ctx = context.WithValue(ctx, plannerCaptureKey{}, capture)
	result, err := repository.NewQueryRepository(db).Execute(ctx, project, &query)
	if err != nil {
		t.Fatal(err)
	}
	if len(capture.statements) != 2 {
		t.Fatal("expected exact canonical COUNT and data SELECT trace")
	}
	if result.Total != int64(len(expectedIDs)) || len(result.Documents) != len(expectedIDs) {
		t.Fatal("query did not return exact seeded count")
	}
	for i, doc := range result.Documents {
		if doc.ProjectID != project || doc.Collection != "planner_items" {
			t.Fatal("query widened project or collection")
		}
		if doc.DocID != expectedIDs[i] {
			t.Fatal("query did not return exact seeded document order")
		}
	}
	// Intentionally exclude only volatile timing/explain observations. All
	// documents, their order, count, pagination and data remain exact.
	stable, err := json.Marshal(struct {
		Documents []*model.Document
		Total     int64
		HasMore   bool
		Next      *string
	}{result.Documents, result.Total, result.HasMore, result.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	return stable, capture.statements
}

// Local representative planner evidence, not a latency/load/global guarantee.
// Direct QueryRepository baseline preserves compiler SQL without weakening the
// separate service INDEX_REQUIRED gate. No identity/approval/clock test exists.
func TestPROG14NaturalQueryPlannerEvidence(t *testing.T) {
	db, project, svc := plannerFixture(t)
	for _, setting := range []string{"enable_seqscan", "enable_indexscan", "enable_indexonlyscan", "enable_bitmapscan"} {
		var value string
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := db.QueryRowContext(ctx, "SELECT current_setting($1)", setting).Scan(&value)
		cancel()
		if err != nil || value != "on" {
			t.Fatal("planner scan switches must remain normal/on")
		}
	}
	for _, setting := range []string{"server_version_num", "random_page_cost", "seq_page_cost", "effective_cache_size", "work_mem"} {
		var value string
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := db.QueryRowContext(ctx, "SELECT current_setting($1)", setting).Scan(&value)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("planner_setting %s=%s", setting, value)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var rows, target int
	if err := db.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE project_id=$1 AND collection='planner_items') FROM db_documents`, project).Scan(&rows, &target); err != nil || rows != 42000 || target != 40000 {
		t.Fatal("representative fixture cardinality changed", err)
	}
	t.Logf("planner_fixture rows=%d target_rows=%d noise_rows=%d; one warm observation per compiled statement, no cold-cache/SLO claim", rows, target, rows-target)
	qualifiedRefreshCounts(t, db, project, "planner_items")
	querySvc, observed := qualifiedQueryService(db)
	native := qualifiedNative(t, db, project, svc)
	firstN := native.create("planner_numeric_capture", "n", "number")
	firstText := native.create("planner_text_capture", "body", "text")
	if _, err := db.ExecContext(ctx, "ANALYZE db_documents"); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		query      model.Query
		ids        []string
		stable     []byte
		statements []plannerStatement
		digest     string
		expected   []string
	}{
		{name: "numeric_range", query: model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Limit: 50}, ids: []string{"040000", "039999", "039998", "039997", "039996", "039995", "039994", "039993", "039992", "039991"}},
		{name: "legacy_equality_order", query: model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 39999}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}, Limit: 50}, ids: []string{"039999"}},
		{name: "english_text", query: model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "body", Operator: model.OpTextSearch, Value: "needle"}}, Limit: 50}, ids: []string{"040000"}},
	}
	// Capture through actual installed service qualification, never a fabricated
	// hint. Retire physical artifacts before replaying this exact canonical SQL.
	for i := range cases {
		r, statements, stable := qualifiedExecute(t, querySvc, observed, project, cases[i].query, cases[i].ids)
		if !observed.last || r.Total != int64(len(cases[i].ids)) {
			t.Fatal("actual installed service qualification/count missing")
		}
		cases[i].statements = statements
		cases[i].stable = stable
		cases[i].digest = qualifiedReplayDigest(t, db, statements, cases[i].ids)
	}
	native.retire(firstN)
	native.retire(firstText)
	for _, tc := range cases {
		if qualifiedReplayDigest(t, db, tc.statements, tc.ids) != tc.digest {
			t.Fatal("indexless canonical replay changed metadata/data/order/count")
		}
		t.Logf("planner_control query=%s indexless_replay_of_qualified_canonical_sql=true", tc.name)
		plannerObserve(t, db, tc.name, "baseline", tc.statements, nil)
	}
	finalN := native.create("planner_numeric_measured", "n", "number")
	finalText := native.create("planner_text_measured", "body", "text")
	cases[0].expected = finalN.PhysicalNames[:1]
	cases[1].expected = finalN.PhysicalNames
	cases[2].expected = finalText.PhysicalNames
	if _, err := db.ExecContext(ctx, "ANALYZE db_documents"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		r, statements, stable := qualifiedExecute(t, querySvc, observed, project, tc.query, tc.ids)
		if !observed.last || r.Total != int64(len(tc.ids)) || string(stable) != string(tc.stable) || !reflect.DeepEqual(statements, tc.statements) || qualifiedReplayDigest(t, db, statements, tc.ids) != tc.digest {
			t.Fatal("requalified canonical SQL/bindings/mode/results/count/order changed")
		}
		plannerObserve(t, db, tc.name, "managed", statements, tc.expected)
	}
}
