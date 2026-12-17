package service_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

type qualifiedNoopAudit struct{ service.AuditService }

func (qualifiedNoopAudit) LogQuery(context.Context, uuid.UUID, string, int, int, int64) {}

type qualifiedNoopUsage struct{ service.UsageService }

func (qualifiedNoopUsage) Track(context.Context, uuid.UUID, int64, int64, int64, int64, int64, int64, int64, model.ActorType) error {
	return nil
}

type qualifiedObservedRepo struct {
	inner repository.QueryRepository
	last  bool
}

func (r *qualifiedObservedRepo) Execute(ctx context.Context, p uuid.UUID, q *model.Query) (*model.QueryResult, error) {
	r.last = q.QualifiedFilterIndex
	return r.inner.Execute(ctx, p, q)
}
func qualifiedQueryService(db *database.DB) (service.QueryService, *qualifiedObservedRepo) {
	r := &qualifiedObservedRepo{inner: repository.NewQueryRepository(db)}
	return service.NewQueryService(r, repository.NewIndexRepository(db), repository.NewCollectionRepository(db), qualifiedNoopAudit{}, qualifiedNoopUsage{}), r
}
func qualifiedRequest(q model.Query) *dto.QueryRequest {
	req := &dto.QueryRequest{Collection: q.Collection, Limit: q.Limit, Offset: q.Offset, Select: q.Select, Count: q.Count, Distinct: q.Distinct, Explain: q.Explain, Owner: q.Owner}
	for _, f := range q.Where {
		req.Where = append(req.Where, dto.WhereClause{Field: f.Field, Operator: string(f.Operator), Value: f.Value, Value2: f.Value2})
	}
	for _, o := range q.OrderBy {
		req.OrderBy = append(req.OrderBy, dto.OrderClause{Field: o.Field, Direction: o.Direction})
	}
	if q.StartAfter != nil {
		v := q.StartAfter.DocumentID
		req.StartAfter = &v
	}
	if q.StartAt != nil {
		v := q.StartAt.DocumentID
		req.StartAt = &v
	}
	return req
}
func qualifiedExecute(t *testing.T, svc service.QueryService, observed *qualifiedObservedRepo, project uuid.UUID, q model.Query, ids []string) (*model.QueryResult, []plannerStatement, []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	capture := &plannerCapture{}
	result, err := svc.Execute(context.WithValue(ctx, plannerCaptureKey{}, capture), project, qualifiedRequest(q))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Documents) != len(ids) {
		t.Fatal("qualified result length changed")
	}
	for i, d := range result.Documents {
		if d.ProjectID != project || d.Collection != q.Collection || d.IsDeleted || d.DocID != ids[i] {
			t.Fatal("qualified project/collection/order/result changed")
		}
	}
	statements := []plannerStatement{}
	for _, s := range capture.statements {
		if strings.HasPrefix(strings.TrimSpace(s.sql), "SELECT EXISTS") {
			continue
		}
		if !s.protocolOK || s.exec != observed.last {
			t.Fatal("qualified/default driver mode did not match actual service qualification")
		}
		statements = append(statements, s)
	}
	expected := 2
	if q.Count {
		expected = 1
	}
	if len(statements) != expected {
		t.Fatal("canonical count/data trace cardinality changed")
	}
	stable, err := json.Marshal(struct {
		Documents []*model.Document
		Total     int64
		HasMore   bool
		Next      *string
	}{result.Documents, result.Total, result.HasMore, result.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	return result, statements, stable
}
func qualifiedRefreshCounts(t *testing.T, db *database.DB, p uuid.UUID, collection string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := repository.NewCollectionRepository(db)
	if err := r.UpdateCounts(ctx, p, collection); err != nil {
		t.Fatal(err)
	}
	c, err := r.Get(ctx, p, collection)
	if err != nil || c == nil {
		t.Fatal("actual collection count unavailable", err)
	}
	var actual int64
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection=$2 AND NOT is_deleted`, p, collection).Scan(&actual); err != nil || c.DocumentCount != actual {
		t.Fatal("fixture metadata count is not actual document cardinality", err)
	}
}

type qualifiedNativeOwner struct {
	t       *testing.T
	db      *database.DB
	svc     service.ManagedIndexService
	project uuid.UUID
	mu      sync.Mutex
	owned   map[uuid.UUID]bool
}

func qualifiedNative(t *testing.T, db *database.DB, p uuid.UUID, svc service.ManagedIndexService) *qualifiedNativeOwner {
	n := &qualifiedNativeOwner{t: t, db: db, project: p, svc: svc, owned: map[uuid.UUID]bool{}}
	svc.SetPreparationAuthorizer(func(_ context.Context, p, o uuid.UUID) error {
		n.mu.Lock()
		defer n.mu.Unlock()
		if p != n.project || !n.owned[o] {
			return fmt.Errorf("synthetic qualified preparation tuple rejected")
		}
		return nil
	})
	return n
}
func (n *qualifiedNativeOwner) operate(action string, definition *model.Index, revision int64) *model.Index {
	n.t.Helper()
	op := uuid.New()
	n.mu.Lock()
	n.owned[op] = true
	n.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tx, err := n.db.BeginTx(ctx, nil)
	if err != nil {
		n.t.Fatal(err)
	}
	job, err := n.svc.EnqueueTx(ctx, tx, n.project, op, definition, &revision, action)
	if err != nil {
		tx.Rollback()
		n.t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		n.t.Fatal(err)
	}
	if err = n.svc.Prepare(ctx, n.project, op); err != nil {
		n.t.Fatal(err)
	}
	tx, err = n.db.BeginTx(ctx, nil)
	if err != nil {
		n.t.Fatal(err)
	}
	if err = n.svc.ActivateTx(ctx, tx, n.project, op); err != nil {
		tx.Rollback()
		n.t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		n.t.Fatal(err)
	}
	if err = n.svc.Retire(ctx, n.project, op); err != nil {
		n.t.Fatal(err)
	}
	idx, err := n.svc.Status(ctx, n.project, job.IndexID)
	if err != nil {
		n.t.Fatal(err)
	}
	return idx
}
func (n *qualifiedNativeOwner) create(name, field, kind string) *model.Index {
	definition := &model.Index{Name: name, Collection: "planner_items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: field, Type: "number", Order: "asc"}}}
	if kind == "text" {
		definition.IndexType = model.IndexTypeText
		definition.Fields = []model.IndexField{{Field: field, Type: "string"}}
	}
	idx := n.operate("create", definition, 0)
	if !idx.PhysicalVerified || idx.State != "ready" {
		n.t.Fatal("actual managed index not verified")
	}
	expectedArtifacts := 2
	if kind == "text" {
		expectedArtifacts = 1
	}
	if len(idx.PhysicalNames) != expectedArtifacts {
		n.t.Fatal("native compiler artifact count changed")
	}
	checkCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	for _, name := range idx.PhysicalNames {
		var valid bool
		if err := n.db.QueryRowContext(checkCtx, `SELECT EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace ns ON ns.oid=c.relnamespace WHERE i.indrelid='db_documents'::regclass AND ns.nspname=current_schema() AND c.relname=$1 AND i.indisvalid AND i.indisready)`, name).Scan(&valid); err != nil || !valid {
			n.t.Fatal("managed generation is not valid/ready on owned document table", err)
		}
	}
	return idx
}
func (n *qualifiedNativeOwner) retire(idx *model.Index) {
	names := append([]string(nil), idx.PhysicalNames...)
	deleted := n.operate("delete", &model.Index{ID: idx.ID}, idx.Revision)
	if deleted.State != "deleted" || deleted.PhysicalVerified {
		n.t.Fatal("managed native retirement incomplete")
	}
	for _, name := range names {
		if physicalExists(n.t, n.db, name) {
			n.t.Fatal("retired artifact still exists")
		}
	}
}

// Replay captured canonical SQL, not a second compiler. Its indexless phase is
// explicit: no repository/service call receives a fabricated qualification hint.
func qualifiedReplayDigest(t *testing.T, db *database.DB, statements []plannerStatement, ids []string) string {
	t.Helper()
	if len(statements) != 2 {
		t.Fatal("replay needs canonical count/data pair")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var total int64
	if err := db.QueryRowContext(ctx, statements[0].sql, plannerDriverArgs(statements[0])...).Scan(&total); err != nil || total != int64(len(ids)) {
		t.Fatal("canonical replay count changed", err)
	}
	rows, err := db.QueryContext(ctx, statements[1].sql, plannerDriverArgs(statements[1])...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil || len(columns) != 14 || columns[3] != "doc_id" {
		t.Fatal("canonical replay metadata changed", err)
	}
	hash := sha256.New()
	enc := json.NewEncoder(hash)
	if err := enc.Encode(columns); err != nil {
		t.Fatal(err)
	}
	count := 0
	for rows.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			t.Fatal(err)
		}
		if count >= len(ids) || fmt.Sprint(values[3]) != ids[count] {
			t.Fatal("canonical replay order changed")
		}
		if err := enc.Encode(values); err != nil {
			t.Fatal(err)
		}
		count++
	}
	if err := rows.Err(); err != nil || count != len(ids) {
		t.Fatal("canonical replay rows changed", err)
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}
func qualifiedPreparedUses(t *testing.T, db *database.DB, statements []plannerStatement) [][3]int64 {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out := [][3]int64{}
	for _, s := range statements {
		var entry [3]int64
		if err := db.QueryRowContext(ctx, `SELECT count(*),COALESCE(sum(custom_plans),0),COALESCE(sum(generic_plans),0) FROM pg_prepared_statements WHERE statement=$1`, s.sql).Scan(&entry[0], &entry[1], &entry[2]); err != nil {
			t.Fatal(err)
		}
		out = append(out, entry)
	}
	return out
}
func TestPROG14QualifiedQueryExecution(t *testing.T) {
	db, p, svc := plannerFixture(t)
	ownerCtx, stopOwners := context.WithTimeout(context.Background(), 5*time.Second)
	_, ownerErr := db.ExecContext(ownerCtx, `UPDATE db_documents SET created_by=CASE WHEN doc_id IN ('039991','039993','039995','039997','039999') THEN 'qualified-owner' ELSE 'other-owner' END,data=data||jsonb_build_object('owner',CASE WHEN doc_id IN ('039992','039994','039996','039998','040000') THEN 'qualified-owner' ELSE 'other-owner' END) WHERE project_id=$1 AND collection='planner_items' AND doc_id>='039991'`, p)
	stopOwners()
	if ownerErr != nil {
		t.Fatal(ownerErr)
	}
	native := qualifiedNative(t, db, p, svc)
	n := native.create("qualified_numeric", "n", "number")
	text := native.create("qualified_english", "body", "text")
	qualifiedRefreshCounts(t, db, p, "planner_items")
	qualifiedRefreshCounts(t, db, p, "other_items")
	// One fixture initialization after every seed/owner/native/count change,
	// before the bypass or any measured query. Never analyze retained failures.
	statisticsBefore := qualifiedStatisticsSnapshot(t, db)
	analyzeCtx, stopAnalyze := context.WithTimeout(context.Background(), 30*time.Second)
	_, analyzeErr := db.ExecContext(analyzeCtx, "ANALYZE db_documents")
	stopAnalyze()
	if analyzeErr != nil {
		t.Fatal("fresh fixture statistics initialization failed", analyzeErr)
	}
	statisticsAfter := qualifiedStatisticsSnapshot(t, db)
	statisticsEvidence, encodeErr := json.Marshal(map[string]any{"before": statisticsBefore, "after": statisticsAfter, "analyze_command_succeeded": true, "scope": "fresh fixture ordinary statistics only; pg_stats coverage is synchronous, manual/auto timestamps may lag"})
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	t.Logf("qualified_fixture_statistics %s", statisticsEvidence)
	for column, present := range statisticsAfter.Columns {
		if !present {
			t.Fatalf("fresh fixture ordinary statistics missing for %s", column)
		}
	}
	querySvc, observed := qualifiedQueryService(db)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var mode string
	if err := db.QueryRowContext(ctx, `SELECT current_setting('plan_cache_mode')`).Scan(&mode); err != nil || mode != "auto" {
		t.Fatal("normal auto plan cache required", err)
	}
	var initialPID int
	if err := db.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&initialPID); err != nil {
		t.Fatal(err)
	}
	// A bypass creates an ordinary cached COUNT with the same SQL template before
	// qualified calls. Exec must leave even that pre-existing entry's uses intact.
	bypass := model.Query{Collection: "other_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Count: true}
	for repeat := 0; repeat < 8; repeat++ {
		r, _, _ := qualifiedExecute(t, querySvc, observed, p, bypass, nil)
		if observed.last || r.Count == nil || *r.Count != 1000 {
			t.Fatal("small-collection bypass mode/count changed")
		}
	}
	descending := []string{"040000", "039999", "039998", "039997", "039996", "039995", "039994", "039993", "039992", "039991"}
	ascending := []string{"039991", "039992", "039993", "039994", "039995", "039996", "039997", "039998", "039999", "040000"}
	cases := []struct {
		name           string
		q              model.Query
		ids            []string
		count          int64
		native         []string
		nativeRequired bool
	}{
		{"numeric", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Explain: true}, descending, 10, n.PhysicalNames, true},
		{"count-only", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Count: true}, nil, 10, n.PhysicalNames, false},
		{"equality", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 39999}}, Explain: true}, []string{"039999"}, 1, n.PhysicalNames, true},
		{"text", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "body", Operator: model.OpTextSearch, Value: "needle"}}, Explain: true}, []string{"040000"}, 1, text.PhysicalNames, true},
		{"text-count", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "body", Operator: model.OpTextSearch, Value: "needle"}}, Count: true}, nil, 1, text.PhysicalNames, false},
		{"projection", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Select: []string{"n"}, Explain: true}, descending, 10, n.PhysicalNames, false},
		{"offset", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Offset: 1, Explain: true}, descending[1:], 10, n.PhysicalNames, false},
		{"custom-order", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}, Explain: true}, ascending, 10, n.PhysicalNames, false},
		{"cursor", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}, StartAfter: &model.QueryCursor{DocumentID: "039995"}, Explain: true}, ascending[5:], 5, n.PhysicalNames, false},
		{"between-projection", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpBetween, Value: 39991, Value2: 40000}}, Select: []string{"n"}, Explain: true}, descending, 10, n.PhysicalNames, true},
		{"owner-or", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Owner: []model.OwnerPred{{Value: "qualified-owner"}, {Field: "owner", Value: "qualified-owner"}}, Explain: true}, descending, 10, n.PhysicalNames, true},
		{"owner-created", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Owner: []model.OwnerPred{{Value: "qualified-owner"}}, Explain: true}, []string{"039999", "039997", "039995", "039993", "039991"}, 5, n.PhysicalNames, true},
		{"owner-field", model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Owner: []model.OwnerPred{{Field: "owner", Value: "qualified-owner"}}, Explain: true}, []string{"040000", "039998", "039996", "039994", "039992"}, 5, n.PhysicalNames, true},
	}
	for _, tc := range cases {
		var firstStatements []plannerStatement
		var firstResult []byte
		var uses [][3]int64
		for repeat := 0; repeat < 8; repeat++ {
			r, statements, stable := qualifiedExecute(t, querySvc, observed, p, tc.q, tc.ids)
			if !observed.last || r.Total != tc.count {
				t.Fatal("real installed filter qualification/count missing")
			}
			if repeat == 0 {
				firstStatements = statements
				firstResult = stable
				uses = qualifiedPreparedUses(t, db, statements)
			} else if !reflect.DeepEqual(statements, firstStatements) || string(stable) != string(firstResult) {
				t.Fatal("qualified steady-state canonical SQL/bindings/mode/results changed")
			}
			if !reflect.DeepEqual(uses, qualifiedPreparedUses(t, db, statements)) {
				t.Fatal("Exec reused/created named target plan")
			}
			if tc.q.Explain {
				found := false
				if r.Explain == nil {
					t.Fatal("representative actual Explain missing")
				}
				for _, name := range tc.native {
					found = found || (r.Explain.IndexUsed != nil && *r.Explain.IndexUsed == name)
				}
				if repeat == 7 || (tc.nativeRequired && !found) {
					var plans []plannerObservation
					if json.Unmarshal([]byte(r.Explain.RawPlan), &plans) != nil || len(plans) != 1 {
						t.Fatal("representative qualified plan invalid")
					}
					evidence, err := json.Marshal(map[string]any{"query": tc.name, "repetition": repeat + 1, "buffers_observed": false, "native_required_for_shape": tc.nativeRequired, "managed_artifact_selected": found, "representative_explain": plans[0], "scope": "separate representative plan, not eight actual data-plan captures; non-CTE optimizer choice is not universal"})
					if err != nil {
						t.Fatal(err)
					}
					marker := "qualified_native_mismatch_observation"
					if repeat == 7 {
						marker = "qualified_representative_observation"
					}
					t.Logf("%s %s", marker, evidence)
				}
				if tc.nativeRequired && !found {
					t.Errorf("representative required shape missed managed artifact; query=%s repetition=%d; observation retained", tc.name, repeat+1)
				}
			}
		}
		t.Logf("qualified_protocol query=%s actual_results=8 named_target_uses_unchanged=true representative_explain=%t; not eight actual data-plan captures", tc.name, tc.q.Explain)
	}
	var finalPID int
	if err := db.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&finalPID); err != nil || finalPID != initialPID {
		t.Fatal("qualified session changed", err)
	}
}

// Catalog presence is the synchronous initialization check. Collector timestamps
// are nullable evidence; do not wait for, or assert, an asynchronous flush.
type qualifiedStatistics struct {
	Columns          map[string]bool `json:"ordinary_columns_present"`
	LastAnalyze      *time.Time      `json:"last_analyze"`
	LastAutoAnalyze  *time.Time      `json:"last_autoanalyze"`
	AnalyzeCount     int64           `json:"analyze_count"`
	AutoAnalyzeCount int64           `json:"autoanalyze_count"`
}

func qualifiedStatisticsSnapshot(t *testing.T, db *database.DB) qualifiedStatistics {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	snapshot := qualifiedStatistics{Columns: map[string]bool{"project_id": false, "collection": false, "is_deleted": false}}
	rows, err := db.QueryContext(ctx, `SELECT attname FROM pg_stats WHERE schemaname=current_schema() AND tablename='db_documents' AND attname IN ('project_id','collection','is_deleted') AND NOT inherited`)
	if err != nil {
		t.Fatal("fixture ordinary statistics flags unavailable", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		if _, expected := snapshot.Columns[name]; !expected {
			rows.Close()
			t.Fatal("unexpected fixture statistics column")
		}
		snapshot.Columns[name] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	rows.Close()
	var manual, automatic sql.NullTime
	if err := db.QueryRowContext(ctx, `SELECT last_analyze,last_autoanalyze,analyze_count,autoanalyze_count FROM pg_stat_all_tables WHERE relid='db_documents'::regclass`).Scan(&manual, &automatic, &snapshot.AnalyzeCount, &snapshot.AutoAnalyzeCount); err != nil {
		t.Fatal("fixture analyze metadata unavailable", err)
	}
	if manual.Valid {
		value := manual.Time.UTC()
		snapshot.LastAnalyze = &value
	}
	if automatic.Valid {
		value := automatic.Time.UTC()
		snapshot.LastAutoAnalyze = &value
	}
	return snapshot
}
