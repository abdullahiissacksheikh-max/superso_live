package workerengine_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Service intents are real durable SQL rows; host metering/stop are explicitly
// simulated fixtures. No provider call or external effect executes here.
func seedEffect(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, state string) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state) VALUES($1,$2,$3,$4,$5,'database','database.document.create','database/collections/fixture',repeat('1',64),$6)`, j.ProjectID, j.Environment, j.ExecutionID, l.ExecutionAttemptID, uuid.New(), state)
	return e
}
func TestBrokerUnknownEffectsCannotBecomeCleanTerminalSuccess(t *testing.T) {
	for _, mode := range []string{"pending", "uncertain", "prior-flag"} {
		for _, outcome := range []string{"succeeded", "failed", "timed_out", "canceled"} {
			t.Run(mode+"/"+outcome, func(t *testing.T) {
				f, eid := reviewNonBuild(t, "execution")
				ctx := context.Background()
				req := request()
				req.Pool = "execution"
				l, e := f.store.Claim(ctx, f.peer, req)
				if e != nil || l == nil {
					t.Fatal(e)
				}
				if mode == "prior-flag" {
					if _, e = f.db.Exec(`UPDATE functions_attempts SET side_effect_state='uncertain' WHERE id=$1`, l.ExecutionAttemptID); e != nil {
						t.Fatal(e)
					}
				} else {
					tx, e := f.db.BeginTx(ctx, nil)
					if e != nil {
						t.Fatal(e)
					}
					j := workerengine.Job{ProjectID: f.project, Environment: "development", ExecutionID: &eid}
					if e = seedEffect(ctx, tx, j, *l, mode); e != nil {
						tx.Rollback()
						t.Fatal(e)
					}
					if e = tx.Commit(); e != nil {
						t.Fatal(e)
					}
				}
				finish := failed(l)
				finish.Kind = "execution"
				finish.Outcome = outcome
				finish.ErrorCode = "USER_ERROR"
				if outcome == "succeeded" {
					finish.ErrorCode = ""
					finish.Output = []byte("null")
				}
				// Missing Successes must not prevent verified stop/accounting of an
				// uncertain operation, and must never publish a purported success result.
				f.store.Successes = nil
				ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish)
				if e != nil || !ack.Accepted {
					t.Fatal("uncertain physical settlement", e)
				}
				var exact bool
				e = f.db.QueryRow(`SELECT e.state='dead_letter' AND e.error_code='UNCERTAIN_EFFECTS' AND e.result_object_id IS NULL AND a.state='uncertain' AND a.side_effect_state='uncertain' AND q.running=0 AND q.reserved_storage_bytes=0 AND EXISTS(SELECT 1 FROM functions_dead_letters dl WHERE dl.execution_id=e.id AND dl.reason='UNCERTAIN_EFFECTS') FROM functions_executions e JOIN functions_attempts a ON a.execution_id=e.id JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, eid).Scan(&exact)
				if e != nil || !exact {
					t.Fatal("broker uncertainty was erased", e)
				}
				if ack, e = f.store.Complete(ctx, f.peer, l.JobID, finish); e != nil || !ack.Accepted {
					t.Fatal("original request replay repeated settlement", e)
				}
			})
		}
	}
}

type lateEffectFlush struct{}

func (lateEffectFlush) VerifyFlush(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job, l workerengine.Lease, _ workerengine.Finish) (bool, error) {
	return true, seedEffect(ctx, tx, j, l, "pending")
}
func TestBrokerEffectInsertedByLateCallbackRollsBackCleanOutcome(t *testing.T) {
	f, eid := reviewNonBuild(t, "execution")
	ctx := context.Background()
	req := request()
	req.Pool = "execution"
	l, e := f.store.Claim(ctx, f.peer, req)
	if e != nil || l == nil {
		t.Fatal(e)
	}
	f.store.LogFinalization = lateEffectFlush{}
	finish := failed(l)
	finish.Kind = "execution"
	finish.ErrorCode = "USER_ERROR"
	if ack, e := f.store.Complete(ctx, f.peer, l.JobID, finish); e == nil || ack.Accepted {
		t.Fatal("late broker mutation committed clean failure")
	}
	var held bool
	e = f.db.QueryRow(`SELECT e.state='leased' AND q.running=1 AND q.reserved_storage_bytes=1310720 AND NOT EXISTS(SELECT 1 FROM functions_service_operations WHERE execution_id=e.id) AND NOT EXISTS(SELECT 1 FROM functions_usage_records WHERE attempt_id=$2) FROM functions_executions e JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, eid, l.ExecutionAttemptID).Scan(&held)
	if e != nil || !held {
		t.Fatal("late effect callback was not rolled back", e)
	}
}
