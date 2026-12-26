package workerengine

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
)

func flushVerifierAvailable(v LogFinalization) bool {
	if v == nil {
		return false
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Func, reflect.Chan, reflect.Slice, reflect.Interface:
		return !r.IsNil()
	}
	return true
}

// Called only inside actual fenced physical settlement, AFTER metering/teardown.
// A missing log-drain proof establishes closure but never lossless delivery.
func (s *Store) logClosure(ctx context.Context, tx *sql.Tx, p Peer, j Job, l Lease, f Finish) (bool, error) {
	var prior sql.NullBool
	var closed sql.NullTime
	var valid bool
	e := tx.QueryRowContext(ctx, `SELECT logs_closed_at,logs_incomplete,(logs_closed_at IS NULL OR (isfinite(logs_closed_at) AND logs_closed_at>=leased_at AND logs_closed_at<=clock_timestamp())) FROM functions_job_leases WHERE id=$1 AND job_id=$2 AND project_id=$3 AND environment=$4 AND worker_id=$5 AND generation=$6 AND state IN ('leased','running') FOR UPDATE`, l.LeaseID, j.ID, j.ProjectID, j.Environment, p.ID, l.Generation).Scan(&closed, &prior, &valid)
	if e != nil || !valid || closed.Valid != prior.Valid {
		return false, ErrUnavailable
	}
	if f.LogsIncomplete || prior.Valid && prior.Bool || !flushVerifierAvailable(s.LogFinalization) {
		return true, nil
	}
	flushed, e := s.LogFinalization.VerifyFlush(ctx, tx, p, cloneJob(j), cloneLease(l), cloneFinish(f))
	if e != nil {
		return false, ErrUnavailable
	}
	return !flushed, nil
}

// WithLogAuthority is the ONLY supported future W03 append seam. It does not
// implement an append/custody writer. Project UPDATE serializes with terminal
// closure and readers; quota precedes function/resource/lease locks. The callback
// must commit no transaction and publish no late/out-of-order indices.
func (s *Store) WithLogAuthority(ctx context.Context, p Peer, job uuid.UUID, proof Proof, callback func(context.Context, *sql.Tx, Job, Lease) error) error {
	if s == nil || s.DB == nil || callback == nil {
		return ErrUnavailable
	}
	if !validProof(proof) {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 11*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = peer(ctx, tx, p, false); e != nil {
		return e
	}
	var projectID uuid.UUID
	var env string
	e = tx.QueryRowContext(ctx, `SELECT project_id,environment FROM functions_job_leases WHERE id=$1 AND job_id=$2 AND worker_id=$3`, proof.LeaseID, job, p.ID).Scan(&projectID, &env)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrStale
	}
	if e != nil {
		return e
	}
	if e = project(ctx, tx, projectID, env); e != nil {
		return e
	}
	if e = (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: projectID, Environment: env}, true); e != nil {
		return ErrUnavailable
	}
	current, e := s.resolveTx(ctx, tx, p, proof.LeaseID, job, &proof, "")
	if e != nil {
		return e
	}
	check := func() error {
		if _, err := peer(ctx, tx, p, false); err != nil {
			return err
		}
		var valid bool
		e := tx.QueryRowContext(ctx, `SELECT coalesce(l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL AND l.state IN ('leased','running') AND j.state IN ('leased','running') AND j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation AND l.generation=$4 AND f.policy_epoch=$5 AND f.state NOT IN ('deleting','deleted') AND (j.kind!='execution' OR (f.enabled AND f.state='enabled')) AND l.kind=j.kind AND l.execution_id IS NOT DISTINCT FROM j.execution_id AND l.execution_attempt_id IS NOT DISTINCT FROM j.attempt_id AND l.lease_expires_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND j.deadline_at>clock_timestamp(),false) FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id JOIN functions_functions f ON f.id=j.function_id WHERE l.id=$1 AND j.id=$2 AND l.worker_id=$3`, proof.LeaseID, job, p.ID, proof.Generation, current.context.PolicyEpoch).Scan(&valid)
		if e != nil || !valid {
			return ErrStale
		}
		return nil
	}
	if e = check(); e != nil {
		return e
	}
	if e = callback(ctx, tx, cloneJob(current.context.Job), cloneLease(current.context.Lease)); e != nil {
		return e
	}
	if s.Qualifications.Job(ctx, tx, p, cloneJob(current.context.Job)) != nil {
		return ErrUnavailable
	}
	if e = check(); e != nil {
		return e
	}
	return tx.Commit()
}
