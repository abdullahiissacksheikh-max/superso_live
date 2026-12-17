package persistence

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"
)

var ErrLeaseLost = errors.New("functions: lease authority lost")

// LeaseIdentity is assembled by the private listener after authenticating worker
// mTLS. CertificateFingerprint is derived from the peer certificate, never JSON.
// PolicyEpoch comes from the admitted job's trusted immutable execution context.
type LeaseIdentity struct {
	ProjectID, FunctionID, JobID, LeaseID, WorkerID uuid.UUID
	Environment, Kind, CertificateFingerprint       string
	Generation, PolicyEpoch                         int64
}

// WithLease validates physical lease authority and executes a bounded database
// mutation in the same transaction. It is not permission to perform external
// service effects: the broker must additionally check grants, caller delegation,
// service rules, budgets, and operation idempotency. No token is logged/stored.
// Callbacks may update the locked job/lease/resource/attempt and append ledgers.
// They must not upgrade the shared authority locks (project/function/worker/runtime).
// A future quota-settling completion must establish a compatible quota lock order.
func (s *Store) WithLease(ctx context.Context, identity LeaseIdentity, token []byte, fn func(*sql.Tx) error) error {
	if s == nil || s.db == nil || fn == nil {
		return ErrProjectUnavailable
	}
	if len(token) < 32 || len(token) > 256 || identity.Generation < 1 || identity.PolicyEpoch < 0 || len(identity.CertificateFingerprint) != 64 {
		return ErrLeaseLost
	}
	if _, err := hex.DecodeString(identity.CertificateFingerprint); err != nil {
		return ErrLeaseLost
	}
	if identity.Kind != "build" && identity.Kind != "execution" && identity.Kind != "readiness" {
		return ErrLeaseLost
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Lock order: project -> function -> worker -> resource/attempt -> job/lease -> runtime.
	var ok bool

	err = tx.QueryRowContext(ctx, `SELECT status='active' AND NOT is_archived AND environment::text=$2 FROM projects WHERE id=$1 FOR SHARE`, identity.ProjectID, identity.Environment).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
		return ErrLeaseLost
	}
	if err != nil {
		return err
	}
	fenced, err := projectDeletionFence(ctx, tx, identity.ProjectID)
	if err != nil {
		return err
	}
	if fenced {
		return ErrLeaseLost
	}
	err = tx.QueryRowContext(ctx, `SELECT state NOT IN ('deleting','deleted') AND policy_epoch=$4 AND ($5!='execution' OR (enabled AND state='enabled')) FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 FOR SHARE`, identity.ProjectID, identity.Environment, identity.FunctionID, identity.PolicyEpoch, identity.Kind).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
		return ErrLeaseLost
	}
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `SELECT state='active' AND revoked_at IS NULL AND pool=$2 AND certificate_fingerprint=$3 FROM functions_workers WHERE id=$1 FOR SHARE`, identity.WorkerID, identity.Kind, identity.CertificateFingerprint).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
		return ErrLeaseLost
	}
	if err != nil {
		return err
	}
	// Lock the owning resource and execution attempt before trusting their current
	// cancel/deadline/worker fields. The generic FK ancestry alone is insufficient.
	switch identity.Kind {
	case "execution":
		err = tx.QueryRowContext(ctx, `SELECT e.cancel_requested_at IS NULL AND e.state IN ('leased','running') AND e.deadline_at>clock_timestamp() FROM functions_jobs j JOIN functions_executions e ON e.id=j.execution_id WHERE j.id=$1 FOR UPDATE OF e`, identity.JobID).Scan(&ok)
		if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
			return ErrLeaseLost
		}
		if err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx, `SELECT coalesce(a.worker_id=$2 AND a.lease_generation=$3 AND a.state IN ('leased','running') AND a.completed_at IS NULL,false) FROM functions_jobs j JOIN functions_attempts a ON a.id=j.attempt_id WHERE j.id=$1 FOR UPDATE OF a`, identity.JobID, identity.WorkerID, identity.Generation).Scan(&ok)
	case "build":
		err = tx.QueryRowContext(ctx, `SELECT b.cancel_requested_at IS NULL AND b.state IN ('leased','running') AND b.deadline_at>clock_timestamp() FROM functions_jobs j JOIN functions_builds b ON b.id=j.build_id WHERE j.id=$1 FOR UPDATE OF b`, identity.JobID).Scan(&ok)
	case "readiness":
		err = tx.QueryRowContext(ctx, `SELECT d.cancel_requested_at IS NULL AND d.state='preparing' FROM functions_jobs j JOIN functions_deployments d ON d.id=j.deployment_id WHERE j.id=$1 FOR UPDATE OF d`, identity.JobID).Scan(&ok)
	}
	if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
		return ErrLeaseLost
	}
	if err != nil {
		return err
	}
	var storedHash string
	var runtime uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT l.lease_token_hash,coalesce(b.runtime_id,v.runtime_id),
 coalesce(j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation AND j.generation=$6
 AND l.execution_id IS NOT DISTINCT FROM j.execution_id AND l.execution_attempt_id IS NOT DISTINCT FROM j.attempt_id
 AND (j.kind!='execution' OR j.attempt_id IS NOT NULL)
 AND j.kind=l.kind AND j.kind=$7 AND j.state IN ('leased','running') AND l.state IN ('leased','running')
 AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp() AND j.deadline_at>clock_timestamp()
 AND (b.id IS NULL OR (b.cancel_requested_at IS NULL AND b.state IN ('leased','running') AND b.deadline_at>clock_timestamp()))
 AND (j.kind!='readiness' OR (d.cancel_requested_at IS NULL AND d.state='preparing'))
 AND (e.id IS NULL OR (e.cancel_requested_at IS NULL AND e.state IN ('leased','running') AND e.deadline_at>clock_timestamp())),false)
 FROM functions_jobs j JOIN functions_job_leases l ON l.job_id=j.id
 LEFT JOIN functions_builds b ON b.id=j.build_id
 LEFT JOIN functions_executions e ON e.id=j.execution_id
 LEFT JOIN functions_deployments d ON d.id=coalesce(j.deployment_id,e.deployment_id)
 LEFT JOIN functions_versions v ON v.id=d.version_id
 WHERE j.project_id=$1 AND j.environment=$2 AND j.function_id=$3 AND j.id=$4 AND l.id=$5 AND l.worker_id=$8
 FOR UPDATE OF j,l`, identity.ProjectID, identity.Environment, identity.FunctionID, identity.JobID, identity.LeaseID, identity.Generation, identity.Kind, identity.WorkerID).Scan(&storedHash, &runtime, &ok)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
		return ErrLeaseLost
	}
	if err != nil {
		return err
	}
	sum := sha256.Sum256(token)
	actual := hex.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(actual)) != 1 {
		return ErrLeaseLost
	}
	err = tx.QueryRowContext(ctx, `SELECT status='qualified' FROM functions_runtimes WHERE id=$1 FOR SHARE`, runtime).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !ok {
		return ErrLeaseLost
	}
	if err != nil {
		return err
	}

	// Runtime/resource row-lock waits may cross an absolute deadline. Re-evaluate
	// database wall time once all locks are held, then again after the callback.
	if err = leaseClock(ctx, tx, identity.JobID, identity.LeaseID); err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		return err
	}
	if err = leaseClock(ctx, tx, identity.JobID, identity.LeaseID); err != nil {
		return err
	}
	return tx.Commit()
}

func leaseClock(ctx context.Context, tx *sql.Tx, job, lease uuid.UUID) error {
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT coalesce(j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp()
 AND (e.id IS NULL OR e.deadline_at>clock_timestamp()) AND (b.id IS NULL OR b.deadline_at>clock_timestamp()),false)
 FROM functions_jobs j JOIN functions_job_leases l ON l.id=$2
 LEFT JOIN functions_executions e ON e.id=j.execution_id LEFT JOIN functions_builds b ON b.id=j.build_id WHERE j.id=$1`, job, lease).Scan(&valid)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !valid {
		return ErrLeaseLost
	}
	return err
}
