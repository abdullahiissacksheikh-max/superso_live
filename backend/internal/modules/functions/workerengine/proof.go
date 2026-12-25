package workerengine

import (
	"bytes"
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

type resolved struct {
	context envelope
	keyID   string
}

func sameJob(a, b Job) bool {
	a.WorkerCapabilities = nil
	b.WorkerCapabilities = nil
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return bytes.Equal(left, right)
}
func validProof(proof Proof) bool {
	return proof.LeaseID != uuid.Nil && proof.Generation > 0 && len(proof.LeaseToken) >= 32 && len(proof.LeaseToken) <= 256
}

func (s *Store) resolveTx(ctx context.Context, tx *sql.Tx, p Peer, leaseID, jobID uuid.UUID, proof *Proof, replayHash string) (resolved, error) {
	var out resolved
	if _, err := peer(ctx, tx, p, false); err != nil {
		return out, err
	}
	var projectID uuid.UUID
	var environment string
	var actualJob uuid.UUID
	err := tx.QueryRowContext(ctx, `SELECT project_id,environment,job_id FROM functions_job_leases WHERE id=$1 AND worker_id=$2`, leaseID, p.ID).Scan(&projectID, &environment, &actualJob)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrStale
	}
	if err != nil {
		return out, err
	}
	if jobID != uuid.Nil && jobID != actualJob {
		return out, ErrStale
	}
	if err = project(ctx, tx, projectID, environment); err != nil {
		return out, err
	}
	current, err := loadJob(ctx, tx, actualJob)
	if err == nil {
		err = s.attachProfiles(ctx, tx, &current)
	}
	if err != nil {
		return out, err
	}
	caps, err := peer(ctx, tx, p, true)
	if err != nil {
		return out, err
	}
	current.WorkerCapabilities = caps
	if current.Kind != p.Pool {
		return out, ErrDenied
	}
	var requestID uuid.UUID
	var keyID, storedHash string
	var sealed []byte
	var replayUntil time.Time
	var generation int64
	var valid bool
	err = tx.QueryRowContext(ctx, `SELECT l.claim_request_id,l.claim_reply_key_id,l.claim_reply_sealed,l.claim_reply_expires_at,l.generation,l.lease_token_hash,
 coalesce(j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation AND j.kind=l.kind AND l.kind=$3
 AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND j.lease_expires_at>clock_timestamp()
 AND l.lease_expires_at>clock_timestamp() AND j.deadline_at>clock_timestamp(),false)
 FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE l.id=$1 AND l.worker_id=$2 FOR UPDATE OF l,j`, leaseID, p.ID, p.Pool).Scan(&requestID, &keyID, &sealed, &replayUntil, &generation, &storedHash, &valid)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !valid {
		return out, ErrStale
	}
	if err != nil {
		return out, ErrUnavailable
	}
	if proof != nil {
		if proof.Generation != generation || subtle.ConstantTimeCompare([]byte(storedHash), []byte(digest([]byte(proof.LeaseToken)))) != 1 {
			return out, ErrStale
		}
	}
	if replayHash != "" {
		clock, err := now(ctx, tx)
		if err != nil {
			return out, err
		}
		if !replayUntil.After(clock) {
			return out, ErrStale
		}
	}
	if s.Cipher == nil || s.Qualifications == nil {
		return out, ErrUnavailable
	}
	plain, err := s.Cipher.Open(ctx, keyID, ClaimBinding{p.ID, requestID, leaseID}, sealed)
	if err != nil {
		return out, ErrUnavailable
	}
	defer clear(plain)
	if fnruntime.ValidateJSON(plain, 16<<10) != nil {
		return out, ErrStale
	}
	decoder := json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&out.context) != nil {
		return out, ErrStale
	}
	canonical, _ := json.Marshal(out.context)
	if !bytes.Equal(plain, canonical) {
		return out, ErrStale
	}
	if err = s.hydrateBuildProfile(ctx, tx, &out.context.Job); err != nil {
		return out, ErrUnavailable
	}
	original := out.context
	if original.Lease.LeaseID != leaseID || original.Lease.JobID != actualJob || original.Lease.Generation != generation || original.PolicyEpoch != current.PolicyEpoch || original.RuntimeKey != current.RuntimeKey || !sameJob(original.Job, current) || !original.Lease.DeadlineAt.Equal(current.DeadlineAt) || !original.ControlDeadline.Equal(current.DeadlineAt) {
		return out, ErrStale
	}
	if subtle.ConstantTimeCompare([]byte(digest([]byte(original.Lease.LeaseToken))), []byte(storedHash)) != 1 {
		return out, ErrStale
	}
	if replayHash != "" && replayHash != original.RequestHash {
		return out, ErrConflict
	}
	if err = s.Qualifications.Peer(ctx, tx, p, []string{original.RuntimeKey}); err != nil {
		return out, ErrUnavailable
	}
	if err = s.Qualifications.Job(ctx, tx, p, cloneJob(original.Job)); err != nil {
		return out, ErrUnavailable
	}
	clock, err := now(ctx, tx)
	if err != nil {
		return out, err
	}
	if !original.ControlDeadline.After(clock) {
		return out, ErrStale
	}
	out.keyID = keyID
	return out, nil
}
func (s *Store) replay(ctx context.Context, tx *sql.Tx, p Peer, lease uuid.UUID, hash string) (Lease, error) {
	out, err := s.resolveTx(ctx, tx, p, lease, uuid.Nil, nil, hash)
	return out.context.Lease, err
}
func (s *Store) resolve(ctx context.Context, p Peer, job uuid.UUID, proof Proof) (resolved, error) {
	var out resolved
	if !validProof(proof) {
		return out, ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	out, err = s.resolveTx(ctx, tx, p, proof.LeaseID, job, &proof, "")
	if err != nil {
		return resolved{}, err
	}
	return out, tx.Commit()
}
func identity(p Peer, e envelope) persistence.LeaseIdentity {
	return persistence.LeaseIdentity{ProjectID: e.Lease.ProjectID, FunctionID: e.Lease.FunctionID, JobID: e.Lease.JobID, LeaseID: e.Lease.LeaseID, WorkerID: p.ID, Environment: e.Lease.Environment, Kind: e.Lease.Kind, CertificateFingerprint: p.CertificateFingerprint, Generation: e.Lease.Generation, PolicyEpoch: e.PolicyEpoch}
}
func (s *Store) Heartbeat(ctx context.Context, p Peer, job uuid.UUID, req HeartbeatRequest) (orchestration.LeaseStatus, error) {
	if s == nil || s.DB == nil {
		return orchestration.LeaseStatus{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 11*time.Second)
	defer cancel()
	if req.Phase != "leased" && req.Phase != "running" {
		return orchestration.LeaseStatus{}, ErrInvalid
	}
	out, err := s.resolve(ctx, p, job, req.Proof)
	if err != nil {
		return orchestration.LeaseStatus{}, err
	}
	status, err := (&orchestration.Scheduler{DB: s.DB}).Heartbeat(ctx, identity(p, out.context), []byte(req.LeaseToken), req.Phase)
	if errors.Is(err, persistence.ErrLeaseLost) {
		return status, ErrStale
	}
	return status, err
}
func (s *Store) WithAuthority(ctx context.Context, p Peer, job uuid.UUID, proof Proof, callback func(context.Context, *sql.Tx, Job, Lease) error) error {
	if s == nil || s.DB == nil {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 11*time.Second)
	defer cancel()
	resolved, err := s.resolve(ctx, p, job, proof)
	if err != nil {
		return err
	}
	err = persistence.New(s.DB).WithLease(ctx, identity(p, resolved.context), []byte(proof.LeaseToken), func(tx *sql.Tx) error {
		if resolved.context.Job.Kind == "readiness" || resolved.context.Job.Kind == "build" {
			current, err := loadJob(ctx, tx, resolved.context.Job.ID)
			if err == nil {
				err = s.attachProfiles(ctx, tx, &current)
			}
			if err != nil || !sameJob(current, resolved.context.Job) {
				return ErrUnavailable
			}
		}
		if err := s.Qualifications.Job(ctx, tx, p, cloneJob(resolved.context.Job)); err != nil {
			return ErrUnavailable
		}
		return callback(ctx, tx, cloneJob(resolved.context.Job), cloneLease(resolved.context.Lease))
	})
	if errors.Is(err, persistence.ErrLeaseLost) {
		return ErrStale
	}
	return err
}
func (s *Store) Assignment(ctx context.Context, p Peer, job uuid.UUID, proof Proof) (out Assignment, retErr error) {
	defer func() {
		if retErr != nil {
			clear(out.Input)
			out = Assignment{}
		}
	}()
	if s == nil || s.DB == nil || missingCustodyCapability(s.Assignments) {
		return out, ErrUnavailable
	}
	err := s.withAssignmentAuthority(ctx, p, job, proof, func(bounded context.Context, tx *sql.Tx, j Job, lease Lease) error {
		if j.Kind == "execution" && j.ActorType != "owner" && j.ActorType != "application" && !TriggerAssignment(bounded, tx, j) {
			return ErrDenied
		}
		var err error
		out, err = s.Assignments.Resolve(bounded, tx, p, cloneJob(j))
		if err != nil {
			return ErrUnavailable
		}
		if out.JobID != j.ID || out.Kind != j.Kind || out.Runtime.ID != j.RuntimeKey || out.Context.ProjectID != j.ProjectID || out.Context.FunctionID != j.FunctionID || out.Context.Environment != j.Environment || !validDigest(out.ManifestSHA256) {
			return ErrUnavailable
		}
		wantRuntime, _ := json.Marshal(j.Runtime)
		gotRuntime, _ := json.Marshal(out.Runtime)
		if !bytes.Equal(wantRuntime, gotRuntime) {
			return ErrUnavailable
		}
		if j.Kind != "build" {
			if out.Configuration == nil || j.ConfigurationID == nil || out.Configuration.ID != *j.ConfigurationID || out.Configuration.ProjectID != j.ProjectID || out.Configuration.FunctionID != j.FunctionID || out.Configuration.Environment != j.Environment || !equalUUID(out.Context.DeploymentID, j.DeploymentID) {
				return ErrUnavailable
			}
		}
		if j.Kind == "build" {
			if out.Context.DeploymentID != nil || out.Configuration != nil || len(out.Input) > 0 || out.Context.ExecutionID != nil || out.Context.ExecutionAttemptID != nil || out.Context.SubjectID != nil {
				return ErrUnavailable
			}
		}
		if j.Kind == "readiness" {
			if j.ReadinessProfile == nil {
				return ErrUnavailable
			}
			r := j.ReadinessProfile.Candidate.Resources
			if out.Configuration == nil || out.Configuration.Limits.MemoryMiB != r.MemoryMiB || out.Configuration.Limits.CPUMillis != r.CPUMillis || out.Configuration.Limits.DeadlineSeconds != r.DeadlineSeconds || out.Configuration.Limits.TmpMiB != r.TmpMiB || out.ManifestSHA256 != j.ReadinessProfile.Candidate.ManifestSHA256 || (len(out.Input) > 0 && !bytes.Equal(bytes.TrimSpace(out.Input), []byte("null"))) {
				return ErrUnavailable
			}
			if readinessConfiguration(bounded, tx, j, out.Configuration) != nil {
				return ErrUnavailable
			}
			out.PhysicalResources = &r
			if out.Configuration == nil || len(out.Configuration.Secrets) > 0 || len(out.Configuration.Grants) > 0 || out.Context.SubjectID != nil || out.Context.ExecutionID != nil || out.Context.ExecutionAttemptID != nil {
				return ErrUnavailable
			}
			// A probe has no secret/grant authority. Preserve canonical required
			// arrays even when a qualified provider uses nil empty slices.
			configuration := *out.Configuration
			configuration.Secrets = []management.SecretBinding{}
			configuration.Grants = []management.Grant{}
			out.Configuration = &configuration
		}
		if j.Kind == "execution" {
			if !equalString(out.Context.SubjectID, j.SubjectID) || out.Configuration == nil || out.Configuration.ID != *j.ConfigurationID || out.Context.ExecutionID == nil || *out.Context.ExecutionID != *j.ExecutionID || out.Context.ExecutionAttemptID == nil || lease.ExecutionAttemptID == nil || *out.Context.ExecutionAttemptID != *lease.ExecutionAttemptID || fnruntime.ValidateJSON(out.Input, 256<<10) != nil {
				return ErrUnavailable
			}
		}
		if !ValidAssignmentFrame(out) {
			return ErrUnavailable
		}
		return nil
	})
	return out, err
}

var _ Service = (*Store)(nil)

func equalUUID(a, b *uuid.UUID) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
func equalString(a, b *string) bool  { return a == nil && b == nil || a != nil && b != nil && *a == *b }
