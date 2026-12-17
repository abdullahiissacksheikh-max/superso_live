package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/limits"
)

type Quotas struct {
	MaxConcurrency  int   `json:"max_concurrency"`
	MaxQueue        int   `json:"max_queue"`
	MaxStorageBytes int64 `json:"max_storage_bytes"`
	Revision        int64 `json:"revision"`
	Running         int   `json:"running"`
	Queued          int   `json:"queued"`
	StorageBytes    int64 `json:"storage_bytes"`
}
type QuotaPut struct {
	MaxConcurrency   int   `json:"max_concurrency"`
	MaxQueue         int   `json:"max_queue"`
	MaxStorageBytes  int64 `json:"max_storage_bytes"`
	ExpectedRevision int64 `json:"expected_revision"`
}

func (q QuotaPut) validate() error {
	if q.MaxConcurrency < 1 || q.MaxConcurrency > limits.MaxConcurrency || q.MaxQueue < 1 || q.MaxQueue > limits.MaxQueue || q.MaxStorageBytes < limits.MinStorageBytes || q.MaxStorageBytes > limits.MaxStorageBytes || q.ExpectedRevision < 1 || q.ExpectedRevision == math.MaxInt64 {
		return ErrInvalid
	}
	return nil
}
func effectiveQuotas(ctx context.Context, tx *sql.Tx, project uuid.UUID) (Quotas, int64, error) {
	var q Quotas
	var reserved int64
	e := tx.QueryRowContext(ctx, `SELECT max_concurrency,max_queue,max_storage_bytes,revision,running,queued,storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, project).Scan(&q.MaxConcurrency, &q.MaxQueue, &q.MaxStorageBytes, &q.Revision, &q.Running, &q.Queued, &q.StorageBytes, &reserved)
	if errors.Is(e, sql.ErrNoRows) {
		// These are the actual initial policy limits used by first admission. GET
		// does not create a quota resource. Existing work without counters is corrupt.
		var used bool
		e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE project_id=$1) OR EXISTS(SELECT 1 FROM functions_jobs WHERE project_id=$1) OR EXISTS(SELECT 1 FROM functions_reservations WHERE project_id=$1)`, project).Scan(&used)
		if e != nil {
			return q, 0, e
		}
		if used {
			return q, 0, ErrUnavailable
		}
		return Quotas{MaxConcurrency: limits.DefaultConcurrency, MaxQueue: limits.DefaultQueue, MaxStorageBytes: limits.DefaultStorageBytes, Revision: limits.DefaultRevision}, 0, nil
	}
	if e != nil {
		return q, 0, e
	}
	if q.MaxConcurrency < 1 || q.MaxConcurrency > limits.MaxConcurrency || q.MaxQueue < 1 || q.MaxQueue > limits.MaxQueue || q.MaxStorageBytes < limits.MinStorageBytes || q.MaxStorageBytes > limits.MaxStorageBytes || q.Revision < 1 || q.Running < 0 || q.Queued < 0 || q.StorageBytes < 0 || reserved < 0 {
		return q, 0, ErrUnavailable
	}
	return q, reserved, nil
}
func (s *Store) GetQuotas(ctx context.Context, p Principal) (Quotas, error) {
	if s == nil || s.DB == nil {
		return Quotas{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return Quotas{}, e
	}
	defer tx.Rollback()
	if _, e = lockedProject(ctx, tx, p, false); e != nil {
		return Quotas{}, e
	}
	q, _, e := effectiveQuotas(ctx, tx, p.ProjectID)
	if e != nil {
		return Quotas{}, e
	}
	return q, tx.Commit()
}
func (s *Store) PutQuotas(ctx context.Context, p Principal, key uuid.UUID, req QuotaPut) (Quotas, error) {
	if s == nil || s.DB == nil {
		return Quotas{}, ErrUnavailable
	}
	if e := req.validate(); e != nil {
		return Quotas{}, e
	}
	if key == uuid.Nil {
		return Quotas{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return Quotas{}, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		return Quotas{}, e
	}
	env, e := lockedProject(ctx, tx, p, true)
	if e != nil {
		return Quotas{}, e
	}
	raw, _ := json.Marshal(req)
	hash := requestHash(raw)
	if _, e = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M56' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actorHash(p), key); e != nil {
		return Quotas{}, e
	}
	var oldHash string
	var reply []byte
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M56' AND key=$4`, p.ProjectID, env, actorHash(p), key).Scan(&oldHash, &reply)
	if e == nil {
		if oldHash != hash {
			return Quotas{}, ErrConflict
		}
		var out Quotas
		if json.Unmarshal(reply, &out) != nil || out.Revision < 1 {
			return Quotas{}, ErrUnavailable
		}
		return out, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return Quotas{}, e
	}
	q, reserved, e := effectiveQuotas(ctx, tx, p.ProjectID)
	if e != nil {
		return Quotas{}, e
	}
	if q.Revision != req.ExpectedRevision || q.Running > req.MaxConcurrency || q.Queued > req.MaxQueue || q.StorageBytes+reserved > req.MaxStorageBytes {
		return Quotas{}, ErrConflict
	}
	var pendingBuilds int
	if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_builds WHERE project_id=$1 AND state IN ('queued','leased','running','retry_wait')`, p.ProjectID).Scan(&pendingBuilds); e != nil {
		return Quotas{}, e
	}
	if pendingBuilds > req.MaxQueue {
		return Quotas{}, ErrConflict
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,'{}',clock_timestamp(),clock_timestamp()) ON CONFLICT(project_id) DO NOTHING`, p.ProjectID, env, limits.DefaultRevision, limits.DefaultConcurrency, limits.DefaultQueue, limits.DefaultStorageBytes); e != nil {
		return Quotas{}, e
	}
	result, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET environment=$2,revision=revision+1,max_concurrency=$3,max_queue=$4,max_storage_bytes=$5,updated_at=clock_timestamp() WHERE project_id=$1 AND revision=$6 AND running<=$3 AND queued<=$4 AND storage_bytes+reserved_storage_bytes<=$5`, p.ProjectID, env, req.MaxConcurrency, req.MaxQueue, req.MaxStorageBytes, req.ExpectedRevision)
	if e != nil {
		return Quotas{}, e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return Quotas{}, e
	}
	if n != 1 {
		return Quotas{}, ErrConflict
	}
	out, _, e := effectiveQuotas(ctx, tx, p.ProjectID)
	if e != nil {
		return Quotas{}, e
	}
	reply, e = json.Marshal(out)
	if e != nil {
		return Quotas{}, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_status,response_metadata,expires_at,created_at) VALUES($1,$2,$3,'M56',$4,$5,200,$6,clock_timestamp()+interval '24 hours',clock_timestamp())`, p.ProjectID, env, actorHash(p), key, hash, reply); e != nil {
		return Quotas{}, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at) VALUES($1,$2,$3,'owner','quotas.update',$1,$4,'success','{}',clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), key); e != nil {
		return Quotas{}, e
	}
	return out, tx.Commit()
}
