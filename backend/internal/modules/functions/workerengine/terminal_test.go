package workerengine_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"sync"
	"testing"
)

type fixtureMetering struct{}

func (fixtureMetering) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}, nil
}

type fixtureTeardown struct{ deny bool }

func (d fixtureTeardown) Stop(context.Context, workerengine.Peer, workerengine.Job, workerengine.Lease) error {
	if d.deny {
		return errors.New("unproven stop")
	}
	return nil
}
func failed(l *workerengine.Lease) workerengine.Finish {
	return workerengine.Finish{Proof: proof(l), Kind: "build", Outcome: "failed", DurationMS: 100, CPUMS: 25, ColdStartMS: 10, PeakMemoryBytes: 4096, ErrorCode: "BUILD_FAILED"}
}
func TestConcurrentTerminalReplaySettlesPhysicalLeaseOnce(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, err := f.store.Claim(ctx, f.peer, request())
	if err != nil {
		t.Fatal(err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	finish := failed(l)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish)
			if e != nil || !ack.Accepted {
				t.Errorf("completion: %v", e)
			}
		}()
	}
	wg.Wait()
	var valid bool
	if err = f.db.QueryRow(`SELECT q.reserved_storage_bytes=0 AND q.storage_bytes=0 AND r.settled_at IS NOT NULL AND b.state='failed' AND l.state='failed' AND j.state='terminal' AND l.memory_mib_ms=102400 FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_builds b ON b.id=r.build_id JOIN functions_jobs j ON j.build_id=b.id JOIN functions_job_leases l ON l.id=j.lease_id WHERE b.id=$1`, f.build).Scan(&valid); err != nil || !valid {
		t.Fatalf("atomic settlement failed: %v", err)
	}
	var count int
	if err = f.db.QueryRow(`SELECT count(*) FROM functions_usage_records WHERE lease_id=$1`, l.LeaseID).Scan(&count); err != nil || count != 4 {
		t.Fatalf("usage duplicated: count=%d err=%v", count, err)
	}
	var cleared bool
	if err = f.db.QueryRow(`SELECT claim_reply_sealed IS NULL AND claim_reply_key_id IS NULL FROM functions_job_leases WHERE id=$1`, l.LeaseID).Scan(&cleared); err != nil || !cleared {
		t.Fatalf("terminal claim secret retained: %v", err)
	}
	noKey := f.store
	noKey.Cipher = nil
	if ack, e := noKey.Complete(ctx, f.peer, l.JobID, finish); e != nil || !ack.Accepted {
		t.Fatalf("terminal replay required expired custody: %v", e)
	}
	changed := finish
	changed.CPUMS++
	if _, err = f.store.Complete(ctx, f.peer, l.JobID, changed); !errors.Is(err, workerengine.ErrConflict) {
		t.Fatalf("changed terminal replay: %v", err)
	}
	forged := finish
	forged.LeaseToken = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
	if _, err = f.store.Complete(ctx, f.peer, l.JobID, forged); !errors.Is(err, workerengine.ErrStale) {
		t.Fatalf("forged terminal replay: %v", err)
	}
}
func TestUnprovenTeardownAndCorruptBudgetRetainLeaseReservation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, err := f.store.Claim(ctx, f.peer, request())
	if err != nil {
		t.Fatal(err)
	}
	finish := failed(l)
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{deny: true}
	if _, err = f.store.Complete(ctx, f.peer, l.JobID, finish); !errors.Is(err, workerengine.ErrUnavailable) {
		t.Fatal(err)
	}
	f.store.Teardown = fixtureTeardown{}
	if _, err = f.db.Exec(`UPDATE functions_reservations SET budget=budget || '{"artifact_storage_bytes":0}' WHERE build_id=$1`, f.build); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.Complete(ctx, f.peer, l.JobID, finish); !errors.Is(err, workerengine.ErrUnavailable) {
		t.Fatal(err)
	}
	var held bool
	if err = f.db.QueryRow(`SELECT q.reserved_storage_bytes=105906176 AND r.settled_at IS NULL AND l.state='leased' AND NOT EXISTS(SELECT 1 FROM functions_usage_records WHERE lease_id=l.id) FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_job_leases l ON l.project_id=q.project_id WHERE l.id=$1`, l.LeaseID).Scan(&held); err != nil || !held {
		t.Fatalf("failed proof leaked terminal writes %v", err)
	}
}
func TestCanceledRevokedEpochCanSettleOnlyVerifiedTeardown(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, err := f.store.Claim(ctx, f.peer, request())
	if err != nil {
		t.Fatal(err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	if _, err = f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function); err != nil {
		t.Fatal(err)
	}
	if _, err = f.db.Exec(`UPDATE functions_builds SET cancel_requested_at=clock_timestamp() WHERE id=$1`, f.build); err != nil {
		t.Fatal(err)
	}
	finish := failed(l)
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	ack, err := f.store.Complete(ctx, f.peer, l.JobID, finish)
	if err != nil || !ack.Accepted {
		t.Fatalf("verified canceled settlement: %v", err)
	}
	if _, err = f.store.Heartbeat(ctx, f.peer, l.JobID, workerengine.HeartbeatRequest{Proof: proof(l), Phase: "running"}); !errors.Is(err, workerengine.ErrStale) {
		t.Fatalf("terminal lease resurrected: %v", err)
	}
	// Caller-supplied resource identity cannot redirect the committed physical job.
	if _, err = f.store.Complete(ctx, f.peer, uuid.New(), finish); !errors.Is(err, workerengine.ErrStale) {
		t.Fatalf("wrong job accepted: %v", err)
	}
}

type fixtureRecovery struct{ deny bool }

func (r fixtureRecovery) Observe(_ context.Context, _ workerengine.Peer, _ workerengine.Job, l workerengine.Lease) (workerengine.Finish, error) {
	if r.deny {
		return workerengine.Finish{}, errors.New("unknown guest")
	}
	f := failed(&l)
	f.Outcome = "uncertain"
	f.ErrorCode = "WORKER_LOST"
	return f, nil
}
func TestExpiredWorkerRecoveryRequiresProofAndSettlesOnceAcrossRaces(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, err := f.store.Claim(ctx, f.peer, request())
	if err != nil {
		t.Fatal(err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	if _, err = f.db.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '6 seconds' WHERE id=$1`, l.LeaseID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.db.Exec(`UPDATE functions_workers SET state='revoked',revoked_at=clock_timestamp() WHERE id=$1`, f.peer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RecoverExpired(ctx, nil, 10); !errors.Is(err, workerengine.ErrUnavailable) {
		t.Fatalf("missing recovery intent: %v", err)
	}
	blocked, err := f.store.RecoverExpired(ctx, fixtureRecovery{deny: true}, 10)
	if err != nil || blocked.Blocked != 1 || blocked.Settled != 0 {
		t.Fatalf("unknown physical proof: %+v %v", blocked, err)
	}
	var wg sync.WaitGroup
	total := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, e := f.store.RecoverExpired(ctx, fixtureRecovery{}, 10)
			if e != nil {
				t.Errorf("recovery: %v", e)
			}
			total <- out.Settled
		}()
	}
	wg.Wait()
	close(total)
	count := 0
	for n := range total {
		count += n
	}
	if count != 1 {
		t.Fatalf("physical recovery settled %d times", count)
	}
	var correct bool
	if err = f.db.QueryRow(`SELECT q.reserved_storage_bytes=0 AND r.settled_at IS NOT NULL AND b.state='failed' AND l.state='uncertain' AND j.state='terminal' AND j.attempt_count=1 FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_builds b ON b.id=r.build_id JOIN functions_jobs j ON j.build_id=b.id JOIN functions_job_leases l ON l.id=j.lease_id WHERE b.id=$1`, f.build).Scan(&correct); err != nil || !correct {
		t.Fatalf("uncertain recovery: %v", err)
	}
	again, err := f.store.RecoverExpired(ctx, fixtureRecovery{}, 10)
	if err != nil || again.Settled != 0 || again.Blocked != 0 {
		t.Fatalf("recovery replay: %+v %v", again, err)
	}
}

// This trusted fixture hook persists real version/object rows; it does not build
// source or attest an actual artifact. Live use requires signed proof adapters.
type fixtureSuccess struct{ failAfterWrite bool }

func (h fixtureSuccess) Commit(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job, _ workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	var out workerengine.SuccessAccounting
	if j.Kind != "build" || f.ArtifactID == nil {
		return out, errors.New("fixture build only")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes) VALUES($1,$2,$3,'artifact','fixture-success-artifact',repeat('a',64),2,'verified','uncharged',0)`, f.ArtifactID, j.ProjectID, j.Environment); err != nil {
		return out, err
	}
	var version uuid.UUID
	if err := tx.QueryRowContext(ctx, `INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,$2,$3,$4,$5,$6,1,'{}') RETURNING id`, j.ProjectID, j.Environment, j.FunctionID, j.BuildID, j.RuntimeID, f.ArtifactID).Scan(&version); err != nil {
		return out, err
	}
	if h.failAfterWrite {
		return out, errors.New("fixture verification rejected")
	}
	return workerengine.SuccessAccounting{VersionID: &version, StorageObjectIDs: []uuid.UUID{*f.ArtifactID}}, nil
}
func TestSuccessHookWritesRollbackUntilVerifiedAndCommitWithSettlement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	l, err := f.store.Claim(ctx, f.peer, request())
	if err != nil {
		t.Fatal(err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	f.store.Successes = fixtureSuccess{failAfterWrite: true}
	finish := failed(l)
	finish.Outcome = "succeeded"
	finish.ErrorCode = ""
	artifact := uuid.New()
	finish.ArtifactID = &artifact
	if _, err = f.store.Complete(ctx, f.peer, l.JobID, finish); !errors.Is(err, workerengine.ErrUnavailable) {
		t.Fatalf("rejected verification: %v", err)
	}
	var count int
	if err = f.db.QueryRow(`SELECT count(*) FROM functions_versions WHERE build_id=$1`, f.build).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed verification committed version: %v", err)
	}
	f.store.Successes = fixtureSuccess{}
	if ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e != nil || !ack.Accepted {
		t.Fatalf("verified fixture commit: %v", e)
	}
	var valid bool
	if err = f.db.QueryRow(`SELECT b.state='succeeded' AND q.storage_bytes=2 AND q.reserved_storage_bytes=0 AND r.settled_at IS NOT NULL AND (SELECT count(*) FROM functions_versions WHERE build_id=b.id)=1 FROM functions_builds b JOIN functions_quotas q ON q.project_id=b.project_id JOIN functions_reservations r ON r.build_id=b.id WHERE b.id=$1`, f.build).Scan(&valid); err != nil || !valid {
		t.Fatalf("version/accounting not atomic: %v", err)
	}
}
func TestAbsoluteDeadlineOnlyAllowsBoundedTimeoutTelemetry(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.db.Exec(`WITH b AS (UPDATE functions_builds SET deadline_at=clock_timestamp()+interval '200 milliseconds' WHERE id=$1 RETURNING deadline_at), j AS (UPDATE functions_jobs SET deadline_at=b.deadline_at FROM b WHERE build_id=$1) UPDATE functions_reservations SET expires_at=b.deadline_at FROM b WHERE build_id=$1`, f.build); err != nil {
		t.Fatal(err)
	}
	l, err := f.store.Claim(ctx, f.peer, request())
	if err != nil || l == nil {
		t.Fatalf("short claim: %v", err)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	if _, err = f.db.Exec(`SELECT pg_sleep(0.3)`); err != nil {
		t.Fatal(err)
	}
	bad := failed(l)
	if _, err = f.store.Complete(ctx, f.peer, l.JobID, bad); !errors.Is(err, workerengine.ErrStale) {
		t.Fatalf("deadline accepted generic failed effect: %v", err)
	}
	finish := failed(l)
	finish.Outcome = "timed_out"
	finish.ErrorCode = "TIMEOUT"
	if ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e != nil || !ack.Accepted {
		t.Fatalf("bounded deadline telemetry denied: %v", e)
	}
}

func TestClaimRejectsMissingReservationAndRetainedDeletionFence(t *testing.T) {
	t.Run("missing reservation", func(t *testing.T) {
		f := setup(t)
		if _, err := f.db.Exec(`DELETE FROM functions_reservations WHERE build_id=$1`, f.build); err != nil {
			t.Fatal(err)
		}
		if lease, err := f.store.Claim(context.Background(), f.peer, request()); err != nil || lease != nil {
			t.Fatalf("unreserved claim: %v", err)
		}
	})
	t.Run("retained fence", func(t *testing.T) {
		f := setup(t)
		if _, err := f.db.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'pending')`, f.project); err != nil {
			t.Fatal(err)
		}
		if lease, err := f.store.Claim(context.Background(), f.peer, request()); err != nil || lease != nil {
			t.Fatalf("deletion fence admitted worker: %v", err)
		}
	})
}
