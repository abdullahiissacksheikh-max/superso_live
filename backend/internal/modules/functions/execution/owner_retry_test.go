package execution_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	coremigrations "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Actual native SQL admission/cancellation/accounting; retained input and runtime
// qualification are explicitly SIMULATED. No tenant code or runtime is executed.
type retryPublisherFixture struct {
	*publicationFixture
	reads    int
	failRead bool
	mutate   bool
}

func (p *retryPublisherFixture) VerifyInputAtKey(ctx context.Context, tx *sql.Tx, s execution.InputScope, id uuid.UUID, key string) (execution.VerifiedInput, error) {
	p.mu.Lock()
	p.reads++
	fail, mutate := p.failRead, p.mutate
	p.mu.Unlock()
	if fail {
		return execution.VerifiedInput{}, execution.ErrUnavailable
	}
	if key == "" {
		key = "fixture-v1"
	}
	v, err := p.publicationFixture.VerifyInputAtKey(ctx, tx, s, id, key)
	if err == nil && mutate {
		_, err = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_key=storage_key||'-changed' WHERE id=$1`, id)
	}
	return v, err
}
func setupOwnerRetry(t *testing.T) (fixture, execution.Principal, execution.OwnerRetry, *retryPublisherFixture) {
	t.Helper()
	return setupOwnerRetryForFixture(t, setup(t))
}

func setupOwnerRetryForFixture(t *testing.T, f fixture) (fixture, execution.Principal, execution.OwnerRetry, *retryPublisherFixture) {
	t.Helper()
	var owner uuid.UUID
	if err := f.db.QueryRow(`SELECT developer_id FROM projects WHERE id=$1`, f.p.ProjectID).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	p := execution.Principal{ProjectID: f.p.ProjectID, Environment: f.p.Environment, OwnerID: owner}
	a, err := f.store.Admit(context.Background(), p, execution.Admission{FunctionID: f.function, InputObjectID: f.input, IdempotencyKey: uuid.New(), Mode: "async"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.Cancel(context.Background(), p, a.Execution.ID, uuid.New(), "synthetic unstarted fixture"); err != nil {
		t.Fatal(err)
	}
	pub := &retryPublisherFixture{publicationFixture: &publicationFixture{db: f.db.DB}}
	f.store.InputPublisher = pub
	return f, p, execution.OwnerRetry{FunctionID: f.function, ExecutionID: a.Execution.ID, IdempotencyKey: uuid.New(), AcknowledgeDuplicateRisk: true}, pub
}
func TestOwnerRetryNewLinkedOwnerAndConcurrentExactReplay(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, err := f.store.RetryOwner(ctx, p, req)
			if err != nil {
				t.Error(err)
				return
			}
			ids <- a.Execution.ID
		}()
	}
	wg.Wait()
	close(ids)
	var got uuid.UUID
	for id := range ids {
		if got == uuid.Nil {
			got = id
		}
		if id != got {
			t.Fatal("replay duplicated execution")
		}
	}
	if got == uuid.Nil || got == req.ExecutionID {
		t.Fatal("retry reused original")
	}
	var bound bool
	err := f.db.QueryRow(`SELECT e.retry_of=$2 AND e.actor_type='owner' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.state='queued' AND o.state='canceled' AND e.input_object_id=o.input_object_id AND q.queued=1 AND q.reserved_storage_bytes=1310720 AND (SELECT count(*) FROM functions_idempotency WHERE operation='M38')=1 FROM functions_executions e JOIN functions_executions o ON o.id=e.retry_of JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, got, req.ExecutionID).Scan(&bound)
	if err != nil || !bound || pub.calls != 0 {
		t.Fatal("linked retry accounting", bound, pub.calls, err)
	}
	before := pub.reads
	if _, err = f.store.RetryOwner(ctx, p, req); err != nil || pub.reads != before {
		t.Fatal("cached replay decrypted", pub.reads, before, err)
	}
	if _, err = f.db.Exec(`UPDATE functions_functions SET enabled=false,state='disabled' WHERE id=$1`, f.function); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RetryOwner(ctx, p, req); err != nil {
		t.Fatal("historical replay after disable", err)
	}
	req.IdempotencyKey = uuid.New()
	if _, err = f.store.RetryOwner(ctx, p, req); !errors.Is(err, execution.ErrDenied) {
		t.Fatal("new disabled retry", err)
	}
}
func TestOwnerRetryRejectsRiskScopeTTLAndUnknownDrain(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	ctx := context.Background()
	noAck := req
	noAck.AcknowledgeDuplicateRisk = false
	if _, err := f.store.RetryOwner(ctx, p, noAck); !errors.Is(err, execution.ErrInvalid) {
		t.Fatal("false risk acknowledgement", err)
	}
	if _, err := f.store.RetryOwner(ctx, f.p, req); !errors.Is(err, execution.ErrDenied) {
		t.Fatal("application impersonation", err)
	}
	wrong := req
	wrong.FunctionID = uuid.New()
	if _, err := f.store.RetryOwner(ctx, p, wrong); !errors.Is(err, execution.ErrNotFound) {
		t.Fatal("wrong parent", err)
	}
	// Import truthful historical states before installing the analytics observer;
	// every assertion runs with the real current observer installed, never disabled.
	for _, state := range []string{"queued", "succeeded", "failed", "dead_letter", "expired"} {
		t.Run(state, func(t *testing.T) {
			var pre []coremigrations.Migration
			for _, m := range migrations.All {
				if m.Name != migrations.AnalyticsExtension.Name {
					pre = append(pre, m)
				}
			}
			old, owner, request, retained := setupOwnerRetryForFixture(t, setupWithFunctionMigrations(t, pre))
			if state == "expired" {
				if _, err := old.db.Exec(`UPDATE functions_executions SET created_at=clock_timestamp()-interval '8 days',deadline_at=clock_timestamp()-interval '7 days 1 second',terminal_at=clock_timestamp()-interval '7 days' WHERE id=$1`, request.ExecutionID); err != nil {
					t.Fatal(err)
				}
			} else if state == "queued" {
				if _, err := old.db.Exec(`UPDATE functions_executions SET state='queued',terminal_at=NULL WHERE id=$1`, request.ExecutionID); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := old.db.Exec(`UPDATE functions_executions SET state=$2 WHERE id=$1`, request.ExecutionID, state); err != nil {
					t.Fatal(err)
				}
			}
			if err := coremigrations.NewRunner(old.db).Run(ctx, []coremigrations.Migration{migrations.AnalyticsExtension}); err != nil {
				t.Fatal(err)
			}
			if _, err := old.store.RetryOwner(ctx, owner, request); !errors.Is(err, execution.ErrConflict) {
				t.Fatal("ineligible historic state", state, err)
			}
			if retained.reads != 0 || retained.calls != 0 {
				t.Fatal("denial decrypted/published", retained.reads, retained.calls)
			}
		})
	}
	if pub.reads != 0 || pub.calls != 0 {
		t.Fatal("denial decrypted/published", pub.reads, pub.calls)
	}
}
func TestOwnerRetryFailedCipherVerificationRetainsAttemptBudget(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	pub.failRead = true
	// Initial source admission consumed one owner admission token but no input-attempt token.
	for i := 0; i < 3; i++ {
		req.IdempotencyKey = uuid.New()
		if _, err := f.store.RetryOwner(context.Background(), p, req); !errors.Is(err, execution.ErrUnavailable) {
			t.Fatal("simulated cipher denial", i, err)
		}
	}
	req.IdempotencyKey = uuid.New()
	if _, err := f.store.RetryOwner(context.Background(), p, req); !errors.Is(err, execution.ErrRate) {
		t.Fatal("fourth failed attempt unbounded", err)
	}
	if pub.reads != 3 || pub.calls != 0 {
		t.Fatal("unexpected IO", pub.reads, pub.calls)
	}
	var intact bool
	if err := f.db.QueryRow(`SELECT queued=0 AND reserved_storage_bytes=0 AND (SELECT count(*) FROM functions_executions)=1 AND NOT EXISTS(SELECT 1 FROM functions_idempotency WHERE operation='M38') FROM functions_quotas WHERE project_id=$1`, p.ProjectID).Scan(&intact); err != nil || !intact {
		t.Fatal("failed cipher leaked admission", intact, err)
	}
}
func TestOwnerRetryPostCipherLedgerMutationRollsBack(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	pub.mutate = true
	var before string
	if err := f.db.QueryRow(`SELECT storage_key FROM functions_objects WHERE id=$1`, f.input).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.RetryOwner(context.Background(), p, req); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatal("mutated retained input admitted", err)
	}
	var after string
	if err := f.db.QueryRow(`SELECT storage_key FROM functions_objects WHERE id=$1`, f.input).Scan(&after); err != nil || before != after {
		t.Fatal("mutation persisted", after, err)
	}
}

