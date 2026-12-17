package logs

import (
	"context"
	"errors"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/accounting"
)

func TestReviewLogsRejectsMislabelledIndexForOwningPhysicalLease(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "trusted static log fixture")
	f.closeLease(l, false)
	f.terminal()
	other := f.id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,function_id,source_id,runtime_id,'succeeded',deadline_at FROM functions_builds WHERE id=$1 RETURNING id`, f.rid)
	f.exec(`UPDATE functions_log_chunks SET build_id=$2 WHERE lease_id=$1`, l.id, other)
	if page, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("actual physical stream index disappeared behind a mismatched parent filter", page.Complete, len(page.Items), e)
	}
}

func TestReviewLogsDoesNotTakeLeaseBeforeNativeQuotaLock(t *testing.T) {
	f := setup(t, "build")
	l := f.addLease(f.job, 1)
	f.chunk(l, 0, "trusted static log fixture")
	ctx := context.Background()
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	ledger := accounting.Ledger{}
	if e = ledger.LockScope(ctx, tx, accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}, false); e != nil {
		t.Fatal(e)
	}
	result := make(chan error, 1)
	go func() { _, e := f.read(Options{}); result <- e }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		var waiting bool
		if e = f.s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT storage_bytes,reserved_storage_bytes,max_storage_bytes,revision FROM functions_quotas%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("reader did not reach actual quota lock wait")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, e = tx.Exec(`SET LOCAL lock_timeout='150ms'`); e != nil {
		t.Fatal(e)
	}
	_, leaseErr := tx.Exec(`SELECT id FROM functions_job_leases WHERE id=$1 FOR UPDATE`, l.id)
	tx.Rollback()
	readErr := <-result
	if leaseErr != nil {
		t.Fatal("quota-before-lease writer blocked by lease-before-quota reader", leaseErr)
	}
	if readErr != nil {
		t.Fatal(readErr)
	}
}

func TestReviewLogsDoesNotTreatConsumedMissingPhysicalHistoryAsPristine(t *testing.T) {
	f := setup(t, "build")
	f.exec(`UPDATE functions_jobs SET state='terminal',generation=1,attempt_count=1,worker_id=$2 WHERE id=$1`, f.job, f.worker)
	f.terminal()
	if page, e := f.read(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("consumed job with missing physical history claimed complete empty log collection", page.Complete, len(page.Items), e)
	}
}
