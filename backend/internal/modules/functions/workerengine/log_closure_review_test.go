package workerengine_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"superso.io/core/internal/modules/functions/workerengine"
)

func TestReviewPhysicalClosureRetainsPriorLeaseLoss(t *testing.T) {
	f, l := closureFixture(t)
	if _, e := f.db.Exec(`UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, l.LeaseID); e != nil {
		t.Fatal(e)
	}
	f.store.LogFinalization = &flushFixture{flushed: true}
	if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, failed(l)); e != nil {
		t.Fatal(e)
	}
	var retained bool
	if e := f.db.QueryRow(`SELECT l.logs_incomplete IS TRUE AND b.logs_incomplete IS TRUE FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id JOIN functions_builds b ON b.id=j.build_id WHERE l.id=$1`, l.LeaseID).Scan(&retained); e != nil || !retained {
		t.Fatalf("prior physical loss erased: %v", e)
	}
}

func TestReviewLogAppendCallbackCannotChangeCurrentEpoch(t *testing.T) {
	f, l := closureFixture(t)
	var epoch int64
	if e := f.db.QueryRow(`SELECT policy_epoch FROM functions_functions WHERE id=$1`, f.function).Scan(&epoch); e != nil {
		t.Fatal(e)
	}
	called := false
	e := f.store.WithLogAuthority(context.Background(), f.peer, l.JobID, proof(l), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, _ workerengine.Lease) error {
		called = true
		if _, e := tx.ExecContext(ctx, `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, j.FunctionID); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, `UPDATE functions_builds SET logs_incomplete=true WHERE id=$1`, j.BuildID)
		return e
	})
	if !called || !errors.Is(e, workerengine.ErrStale) {
		t.Fatalf("callback changed append authority: called=%t err=%v", called, e)
	}
	var after int64
	var loss bool
	if e := f.db.QueryRow(`SELECT f.policy_epoch,b.logs_incomplete FROM functions_functions f JOIN functions_builds b ON b.function_id=f.id WHERE b.id=$1`, f.build).Scan(&after, &loss); e != nil || after != epoch || loss {
		t.Fatalf("callback side effects escaped rollback: epoch=%d loss=%t err=%v", after, loss, e)
	}
}
