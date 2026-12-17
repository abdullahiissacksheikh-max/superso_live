package accounting

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"sort"
	"time"
)

func (l Ledger) reservation(ctx context.Context, tx *sql.Tx, s Scope, id uuid.UUID) (Reservation, int64, error) {
	r := Reservation{ID: id, Scope: s}
	if l.Reservations == nil {
		return r, 0, ErrUnavailable
	}
	var budget []byte
	e := tx.QueryRowContext(ctx, `SELECT kind,execution_id,build_id,budget,charged_storage_bytes,settled_at FROM functions_reservations WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, id, s.ProjectID, s.Environment).Scan(&r.Kind, &r.ExecutionID, &r.BuildID, &budget, &r.ChargedBytes, &r.SettledAt)
	if errors.Is(e, sql.ErrNoRows) {
		return r, 0, ErrConflict
	}
	if e != nil {
		return r, 0, e
	}
	r.Budget = json.RawMessage(budget)
	total, e := l.Reservations.Validate(ctx, tx, r)
	if e != nil {
		return r, 0, e
	}
	if total < 0 || total > 101<<20 || r.ChargedBytes < 0 || r.ChargedBytes > total {
		return r, 0, ErrUnknown
	}
	return r, total, nil
}
func ordered(ids []uuid.UUID) ([]uuid.UUID, error) {
	if len(ids) == 0 || len(ids) > 10000 {
		return nil, ErrInvalid
	}
	out := append([]uuid.UUID{}, ids...)
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	for i, id := range out {
		if id == uuid.Nil || i > 0 && out[i-1] == id {
			return nil, ErrInvalid
		}
	}
	return out, nil
}

// ChargeReserved moves only new known object bytes from the already-held budget
// into used quota. Existing charged shared objects cost zero. Lifetime consumed
// storage never replenishes if an object is later erased. Caller must integrate
// this with the physical lease fence and successful private object receipt.
func (l Ledger) ChargeReserved(ctx context.Context, tx *sql.Tx, s Scope, rid uuid.UUID, ids []uuid.UUID) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ids, e := ordered(ids)
	if e != nil {
		return 0, e
	}
	q, e := lockQuota(ctx, tx, s, true)
	if e != nil {
		return 0, e
	}
	r, total, e := l.reservation(ctx, tx, s, rid)
	if e != nil {
		return 0, e
	}
	if r.SettledAt.Valid {
		return 0, ErrConflict
	}
	var delta int64
	charges := []Charge{}
	for _, id := range ids {
		c, e := row(ctx, tx, s, id)
		if e != nil {
			return 0, e
		}
		// Physical retirement forbids reuse even when a prior charge is known.
		// Check before the zero-delta shared-object fast path.
		if c.Object.State == "deleted" || c.Object.State == "deleting" {
			return 0, ErrConflict
		}
		switch c.State {
		case "charged":
			continue
		case "uncharged":
			if c.Object.SizeBytes > total-r.ChargedBytes-delta {
				return 0, ErrQuota
			}
			delta += c.Object.SizeBytes
			charges = append(charges, c)
		default:
			return 0, ErrConflict
		}
	}
	if q.Reserved < total-r.ChargedBytes || q.Used > q.Max || q.Reserved > q.Max-q.Used {
		return 0, ErrUnknown
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes-$2,storage_bytes=storage_bytes+$2,updated_at=clock_timestamp() WHERE project_id=$1`, s.ProjectID, delta); e != nil {
		return 0, e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_reservations SET charged_storage_bytes=charged_storage_bytes+$2,updated_at=clock_timestamp() WHERE id=$1`, rid, delta); e != nil {
		return 0, e
	}
	for _, c := range charges {
		if _, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin='reservation',storage_charge_ref=$2,storage_charged_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, c.Object.ID, rid); e != nil {
			return 0, e
		}
	}
	return delta, nil
}

// SettleReservation releases the remaining hold once. It does not charge bytes,
// adjust running/queued slots, insert usage or authenticate worker completion;
// the native engine must commit those operations in the same fenced tx.
func (l Ledger) SettleReservation(ctx context.Context, tx *sql.Tx, s Scope, rid uuid.UUID) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	q, e := lockQuota(ctx, tx, s, false)
	if e != nil {
		return 0, e
	}
	r, total, e := l.reservation(ctx, tx, s, rid)
	if e != nil {
		return 0, e
	}
	if r.SettledAt.Valid {
		return 0, nil
	}
	remaining := total - r.ChargedBytes
	if q.Reserved < remaining {
		return 0, ErrUnknown
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes-$2,updated_at=clock_timestamp() WHERE project_id=$1`, s.ProjectID, remaining); e != nil {
		return 0, e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_reservations SET settled_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, rid); e != nil {
		return 0, e
	}
	return remaining, nil
}
