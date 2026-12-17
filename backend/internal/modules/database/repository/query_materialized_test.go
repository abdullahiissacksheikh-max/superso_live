package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

func candidateQuery() model.Query {
	return model.Query{QualifiedFilterIndex: true, Collection: "items", Where: []model.QueryFilter{{Field: "nested.score", Operator: model.OpGreaterThan, Value: 99}}}
}
func TestFilteredCandidateEligibility(t *testing.T) {
	for _, op := range []model.QueryOperator{model.OpGreaterThan, model.OpGreaterThanEq, model.OpLessThan, model.OpLessThanEq, model.OpBetween} {
		q := candidateQuery()
		q.Where[0].Operator = op
		if !useFilteredCandidates(&q, 1, 50) {
			t.Fatalf("numeric operator %s excluded", op)
		}
	}
	for _, limit := range []int{1, 50, 51, 1000} {
		cap := limit
		if cap > 50 {
			cap = 50
		}
		for _, n := range []int64{-1, 0, 1, int64(cap), int64(cap + 1)} {
			q := candidateQuery()
			want := n > 0 && n <= int64(cap)
			if useFilteredCandidates(&q, n, limit) != want {
				t.Fatalf("limit=%d count=%d", limit, n)
			}
		}
	}
	for name, mutate := range map[string]func(*model.Query){
		"unqualified": func(q *model.Query) { q.QualifiedFilterIndex = false }, "count": func(q *model.Query) { q.Count = true }, "offset": func(q *model.Query) { q.Offset = 1 }, "negative offset": func(q *model.Query) { q.Offset = -1 }, "order": func(q *model.Query) { q.OrderBy = []model.QueryOrderBy{{Field: "score"}} }, "projection": func(q *model.Query) { q.Select = []string{"score"} }, "distinct": func(q *model.Query) { q.Distinct = "score" }, "startafter": func(q *model.Query) { q.StartAfter = &model.QueryCursor{} }, "startat": func(q *model.Query) { q.StartAt = &model.QueryCursor{} }, "endbefore": func(q *model.Query) { q.EndBefore = &model.QueryCursor{} }, "endat": func(q *model.Query) { q.EndAt = &model.QueryCursor{} }, "equality": func(q *model.Query) { q.Where[0].Operator = model.OpEqual }, "no filter": func(q *model.Query) { q.Where = nil },
	} {
		t.Run(name, func(t *testing.T) {
			q := candidateQuery()
			mutate(&q)
			if useFilteredCandidates(&q, 1, 50) {
				t.Fatal("excluded shape accepted")
			}
		})
	}
}

type materializedCall struct {
	ctx  context.Context
	sql  string
	args []driver.NamedValue
}
type materializedDriver struct {
	count                     int64
	additionalRows            int
	calls                     []materializedCall
	dataError, errorAfterRows error
	countError                error
	explainError              error
	scanError                 bool
	cancel                    context.CancelFunc
}
type materializedConn struct{ d *materializedDriver }
type materializedRows struct {
	values  [][]driver.Value
	columns []string
	next    int
	failure error
}

var materializedSerial atomic.Int64

