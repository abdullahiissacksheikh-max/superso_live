package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"testing"

	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/buildplane"
)

// Native SQL and actual encrypted gateway receipts; physical/key qualification
// remains explicitly simulated by the existing owned cipher fixture.
type recoveryBrokerQuotaPutGateway struct{ buildplane.Gateway }

func (g recoveryBrokerQuotaPutGateway) Put(ctx context.Context, s buildplane.ObjectSpec, r io.Reader) (buildplane.Signed, error) {
	receipt, err := g.Gateway.Put(ctx, s, r)
	if err != nil {
		return receipt, err
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		return receipt, ErrUnavailable
	}
	result, err := access.Transaction.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, s.ProjectID)
	if err != nil {
		return receipt, err
	}
	if n, e := result.RowsAffected(); e != nil || n != 1 {
		return receipt, ErrUnavailable
	}
	return receipt, nil
}
func TestRecoveryBrokerResponseUploadCannotManufactureQuotaUsage(t *testing.T) {
	f := setupBrokerCipher(t)
	objects := *f.store.Objects
	objects.Gateway = recoveryBrokerQuotaPutGateway{objects.Gateway}
	f.store.Objects = &objects
	err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		_, err := f.store.PublishBrokerResult(ctx, tx, s, json.RawMessage(`{"review":"actual encrypted response"}`))
		return err
	})
	if err == nil {
		t.Fatal("gateway quota mutation committed: response publication must reject and roll back manufactured storage usage")
	}
	var preserved bool
	if e := f.base.s.DB.QueryRow(`SELECT q.storage_bytes=0 AND q.reserved_storage_bytes=1310720+4096 AND o.state='pending' AND o.response_settled_at IS NULL AND o.result_object_id IS NULL AND NOT EXISTS(SELECT 1 FROM functions_objects WHERE kind='result') FROM functions_service_operations o JOIN functions_quotas q ON q.project_id=o.project_id WHERE o.id=$1`, f.scope.Operation.ID).Scan(&preserved); e != nil || !preserved {
		t.Fatal("rejected external callback lost durable hold or committed mutation", preserved, e)
	}
}

func TestRecoveryBrokerResponseReadRejectsPostCipherChargeAndQuotaDrift(t *testing.T) {
	for _, mode := range []string{"charge_ref", "storage_key", "quota", "operation"} {
		t.Run(mode, func(t *testing.T) {
			f := setupBrokerCipher(t)
			if err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
				_, e := f.store.PublishBrokerResult(ctx, tx, s, json.RawMessage(`{"known":"encrypted"}`))
				return e
			}); err != nil {
				t.Fatal(err)
			}
			objects := *f.store.Objects
			objects.Gateway = recoveryResultGateway{Gateway: objects.Gateway, mutate: func(tx *sql.Tx) error {
				var e error
				switch mode {
				case "charge_ref":
					_, e = tx.Exec(`UPDATE functions_objects SET storage_charge_ref=$1 WHERE id=(SELECT result_object_id FROM functions_service_operations WHERE id=$2)`, uuid.New(), f.scope.Operation.ID)
				case "storage_key":
					_, e = tx.Exec(`UPDATE functions_objects SET storage_key=storage_key||'/altered' WHERE id=(SELECT result_object_id FROM functions_service_operations WHERE id=$1)`, f.scope.Operation.ID)
				case "quota":
					_, e = tx.Exec(`UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, f.scope.Operation.Scope.ProjectID)
				case "operation":
					_, e = tx.Exec(`UPDATE functions_service_operations SET request_hash=repeat('f',64) WHERE id=$1`, f.scope.Operation.ID)
				}
				return e
			}}
			f.store.Objects = &objects
			err := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
				raw, e := f.store.ReadBrokerResult(ctx, tx, s)
				defer clear(raw)
				if e == nil || len(raw) != 0 {
					t.Error("postIO logical drift returned known response", mode, e)
				}
				return e
			})
			if err == nil {
				t.Fatal("postIO drift committed", mode)
			}
		})
	}
}

func TestRecoveryBrokerResponseReadRejectsLateNativeAuthorityMutation(t *testing.T) {
	for _, mode := range []string{"epoch", "cancel", "worker", "lease_expiry"} {
		t.Run(mode, func(t *testing.T) {
			f := setupBrokerCipher(t)
			if e := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
				_, e := f.store.PublishBrokerResult(ctx, tx, s, json.RawMessage(`{"known":true}`))
				return e
			}); e != nil {
				t.Fatal(e)
			}
			objects := *f.store.Objects
			objects.Gateway = recoveryResultGateway{Gateway: objects.Gateway, mutate: func(tx *sql.Tx) error {
				var e error
				switch mode {
				case "epoch":
					_, e = tx.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.scope.Job.FunctionID)
				case "cancel":
					_, e = tx.Exec(`UPDATE functions_executions SET cancel_requested_at=clock_timestamp() WHERE id=$1`, f.scope.Claims.ExecutionID)
				case "worker":
					_, e = tx.Exec(`UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.scope.Peer.ID)
				case "lease_expiry":
					_, e = tx.Exec(`UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, f.scope.Lease.LeaseID)
				}
				return e
			}}
			f.store.Objects = &objects
			if e := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
				b, e := f.store.ReadBrokerResult(ctx, tx, s)
				defer clear(b)
				if len(b) > 0 {
					t.Error("closed native authority returned plaintext", mode)
				}
				return e
			}); e == nil {
				t.Fatal("late native authority mutation committed", mode)
			}
		})
	}
}

func TestRecoveryBrokerResponseFutureSettlementEvidenceIsUnknown(t *testing.T) {
	f := setupBrokerCipher(t)
	if e := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		_, e := f.store.PublishBrokerResult(ctx, tx, s, json.RawMessage(`{"known":"settlement-clock"}`))
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if _, e := f.base.s.DB.Exec(`UPDATE functions_service_operations SET response_settled_at=clock_timestamp()+interval '1 day' WHERE id=$1`, f.scope.Operation.ID); e != nil {
		t.Fatal(e)
	}
	// Use the originally native-authorized physical TX directly: withCurrent's
	// initial operation Inspect must itself deny a future settlement profile.
	if e := f.withCurrent(t, func(ctx context.Context, tx *sql.Tx, s broker.Scope) error {
		raw, e := f.store.ReadBrokerResult(ctx, tx, s)
		defer clear(raw)
		if len(raw) > 0 {
			t.Error("future settlement profile returned plaintext")
		}
		return e
	}); e == nil {
		t.Fatal("future SQL settlement evidence accepted as known")
	}
}
