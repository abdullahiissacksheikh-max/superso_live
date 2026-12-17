package accounting

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"time"
)

type quota struct {
	Used, Reserved, Max int64
	Revision            int64
}

func lockQuota(ctx context.Context, tx *sql.Tx, s Scope, charge bool) (quota, error) {
	var q quota
	if tx == nil || !validScope(s) {
		return q, ErrInvalid
	}
	var active bool
	var env string
	e := tx.QueryRowContext(ctx, `SELECT environment::text,status='active' AND NOT is_archived FROM projects WHERE id=$1 FOR SHARE`, s.ProjectID).Scan(&env, &active)
	if e != nil {
		return q, e
	}
	if env != s.Environment {
		return q, ErrConflict
	}
	if charge {
		if !active {
			return q, ErrConflict
		}
		var fence bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, s.ProjectID).Scan(&fence); e != nil {
			return q, e
		}
		if fence {
			return q, ErrConflict
		}
	}
	e = tx.QueryRowContext(ctx, `SELECT storage_bytes,reserved_storage_bytes,max_storage_bytes,revision FROM functions_quotas WHERE project_id=$1 FOR UPDATE`, s.ProjectID).Scan(&q.Used, &q.Reserved, &q.Max, &q.Revision)
	if e != nil {
		return q, e
	}
	if q.Used < 0 || q.Reserved < 0 || q.Max < 0 {
		return q, ErrUnknown
	}
	return q, nil
}
func row(ctx context.Context, tx *sql.Tx, s Scope, id uuid.UUID) (Charge, error) {
	var c Charge
	var current bool
	e := tx.QueryRowContext(ctx, `SELECT id,kind,sha256,storage_key,state,size_bytes,manifest_sha256,signing_key_id,storage_charge_state,storage_charged_bytes,storage_charge_origin,storage_charge_ref,storage_charged_at,storage_released_at,storage_release_evidence_sha256,coalesce(storage_charged_at<=clock_timestamp(),true) AND coalesce(storage_released_at<=clock_timestamp(),true) FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, id, s.ProjectID, s.Environment).Scan(&c.Object.ID, &c.Object.Kind, &c.Object.SHA256, &c.Object.StorageKey, &c.Object.State, &c.Object.SizeBytes, &c.Object.ManifestSHA256, &c.Object.SigningKeyID, &c.State, &c.Bytes, &c.Origin, &c.Reference, &c.ChargedAt, &c.ReleasedAt, &c.ReleaseEvidence, &current)
	if errors.Is(e, sql.ErrNoRows) {
		return c, ErrConflict
	}
	if e != nil {
		return c, e
	}
	if !validObject(c.Object) {
		return c, ErrUnknown
	}
	if c.State == "unknown" {
		return c, ErrUnknown
	}
	if !current {
		return c, ErrUnknown
	}
	return c, nil
}

// InsertUncharged creates a new ledger-aware object. Existing legacy rows cannot
// be adopted as zero-charge objects. Upstream must validate private custody.
func (l Ledger) InsertUncharged(ctx context.Context, tx *sql.Tx, s Scope, o Object) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if !validObject(o) {
		return ErrInvalid
	}
	if _, e := lockQuota(ctx, tx, s, true); e != nil {
		return e
	}
	_, e := tx.ExecContext(ctx, `INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state,manifest_sha256,signing_key_id,storage_charge_state,storage_charged_bytes,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'uncharged',0,clock_timestamp(),clock_timestamp())`, o.ID, s.ProjectID, s.Environment, o.Kind, o.StorageKey, o.SHA256, o.SizeBytes, o.State, o.ManifestSHA256, o.SigningKeyID)
	return e
}
func (l Ledger) ReserveDirect(ctx context.Context, tx *sql.Tx, s Scope, bytes int64) (*DirectHold, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if bytes < 0 {
		return nil, ErrInvalid
	}
	q, e := lockQuota(ctx, tx, s, true)
	if e != nil {
		return nil, e
	}
	if q.Used > q.Max || q.Reserved > q.Max-q.Used || bytes > q.Max-q.Used-q.Reserved {
		return nil, ErrQuota
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+$2,updated_at=clock_timestamp() WHERE project_id=$1`, s.ProjectID, bytes); e != nil {
		return nil, e
	}
	return &DirectHold{tx: tx, scope: s, bytes: bytes, reference: uuid.New()}, nil
}
func (l Ledger) ChargeDirect(ctx context.Context, tx *sql.Tx, h *DirectHold, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if h == nil || h.tx != tx || h.consumed {
		return ErrConflict
	}
	q, e := lockQuota(ctx, tx, h.scope, true)
	if e != nil {
		return e
	}
	c, e := row(ctx, tx, h.scope, id)
	if e != nil {
		return e
	}
	if c.State != "uncharged" || c.Object.SizeBytes != h.bytes || c.Object.State == "deleted" || c.Object.State == "deleting" || q.Reserved < h.bytes || q.Used > q.Max || h.bytes > q.Max-q.Used {
		return ErrConflict
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes-$2,storage_bytes=storage_bytes+$2,updated_at=clock_timestamp() WHERE project_id=$1`, h.scope.ProjectID, h.bytes); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin='direct',storage_charge_ref=$2,storage_charged_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, id, h.reference); e != nil {
		return e
	}
	h.consumed = true
	return nil
}
func (l Ledger) CancelDirect(ctx context.Context, tx *sql.Tx, h *DirectHold) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if h == nil || h.tx != tx || h.consumed {
		return ErrConflict
	}
	q, e := lockQuota(ctx, tx, h.scope, false)
	if e != nil {
		return e
	}
	if q.Reserved < h.bytes {
		return ErrUnknown
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes-$2,updated_at=clock_timestamp() WHERE project_id=$1`, h.scope.ProjectID, h.bytes); e != nil {
		return e
	}
	h.consumed = true
	return nil
}

// LockScope establishes quota-before-object ordering for existing native callers
// before they inspect candidate object IDs. It grants no owner/worker authority.
func (l Ledger) LockScope(ctx context.Context, tx *sql.Tx, s Scope, charge bool) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, e := lockQuota(ctx, tx, s, charge)
	return e
}

// Inspect returns private ledger state only to internal transactional adapters.
// It deliberately fails closed for unknown legacy objects.
func (l Ledger) Inspect(ctx context.Context, tx *sql.Tx, s Scope, id uuid.UUID) (Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, e := lockQuota(ctx, tx, s, false); e != nil {
		return Charge{}, e
	}
	return row(ctx, tx, s, id)
}
