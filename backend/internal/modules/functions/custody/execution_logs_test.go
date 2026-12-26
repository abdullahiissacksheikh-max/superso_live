package custody

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// The host/meter and EOF observer are synthetic. Native admission, signed
// version ancestry, sealed worker claim, ciphertext, ledger and settlement
// use the real implementations in this disposable PostgreSQL fixture.
type executionEOF struct {
	want   workerlogs.FlushBinding
	chunks []workerlogs.FlushChunk
	calls  int
}

func (r *executionEOF) VerifiedFlush(_ context.Context, tx *sql.Tx, b workerlogs.FlushBinding) (workerlogs.FlushReceipt, bool, error) {
	if tx == nil || b != r.want {
		return workerlogs.FlushReceipt{}, false, errors.New("wrong physical scope")
	}
	r.calls++
	return workerlogs.FlushReceipt{Binding: b, Chunks: r.chunks}, true, nil
}

type executionCapture struct{ build, execution uuid.UUID }

func (c executionCapture) Validate(_ context.Context, _ *sql.Tx, s workerlogs.Scope, _ []byte) error {
	if s.Job.BuildID == nil || *s.Job.BuildID != c.build || s.Job.ExecutionID == nil || *s.Job.ExecutionID != c.execution || s.Lease.ExecutionAttemptID == nil {
		return errors.New("missing original execution ancestry")
	}
	return nil
}
func TestExecutionArtifactAncestryAndAttemptLogSettlement(t *testing.T) {
	for _, matches := range []bool{true, false} {
		name := "exact"
		if !matches {
			name = "mismatched-receipt"
		}
		t.Run(name, func(t *testing.T) {
			f, _ := setupAssignmentExecution(t, false)
			ctx := context.Background()
			db := f.s.DB
			lease := f.lease
			if _, e := f.get(); e != nil {
				t.Fatal("assignment", e)
			}
			f.fixture.policy.committedOnly.Store(db)
			logs := &Logs{DB: db, Objects: f.s.Objects}
			writer := workerlogs.Store{DB: db, Engine: f.engine, Publisher: logs, Redactor: executionCapture{f.build, f.execution}}
			var epoch int64
			if e := db.QueryRow("SELECT policy_epoch FROM functions_functions WHERE id=$1", f.scope.FunctionID).Scan(&epoch); e != nil {
				t.Fatal(e)
			}
			observer := &executionEOF{want: workerlogs.FlushBinding{JobID: lease.JobID, LeaseID: lease.LeaseID, WorkerID: f.peer.ID, ProjectID: lease.ProjectID, Environment: lease.Environment, Kind: lease.Kind, Generation: lease.Generation, PolicyEpoch: epoch}}
			f.engine.LogFinalization = &workerlogs.FlushVerifier{DB: db, Receipts: observer, Custody: logs}
			f.engine.Metering = resultMeter{}
			f.engine.Teardown = resultStop{}
			f.engine.Successes = &Results{DB: db, Objects: f.s.Objects}
			var last workerlogs.Append
			for n, text := range []string{"before\n", "after\n"} {
				last = pipelineChunk(pipelineFixture{lease: lease}, text, int64(n))
				for i := 0; i < 2; i++ {
					if _, e := writer.Append(ctx, f.peer, lease.JobID, last); e != nil {
						t.Fatalf("append %d replay %d: %v", n, i, e)
					}
				}
				observer.chunks = append(observer.chunks, workerlogs.FlushChunk{SHA256: digest([]byte(text)), Bytes: int64(len(text))})
			}
			var count int
			if e := db.QueryRow("SELECT count(*) FROM functions_log_chunks WHERE lease_id=$1 AND attempt_id=$2 AND build_id IS NULL AND deployment_id IS NULL", lease.LeaseID, lease.ExecutionAttemptID).Scan(&count); e != nil || count != 2 {
				t.Fatal("wrong stream", count, e)
			}
			if !matches {
				observer.chunks[0].SHA256 = digest([]byte("different"))
			}
			finish := (resultFixture{lease: lease}).finish(`{"ok":true}`)
			if ack, e := f.engine.Complete(ctx, f.peer, lease.JobID, finish); e != nil || !ack.Accepted {
				t.Fatal("settlement", e)
			}
			var incomplete bool
			if e := db.QueryRow("SELECT logs_incomplete FROM functions_job_leases WHERE id=$1 AND logs_closed_at IS NOT NULL", lease.LeaseID).Scan(&incomplete); e != nil || incomplete == matches || observer.calls < 1 {
				t.Fatal("drain proof", incomplete, observer.calls, e)
			}
			if _, e := writer.Append(ctx, f.peer, lease.JobID, last); e == nil {
				t.Fatal("late append")
			}
		})
	}
}