type retryWorkerQualification struct{}

func (retryWorkerQualification) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (retryWorkerQualification) Job(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error {
	return nil
}

type retryWorkerAssignment struct{}

func (retryWorkerAssignment) Resolve(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	return workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Context: workerengine.AssignmentContext{FunctionID: j.FunctionID, ProjectID: j.ProjectID, Environment: j.Environment}, ManifestSHA256: strings.Repeat("a", 64)}, nil
}

type retryWorkerMeter struct{}

func (retryWorkerMeter) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}, nil
}

type retryWorkerStop struct{}

func (retryWorkerStop) Stop(context.Context, workerengine.Peer, workerengine.Job, workerengine.Lease) error {
	return nil
}
func TestOwnerRetryNativePhysicalFailureRequiresKnownDrainedMeters(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	ctx := context.Background()
	a, err := f.store.Admit(ctx, p, execution.Admission{FunctionID: f.function, InputObjectID: f.input, IdempotencyKey: uuid.New(), Mode: "async"})
	if err != nil {
		t.Fatal(err)
	}
	req.ExecutionID = a.Execution.ID
	var wid uuid.UUID
	if err = f.db.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('f',64),'{}') RETURNING id`).Scan(&wid); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	rand.Read(key)
	cipher, err := workerengine.NewAESReplayCipher("retry-fixture", map[string][]byte{"retry-fixture": key})
	clear(key)
	if err != nil {
		t.Fatal(err)
	}
	engine := workerengine.Store{DB: f.db.DB, Cipher: cipher, Qualifications: retryWorkerQualification{}, Assignments: retryWorkerAssignment{}, Metering: retryWorkerMeter{}, Teardown: retryWorkerStop{}, PoolSlots: map[string]int{"execution": 2}}
	peer := workerengine.Peer{ID: wid, Pool: "execution", CertificateFingerprint: strings.Repeat("f", 64)}
	lease, err := engine.Claim(ctx, peer, workerengine.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"execution-fixture"}})
	if err != nil || lease == nil {
		t.Fatal("actual SQL claim", err)
	}
	if _, err = f.store.RetryOwner(ctx, p, req); !errors.Is(err, execution.ErrConflict) {
		t.Fatal("live source retried", err)
	}
	finish := workerengine.Finish{Proof: workerengine.Proof{LeaseID: lease.LeaseID, Generation: lease.Generation, LeaseToken: lease.LeaseToken}, Kind: "execution", Outcome: "failed", ErrorCode: "USER_ERROR", DurationMS: 100, CPUMS: 20, ColdStartMS: 10, PeakMemoryBytes: 1024}
	if _, err = engine.Complete(ctx, peer, lease.JobID, finish); err != nil {
		t.Fatal("actual SQL physical terminal settlement", err)
	}
	// Retention may erase raw usage while immutable per-lease native meter markers remain.
	if _, err = f.db.Exec(`DELETE FROM functions_usage_records WHERE lease_id=$1`, lease.LeaseID); err != nil {
		t.Fatal(err)
	}
	result, err := f.store.RetryOwner(ctx, p, req)
	if err != nil || result.Execution.ID == req.ExecutionID || pub.calls != 0 {
		t.Fatal("drained physical retry", result, err)
	}
	if _, err = f.db.Exec(`UPDATE functions_job_leases SET usage_rollup_meters=NULL WHERE id=$1`, lease.LeaseID); err != nil {
		t.Fatal(err)
	}
	req.IdempotencyKey = uuid.New()
	if _, err = f.store.RetryOwner(ctx, p, req); !errors.Is(err, execution.ErrConflict) {
		t.Fatal("unknown historical meter guessed", err)
	}
}
func TestOwnerRetryApplicationSourceNeverImpersonatesAndCacheIsBound(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	if _, err := f.db.Exec(`UPDATE functions_executions SET actor_type='application',actor_key_id=$2,subject_id=$3 WHERE id=$1`, req.ExecutionID, f.p.KeyID, f.p.SubjectID); err != nil {
		t.Fatal(err)
	}
	a, err := f.store.RetryOwner(context.Background(), p, req)
	if err != nil {
		t.Fatal(err)
	}
	var actor string
	var key, subject sql.NullString
	if err = f.db.QueryRow(`SELECT actor_type,actor_key_id::text,subject_id FROM functions_executions WHERE id=$1`, a.Execution.ID).Scan(&actor, &key, &subject); err != nil || actor != "owner" || key.Valid || subject.Valid || pub.calls != 0 {
		t.Fatal("original app identity impersonated", actor, key, subject, err)
	}
	before := pub.reads
	if _, err = f.db.Exec(`UPDATE functions_idempotency SET response_status=200 WHERE operation='M38'`); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RetryOwner(context.Background(), p, req); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatal("invalid cached status", err)
	}
	if pub.reads != before {
		t.Fatal("invalid cached replay decrypted")
	}
	if _, err = f.db.Exec(`UPDATE functions_idempotency SET response_status=202,response_metadata=jsonb_set(response_metadata,'{execution,deployment_id}',to_jsonb($1::text)) WHERE operation='M38'`, uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RetryOwner(context.Background(), p, req); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatal("forged cached deployment", err)
	}
}

type retryQuotaMutationFixture struct{ *retryPublisherFixture }

func (p retryQuotaMutationFixture) VerifyInputAtKey(ctx context.Context, tx *sql.Tx, s execution.InputScope, id uuid.UUID, key string) (execution.VerifiedInput, error) {
	v, err := p.retryPublisherFixture.VerifyInputAtKey(ctx, tx, s, id, key)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+1 WHERE project_id=$1`, s.Principal.ProjectID)
	}
	return v, err
}
func TestOwnerRetryCipherVerifierCannotAlterNativeQuota(t *testing.T) {
	f, p, req, pub := setupOwnerRetry(t)
	f.store.InputPublisher = retryQuotaMutationFixture{pub}
	if _, err := f.store.RetryOwner(context.Background(), p, req); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatal("read-only verifier changed native quota", err)
	}
	var clean bool
	if err := f.db.QueryRow(`SELECT reserved_storage_bytes=0 AND queued=0 FROM functions_quotas WHERE project_id=$1`, p.ProjectID).Scan(&clean); err != nil || !clean {
		t.Fatal("quota drift survived rollback", err)
	}
}
