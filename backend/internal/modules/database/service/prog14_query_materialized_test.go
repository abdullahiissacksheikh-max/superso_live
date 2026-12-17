package service_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

// Uses only the existing explicit fresh-owned planner fixture. Default runs skip;
// source review and separate runtime approval precede any PostgreSQL execution.
func TestPROG14FilteredCandidatePostgresCompatibility(t *testing.T) {
	db, project, svc := plannerFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var other uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT id FROM projects WHERE id<>$1`, project).Scan(&other); err != nil {
		t.Fatal(err)
	}
	// Both ownership forms, mixed numeric values, timestamp ties, and denied rows.
	seeds := []struct {
		p                      uuid.UUID
		col, id, data, creator string
		deleted                bool
	}{
		{project, "planner_items", "score-a", `{"score":100,"owner":"alice"}`, "alice", false},
		{project, "planner_items", "score-b", `{"score":101,"owner":"bob"}`, "alice", false},
		{project, "planner_items", "score-c", `{"score":102,"owner":"alice"}`, "bob", false},
		{project, "planner_items", "score-denied", `{"score":103,"owner":"bob"}`, "bob", false},
		{project, "planner_items", "score-typed", `{"score":"104.5","owner":"alice"}`, "bob", false},
		{project, "planner_items", "score-invalid", `{"score":"bad","owner":"alice"}`, "alice", false},
		{project, "planner_items", "score-missing", `{"owner":"alice"}`, "alice", false},
		{project, "planner_items", "score-null", `{"score":null,"owner":"alice"}`, "alice", false},
		{project, "planner_items", "score-deleted", `{"score":105,"owner":"alice"}`, "alice", true},
		{other, "planner_items", "score-other-project", `{"score":105,"owner":"alice"}`, "alice", false},
		{project, "other_items", "score-other-collection", `{"score":105,"owner":"alice"}`, "alice", false},
	}
	for _, seed := range seeds {
		if _, err := db.ExecContext(ctx, `INSERT INTO db_documents(project_id,collection,doc_id,path,data,created_by,is_deleted,created_at,updated_at)VALUES($1,$2,$3,$2||'/'||$3,$4::jsonb,$5,$6,'2050-01-01Z','2050-01-01Z')`, seed.p, seed.col, seed.id, seed.data, seed.creator, seed.deleted); err != nil {
			t.Fatal(err)
		}
	}
	var numericNames []string
	// Only the known numeric n field is indexed. Mixed score values exercise
	// guarded query semantics; invalid score types are not index-build eligibility.
	for _, field := range []string{"n"} {
		op := uuid.New()
		svc.SetPreparationAuthorizer(func(_ context.Context, p, o uuid.UUID) error {
			if p != project || o != op {
				return fmt.Errorf("synthetic compatibility preparation tuple rejected")
			}
			return nil
		})
		definition := &model.Index{Name: "bounded_" + field, Collection: "planner_items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: field, Type: "number", Order: "asc"}}}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		zero := int64(0)
		job, err := svc.EnqueueTx(ctx, tx, project, op, definition, &zero, "create")
		if err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if err = svc.Prepare(ctx, project, op); err != nil {
			t.Fatal(err)
		}
		tx, err = db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = svc.ActivateTx(ctx, tx, project, op); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if err = svc.Retire(ctx, project, op); err != nil {
			t.Fatal(err)
		}
		status, err := svc.Status(ctx, project, job.IndexID)
		if err != nil || !status.PhysicalVerified || status.State != "ready" {
			t.Fatal("native compatibility artifact unavailable", err)
		}
		for _, name := range status.PhysicalNames {
			var valid bool
			if err = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE i.indrelid='db_documents'::regclass AND n.nspname=current_schema() AND c.relname=$1 AND i.indisvalid AND i.indisready)`, name).Scan(&valid); err != nil || !valid {
				t.Fatal("native compatibility artifact invalid", err)
			}
		}
		if field == "n" {
			numericNames = status.PhysicalNames[:1]
		}
	}
	if _, err := db.ExecContext(ctx, "ANALYZE db_documents"); err != nil {
		t.Fatal(err)
	}
	owners := []model.OwnerPred{{Value: "alice"}, {Field: "owner", Value: "alice"}}
	base := func() model.Query {
		return model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "score", Operator: model.OpGreaterThan, Value: 99}}, Owner: owners}
	}
	run := func(q model.Query, ids []string, candidate bool) *model.QueryResult {
		t.Helper()
		capture := &plannerCapture{}
		callCtx := context.WithValue(ctx, plannerCaptureKey{}, capture)
		result, err := repository.NewQueryRepository(db).Execute(callCtx, project, &q)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Documents) != len(ids) {
			t.Fatalf("unexpected bounded result length: %d", len(result.Documents))
		}
		for i, d := range result.Documents {
			if d.ProjectID != project || d.Collection != "planner_items" || d.IsDeleted || d.DocID != ids[i] {
				t.Fatal("tenant/collection/deletion/order isolation failed")
			}
		}
		dataSQL := ""
		for _, s := range capture.statements {
			if !strings.HasPrefix(strings.TrimSpace(s.sql), "SELECT COUNT(*)") && !strings.HasPrefix(strings.TrimSpace(s.sql), "SELECT EXISTS") {
				dataSQL = s.sql
			}
		}
		if strings.HasPrefix(dataSQL, `WITH "superso_filtered" AS MATERIALIZED (`) != candidate {
			t.Fatal("candidate eligibility differs from intended compatibility scope")
		}
		return result
	}
	for name, owner := range map[string][]model.OwnerPred{"created_by": {{Value: "alice"}}, "data_field": {{Field: "owner", Value: "alice"}}, "or": owners} {
		q := base()
		q.Owner = owner
		ids := []string{"score-a", "score-b", "score-c", "score-typed"}
		if name == "created_by" {
			ids = []string{"score-a", "score-b"}
		}
		if name == "data_field" {
			ids = []string{"score-a", "score-c", "score-typed"}
		}
		r := run(q, ids, false)
		if r.Total != int64(len(ids)) || r.HasMore {
			t.Fatal("bounded total/pagination changed")
		}
	}
	q := base()
	q.Where[0] = model.QueryFilter{Field: "score", Operator: model.OpBetween, Value: 100, Value2: 102}
	run(q, []string{"score-a", "score-b", "score-c"}, false)
	q = base()
	q.Limit = 2
	run(q, []string{"score-a", "score-b"}, false) // actual COUNT4 exceeds page2.
	q = base()
	q.Offset = 1
	q.Limit = 2
	r := run(q, []string{"score-b", "score-c"}, false)
	if !r.HasMore || r.NextCursor == nil || *r.NextCursor != "score-c" {
		t.Fatal("offset pagination changed")
	}
	q = base()
	q.StartAfter = &model.QueryCursor{DocumentID: "score-a"}
	run(q, []string{"score-b", "score-c", "score-typed"}, false)
	q = base()
	q.Select = []string{"score"}
	r = run(q, []string{"score-a", "score-b", "score-c", "score-typed"}, false)
	for _, d := range r.Documents {
		if len(d.Data) != 1 || d.Data["score"] == nil {
			t.Fatal("projection changed")
		}
	}
	q = base()
	q.OrderBy = []model.QueryOrderBy{{Field: "score", Direction: "asc"}}
	run(q, []string{"score-a", "score-b", "score-c", "score-typed"}, false)
	q = base()
	q.Count = true
	r, err := repository.NewQueryRepository(db).Execute(ctx, project, &q)
	if err != nil || r.Count == nil || *r.Count != 4 || len(r.Documents) != 0 {
		t.Fatal("count-only behavior changed", err)
	}
	qualifiedRefreshCounts(t, db, project, "planner_items")
	querySvc, observed := qualifiedQueryService(db)
	q = model.Query{Collection: "planner_items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 39990}}, Limit: 50, Explain: true}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	var mode string
	if err := db.QueryRowContext(ctx, `SELECT current_setting('plan_cache_mode')`).Scan(&mode); err != nil || mode != "auto" {
		t.Fatal("normal auto plan-cache setting required", err)
	}
	var initialPID int
	if err := db.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&initialPID); err != nil {
		t.Fatal(err)
	}
	var lastStatements []plannerStatement
	for repeat := 0; repeat < 8; repeat++ {
		r, lastStatements, _ = qualifiedExecute(t, querySvc, observed, project, q, []string{"040000", "039999", "039998", "039997", "039996", "039995", "039994", "039993", "039992", "039991"})
		if !observed.last || len(lastStatements) != 2 || !cachedFixtureArgumentsMatch(lastStatements[1].rawArgs, project) {
			t.Fatal("actual qualified data bindings/protocol missing")
		}
		if r.Explain == nil || r.Explain.IndexUsed == nil || !strings.Contains(r.Explain.RawPlan, `"CTE Scan"`) {
			t.Fatal("representative selected CTE Explain missing")
		}
		found := false
		for _, name := range numericNames {
			found = found || *r.Explain.IndexUsed == name
		}
		if !found {
			t.Fatal("representative CTE Explain missed actual numeric native artifact")
		}
	}
	var finalPID int
	if err := db.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&finalPID); err != nil || initialPID != finalPID {
		t.Fatal("single-session qualified observation unavailable", err)
	}
	for _, uses := range qualifiedPreparedUses(t, db, lastStatements) {
		if uses[0] != 0 {
			t.Fatal("qualified COUNT/data unexpectedly created named target plan")
		}
	}
	var plans []plannerObservation
	if json.Unmarshal([]byte(r.Explain.RawPlan), &plans) != nil || len(plans) != 1 {
		t.Fatal("representative qualified plan invalid")
	}
	evidence, err := json.Marshal(map[string]any{"data_sql_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(lastStatements[1].sql))), "actual_results": 8, "qualified_exec": true, "named_count_data_entries": 0, "same_backend": true, "representative_explain": plans[0], "scope": "binding/results/no named generic proof plus separate representative Explain; not eight data-plan captures"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("qualified_data_observation %s", evidence)
}

// The separately reviewed actual stdlib tracer probe observed a leading
// QueryResultFormatsByOID option and per-query Exec, followed by three bindings. Recognize only
// that concrete option and the exact fixture binding types/values; never coerce
// unknown values or treat an arbitrary leading argument as a protocol option.
func cachedFixtureArgumentsMatch(raw []any, project uuid.UUID) bool {
	if len(raw) != 5 {
		return false
	}
	if _, ok := raw[0].(pgx.QueryResultFormatsByOID); !ok {
		return false
	}
	mode, modeOK := raw[1].(pgx.QueryExecMode)
	if !modeOK || mode != pgx.QueryExecModeExec {
		return false
	}
	p, pOK := raw[2].(uuid.UUID)
	collection, cOK := raw[3].(string)
	threshold, nOK := raw[4].(string)
	return pOK && cOK && nOK && p == project && collection == "planner_items" && threshold == "39990"
}
func TestPROG14CachedDataBindingRecognition(t *testing.T) {
	project := uuid.New()
	option := pgx.QueryResultFormatsByOID{}
	valid := []any{option, pgx.QueryExecModeExec, project, "planner_items", "39990"}
	if !cachedFixtureArgumentsMatch(valid, project) {
		t.Fatal("verified stdlib option and fixture bindings rejected")
	}
	tests := map[string][]any{
		"wrong_mode":               {option, pgx.QueryExecModeCacheStatement, project, "planner_items", "39990"},
		"missing_exec":             {option, project, "planner_items", "39990"},
		"missing_option":           {project, "planner_items", "39990"},
		"unknown_option":           {pgx.QueryExecModeDescribeExec, project, "planner_items", "39990"},
		"unnamed_map":              {map[uint32]int16{}, project, "planner_items", "39990"},
		"extra_option":             {option, option, project, "planner_items", "39990"},
		"wrong_uuid":               {option, pgx.QueryExecModeExec, uuid.New(), "planner_items", "39990"},
		"uuid_string_not_observed": {option, pgx.QueryExecModeExec, project.String(), "planner_items", "39990"},
		"wrong_collection":         {option, pgx.QueryExecModeExec, project, "other_items", "39990"},
		"wrong_threshold":          {option, pgx.QueryExecModeExec, project, "planner_items", "39991"},
		"numeric_coercion":         {option, pgx.QueryExecModeExec, project, "planner_items", 39990},
		"missing_binding":          {option, pgx.QueryExecModeExec, project, "planner_items"},
		"extra_binding":            {option, pgx.QueryExecModeExec, project, "planner_items", "39990", "extra"},
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if cachedFixtureArgumentsMatch(raw, project) {
				t.Fatal("unexpected protocol option or SQL binding accepted")
			}
		})
	}
}