func (d *materializedDriver) Open(string) (driver.Conn, error) { return &materializedConn{d}, nil }
func (*materializedConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (*materializedConn) CheckNamedValue(*driver.NamedValue) error { return nil }
func (*materializedConn) Begin() (driver.Tx, error)                { return nil, errors.New("unexpected transaction") }
func (*materializedConn) Close() error                             { return nil }
func (c *materializedConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	d := c.d
	d.calls = append(d.calls, materializedCall{ctx, query, append([]driver.NamedValue(nil), args...)})
	if strings.HasPrefix(query, "SELECT COUNT(*)") {
		if d.countError != nil {
			return nil, d.countError
		}
		return &materializedRows{columns: []string{"count"}, values: [][]driver.Value{{d.count}}}, nil
	}
	if strings.HasPrefix(query, "EXPLAIN") {
		if d.explainError != nil {
			return nil, d.explainError
		}
		return &materializedRows{columns: []string{"plan"}, values: [][]driver.Value{{[]byte(`[{"Plan":{"Node Type":"CTE Scan","Plans":[{"Node Type":"Index Scan","Relation Name":"db_documents","Index Name":"synthetic_numeric","Actual Rows":1,"Actual Loops":1}]} }]`)}}}, nil
	}
	if d.cancel != nil {
		d.cancel()
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if d.dataError != nil {
		return nil, d.dataError
	}
	id := driver.Value(uuid.NewString())
	if d.scanError {
		id = "invalid-uuid"
	}
	sqlArgs := args
	if mode, ok := args[0].Value.(pgx.QueryExecMode); ok {
		if mode != pgx.QueryExecModeExec {
			return nil, errors.New("unexpected execution mode")
		}
		sqlArgs = args[1:]
	}
	project := fmt.Sprint(sqlArgs[0].Value)
	row := []driver.Value{id, project, "items", "one", "items/one", []byte(`{"nested":{"score":100}}`), int64(1), int64(25), false, nil, nil, nil, time.Unix(1, 0), time.Unix(1, 0)}
	values := [][]driver.Value{row}
	for i := 0; i < d.additionalRows; i++ {
		extra := append([]driver.Value(nil), row...)
		extra[0] = uuid.NewString()
		extra[3] = fmt.Sprintf("extra-%d", i)
		extra[4] = fmt.Sprintf("items/extra-%d", i)
		values = append(values, extra)
	}
	return &materializedRows{columns: strings.Fields("id project_id collection doc_id path data version size_bytes is_deleted deleted_at created_by updated_by created_at updated_at"), values: values, failure: d.errorAfterRows}, nil
}
func (r *materializedRows) Columns() []string { return r.columns }
func (*materializedRows) Close() error        { return nil }
func (r *materializedRows) Next(dest []driver.Value) error {
	if r.next < len(r.values) {
		copy(dest, r.values[r.next])
		r.next++
		return nil
	}
	if r.failure != nil {
		e := r.failure
		r.failure = nil
		return e
	}
	return io.EOF
}
func materializedRepo(t *testing.T, d *materializedDriver) QueryRepository {
	t.Helper()
	name := fmt.Sprintf("materialized-%d", materializedSerial.Add(1))
	sql.Register(name, d)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewQueryRepository(&database.DB{DB: db})
}
func TestFilteredCandidateCompositionContextAndExplain(t *testing.T) {
	key := struct{}{}
	parent := context.WithValue(context.Background(), key, "preserved")
	d := &materializedDriver{count: 1}
	q := candidateQuery()
	q.Explain = true
	q.Owner = []model.OwnerPred{{Value: "alice"}, {Field: "owner", Value: "alice"}}
	before := time.Now()
	result, err := materializedRepo(t, d).Execute(parent, uuid.New(), &q)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.calls) != 3 || result.Explain == nil || result.Explain.IndexUsed == nil {
		t.Fatal("count/data/actual explain not captured")
	}
	count, data, explain := d.calls[0], d.calls[1], d.calls[2]
	where := strings.TrimPrefix(count.sql, "SELECT COUNT(*) FROM db_documents WHERE ")
	if strings.Count(data.sql, where) != 1 || !strings.Contains(data.sql, "SELECT * FROM db_documents WHERE "+where) || !strings.Contains(where, "project_id = $1 AND collection = $2 AND is_deleted = FALSE") || !strings.Contains(where, "(created_by = $4 OR (data->>$5) = $6)") {
		t.Fatal("complete tenant/ownership WHERE not retained exactly once")
	}
	if !reflect.DeepEqual(count.args, data.args) || !reflect.DeepEqual(data.args, explain.args) || explain.sql != "EXPLAIN (ANALYZE, FORMAT JSON) "+data.sql {
		t.Fatal("arguments or actual explain SQL changed")
	}
	if !strings.HasSuffix(data.sql, "ORDER BY created_at DESC, doc_id ASC LIMIT 50 OFFSET 0") {
		t.Fatal("outer order/limit changed")
	}
	if data.ctx == parent || data.ctx != explain.ctx || data.ctx.Value(key) != "preserved" || count.ctx != parent {
		t.Fatal("candidate context scope/value not preserved")
	}
	deadline, ok := data.ctx.Deadline()
	if !ok || deadline.Before(before.Add(29*time.Second)) || deadline.After(time.Now().Add(30*time.Second)) {
		t.Fatal("candidate30s budget missing")
	}
	if data.ctx.Err() != context.Canceled {
		t.Fatal("candidate context not released")
	}
}
func TestFilteredCandidateEarlierDeadlineAndExclusions(t *testing.T) {
	parent, cancel := context.WithDeadline(context.Background(), time.Now().Add(time.Minute/2))
	defer cancel()
	d := &materializedDriver{count: 1}
	q := candidateQuery()
	if _, err := materializedRepo(t, d).Execute(parent, uuid.New(), &q); err != nil {
		t.Fatal(err)
	}
	want, _ := parent.Deadline()
	got, _ := d.calls[1].ctx.Deadline()
	if !got.Equal(want) {
		t.Fatal("earlier caller deadline extended")
	}
	for _, limit := range []int{-1, 0, 1, 50, 1000} {
		for _, exclude := range []bool{false, true} {
			d := &materializedDriver{count: 1}
			q := candidateQuery()
			q.Limit = limit
			if exclude {
				q.Select = []string{"nested"}
			}
			_, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(d.calls[1].sql, `WITH "superso_filtered"`) == exclude {
				t.Fatal("normalized limit or projection exclusion wrong")
			}
			if exclude && d.calls[1].ctx.Err() != nil {
				t.Fatal("excluded path acquired candidate context")
			}
		}
	}
}
func TestFilteredCandidateErrorsNeverRetry(t *testing.T) {
	sentinel := errors.New("synthetic rows failure")
	for name, d := range map[string]*materializedDriver{"query": {count: 1, dataError: sentinel}, "rows": {count: 1, errorAfterRows: sentinel}, "scan": {count: 1, scanError: true}, "deadline": {count: 1, dataError: context.DeadlineExceeded}, "pattern": {count: 1, dataError: &pgconn.PgError{Code: "2201B"}}} {
		t.Run(name, func(t *testing.T) {
			_, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), func() *model.Query { q := candidateQuery(); return &q }())
			if err == nil || len(d.calls) != 2 {
				t.Fatal("error swallowed or fallback executed")
			}
			if name == "pattern" && !errors.Is(err, dbErrors.ErrQueryPatternInvalid) {
				t.Fatal("existing error mapping changed")
			}
			if name == "deadline" && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("deadline error lost")
			}
			if (name == "query" || name == "rows") && !errors.Is(err, sentinel) {
				t.Fatal("driver error lost")
			}
		})
	}
	parent, cancel := context.WithCancel(context.Background())
	d := &materializedDriver{count: 1, cancel: cancel}
	q := candidateQuery()
	_, err := materializedRepo(t, d).Execute(parent, uuid.New(), &q)
	if !errors.Is(err, context.Canceled) || len(d.calls) != 2 {
		t.Fatal("caller cancellation lost or fallback executed")
	}
}
func TestFilteredCandidateInconsistentCountRetainsOuterLimit(t *testing.T) {
	d := &materializedDriver{count: 1, additionalRows: 2}
	q := candidateQuery()
	q.Limit = 50
	q.Owner = []model.OwnerPred{{Value: "alice"}}
	result, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q)
	if err != nil {
		t.Fatal(err)
	}
	// A deliberately inconsistent fake COUNT1/data3 is not live concurrency or
	// snapshot proof. The driver does not parse or enforce the SQL response limit.
	if result.Total != 1 || len(result.Documents) != 3 {
		t.Fatal("earlier count incorrectly capped returned data")
	}
	where := strings.TrimPrefix(d.calls[0].sql, "SELECT COUNT(*) FROM db_documents WHERE ")
	if strings.Count(d.calls[1].sql, where) != 1 || !strings.Contains(d.calls[1].sql, "SELECT * FROM db_documents WHERE "+where) {
		t.Fatal("count/data complete predicate changed")
	}
	// An earlier COUNT=1 must not be substituted for, or remove, response LIMIT50.
	if !strings.HasSuffix(d.calls[1].sql, "LIMIT 50 OFFSET 0") || !reflect.DeepEqual(d.calls[0].args, d.calls[1].args) || !strings.Contains(d.calls[1].sql, "created_by = $4") {
		t.Fatal("count hint changed response bound or predicates")
	}
}

