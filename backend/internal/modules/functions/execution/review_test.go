package execution_test

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
	"time"
)

func TestReviewMissingDatabaseFailsClosed(t *testing.T) {
	store := &execution.Store{}
	ctx := context.Background()
	p := execution.Principal{ProjectID: uuid.New(), KeyID: uuid.New(), Environment: "development", SubjectID: "fixture"}
	for name, call := range map[string]func() error{
		"admit": func() error {
			_, e := store.Admit(ctx, p, execution.Admission{FunctionID: uuid.New(), InputObjectID: uuid.New(), IdempotencyKey: uuid.New(), Mode: "async"})
			return e
		},
		"status":   func() error { _, e := store.Status(ctx, p, uuid.New()); return e },
		"cancel":   func() error { _, e := store.Cancel(ctx, p, uuid.New(), uuid.New(), "fixture"); return e },
		"recovery": func() error { _, e := store.TimeoutUnstarted(ctx, fixtureRecovery{}, 1); return e },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("missing DB panicked instead of denying: %v", r)
				}
			}()
			if e := call(); !errors.Is(e, execution.ErrUnavailable) {
				t.Fatalf("missing DB: %v", e)
			}
		})
	}
}
func TestReviewAdmissionHonorsDurableDeletionFence(t *testing.T) {
	f := setup(t)
	if _, e := f.db.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Admit(context.Background(), f.p, f.request()); !errors.Is(e, execution.ErrDenied) {
		t.Fatal("active metadata bypassed durable fence", e)
	}
	var n int
	if e := f.db.QueryRow(`SELECT count(*) FROM functions_executions WHERE project_id=$1`, f.p.ProjectID).Scan(&n); e != nil || n != 0 {
		t.Fatal("fenced project committed admission", n, e)
	}
}
func TestReviewCorruptReservationNeverSettles(t *testing.T) {
	for _, mode := range []string{"cancel", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			out, e := f.store.Admit(ctx, f.p, f.request())
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.db.Exec(`UPDATE functions_reservations SET budget=jsonb_set(budget,'{storage_bytes}','0') WHERE execution_id=$1`, out.Execution.ID); e != nil {
				t.Fatal(e)
			}
			if mode == "cancel" {
				_, e = f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture")
			} else {
				deadline := time.Now().Add(-time.Second)
				for _, q := range []string{`UPDATE functions_executions SET deadline_at=$2 WHERE id=$1`, `UPDATE functions_jobs SET deadline_at=$2 WHERE execution_id=$1`, `UPDATE functions_reservations SET expires_at=$2 WHERE execution_id=$1`} {
					if _, e = f.db.Exec(q, out.Execution.ID, deadline); e != nil {
						t.Fatal(e)
					}
				}
				_, e = f.store.TimeoutUnstarted(ctx, fixtureRecovery{}, 10)
			}
			if !errors.Is(e, execution.ErrUnavailable) {
				t.Fatal("corrupt budget marked settled", e)
			}
			var safe bool
			if e = f.db.QueryRow(`SELECT e.state='queued' AND r.settled_at IS NULL AND q.queued=1 AND q.reserved_storage_bytes=1310720 FROM functions_executions e JOIN functions_reservations r ON r.execution_id=e.id JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, out.Execution.ID).Scan(&safe); e != nil || !safe {
				t.Fatal("corruption released or orphaned reservation", safe, e)
			}
		})
	}
}
