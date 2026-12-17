package workerlogs_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/workerlogs"
	"sync"
	"testing"
)

// Explicit simulated custody/redaction over actual PostgreSQL; no VM evidence.
type publisher struct {
	db   *sql.DB
	deny bool
}

func (p publisher) Database() *sql.DB { return p.db }
func (p publisher) PublishLog(ctx context.Context, tx *sql.Tx, s workerlogs.Scope, b []byte) (accounting.Object, error) {
	h := sha256.Sum256(b)
	var existing accounting.Object
	e := tx.QueryRowContext(ctx, `SELECT id,kind,sha256,storage_key,size_bytes,state FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='log' AND sha256=$3 AND state='verified'`, s.Job.ProjectID, s.Job.Environment, hex.EncodeToString(h[:])).Scan(&existing.ID, &existing.Kind, &existing.SHA256, &existing.StorageKey, &existing.SizeBytes, &existing.State)
	if e == nil {
		return existing, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return accounting.Object{}, e
	}
	o := accounting.Object{ID: uuid.New(), Kind: "log", SHA256: hex.EncodeToString(h[:]), StorageKey: "simulated-log-" + uuid.NewString(), SizeBytes: int64(len(b)), State: "verified"}
	e = (accounting.Ledger{}).InsertUncharged(ctx, tx, accounting.Scope{ProjectID: s.Job.ProjectID, Environment: s.Job.Environment}, o)
	return o, e
}
func (p publisher) VerifyLog(context.Context, *sql.Tx, workerlogs.Scope, accounting.Object) error {
	if p.deny {
		return errors.New("simulated custody denied")
	}
	return nil
}

type redactor struct{ deny bool }

