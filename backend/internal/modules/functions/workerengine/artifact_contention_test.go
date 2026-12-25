package workerengine_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerrate"
)

// Live staging defect (4d949dd): an authorized artifact Register transaction
// holds the project/lease row locks through the whole review chain (>1 s). A
// same-lease request issued meanwhile (authentication, rate accounting,
// heartbeat, log append) must wait for it, not time out at 1-3 s, or the worker
// abandons a successful build.
func TestSameLeaseRequestsWaitBehindArtifactAuthority(t *testing.T) {
	f, l := closureFixture(t)
	ctx := context.Background()
	held := make(chan struct{})
	artifact := make(chan error, 1)
	go func() {
		artifact <- f.store.WithArtifactAuthority(ctx, f.peer, l.JobID, proof(l), func(ctx context.Context, tx *sql.Tx, _ workerengine.Job, _ workerengine.Lease) error {
			close(held)
			_, e := tx.ExecContext(ctx, `SELECT pg_sleep(3.5)`)
			return e
		})
	}()
	<-held
	start := time.Now()
	admission := make(chan error, 1)
	go func() {
		w, e := workerapi.SQLRegistry{DB: f.db.DB}.Authenticate(ctx, f.peer.CertificateFingerprint)
		if e == nil {
			e = workerrate.Store{DB: f.db.DB}.Consume(ctx, workerrate.Identity{WorkerID: w.ID, Pool: w.Pool, CertificateFingerprint: w.CertificateFingerprint}, false)
		}
		admission <- e
	}()
	heartbeat := make(chan error, 1)
	go func() {
		_, e := f.store.Heartbeat(ctx, f.peer, l.JobID, workerengine.HeartbeatRequest{Proof: proof(l), Phase: "running"})
		heartbeat <- e
	}()
	logs := make(chan error, 1)
	go func() {
		logs <- f.store.WithLogAuthority(ctx, f.peer, l.JobID, proof(l), func(context.Context, *sql.Tx, workerengine.Job, workerengine.Lease) error { return nil })
	}()
	if e := <-heartbeat; e != nil {
		t.Fatal("heartbeat behind artifact registration failed:", e)
	}
	if time.Since(start) < 3*time.Second {
		t.Fatal("heartbeat did not contend with the artifact transaction")
	}
	if e := <-admission; e != nil {
		t.Fatal("worker authentication/rate accounting behind artifact registration failed:", e)
	}
	if e := <-logs; e != nil {
		t.Fatal("log append behind artifact registration failed:", e)
	}
	if e := <-artifact; e != nil {
		t.Fatal("artifact registration failed:", e)
	}
}
