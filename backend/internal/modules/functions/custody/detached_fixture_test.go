package custody

import (
	"bytes"
	"context"
	"database/sql"
	"superso.io/core/internal/modules/functions/logcapture"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"testing"
)

func ExerciseDetachedDrain(t *testing.T, ctx context.Context, authority workerlogs.FlushReceipts, publish func(w.Physical, []byte, []byte) func()) {
	t.Helper()
	f, _ := setupAssignmentExecution(t, false)
	if _, e := f.get(); e != nil {
		t.Fatal("assignment", e)
	}
	db, l := f.s.DB, f.lease
	var phys w.Physical
	e := f.engine.WithAuthority(ctx, f.peer, l.JobID, artifactLeaseProof(l), func(_ context.Context, _ *sql.Tx, j w.Job, lease w.Lease) error {
		var err error
		phys, err = w.PhysicalScope(f.peer, j, lease)
		return err
	})
	if e != nil || phys.Lease.LeaseToken != "" {
		t.Fatal("scope", e)
	}

	logs := &Logs{DB: db, Objects: f.s.Objects}
	writer := workerlogs.Store{DB: db, Engine: f.engine, Publisher: logs, Redactor: executionCapture{f.build, f.execution}}
	// The independently expected stream is derived from known-safe bytes,
	// never from the worker's digests or persisted index.
	expected := []byte("before\nafter\n")
	marker := []byte("synthetic-value")
	filter, e := logcapture.NewFilter([][]byte{marker})
	if e != nil {
		t.Fatal("filter")
	}
	defer filter.Destroy()
	var count int64
	emit := func(data []byte) error {
		if !bytes.Equal(data, expected) || bytes.Contains(data, marker) {
			t.Fatal("unexpected filtered bytes")
		}
		entry := pipelineChunk(pipelineFixture{lease: l}, string(data), count)
		for i := 0; i < 2; i++ {
			if _, e := writer.Append(ctx, f.peer, l.JobID, entry); e != nil {
				return e
			}
		}
		count++
		return nil
	}
	for _, part := range []string{"before\nsynt", "hetic-va", "lueafter\n"} {
		if filter.Feed([]byte(part), false, emit) != nil {
			t.Fatal("capture")
		}
	}
	if filter.Feed(nil, true, emit) != nil || count != 1 {
		t.Fatal("drain")
	}
	restart := publish(phys, marker, expected)
	f.engine.LogFinalization = &workerlogs.FlushVerifier{DB: db, Receipts: authority, Custody: logs}
	f.engine.Metering = resultMeter{}
	f.engine.Teardown = resultStop{}
	f.engine.Successes = &Results{DB: db, Objects: f.s.Objects}
	finish := (resultFixture{lease: l}).finish(`{"ok":true}`)
	if _, e := f.engine.Complete(ctx, f.peer, l.JobID, finish); e == nil {
		t.Fatal("settlement with missing authority")
	}
	var intact bool
	if e := db.QueryRow("SELECT logs_closed_at IS NULL AND NOT EXISTS (SELECT 1 FROM functions_usage_records WHERE lease_id=$1) AND (SELECT count(*) FROM functions_log_chunks WHERE lease_id=$1)=1 FROM functions_job_leases WHERE id=$1", l.LeaseID).Scan(&intact); e != nil || !intact {
		t.Fatal("interrupted drain modified settlement", e)
	}
	restart()
	if ack, e := f.engine.Complete(ctx, f.peer, l.JobID, finish); e != nil || !ack.Accepted {
		t.Fatal("settlement", e)
	}
	var complete bool
	if e := db.QueryRow("SELECT NOT logs_incomplete AND logs_closed_at IS NOT NULL AND (SELECT count(*) FROM functions_log_chunks WHERE lease_id=$1)=1 FROM functions_job_leases WHERE id=$1", l.LeaseID).Scan(&complete); e != nil || !complete {
		t.Fatal("closure", e)
	}
}
