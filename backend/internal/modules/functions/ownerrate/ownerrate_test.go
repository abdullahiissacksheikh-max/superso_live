package ownerrate_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/control"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/ownerrate"
	mediamigrations "superso.io/core/internal/modules/media/migrations"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	projectrepository "superso.io/core/internal/modules/project/repository"
)

const schema = "superso.functions.owner-rate/1"
const readOp = "internal_owner_rate_read"
const mutationOp = "internal_owner_rate_mutation"

type fixture struct {
	db                       *database.DB
	store                    *ownerrate.Store
	p                        ownerrate.Principal
	otherOwner, otherProject uuid.UUID
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	for _, m := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All} {
		if err := coremigrations.NewRunner(db).Run(context.Background(), m); err != nil {
			t.Fatal(err)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if err := db.QueryRow(q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('owner-rate','owner-rate@example.invalid','fixture','Owner') RETURNING id`)
	other := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('rate-foreign','rate-foreign@example.invalid','fixture','Foreign') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Owner rates','owner-rate') RETURNING id`, owner)
	otherProject := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Other owner rates','other-owner-rate') RETURNING id`, other)
	return &fixture{db: db, store: &ownerrate.Store{DB: db.DB}, p: ownerrate.Principal{ProjectID: project, DeveloperID: owner, Environment: "development"}, otherOwner: other, otherProject: otherProject}
}
func (f *fixture) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}
func (f *fixture) consume(t *testing.T, action ownerrate.Action) ownerrate.Decision {
	t.Helper()
	decision, err := f.store.Consume(context.Background(), f.p, action)
	if err != nil {
		t.Fatal(err)
	}
	return decision
}
func (f *fixture) metadata(t *testing.T, operation string) []byte {
	t.Helper()
	var b []byte
	if err := f.db.QueryRow(`SELECT response_metadata FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, f.p.ProjectID, operation).Scan(&b); err != nil {
		t.Fatal(err)
	}
	return b
}
func (f *fixture) count(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND operation IN ('internal_owner_rate_read','internal_owner_rate_mutation')`, f.p.ProjectID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
func (f *fixture) seed(t *testing.T, op string, limit int, ages ...time.Duration) {
	t.Helper()
	var now time.Time
	if err := f.db.QueryRow(`SELECT clock_timestamp()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	times := make([]int64, len(ages))
	for i, age := range ages {
		times[i] = now.Add(-age).UnixMicro()
	}
	b, err := json.Marshal(struct {
		Schema     string  `json:"schema"`
		Limit      int     `json:"limit"`
		Admissions []int64 `json:"admissions"`
	}{schema, limit, times})
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, `UPDATE functions_idempotency SET response_metadata=$3 WHERE project_id=$1 AND operation=$2`, f.p.ProjectID, op, b)
}
func repeat(n int, age time.Duration) []time.Duration {
	v := make([]time.Duration, n)
	for i := range v {
		v[i] = age
	}
	return v
}
func requireLimited(t *testing.T, decision ownerrate.Decision, err error) {
	t.Helper()
	var limited *ownerrate.LimitedError
	if !errors.Is(err, ownerrate.ErrLimited) || !errors.As(err, &limited) {
		t.Fatalf("expected typed rate denial, got %v", err)
	}
	if decision.Remaining != 0 || decision.RetryAt.IsZero() || decision.RetryAfterSeconds < 1 || decision.RetryAfterSeconds > 60 {
		t.Fatalf("invalid limited decision %+v", decision)
	}
	wait := decision.RetryAt.Sub(decision.ObservedAt)
	if time.Duration(decision.RetryAfterSeconds)*time.Second < wait || time.Duration(decision.RetryAfterSeconds-1)*time.Second >= wait {
		t.Fatal("Retry-After is not the exact positive ceiling of the DB-clock lower bound")
	}
	if limited.Decision.RetryAt != decision.RetryAt {
		t.Fatal("typed error lost retry boundary")
	}
}
func TestOwnerLimitsIndependentDurableAndNoPublicReplayCollision(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	first := f.consume(t, ownerrate.Read)
	if first.Limit != 120 || first.Remaining != 119 {
		t.Fatalf("first read %+v", first)
	}
	// Same public UUID/actor cannot collide because the server operation namespace
	// is fixed and never taken from a request. Execution buckets are also disjoint.
	f.exec(t, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_metadata,expires_at) SELECT project_id,environment,actor_hash,'M01',key,repeat('a',64),'{"public_fixture":"preserve"}',clock_timestamp()+interval '1 day' FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, f.p.ProjectID, readOp)
	f.exec(t, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_metadata,expires_at) SELECT project_id,environment,actor_hash,'internal_rate_bucket',key,repeat('b',64),'{"execution_fixture":"preserve"}',clock_timestamp()+interval '1 day' FROM functions_idempotency WHERE project_id=$1 AND operation=$2`, f.p.ProjectID, readOp)
	replica := &ownerrate.Store{DB: f.db.DB}
	for i := 1; i < 120; i++ {
		store := f.store
		if i%2 == 0 {
			store = replica
		}
		if _, err := store.Consume(ctx, f.p, ownerrate.Read); err != nil {
			t.Fatalf("read%d: %v", i+1, err)
		}
	}
	before := f.metadata(t, readOp)
	decision, err := replica.Consume(ctx, f.p, ownerrate.Read)
	requireLimited(t, decision, err)
	if !bytes.Equal(before, f.metadata(t, readOp)) {
		t.Fatal("denied read mutated the counter")
	}
	for i := 0; i < 30; i++ {
		f.consume(t, ownerrate.Mutation)
	}
	decision, err = replica.Consume(ctx, f.p, ownerrate.Mutation)
	requireLimited(t, decision, err)
	if f.count(t) != 2 {
		t.Fatal("state cardinality is not two private rows per project")
	}
	rows, err := f.db.Query(`SELECT operation,response_metadata,function_id IS NULL,response_status IS NULL FROM functions_idempotency WHERE project_id=$1`, f.p.ProjectID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var op string
		var raw []byte
		var noFunction, noStatus bool
		if err = rows.Scan(&op, &raw, &noFunction, &noStatus); err != nil {
			t.Fatal(err)
		}
		if op == "M01" || op == "internal_rate_bucket" {
			if !bytes.Contains(raw, []byte("preserve")) {
				t.Fatal("unrelated metadata was overwritten")
			}
			continue
		}
		var fields map[string]any
		if err = json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		if len(fields) != 3 || fields["schema"] != schema || !noFunction || !noStatus {
			t.Fatal("private accounting stored nonminimal or user-bound state")
		}
		if bytes.Contains(raw, []byte(f.p.DeveloperID.String())) || bytes.Contains(raw, []byte("preserve")) {
			t.Fatal("actor/payload copied into accounting state")
		}
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
}
func TestOwnerRateConcurrentLastTokenAcrossStoreInstances(t *testing.T) {
	f := setup(t)
	for _, tc := range []struct {
		action ownerrate.Action
		op     string
		limit  int
	}{{ownerrate.Read, readOp, 120}, {ownerrate.Mutation, mutationOp, 30}} {
		t.Run(tc.op, func(t *testing.T) {
			f.consume(t, tc.action)
			f.seed(t, tc.op, tc.limit, repeat(tc.limit-1, 10*time.Second)...)
			start := make(chan struct{})
			var allowed, limited atomic.Int32
			var wg sync.WaitGroup
			replicas := []*ownerrate.Store{f.store, {DB: f.db.DB}}
			for i := 0; i < 24; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					<-start
					_, err := replicas[i%2].Consume(context.Background(), f.p, tc.action)
					if err == nil {
						allowed.Add(1)
					} else if errors.Is(err, ownerrate.ErrLimited) {
						limited.Add(1)
					} else {
						t.Errorf("concurrent consume: %v", err)
					}
				}(i)
			}
			close(start)
			wg.Wait()
			if allowed.Load() != 1 || limited.Load() != 23 {
				t.Fatalf("last-token outcomes allowed%d limited%d", allowed.Load(), limited.Load())
			}
		})
	}
}
func TestOwnerRollingWindowAndExactRetry(t *testing.T) {
	f := setup(t)
	f.consume(t, ownerrate.Mutation)
	ages := append(repeat(29, 59*time.Second), 10*time.Second)
	f.seed(t, mutationOp, 30, ages...)
	decision, err := f.store.Consume(context.Background(), f.p, ownerrate.Mutation)
	requireLimited(t, decision, err)
	if decision.RetryAfterSeconds != 1 {
		t.Fatalf("oldest event lower bound should be1second: %+v", decision)
	}
	// Only expired admissions are pruned; newer admissions are retained rather
	// than resetting an entire calendar bucket at a boundary.
	ages = append(repeat(29, 61*time.Second), 10*time.Second)
	f.seed(t, mutationOp, 30, ages...)
	decision = f.consume(t, ownerrate.Mutation)
	if decision.Remaining != 28 {
		t.Fatalf("rolling prune lost live event: %+v", decision)
	}
}
func TestOwnerAuthorizationBeforeCounterAccessAndCrossLabelBudget(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.consume(t, ownerrate.Read)
	initial := f.metadata(t, readOp)
	lock, err := f.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Rollback()
	if _, err = lock.Exec(`SELECT id FROM functions_idempotency WHERE project_id=$1 FOR UPDATE`, f.p.ProjectID); err != nil {
		t.Fatal(err)
	}
	deniedCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	foreign := f.p
	foreign.DeveloperID = f.otherOwner
	if _, err = f.store.Consume(deniedCtx, foreign, ownerrate.Read); !errors.Is(err, ownerrate.ErrNotFound) {
		t.Fatalf("foreign owner reached locked private counter: %v", err)
	}
	if err = lock.Rollback(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(initial, f.metadata(t, readOp)) {
		t.Fatal("foreign owner changed counters")
	}
	for i := 1; i < 120; i++ {
		f.consume(t, ownerrate.Read)
	}
	for i := 0; i < 5; i++ {
		f.consume(t, ownerrate.Mutation)
	}
	f.exec(t, `UPDATE projects SET environment='production' WHERE id=$1`, f.p.ProjectID)
	if _, err = f.store.Consume(ctx, f.p, ownerrate.Read); !errors.Is(err, ownerrate.ErrConflict) {
		t.Fatalf("stale label passed: %v", err)
	}
	current := f.p
	current.Environment = "production"
	decision, err := f.store.Consume(ctx, current, ownerrate.Read)
	requireLimited(t, decision, err)
	decision, err = f.store.Consume(ctx, current, ownerrate.Mutation)
	if err != nil || decision.Remaining != 24 {
		t.Fatalf("relabel reset project budget: %+v %v", decision, err)
	}
	f.seed(t, readOp, 120, repeat(120, 61*time.Second)...)
	if _, err = f.store.Consume(ctx, current, ownerrate.Read); err != nil {
		t.Fatal(err)
	}
	var labels int
	if err = f.db.QueryRow(`SELECT count(DISTINCT environment) FROM functions_idempotency WHERE project_id=$1 AND operation IN ($2,$3)`, f.p.ProjectID, readOp, mutationOp).Scan(&labels); err != nil || labels != 1 || f.count(t) != 2 {
		t.Fatalf("relabel multiplied accounting labels: %d %v", labels, err)
	}
	f.exec(t, `UPDATE projects SET developer_id=$2 WHERE id=$1`, f.p.ProjectID, f.otherOwner)
	if _, err = f.store.Consume(ctx, current, ownerrate.Read); !errors.Is(err, ownerrate.ErrNotFound) {
		t.Fatalf("previous owner still consumed: %v", err)
	}
	current.DeveloperID = f.otherOwner
	decision, err = f.store.Consume(ctx, current, ownerrate.Read)
	if err != nil || decision.Remaining != 118 {
		t.Fatalf("new owner reset project budget: %+v %v", decision, err)
	}
	other := ownerrate.Principal{ProjectID: f.otherProject, DeveloperID: f.otherOwner}
	if _, err = f.store.Consume(ctx, other, ownerrate.Read); err != nil {
		t.Fatalf("DB-derived label failed for current native owner: %v", err)
	}
}
func TestOwnerRateCorruptionUnavailableAndRollback(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.consume(t, ownerrate.Read)
	original := f.metadata(t, readOp)
	for _, raw := range []string{`null`, `{}`, `{"schema":"wrong","limit":120,"admissions":[]}`, `{"schema":"superso.functions.owner-rate/1","limit":120,"admissions":[-1]}`, `{"schema":"superso.functions.owner-rate/1","limit":120,"admissions":[2,1]}`, `{"schema":"superso.functions.owner-rate/1","limit":120,"admissions":[],"payload":"not-allowed"}`} {
		f.exec(t, `UPDATE functions_idempotency SET response_metadata=$2 WHERE project_id=$1 AND operation=$3`, f.p.ProjectID, []byte(raw), readOp)
		before := f.metadata(t, readOp)
		if _, err := f.store.Consume(ctx, f.p, ownerrate.Read); !errors.Is(err, ownerrate.ErrUnavailable) {
			t.Fatalf("corrupt state accepted: %v", err)
		}
		if !bytes.Equal(before, f.metadata(t, readOp)) {
			t.Fatal("corruption failure rewrote private state")
		}
	}
	f.exec(t, `UPDATE functions_idempotency SET response_metadata=$2 WHERE project_id=$1 AND operation=$3`, f.p.ProjectID, original, readOp)
	f.seed(t, readOp, 120, -time.Hour)
	if _, err := f.store.Consume(ctx, f.p, ownerrate.Read); !errors.Is(err, ownerrate.ErrUnavailable) {
		t.Fatalf("future counter clock accepted: %v", err)
	}
	f.exec(t, `UPDATE functions_idempotency SET response_metadata=$2 WHERE project_id=$1 AND operation=$3`, f.p.ProjectID, original, readOp)
	f.exec(t, `CREATE FUNCTION owner_rate_review_abort() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture accounting write abort'; END $$`)
	f.exec(t, `CREATE TRIGGER owner_rate_review_abort BEFORE UPDATE ON functions_idempotency FOR EACH ROW EXECUTE FUNCTION owner_rate_review_abort()`)
	if _, err := f.store.Consume(ctx, f.p, ownerrate.Read); !errors.Is(err, ownerrate.ErrUnavailable) {
		t.Fatalf("failed SQL write not denied: %v", err)
	}
	if !bytes.Equal(original, f.metadata(t, readOp)) {
		t.Fatal("failed write did not roll back")
	}
	var nilStore *ownerrate.Store
	if _, err := nilStore.Consume(ctx, f.p, ownerrate.Read); !errors.Is(err, ownerrate.ErrUnavailable) {
		t.Fatal("missing database did not fail closed")
	}
	if _, err := f.store.Consume(ctx, f.p, ownerrate.Action(99)); !errors.Is(err, ownerrate.ErrInvalid) {
		t.Fatal("arbitrary action accepted")
	}
}
func TestOwnerRateContextBoundsAndDeletionFenceReadSemantics(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.consume(t, ownerrate.Read)
	before := f.metadata(t, readOp)
	blocker, err := f.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback()
	if _, err = blocker.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, f.p.ProjectID); err != nil {
		t.Fatal(err)
	}
	bounded, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err = f.store.Consume(bounded, f.p, ownerrate.Read); !errors.Is(err, ownerrate.ErrUnavailable) {
		t.Fatalf("blocked call did not fail closed: %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("caller context failed to bound project lock wait")
	}
	if err = blocker.Rollback(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, f.metadata(t, readOp)) {
		t.Fatal("timed-out request changed counters")
	}
	f.exec(t, `UPDATE projects SET status='archived',is_archived=true WHERE id=$1`, f.p.ProjectID)
	f.consume(t, ownerrate.Read)
	if _, err = f.store.Consume(ctx, f.p, ownerrate.Mutation); !errors.Is(err, ownerrate.ErrConflict) {
		t.Fatal("archived mutation was accounted/allowed")
	}
	f.exec(t, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.p.ProjectID)
	f.exec(t, `UPDATE projects SET status='active',is_archived=false WHERE id=$1`, f.p.ProjectID)
	f.consume(t, ownerrate.Read)
	if _, err = f.store.Consume(ctx, f.p, ownerrate.Mutation); !errors.Is(err, ownerrate.ErrConflict) {
		t.Fatal("durable deletion fence did not independently deny mutation")
	}
}
func TestOwnerRateReadAfterDrainAndNativeAtomicDelete(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if err := coremigrations.NewRunner(f.db).Run(ctx, mediamigrations.All); err != nil {
		t.Fatal(err)
	}
	f.consume(t, ownerrate.Read)
	if err := (control.Lifecycle{DB: f.db.DB}).DeleteProject(ctx, f.p.ProjectID); err != nil {
		t.Fatal(err)
	}
	if f.count(t) != 0 {
		t.Fatal("drain failed to remove private accounting")
	}
	f.consume(t, ownerrate.Read)
	if f.count(t) != 1 {
		t.Fatal("authorized read after drain did not recreate accounting")
	}
	if _, err := f.store.Consume(ctx, f.p, ownerrate.Mutation); !errors.Is(err, ownerrate.ErrConflict) {
		t.Fatal("mutation crossed delete fence")
	}
	// Native final deletion must not silently erase unrelated request replay rows.
	f.exec(t, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_metadata,expires_at) VALUES($1,'development',repeat('a',64),'M01',$2,repeat('b',64),'{}',clock_timestamp()+interval '1 day')`, f.p.ProjectID, uuid.New())
	repo := projectrepository.NewProjectRepository(f.db)
	if err := repo.Delete(ctx, f.p.ProjectID, f.p.DeveloperID); err == nil {
		t.Fatal("native delete bypassed unrelated replay FK")
	}
	var fences int
	if err := f.db.QueryRow(`SELECT count(*) FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete'`, f.p.ProjectID).Scan(&fences); err != nil || fences != 1 || f.count(t) != 1 {
		t.Fatal("failed native delete lost fence or rolled-back accounting")
	}
	f.exec(t, `DELETE FROM functions_idempotency WHERE project_id=$1 AND operation='M01'`, f.p.ProjectID)
	if err := repo.Delete(ctx, f.p.ProjectID, f.p.DeveloperID); err != nil {
		t.Fatalf("private GET accounting stranded final deletion: %v", err)
	}
	var remaining int
	if err := f.db.QueryRow(`SELECT (SELECT count(*) FROM projects WHERE id=$1)+(SELECT count(*) FROM functions_idempotency WHERE project_id=$1)+(SELECT count(*) FROM functions_operations WHERE project_id=$1)`, f.p.ProjectID).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("final project/accounting/fence rows %d %v", remaining, err)
	}
}