func (r redactor) Validate(context.Context, *sql.Tx, workerlogs.Scope, []byte) error {
	if r.deny {
		return errors.New("simulated redaction denied")
	}
	return nil
}
func appendFixture(t *testing.T) (fixture, *workerlogs.Store, workerlogs.Append, uuid.UUID) {
	t.Helper()
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	s := &workerlogs.Store{DB: f.db.DB, Engine: &f.store, Publisher: publisher{db: f.db.DB}, Redactor: redactor{}}
	a := chunk("safe fixture", 0)
	a.LeaseID = l.LeaseID
	a.Generation = l.Generation
	a.LeaseToken = l.LeaseToken
	return f, s, a, l.JobID
}
func chunk(b string, n int64) workerlogs.Append {
	h := sha256.Sum256([]byte(b))
	return workerlogs.Append{Content: b, SHA256: hex.EncodeToString(h[:]), Sequence: n}
}
func next(a workerlogs.Append, b string, n int64) workerlogs.Append {
	x := chunk(b, n)
	x.LeaseID = a.LeaseID
	x.Generation = a.Generation
	x.LeaseToken = a.LeaseToken
	return x
}
func TestAppendDurableReplayAndConcurrentSequence(t *testing.T) {
	f, s, a, id := appendFixture(t)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if out, e := s.Append(context.Background(), f.peer, id, a); e != nil || !out.Accepted {
				t.Errorf("append: %v", e)
			}
		}()
	}
	wg.Wait()
	var n int
	var used int64
	if e := f.db.QueryRow(`SELECT count(*),coalesce(sum(o.size_bytes),0) FROM functions_log_chunks c JOIN functions_objects o ON o.id=c.object_id`).Scan(&n, &used); e != nil || n != 1 || used != int64(len(a.Content)) {
		t.Fatal(n, used, e)
	}
	restart := *s
	if _, e := restart.Append(context.Background(), f.peer, id, a); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Append(context.Background(), f.peer, id, next(a, "changed", 0)); !errors.Is(e, workerlogs.ErrConflict) {
		t.Fatal("conflicting replay", e)
	}
	if _, e := s.Append(context.Background(), f.peer, id, next(a, "gap", 2)); !errors.Is(e, workerlogs.ErrConflict) {
		t.Fatal("gap", e)
	}
	var charged, reserved int64
	if e := f.db.QueryRow(`SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&charged, &reserved); e != nil || charged != used || reserved != (101<<20)-used {
		t.Fatal(charged, reserved, e)
	}
}
func TestAppendPolicyCustodyAndPhysicalFences(t *testing.T) {
	for _, mode := range []string{"redactor-missing", "redactor-deny", "publisher-missing", "publisher-deny", "closed", "epoch", "wrong-worker", "bad-sha", "too-large", "unicode-byte-limit"} {
		t.Run(mode, func(t *testing.T) {
			f, s, a, id := appendFixture(t)
			switch mode {
			case "redactor-missing":
				s.Redactor = nil
			case "redactor-deny":
				s.Redactor = redactor{true}
			case "publisher-missing":
				s.Publisher = nil
			case "publisher-deny":
				s.Publisher = publisher{f.db.DB, true}
			case "closed":
				_, e := f.db.Exec(`UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, a.LeaseID)
				if e != nil {
					t.Fatal(e)
				}
			case "epoch":
				_, e := f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function)
				if e != nil {
					t.Fatal(e)
				}
			case "wrong-worker":
				f.peer.ID = uuid.New()
			case "bad-sha":
				a.SHA256 = strings.Repeat("0", 64)
			case "too-large":
				a = next(a, strings.Repeat("a", 65537), 0)
			case "unicode-byte-limit":
				a = next(a, strings.Repeat("é", 32769), 0)
			}
			if _, e := s.Append(context.Background(), f.peer, id, a); e == nil {
				t.Fatal("denied append acknowledged")
			}
			var n int
			if e := f.db.QueryRow(`SELECT count(*) FROM functions_log_chunks`).Scan(&n); e != nil || n != 0 {
				t.Fatal("index escaped rollback", n, e)
			}
			var used int64
			if e := f.db.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&used); e != nil || used != 0 {
				t.Fatal("charge escaped rollback", used, e)
			}
		})
	}
}
func TestAppendByteBucketDurableAndClockFailsClosed(t *testing.T) {
	f, s, a, id := appendFixture(t)
	a = next(a, strings.Repeat("a", 64<<10), 0)
	if _, e := s.Append(context.Background(), f.peer, id, a); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Append(context.Background(), f.peer, id, a); e != nil {
		t.Fatal("exact replay consumed tokens", e)
	}
	var rate *workerlogs.RateError
	if _, e := s.Append(context.Background(), f.peer, id, next(a, strings.Repeat("b", 64<<10), 1)); !errors.As(e, &rate) || rate.After <= 0 {
		t.Fatal("durable byte bucket did not limit", e)
	}
	if _, e := f.db.Exec(`UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{at}',to_jsonb(clock_timestamp()+interval '1 hour')) WHERE operation='internal_worker_log_rate'`); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Append(context.Background(), f.peer, id, next(a, "late", 1)); !errors.Is(e, workerlogs.ErrUnavailable) {
		t.Fatal("future rate state allowed", e)
	}
}

