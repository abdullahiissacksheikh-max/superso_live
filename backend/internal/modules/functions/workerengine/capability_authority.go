package workerengine

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/brokercap"
)

func claimUUID(id uuid.UUID, p *uuid.UUID) bool { return p != nil && id != uuid.Nil && id == *p }

// CheckBrokerIdentity matches a verified capability to the exact actor,
// job and sealed lease. It never replaces signature or transaction checks.
func CheckBrokerIdentity(p Peer, j Job, l Lease, c brokercap.Claims) error {
	if j.Kind != "execution" || c.Pool != "execution" || p.Pool != "execution" || c.WorkerID != p.ID || c.CertificateFingerprint != p.CertificateFingerprint || c.JobID != j.ID || c.LeaseID != l.LeaseID || c.Generation != l.Generation || c.PolicyEpoch != j.PolicyEpoch || c.ProjectID != j.ProjectID || c.Environment != j.Environment || c.FunctionID != j.FunctionID || !claimUUID(c.ExecutionID, j.ExecutionID) || !claimUUID(c.AttemptID, l.ExecutionAttemptID) || !claimUUID(c.DeploymentID, j.DeploymentID) || !claimUUID(c.ConfigurationID, j.ConfigurationID) || !claimUUID(c.VersionID, j.VersionID) || !claimUUID(c.ArtifactID, j.ArtifactID) || c.RuntimeID != j.RuntimeID || c.ActorType != j.ActorType {
		return ErrDenied
	}
	key := uuid.Nil
	if j.ActorKeyID != nil {
		key = *j.ActorKeyID
	}
	subject := ""
	if j.SubjectID != nil {
		subject = *j.SubjectID
	}
	if c.ActorKeyID != key || c.SubjectID != subject {
		return ErrDenied
	}
	return nil
}

func capabilityMatches(ctx context.Context, tx *sql.Tx, p Peer, e envelope, c brokercap.Claims) error {
	j, l := e.Job, e.Lease
	if e.PolicyEpoch != j.PolicyEpoch || CheckBrokerIdentity(p, j, l, c) != nil {
		return ErrDenied
	}
	var revision int64
	var hash string
	err := tx.QueryRowContext(ctx, `SELECT revision,content_hash FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4`, c.ConfigurationID, j.ProjectID, j.Environment, j.FunctionID).Scan(&revision, &hash)
	if err != nil || revision != c.ConfigurationRevision || hash != c.ConfigurationSHA256 {
		return ErrUnavailable
	}
	return nil
}

// WithCapabilityAuthority permits a short native metadata transaction after a
// dedicated signed execution capability has been verified. It exposes no raw
// worker lease token to the runtime, capability or broker callback. Domain/provider
// IO belongs OUTSIDE this callback, after its durable intent initiation commit.
func (s *Store) WithCapabilityAuthority(ctx context.Context, p Peer, raw string, fn func(context.Context, *sql.Tx, Job, Lease, brokercap.Claims) error) error {
	if s == nil || s.DB == nil || fn == nil || missingCustodyCapability(s.BrokerCapabilities) || missingCustodyCapability(s.Cipher) || missingCustodyCapability(s.Qualifications) {
		return ErrUnavailable
	}
	if len(raw) < 1 || len(raw) > brokercap.MaxTokenBytes {
		return ErrDenied
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	ctx = brokercap.WithTransaction(ctx, tx)
	clock, e := now(ctx, tx)
	if e != nil {
		return e
	}
	c, e := s.BrokerCapabilities.Verify(ctx, raw, clock)
	if e != nil || brokercap.Validate(c, clock) != nil {
		return ErrDenied
	}
	if c.WorkerID != p.ID || c.Pool != p.Pool || c.CertificateFingerprint != p.CertificateFingerprint {
		return ErrDenied
	}
	if _, e = peer(ctx, tx, p, false); e != nil {
		return e
	}
	var projectID uuid.UUID
	var env string
	e = tx.QueryRowContext(ctx, `SELECT project_id,environment FROM functions_job_leases WHERE id=$1 AND job_id=$2 AND worker_id=$3 AND generation=$4`, c.LeaseID, c.JobID, p.ID, c.Generation).Scan(&projectID, &env)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrStale
	}
	if e != nil {
		return e
	}
	if projectID != c.ProjectID || env != c.Environment {
		return ErrDenied
	}
	if e = project(ctx, tx, projectID, env); e != nil {
		return e
	}
	if e = (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: projectID, Environment: env}, true); e != nil {
		return ErrUnavailable
	}
	// Only this engine can decrypt its sealed original claim. The capability
	// authenticates the lease selection; resolveTx checks its original token hash
	// internally. The broker never supplies or receives that privileged token.
	original, e := s.resolveTx(ctx, tx, p, c.LeaseID, c.JobID, nil, "")
	if e != nil {
		return e
	}
	if e = capabilityMatches(ctx, tx, p, original.context, c); e != nil {
		return e
	}
	var deadline time.Time
	var open bool
	e = tx.QueryRowContext(ctx, `SELECT least(j.deadline_at,j.lease_expires_at,l.lease_expires_at),l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id WHERE j.id=$1 AND l.id=$2`, c.JobID, c.LeaseID).Scan(&deadline, &open)
	if e != nil || !open || deadline.IsZero() {
		return ErrStale
	}
	if c.ExpiresAt.Before(deadline) {
		deadline = c.ExpiresAt
	}
	bounded, stop := context.WithDeadline(ctx, deadline)
	defer stop()
	if bounded.Err() != nil {
		return ErrStale
	}
	lease := cloneLease(original.context.Lease)
	lease.LeaseToken = ""
	if e = s.withTrigger(bounded, tx, original.context.Job, func(scoped context.Context) error {
		return fn(scoped, tx, cloneJob(original.context.Job), lease, c)
	}); e != nil {
		return e
	}
	clock, e = now(bounded, tx)
	if e != nil {
		return e
	}
	after, e := s.BrokerCapabilities.Verify(bounded, raw, clock)
	if e != nil || brokercap.Validate(after, clock) != nil || after != c {
		return ErrDenied
	}
	current, e := s.resolveTx(bounded, tx, p, c.LeaseID, c.JobID, nil, "")
	if e != nil {
		return e
	}
	if !sameJob(current.context.Job, original.context.Job) {
		return ErrStale
	}
	if e = capabilityMatches(bounded, tx, p, current.context, after); e != nil {
		return e
	}
	if e = tx.QueryRowContext(bounded, `SELECT logs_closed_at IS NULL AND logs_incomplete IS NULL FROM functions_job_leases WHERE id=$1 AND job_id=$2`, c.LeaseID, c.JobID).Scan(&open); e != nil || !open {
		return ErrStale
	}
	if bounded.Err() != nil {
		return ErrStale
	}
	return tx.Commit()
}
