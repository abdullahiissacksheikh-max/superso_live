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

func missingCustodyCapability(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Interface, reflect.Chan:
		return r.IsNil()
	}
	return false
}

// WithArtifactAuthority is the build-only private upload/registration boundary.
// It does not grant signing, artifact promotion, broker or host-launch authority.
func (s *Store) WithArtifactAuthority(ctx context.Context, p Peer, job uuid.UUID, proof Proof, fn func(context.Context, *sql.Tx, Job, Lease) error) error {
	return s.withCustodyAuthority(ctx, p, job, proof, true, fn)
}

// WithObjectAuthority permits only a native caller's scoped assigned-object
// operation. The caller must resolve the object's exact immutable job ancestry.
func (s *Store) WithObjectAuthority(ctx context.Context, p Peer, job uuid.UUID, proof Proof, fn func(context.Context, *sql.Tx, Job, Lease) error) error {
	return s.withCustodyAuthority(ctx, p, job, proof, false, fn)
}

func (s *Store) withCustodyAuthority(ctx context.Context, p Peer, job uuid.UUID, proof Proof, buildOnly bool, fn func(context.Context, *sql.Tx, Job, Lease) error) error {
	return s.withCustodyAuthorityChecked(ctx, p, job, proof, buildOnly, nil, fn)
}

// guard is assignment-only. Existing artifact/object callers retain the nil-guard
// path and original authority behavior. It returns an internal bounded state hash.
func (s *Store) withCustodyAuthorityChecked(ctx context.Context, p Peer, job uuid.UUID, proof Proof, buildOnly bool, guard func(context.Context, *sql.Tx) (string, error), fn func(context.Context, *sql.Tx, Job, Lease) error) error {
	if s == nil || s.DB == nil || fn == nil || missingCustodyCapability(s.Cipher) || missingCustodyCapability(s.Qualifications) {
		return ErrUnavailable
	}
	if job == uuid.Nil || !validProof(proof) {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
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
	// Storage publication inspects quota/object rows. Establish this order BEFORE
	// resolving/locking the owning resource, physical job/lease and runtime.
	if e = project(ctx, tx, projectID, env); e != nil {
		return e
	}
	if e = (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: projectID, Environment: env}, true); e != nil {
		return ErrUnavailable
	}
	baseline := ""
	if guard != nil {
		baseline, e = guard(ctx, tx)
		if e != nil {
			return e
		}
	}
	check := func(c context.Context) error {
		if guard == nil {
			return nil
		}
		now, err := guard(c, tx)
		if err != nil {
			return err
		}
		if baseline == "" || now != baseline {
			return ErrUnavailable
		}
		return nil
	}
	original, e := s.resolveTx(ctx, tx, p, proof.LeaseID, job, &proof, "")
	if e != nil {
		return e
	}
	if e = check(ctx); e != nil {
		return e
	}
	if buildOnly && original.context.Job.Kind != "build" {
		return ErrDenied
	}
	var deadline time.Time
	var open bool
	e = tx.QueryRowContext(ctx, `SELECT least(j.deadline_at,j.lease_expires_at,l.lease_expires_at),l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL FROM functions_jobs j JOIN functions_job_leases l ON l.job_id=j.id AND l.id=j.lease_id WHERE j.id=$1 AND l.id=$2`, job, proof.LeaseID).Scan(&deadline, &open)
	if e != nil || deadline.IsZero() || !open {
		return ErrStale
	}
	// Use actual CURRENT SQL expiry, not the earlier sealed claim reply's expiry:
	// legitimate heartbeats may have extended the physical lease since admission.
	bounded, stop := context.WithDeadline(ctx, deadline)
	defer stop()
	if bounded.Err() != nil {
		return ErrStale
	}
	if e = check(bounded); e != nil {
		return e
	}
	if e = s.withTrigger(bounded, tx, original.context.Job, func(scoped context.Context) error {
		return fn(scoped, tx, cloneJob(original.context.Job), cloneLease(original.context.Lease))
	}); e != nil {
		return e
	}
	if e = check(bounded); e != nil {
		return e
	}
	// Re-resolve inside the same already ordered transaction. This also catches
	// same-TX provider mutations and current key/profile/peer revocation before ACK.
	current, e := s.resolveTx(bounded, tx, p, proof.LeaseID, job, &proof, "")
	if e != nil {
		return e
	}
	if e = check(bounded); e != nil {
		return e
	}
	if !sameJob(current.context.Job, original.context.Job) {
		return ErrStale
	}
	if e = tx.QueryRowContext(bounded, `SELECT logs_closed_at IS NULL AND logs_incomplete IS NULL FROM functions_job_leases WHERE id=$1 AND job_id=$2`, proof.LeaseID, job).Scan(&open); e != nil || !open {
		return ErrStale
	}
	if bounded.Err() != nil {
		return ErrStale
	}
	return tx.Commit()
}
