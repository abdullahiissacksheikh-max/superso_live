//go:build darwin || linux

package workerengine_test

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	w "superso.io/core/internal/modules/functions/workerengine"
)

// Only the lease ID crosses this test barrier. Guest observations are
// explicitly synthetic and are generated inside the worker process.
type recoveryPipe struct{ expiryPipe }

func (p recoveryPipe) Observe(ctx context.Context, peer w.Peer, job w.Job, l w.Lease) (w.Finish, error) {
	var resume bool
	if p.out.Encode(l.LeaseID) != nil || p.in.Decode(&resume) != nil || !resume {
		return w.Finish{}, w.ErrUnavailable
	}
	return (fixtureRecovery{}).Observe(ctx, peer, job, l)
}

func recoveryCipher(t *testing.T, key []byte) w.ReplayCipher {
	t.Helper()
	cipher, err := w.NewAESReplayCipher("disposable-recovery", map[string][]byte{"disposable-recovery": key})
	if err != nil {
		t.Fatal("disposable cipher")
	}
	return cipher
}

func TestExpiredLeaseProcessCrash(t *testing.T) {
	f := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	defer clear(key)
	f.store.Cipher = recoveryCipher(t, key)
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	l, e := f.store.Claim(ctx, f.peer, request())
	if e != nil || l == nil {
		t.Fatal("claim", e)
	}
	if _, e = f.db.ExecContext(ctx, `UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '6 seconds' WHERE id=$1`, l.LeaseID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.ExecContext(ctx, `UPDATE functions_workers SET state='revoked',revoked_at=clock_timestamp() WHERE id=$1`, f.peer.ID); e != nil {
		t.Fatal(e)
	}
	check := func(terminal bool) {
		t.Helper()
		var ok bool
		// Wait for rollback on the abandoned connection, and check the entire
		// lease, quota, reply custody, accounting and replay boundary together.
		if e := f.db.QueryRowContext(ctx, `SELECT true FROM functions_jobs WHERE id=$1 FOR UPDATE`, l.JobID).Scan(&ok); e != nil {
			t.Fatal(e)
		}
		e := f.db.QueryRowContext(ctx, `SELECT j.attempt_count=1 AND w.state='revoked'
 AND (SELECT count(*) FROM functions_job_leases WHERE job_id=j.id)=1 AND CASE WHEN $2 THEN
  j.state='terminal' AND b.state='failed' AND l.state='uncertain' AND l.memory_mib_ms=102400
  AND q.reserved_storage_bytes=0 AND r.settled_at IS NOT NULL
  AND l.claim_reply_sealed IS NULL AND l.claim_reply_key_id IS NULL
  AND (SELECT count(*) FROM functions_usage_records WHERE lease_id=l.id)=4
  AND (SELECT count(*) FROM functions_idempotency WHERE key=l.id AND response_status=200)=1
 ELSE
  j.state='leased' AND l.state='leased' AND q.reserved_storage_bytes=105906176
  AND r.settled_at IS NULL AND l.claim_reply_sealed IS NOT NULL
  AND NOT EXISTS(SELECT FROM functions_usage_records WHERE lease_id=l.id)
  AND NOT EXISTS(SELECT FROM functions_idempotency WHERE key=l.id)
 END FROM functions_jobs j JOIN functions_builds b ON j.build_id=b.id
 JOIN functions_job_leases l ON l.id=j.lease_id JOIN functions_workers w ON w.id=l.worker_id
 JOIN functions_reservations r ON b.id=r.build_id JOIN functions_quotas q ON q.project_id=b.project_id
 WHERE j.id=$1`, l.JobID, terminal).Scan(&ok)
		if e != nil || !ok {
			t.Fatal("inconsistent lease outcome", terminal, e)
		}
		if _, e = f.store.Heartbeat(ctx, f.peer, l.JobID, w.HeartbeatRequest{Proof: proof(l), Phase: "running"}); !errors.Is(e, w.ErrDenied) {
			t.Fatal("revoked lease heartbeat", e)
		}
	}
	runCrashChild(t, f, l.LeaseID, nil, key, "precommit")
	check(false)
	if out, e := f.store.RecoverExpired(ctx, fixtureRecovery{deny: true}, 1); e != nil || out.Settled != 0 || out.Blocked != 1 {
		t.Fatal("missing recovery observation", e)
	}
	check(false)
	runCrashChild(t, f, l.LeaseID, nil, key, "postcommit")
	check(true)
	runCrashChild(t, f, l.LeaseID, nil, key, "replay")
	check(true)
}