func TestAppendStreamLimitRefillAndCustodyReplay(t *testing.T) {
	f, s, a, id := appendFixture(t)
	for i := int64(0); i < 16; i++ {
		if i > 0 {
			if _, e := f.db.Exec(`UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{at}',to_jsonb(clock_timestamp()-interval '5 seconds')) WHERE operation='internal_worker_log_rate'`); e != nil {
				t.Fatal(e)
			}
		}
		a = next(a, strings.Repeat("z", 64<<10), i)
		if _, e := s.Append(context.Background(), f.peer, id, a); e != nil {
			t.Fatalf("chunk%d: %v", i, e)
		}
	}
	if _, e := s.Append(context.Background(), f.peer, id, next(a, "overflow", 16)); !errors.Is(e, workerlogs.ErrQuota) {
		t.Fatal("stream cap", e)
	}
	s.Publisher = publisher{db: f.db.DB, deny: true}
	if _, e := s.Append(context.Background(), f.peer, id, a); !errors.Is(e, workerlogs.ErrUnavailable) {
		t.Fatal("revoked custody replay acknowledged", e)
	}
	var n int
	var used int64
	if e := f.db.QueryRow(`SELECT count(*),sum(o.size_bytes) FROM functions_log_chunks c JOIN functions_objects o ON o.id=c.object_id`).Scan(&n, &used); e != nil || n != 16 || used != 1<<20 {
		t.Fatal(n, used, e)
	}
}
func TestAppendCannotSkipUnknownProducerOrResetRateState(t *testing.T) {
	for _, mode := range []string{"newer-job", "missing-bucket", "null-credit", "removed-index"} {
		t.Run(mode, func(t *testing.T) {
			f, s, a, id := appendFixture(t)
			if _, e := s.Append(context.Background(), f.peer, id, a); e != nil {
				t.Fatal(e)
			}
			var e error
			switch mode {
			case "newer-job":
				_, e = f.db.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT project_id,environment,kind,function_id,build_id,'queued',clock_timestamp(),deadline_at FROM functions_jobs WHERE id=$1`, id)
			case "removed-index":
				_, e = f.db.Exec(`DELETE FROM functions_log_chunks`)
			case "missing-bucket":
				_, e = f.db.Exec(`DELETE FROM functions_idempotency WHERE operation='internal_worker_log_rate'`)
			case "null-credit":
				_, e = f.db.Exec(`UPDATE functions_idempotency SET response_metadata=jsonb_set(response_metadata,'{credit}','null'::jsonb) WHERE operation='internal_worker_log_rate'`)
			}
			if e != nil {
				t.Fatal(e)
			}
			sequence := int64(1)
			if mode == "removed-index" {
				sequence = 0
			}
			if _, e = s.Append(context.Background(), f.peer, id, next(a, "later", sequence)); !errors.Is(e, workerlogs.ErrUnavailable) {
				t.Fatal("unknown producer/budget allowed", e)
			}
			var n int
			if e = f.db.QueryRow(`SELECT count(*) FROM functions_log_chunks`).Scan(&n); e != nil || n != map[bool]int{true: 0, false: 1}[mode == "removed-index"] {
				t.Fatal(n, e)
			}
		})
	}
}

type mutatingRedactor struct{ bytes bool }

func (r mutatingRedactor) Validate(_ context.Context, _ *sql.Tx, s workerlogs.Scope, b []byte) error {
	if r.bytes {
		b[0] ^= 1
	} else {
		*s.Job.BuildID = uuid.New()
	}
	return nil
}

type mutatingPublisher struct {
	publisher
	mode string
}

func (p mutatingPublisher) PublishLog(ctx context.Context, tx *sql.Tx, s workerlogs.Scope, b []byte) (accounting.Object, error) {
	o, e := p.publisher.PublishLog(ctx, tx, s, b)
	if p.mode == "publish-scope" {
		*s.Job.BuildID = uuid.New()
	}
	if p.mode == "publish-bytes" {
		b[0] ^= 1
	}
	return o, e
}
func (p mutatingPublisher) VerifyLog(ctx context.Context, tx *sql.Tx, s workerlogs.Scope, o accounting.Object) error {
	if p.mode == "verify-scope" {
		*s.Lease.SourceID = uuid.New()
	}
	return p.publisher.VerifyLog(ctx, tx, s, o)
}
func TestHookMutationsCannotEscapeNativeAppendTransaction(t *testing.T) {
	for _, mode := range []string{"redact-scope", "redact-bytes", "publish-scope", "publish-bytes", "verify-scope"} {
		t.Run(mode, func(t *testing.T) {
			f, s, a, id := appendFixture(t)
			if mode == "redact-scope" || mode == "redact-bytes" {
				s.Redactor = mutatingRedactor{bytes: mode == "redact-bytes"}
			} else {
				s.Publisher = mutatingPublisher{publisher{db: f.db.DB}, mode}
			}
			if _, e := s.Append(context.Background(), f.peer, id, a); !errors.Is(e, workerlogs.ErrUnavailable) {
				t.Fatal("mutating hook acknowledged", e)
			}
			var chunks, objects int
			var used int64
			if e := f.db.QueryRow(`SELECT (SELECT count(*) FROM functions_log_chunks),(SELECT count(*) FROM functions_objects WHERE kind='log'),storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&chunks, &objects, &used); e != nil || chunks != 0 || objects != 0 || used != 0 {
				t.Fatal("hook escaped rollback", chunks, objects, used, e)
			}
		})
	}
}