func TestFilteredCandidateExplainErrorSharedBudgetNoRetry(t *testing.T) {
	sentinel := errors.New("synthetic actual explain failure")
	d := &materializedDriver{count: 1, explainError: sentinel}
	q := candidateQuery()
	q.Explain = true
	result, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q)
	if result != nil || !errors.Is(err, sentinel) || len(d.calls) != 3 || d.calls[1].ctx != d.calls[2].ctx {
		t.Fatal("actual explain error/budget or no-retry behavior changed")
	}
}
func TestFilteredCandidateExcludedSQLRemainsOriginal(t *testing.T) {
	for name, mutate := range map[string]func(*model.Query){
		"unqualified": func(q *model.Query) { q.QualifiedFilterIndex = false }, "projection": func(q *model.Query) { q.Select = []string{"nested"} }, "distinct": func(q *model.Query) { q.Distinct = "nested" }, "order": func(q *model.Query) { q.OrderBy = []model.QueryOrderBy{{Field: "nested", Direction: "desc"}} }, "offset": func(q *model.Query) { q.Offset = 2 }, "startafter empty pointer": func(q *model.Query) { q.StartAfter = &model.QueryCursor{} }, "startat empty pointer": func(q *model.Query) { q.StartAt = &model.QueryCursor{} }, "endbefore empty pointer": func(q *model.Query) { q.EndBefore = &model.QueryCursor{} }, "endat empty pointer": func(q *model.Query) { q.EndAt = &model.QueryCursor{} },
	} {
		t.Run(name, func(t *testing.T) {
			q := candidateQuery()
			mutate(&q)
			q.Owner = []model.OwnerPred{{Value: "alice"}}
			d := &materializedDriver{count: 1}
			_, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q)
			if err != nil {
				t.Fatal(err)
			}
			where := strings.TrimPrefix(d.calls[0].sql, "SELECT COUNT(*) FROM db_documents WHERE ")
			parts := []string{}
			for _, col := range effectiveOrderColumns(q.OrderBy) {
				parts = append(parts, col.expr+" "+col.direction)
			}
			expected := fmt.Sprintf("\n\t\tSELECT %s\n\t\tFROM db_documents\n\t\tWHERE %s\n\t\tORDER BY %s\n\t\tLIMIT %d OFFSET %d", buildSelectProjection(q.Select), where, strings.Join(parts, ", "), 50, q.Offset)
			if d.calls[1].sql != expected || !reflect.DeepEqual(d.calls[0].args, d.calls[1].args) {
				t.Fatal("excluded original SQL/args changed")
			}
			if _, ok := d.calls[1].ctx.Deadline(); ok {
				t.Fatal("excluded path acquired candidate budget")
			}
		})
	}
	d := &materializedDriver{count: 1}
	q := candidateQuery()
	q.Count = true
	if _, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q); err != nil || len(d.calls) != 1 {
		t.Fatal("count-only unexpectedly selected data", err)
	}
}

