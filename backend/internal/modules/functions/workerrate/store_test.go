package workerrate

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

type fixture struct {
	s  Store
	id Identity
	t  *testing.T
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	if e := core.NewRunner(db).Run(context.Background(), append(append([]core.Migration{}, admin.All...), project.All...)); e != nil {
		t.Fatal(e)
	}
	for _, file := range []string{"../migrations/001_native_schema.sql", "../migrations/002_worker_request_rate.sql"} {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(string(b)); e != nil {
			t.Fatal(e)
		}
	}
	f := &fixture{Store{db.DB}, Identity{uuid.New(), "execution", strings.Repeat("a", 64)}, t}
	if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,$2,$3,'[]')`, f.id.WorkerID, f.id.Pool, f.id.CertificateFingerprint); e != nil {
		t.Fatal(e)
	}
	return f
}
func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, e := f.s.DB.Exec(q, args...); e != nil {
		f.t.Fatal(e)
	}
}
func (f *fixture) seed(history []time.Time) {
	b, _ := json.Marshal(history)
	f.exec(`UPDATE functions_workers SET request_rate_timestamps=ARRAY(SELECT value::timestamptz FROM jsonb_array_elements_text($2::jsonb)) WHERE id=$1`, f.id.WorkerID, b)
}
func (f *fixture) count() int {
	var n int
	if e := f.s.DB.QueryRow(`SELECT cardinality(request_rate_timestamps) FROM functions_workers WHERE id=$1`, f.id.WorkerID).Scan(&n); e != nil {
		f.t.Fatal(e)
	}
	return n
}
func (f *fixture) now() time.Time {
	var now time.Time
	if e := f.s.DB.QueryRow(`SELECT clock_timestamp()`).Scan(&now); e != nil {
		f.t.Fatal(e)
	}
	return now
}

func TestRollingLimitConcurrencyAndCertificateRotation(t *testing.T) {
	f := setup(t)
	now := f.now()
	h := make([]time.Time, 599)
	for i := range h {
		h[i] = now
	}
	f.seed(h)
	var wg sync.WaitGroup
	out := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); out <- f.s.Consume(context.Background(), f.id, false) }()
	}
	wg.Wait()
	close(out)
	passed := 0
	for e := range out {
		if e == nil {
			passed++
			continue
		}
		var rate *RateError
		if !errors.As(e, &rate) || rate.RetryAfterSeconds < 1 || rate.RetryAfterSeconds > 60 {
			t.Fatal(e)
		}
	}
	if passed != 1 || f.count() != 600 {
		t.Fatal("cap race", passed, f.count())
	}
	old := f.id
	f.id.CertificateFingerprint = strings.Repeat("b", 64)
	f.exec(`UPDATE functions_workers SET certificate_fingerprint=$2 WHERE id=$1`, f.id.WorkerID, f.id.CertificateFingerprint)
	if e := f.s.Consume(context.Background(), old, false); !errors.Is(e, ErrUnauthorized) {
		t.Fatal("old certificate", e)
	}
	if e := f.s.Consume(context.Background(), f.id, false); !errors.Is(e, ErrRate) {
		t.Fatal("rotation reset", e)
	}
	f.seed([]time.Time{now.Add(-2 * time.Minute)})
	if e := f.s.Consume(context.Background(), f.id, false); e != nil || f.count() != 1 {
		t.Fatal("expiry", e)
	}
}
func TestClaimIntervalCountsRejectedPollAndDoesNotExtendInterval(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if e := f.s.Consume(ctx, f.id, true); e != nil {
		t.Fatal(e)
	}
	var before, after time.Time
	f.s.DB.QueryRow(`SELECT last_claim_admitted_at FROM functions_workers WHERE id=$1`, f.id.WorkerID).Scan(&before)
	e := f.s.Consume(ctx, f.id, true)
	var rate *RateError
	if !errors.As(e, &rate) || rate.RetryAfterSeconds != 1 || f.count() != 2 {
		t.Fatal(e, f.count())
	}
	f.s.DB.QueryRow(`SELECT last_claim_admitted_at FROM functions_workers WHERE id=$1`, f.id.WorkerID).Scan(&after)
	if !before.Equal(after) {
		t.Fatal("rejected poll extended interval")
	}
	f.exec(`UPDATE functions_workers SET last_claim_admitted_at=clock_timestamp()-interval '2 seconds' WHERE id=$1`, f.id.WorkerID)
	if e = f.s.Consume(ctx, f.id, true); e != nil {
		t.Fatal(e)
	}
}
func TestIdentityRevocationAndUnavailableDeny(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	cases := []Identity{f.id, f.id, f.id, f.id}
	cases[0].Pool = "build"
	cases[1].WorkerID = uuid.New()
	cases[2].CertificateFingerprint = strings.Repeat("c", 64)
	cases[3].CertificateFingerprint = "invalid"
	for _, id := range cases {
		if e := f.s.Consume(ctx, id, false); !errors.Is(e, ErrUnauthorized) {
			t.Fatal(e)
		}
	}
	f.exec(`UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.id.WorkerID)
	if e := f.s.Consume(ctx, f.id, false); !errors.Is(e, ErrUnauthorized) || f.count() != 0 {
		t.Fatal(e)
	}
	if e := (Store{}).Consume(ctx, f.id, false); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	f.exec(`UPDATE functions_workers SET revoked_at=NULL WHERE id=$1`, f.id.WorkerID)
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`SELECT id FROM functions_workers WHERE id=$1 FOR UPDATE`, f.id.WorkerID); e != nil {
		t.Fatal(e)
	}
	deadline, cancel := context.WithTimeout(ctx, 40*time.Millisecond)
	defer cancel()
	start := time.Now()
	if e = f.s.Consume(deadline, f.id, false); !errors.Is(e, ErrUnavailable) || time.Since(start) > time.Second {
		t.Fatal("unbounded wait", e)
	}
}
func TestCorruptFutureAndOrderingFailClosed(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	now := f.now()
	for _, h := range [][]time.Time{{now.Add(time.Hour)}, {now.Add(-time.Second), now.Add(-2 * time.Second)}} {
		f.seed(h)
		if e := f.s.Consume(ctx, f.id, false); !errors.Is(e, ErrUnavailable) {
			t.Fatal(e)
		}
	}
	f.seed([]time.Time{})
	f.exec(`UPDATE functions_workers SET last_claim_admitted_at=clock_timestamp()+interval '1 hour' WHERE id=$1`, f.id.WorkerID)
	if e := f.s.Consume(ctx, f.id, false); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
func TestAdditiveConstraintsEnforceArrayBoundsAndFinite(t *testing.T) {
	f := setup(t)
	for _, q := range []string{
		`UPDATE functions_workers SET request_rate_timestamps=array_fill(clock_timestamp(),ARRAY[601])`,
		`UPDATE functions_workers SET request_rate_timestamps=array_fill(clock_timestamp(),ARRAY[2,2])`,
		`UPDATE functions_workers SET request_rate_timestamps=ARRAY[NULL::timestamptz]`,
		`UPDATE functions_workers SET request_rate_timestamps=ARRAY['infinity'::timestamptz]`,
		`UPDATE functions_workers SET request_rate_timestamps=ARRAY['-infinity'::timestamptz]`,
		`UPDATE functions_workers SET last_claim_admitted_at='infinity'::timestamptz`,
	} {
		_, e := f.s.DB.Exec(q)
		var pg *pgconn.PgError
		if !errors.As(e, &pg) || pg.Code != "23514" || !strings.HasPrefix(pg.ConstraintName, "functions_wr") {
			t.Fatalf("constraint %s: %v", q, e)
		}
	}
}

func TestCertificateIsRevalidatedAfterWorkerLockWait(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`UPDATE functions_workers SET certificate_fingerprint=$2 WHERE id=$1`, f.id.WorkerID, strings.Repeat("b", 64)); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- f.s.Consume(ctx, f.id, false) }()
	deadline := time.Now().Add(2 * time.Second)
	waiting := false
	for time.Now().Before(deadline) {
		if e = f.s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT to_json(request_rate_timestamps)%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("worker lock wait not observed")
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	select {
	case e = <-done:
		if !errors.Is(e, ErrUnauthorized) || f.count() != 0 {
			t.Fatal("stale identity consumed", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("blocked accounting did not return")
	}
}
