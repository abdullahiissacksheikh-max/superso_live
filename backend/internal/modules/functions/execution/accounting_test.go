package execution_test

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"testing"
)

func TestAdmissionRejectsUnknownInputChargeWithoutInferringFreeStorage(t *testing.T) {
	f := setup(t)
	if _, err := f.db.Exec(`UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE id=$1`, f.input); err != nil {
		t.Fatal(err)
	}
	out, err := f.store.Admit(context.Background(), f.p, f.request())
	if !errors.Is(err, execution.ErrUnavailable) || out.Execution.ID != uuid.Nil {
		t.Fatalf("unknown input accepted %+v %v", out, err)
	}
	var intact bool
	if err = f.db.QueryRow(`SELECT storage_bytes=2 AND queued=0 AND reserved_storage_bytes=0 AND NOT EXISTS(SELECT 1 FROM functions_executions) FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&intact); err != nil || !intact {
		t.Fatal("unknown charge changed counters", err)
	}
}
func TestUnstartedCancellationCannotSettleUnexpectedLifetimeCharges(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	out, err := f.store.Admit(ctx, f.p, f.request())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.db.Exec(`UPDATE functions_reservations SET charged_storage_bytes=1 WHERE execution_id=$1`, out.Execution.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.Cancel(ctx, f.p, out.Execution.ID, uuid.New(), "fixture"); !errors.Is(err, execution.ErrUnavailable) {
		t.Fatalf("unstarted execution inferred charged bytes safe %+v", err)
	}
	var held bool
	if err = f.db.QueryRow(`SELECT q.queued=1 AND q.reserved_storage_bytes=1310720 AND r.settled_at IS NULL FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id WHERE r.execution_id=$1`, out.Execution.ID).Scan(&held); err != nil || !held {
		t.Fatal("unexpected charge released hold", err)
	}
}
