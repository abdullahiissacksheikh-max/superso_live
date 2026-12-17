package accounting

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"testing"
)

type recoveryBrokerResponseVerifier struct {
	mutate func(context.Context, *sql.Tx, BrokerOperation, Object) error
}

func (v recoveryBrokerResponseVerifier) VerifyBrokerResponse(ctx context.Context, tx *sql.Tx, o BrokerOperation, obj Object) error {
	return v.mutate(ctx, tx, o, obj)
}
func TestRecoveryBrokerResponseSettlementRejectsVerifierAccountingMutation(t *testing.T) {
	for _, mode := range []string{"used", "reserved", "max", "revision", "charge_ref", "operation"} {
		t.Run(mode, func(t *testing.T) {
			f, b := brokerSeed(t)
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); e != nil {
				t.Fatal(e)
			}
			obj := object(7)
			obj.Kind = "result"
			obj.State = "verified"
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, obj) }); e != nil {
				t.Fatal(e)
			}
			v := recoveryBrokerResponseVerifier{mutate: func(ctx context.Context, tx *sql.Tx, o BrokerOperation, obj Object) error {
				var e error
				switch mode {
				case "used":
					_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, f.s.ProjectID)
				case "reserved":
					_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+1 WHERE project_id=$1`, f.s.ProjectID)
				case "max":
					_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET max_storage_bytes=max_storage_bytes+1 WHERE project_id=$1`, f.s.ProjectID)
				case "revision":
					_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET revision=revision+1 WHERE project_id=$1`, f.s.ProjectID)
				case "charge_ref":
					_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_key=storage_key||'/changed' WHERE id=$1`, obj.ID)
				case "operation":
					_, e = tx.ExecContext(ctx, `UPDATE functions_service_operations SET request_hash=repeat('f',64) WHERE id=$1`, o.ID)
				}
				return e
			}}
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
				_, e := f.l.SettleBrokerResponse(ctx, tx, f.s, b.ID, obj.ID, v)
				return e
			}); e == nil {
				t.Fatal("verifier accounting mutation accepted", mode)
			}
			used, held := f.counters()
			if used != 0 || held != 4096 {
				t.Fatal("mutation escaped rollback", used, held)
			}
		})
	}
}
func TestRecoveryBrokerResponseDedupReleasesOnlyItsOwnHold(t *testing.T) {
	f, b := brokerSeed(t)
	second := b
	second.ID = uuid.New()
	second.OperationID = uuid.New()
	for _, x := range []BrokerInitiation{b, second} {
		if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, x) }); e != nil {
			t.Fatal(e)
		}
	}
	obj := object(7)
	obj.Kind = "result"
	obj.State = "verified"
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.InsertUncharged(ctx, tx, f.s, obj) }); e != nil {
		t.Fatal(e)
	}
	for i, id := range []uuid.UUID{b.ID, second.ID, second.ID} {
		if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
			delta, e := f.l.SettleBrokerResponse(ctx, tx, f.s, id, obj.ID, brokerReceiptFixture{})
			want := int64(0)
			if i == 0 {
				want = 7
			}
			if e == nil && delta != want {
				t.Error("incorrect dedup charge", delta, want)
			}
			return e
		}); e != nil {
			t.Fatal(e)
		}
		used, held := f.counters()
		want := int64(0)
		if i == 0 {
			want = 4096
		}
		if used != 7 || held != want {
			t.Fatal("hold/dedup counters", used, held)
		}
	}
	var exact bool
	if e := f.db.QueryRow(`SELECT a.response_consumed_bytes=7 AND b.response_consumed_bytes=0 AND a.response_settled_at IS NOT NULL AND b.response_settled_at IS NOT NULL AND a.result_object_id=b.result_object_id AND obj.storage_charge_ref=a.id FROM functions_service_operations a JOIN functions_service_operations b ON b.id=$2 JOIN functions_objects obj ON obj.id=a.result_object_id WHERE a.id=$1`, b.ID, second.ID).Scan(&exact); e != nil || !exact {
		t.Fatal("dedup rewrote original provenance", exact, e)
	}
}
func TestRecoveryBrokerResponsePendingAndUncertainCannotLoseDurableHold(t *testing.T) {
	for _, state := range []string{"pending", "uncertain"} {
		t.Run(state, func(t *testing.T) {
			f, b := brokerSeed(t)
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); e != nil {
				t.Fatal(e)
			}
			f.exec(`UPDATE functions_service_operations SET state=$2 WHERE id=$1`, b.ID, state)
			if _, e := f.db.Exec(`DELETE FROM functions_service_operations WHERE id=$1`, b.ID); e == nil {
				t.Fatal("unsettled intent deleted")
			}
			used, held := f.counters()
			if used != 0 || held != 4096 {
				t.Fatal("deletion released hold", used, held)
			}
		})
	}
}

func TestRecoveryBrokerResponseInvalidInitiationClockIsUnknown(t *testing.T) {
	for _, timestamp := range []string{"clock_timestamp()+interval '1 day'", "'infinity'::timestamptz", "'-infinity'::timestamptz"} {
		t.Run(timestamp, func(t *testing.T) {
			f, b := brokerSeed(t)
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); e != nil {
				t.Fatal(e)
			}
			if _, e := f.db.Exec(`UPDATE functions_service_operations SET created_at=`+timestamp+` WHERE id=$1`, b.ID); e != nil {
				t.Fatal(e)
			}
			if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
				_, e := f.l.InspectBrokerOperation(ctx, tx, f.s, b.ID)
				return e
			}); e == nil {
				t.Fatal("invalid native initiation clock accepted as known", timestamp)
			}
		})
	}
}