func TestQualifiedQueryProtocolScope(t *testing.T) {
	for name, change := range map[string]func(*model.Query){
		"numeric": func(*model.Query) {}, "equality": func(q *model.Query) { q.Where[0].Operator = model.OpEqual }, "text": func(q *model.Query) { q.Where[0].Operator = model.OpTextSearch; q.Where[0].Value = "needle" }, "count": func(q *model.Query) { q.Count = true }, "projection": func(q *model.Query) { q.Select = []string{"nested"} }, "offset": func(q *model.Query) { q.Offset = 1 }, "custom-order": func(q *model.Query) { q.OrderBy = []model.QueryOrderBy{{Field: "nested", Direction: "asc"}} }, "cursor-pointer": func(q *model.Query) { q.StartAfter = &model.QueryCursor{} },
	} {
		for _, qualified := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/qualified=%t", name, qualified), func(t *testing.T) {
				q := candidateQuery()
				q.QualifiedFilterIndex = qualified
				q.Explain = true
				change(&q)
				d := &materializedDriver{count: 1}
				_, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q)
				if err != nil {
					t.Fatal(err)
				}
				for _, call := range d.calls {
					hasMode := false
					if len(call.args) > 0 {
						mode, ok := call.args[0].Value.(pgx.QueryExecMode)
						hasMode = ok && mode == pgx.QueryExecModeExec
					}
					if hasMode != qualified {
						t.Fatal("qualified/default COUNT/data/Explain mode scope changed")
					}
				}
				if !qualified {
					for _, call := range d.calls {
						if _, ok := call.ctx.Deadline(); ok {
							t.Fatal("unqualified path acquired candidate deadline")
						}
					}
					if len(d.calls) > 1 && strings.HasPrefix(d.calls[1].sql, `WITH "superso_filtered"`) {
						t.Fatal("unqualified numeric path materialized")
					}
				}
			})
		}
	}
}

func TestQualifiedCountErrorNoFallback(t *testing.T) {
	for name, failure := range map[string]error{"driver": errors.New("synthetic count failure"), "canceled": context.Canceled, "pattern": &pgconn.PgError{Code: "2201B"}} {
		t.Run(name, func(t *testing.T) {
			d := &materializedDriver{countError: failure}
			q := candidateQuery()
			result, err := materializedRepo(t, d).Execute(context.Background(), uuid.New(), &q)
			if result != nil || err == nil || len(d.calls) != 1 {
				t.Fatal("COUNT error swallowed or query retried")
			}
			if name == "pattern" {
				if !errors.Is(err, dbErrors.ErrQueryPatternInvalid) {
					t.Fatal("COUNT error mapping changed")
				}
			} else if !errors.Is(err, failure) {
				t.Fatal("COUNT error wrapping changed")
			}
			if mode, ok := d.calls[0].args[0].Value.(pgx.QueryExecMode); !ok || mode != pgx.QueryExecModeExec {
				t.Fatal("qualified COUNT mode missing")
			}
		})
	}
}
