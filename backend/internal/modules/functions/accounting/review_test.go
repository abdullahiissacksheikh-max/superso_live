package accounting

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"testing"
)

// A charged object awaiting physical cleanup may retain its accounting history,
// but must never be reused as a valid object by a new reservation.
func TestReviewChargedDeletedObjectCannotBeReused(t *testing.T) {
	f := setup(t)
	o := object(7)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		h, e := f.l.ReserveDirect(ctx, tx, f.s, o.SizeBytes)
		if e != nil {
			return e
		}
		if e = f.l.InsertUncharged(ctx, tx, f.s, o); e != nil {
			return e
		}
		return f.l.ChargeDirect(ctx, tx, h, o.ID)
	}); e != nil {
		t.Fatal(e)
	}
	f.exec(`UPDATE functions_objects SET state='deleted' WHERE id=$1`, o.ID)
	rid := f.reservation()
	f.l.Reservations = fixtureBudget{}
	e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		_, e := f.l.ChargeReserved(ctx, tx, f.s, rid, []uuid.UUID{o.ID})
		return e
	})
	if !errors.Is(e, ErrConflict) {
		t.Fatalf("deleted object reused: %v", e)
	}
}