func TestPROG14PlannerProtocolNormalization(t *testing.T) {
	project := uuid.New()
	bindings := []any{project, "planner_items", "39990"}
	formats := pgx.QueryResultFormatsByOID{}
	for _, exec := range []bool{false, true} {
		raw := []any{formats}
		if exec {
			raw = append(raw, pgx.QueryExecModeExec)
		}
		raw = append(raw, bindings...)
		s := plannerNormalizeStatement("synthetic canonical SQL", raw)
		if !s.protocolOK || s.exec != exec || !reflect.DeepEqual(s.args, bindings) || !reflect.DeepEqual(s.rawArgs, raw) {
			t.Fatal("known driver protocol changed exact SQL bindings")
		}
	}
	for name, raw := range map[string][]any{"missing-formats": bindings, "wrong-mode": {formats, pgx.QueryExecModeDescribeExec, project, "planner_items", "39990"}, "duplicate-mode": {formats, pgx.QueryExecModeExec, pgx.QueryExecModeExec, project, "planner_items", "39990"}, "duplicate-formats": {formats, formats, project, "planner_items", "39990"}, "unnamed-formats": {map[uint32]int16{}, project, "planner_items", "39990"}, "string-uuid": {formats, project.String(), "planner_items", "39990"}} {
		t.Run(name, func(t *testing.T) {
			if plannerNormalizeStatement("synthetic canonical SQL", raw).protocolOK {
				t.Fatal("unknown protocol or unobserved scoped binding type accepted")
			}
		})
	}
}
