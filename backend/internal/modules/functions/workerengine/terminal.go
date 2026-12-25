package workerengine

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"math"
	"regexp"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

var errorPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

const completionOperation = "internal_worker_finish"

func validateFinish(f Finish) error {
	if !validProof(f.Proof) || !kind(f.Kind) || f.DurationMS < 0 || f.CPUMS < 0 || f.PeakMemoryBytes < 0 || f.ColdStartMS < 0 || f.ColdStartMS > f.DurationMS {
		return ErrInvalid
	}
	if f.Outcome == "succeeded" {
		if f.ErrorCode != "" {
			return ErrInvalid
		}
		switch f.Kind {
		case "build":
			if f.ArtifactID == nil || *f.ArtifactID == uuid.Nil || len(f.Output) > 0 || f.ProtocolValid != nil {
				return ErrInvalid
			}
		case "execution":
			if f.ArtifactID != nil || f.ProtocolValid != nil || fnruntime.ValidateJSON(f.Output, 256<<10) != nil {
				return ErrInvalid
			}
		case "readiness":
			if f.ProtocolValid == nil || !*f.ProtocolValid || f.ArtifactID != nil || len(f.Output) > 0 {
				return ErrInvalid
			}
		}
	} else if f.Outcome != "failed" && f.Outcome != "canceled" && f.Outcome != "timed_out" && f.Outcome != "uncertain" {
		return ErrInvalid
	} else if !errorPattern.MatchString(f.ErrorCode) || f.ArtifactID != nil || len(f.Output) > 0 || f.ProtocolValid != nil {
		return ErrInvalid
	}
	return nil
}

type terminalAuthority struct {
	envelope
	keyID        string
	state        string
	currentEpoch int64
	active       bool
	leaseExpiry  time.Time
}

// terminalTx authenticates physical history without granting effect authority.
// This permits revoked/canceled resources to report verified teardown, never to
// publish success. All row locks use project→function→worker→owner→job/lease.
func (s *Store) terminalTx(ctx context.Context, tx *sql.Tx, p Peer, jobID uuid.UUID, proof Proof, recovery bool) (terminalAuthority, error) {
	var a terminalAuthority
	var projectID, functionID uuid.UUID
	var environment, kind string
	var buildID, executionID, deploymentID, attemptID *uuid.UUID
	err := tx.QueryRowContext(ctx, `SELECT project_id,environment,function_id,kind,build_id,execution_id,deployment_id,attempt_id FROM functions_jobs WHERE id=$1`, jobID).Scan(&projectID, &environment, &functionID, &kind, &buildID, &executionID, &deploymentID, &attemptID)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrStale
	}
	if err != nil {
		return a, err
	}
	var currentEnv string
	var status string
	var archived bool
	err = tx.QueryRowContext(ctx, `SELECT environment::text,status,is_archived FROM projects WHERE id=$1 FOR UPDATE`, projectID).Scan(&currentEnv, &status, &archived)
	if err != nil || currentEnv != environment {
		return a, ErrStale
	}
	var enabled bool
	var functionState string
	err = tx.QueryRowContext(ctx, `SELECT policy_epoch,enabled,state FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, functionID, projectID, environment).Scan(&a.currentEpoch, &enabled, &functionState)
	if err != nil {
		return a, ErrStale
	}
	if !recovery {
		if _, err = peer(ctx, tx, p, true); err != nil {
			return a, err
		}
	} else {
		var fingerprint string
		var pool string
		if err = tx.QueryRowContext(ctx, `SELECT certificate_fingerprint,pool FROM functions_workers WHERE id=$1 FOR SHARE`, p.ID).Scan(&fingerprint, &pool); err != nil || fingerprint != p.CertificateFingerprint || pool != p.Pool {
			return a, ErrDenied
		}
	}
	if p.Pool != kind {
		return a, ErrDenied
	}
	var canceled bool
	var ownerState string
	attemptLive := true
	switch kind {
	case "build":
		err = tx.QueryRowContext(ctx, `SELECT cancel_requested_at IS NOT NULL,state FROM functions_builds WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR UPDATE`, buildID, projectID, environment, functionID).Scan(&canceled, &ownerState)
	case "execution":
		err = tx.QueryRowContext(ctx, `SELECT cancel_requested_at IS NOT NULL,state FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR UPDATE`, executionID, projectID, environment, functionID).Scan(&canceled, &ownerState)
		if err == nil {
			var matching bool
			err = tx.QueryRowContext(ctx, `SELECT worker_id=$2 AND lease_generation=$3,state IN ('leased','running') AND completed_at IS NULL FROM functions_attempts WHERE id=$1 AND execution_id=$4 FOR UPDATE`, attemptID, p.ID, proof.Generation, executionID).Scan(&matching, &attemptLive)
			if err == nil && !matching {
				return a, ErrStale
			}
		}
	case "readiness":
		err = tx.QueryRowContext(ctx, `SELECT cancel_requested_at IS NOT NULL,state FROM functions_deployments WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR UPDATE`, deploymentID, projectID, environment, functionID).Scan(&canceled, &ownerState)
	default:
		return a, ErrStale
	}
	if err != nil {
		return a, ErrStale
	}
	var requestID uuid.UUID
	var tokenHash string
	var sealed []byte
	var generation int64
	var pointer bool
	var deadline time.Time
	var jobState string
	err = tx.QueryRowContext(ctx, `SELECT l.claim_request_id,coalesce(l.claim_reply_key_id,''),l.claim_reply_sealed,l.lease_token_hash,l.generation,l.state,least(l.lease_expires_at,j.lease_expires_at),j.deadline_at,j.state,
 coalesce(j.lease_expires_at IS NOT NULL AND j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation AND j.kind=l.kind AND l.kind=$4 AND l.execution_id IS NOT DISTINCT FROM j.execution_id AND l.execution_attempt_id IS NOT DISTINCT FROM j.attempt_id,false)
 FROM functions_jobs j JOIN functions_job_leases l ON l.job_id=j.id WHERE j.id=$1 AND l.id=$2 AND l.worker_id=$3 FOR UPDATE OF j,l`, jobID, proof.LeaseID, p.ID, kind).Scan(&requestID, &a.keyID, &sealed, &tokenHash, &generation, &a.state, &a.leaseExpiry, &deadline, &jobState, &pointer)
	if err != nil || !pointer || generation != proof.Generation || subtle.ConstantTimeCompare([]byte(tokenHash), []byte(digest([]byte(proof.LeaseToken)))) != 1 {
		return a, ErrStale
	}
	if (a.state == "leased" || a.state == "running") && jobState != "leased" && jobState != "running" {
		return a, ErrStale
	}
	if a.state != "leased" && a.state != "running" {
		// Terminal replay needs the supplied random token and its stored hash,
		// not an expired claim decryption key or retained secret envelope.
		a.Job = Job{ID: jobID, ProjectID: projectID, FunctionID: functionID, Environment: environment, Kind: kind}
		return a, nil
	}
	if (kind == "readiness" && ownerState != "preparing") || (kind != "readiness" && (ownerState != "leased" && ownerState != "running")) || !attemptLive {
		return a, ErrStale
	}
	if s.Cipher == nil {
		return a, ErrUnavailable
	}
	plain, err := s.Cipher.Open(ctx, a.keyID, ClaimBinding{p.ID, requestID, proof.LeaseID}, sealed)
	if err != nil {
		return a, ErrUnavailable
	}
	defer clear(plain)
	decoder := json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	if fnruntime.ValidateJSON(plain, 16<<10) != nil || decoder.Decode(&a.envelope) != nil {
		return a, ErrStale
	}
	canonical, _ := json.Marshal(a.envelope)
	if !bytes.Equal(canonical, plain) || a.Lease.JobID != jobID || a.Lease.LeaseID != proof.LeaseID || a.Lease.Generation != generation || a.Job.ID != jobID || a.Job.ProjectID != projectID || a.Job.FunctionID != functionID || a.Job.Kind != kind || a.Job.Environment != environment || !a.ControlDeadline.Equal(deadline) || !a.Lease.DeadlineAt.Equal(deadline) || a.PolicyEpoch != a.Job.PolicyEpoch || a.Lease.LeaseToken != proof.LeaseToken {
		return a, ErrStale
	}
	if (kind == "build" && (a.Job.BuildID == nil || buildID == nil || *a.Job.BuildID != *buildID || a.Job.ResourceID != *buildID)) || (kind == "execution" && (a.Job.ExecutionID == nil || executionID == nil || *a.Job.ExecutionID != *executionID || a.Job.ResourceID != *executionID || a.Lease.ExecutionAttemptID == nil || attemptID == nil || *a.Lease.ExecutionAttemptID != *attemptID)) || (kind == "readiness" && (a.Job.DeploymentID == nil || deploymentID == nil || *a.Job.DeploymentID != *deploymentID || a.Job.ResourceID != *deploymentID)) {
		return a, ErrStale
	}
	if err = s.hydrateBuildProfile(ctx, tx, &a.Job); err != nil {
		return a, ErrUnavailable
	}
	var deleting bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, projectID).Scan(&deleting); err != nil {
		return a, err
	}
	a.active = !deleting && status == "active" && !archived && functionState != "deleting" && functionState != "deleted" && !canceled && a.currentEpoch == a.PolicyEpoch && (kind != "execution" || (enabled && functionState == "enabled"))
	return a, nil
}

func (s *Store) Complete(ctx context.Context, p Peer, jobID uuid.UUID, f Finish) (out Ack, retErr error) {
	defer func() {
		if retErr != nil {
			out = Ack{}
		}
	}()
	if err := validateFinish(f); err != nil {
		return out, err
	}
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	a, err := s.terminalTx(ctx, tx, p, jobID, f.Proof, false)
	if err != nil {
		return out, err
	}
	if f.Kind != a.Job.Kind {
		return out, ErrStale
	}
	body, _ := json.Marshal(f)
	defer clear(body)
	hash := terminalFingerprint(f.LeaseToken, body)
	var oldHash string
	err = tx.QueryRowContext(ctx, `SELECT request_hash FROM functions_idempotency WHERE project_id=$1 AND operation=$2 AND key=$3 AND expires_at>clock_timestamp()`, a.Job.ProjectID, completionOperation, f.LeaseID).Scan(&oldHash)
	if err == nil {
		if oldHash != hash {
			return out, ErrConflict
		}
		return Ack{true}, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	if a.state != "leased" && a.state != "running" {
		return out, ErrStale
	}
	if err = s.finish(ctx, tx, p, a, f, false); err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,200,'{"accepted":true}',clock_timestamp()+interval '7 days',clock_timestamp(),clock_timestamp())`, a.Job.ProjectID, a.Job.Environment, digest([]byte(p.ID.String())), completionOperation, a.Job.FunctionID, f.LeaseID, hash)
	if err != nil {
		return out, err
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	return Ack{true}, nil
}

func (s *Store) finish(ctx context.Context, tx *sql.Tx, p Peer, a terminalAuthority, f Finish, recovery bool) error {
	return s.finishWith(ctx, tx, p, a, f, recovery, false)
}

// finishUnmetered settles a recovered lease that has no launcher meter (P6):
// only uncertain/WORKER_LOST with zero usage. The allocation comes from the
// engine's own immutable profile (build: canonical; readiness: the retained
// profile; execution: the pinned configuration), never from the authority.
// Only recoverOne calls it, after UnmeteredRecovery proved the case.
func (s *Store) finishUnmetered(ctx context.Context, tx *sql.Tx, p Peer, a terminalAuthority, f Finish) error {
	if f.Kind != a.Job.Kind || f.Outcome != "uncertain" || f.ErrorCode != "WORKER_LOST" || f.DurationMS != 0 || f.CPUMS != 0 || f.PeakMemoryBytes != 0 || f.ColdStartMS != 0 || f.ArtifactID != nil || len(f.Output) != 0 || f.ProtocolValid != nil {
		return ErrUnavailable
	}
	// No launcher log drain can be proven for an unmetered settlement (no
	// guest ran, or none left a stop record), so it never asks for launcher
	// log-EOF evidence and closes the logs as incomplete.
	f.LogsIncomplete = true
	return s.finishWith(ctx, tx, p, a, f, true, true)
}

func (s *Store) unmeteredAllocation(ctx context.Context, tx *sql.Tx, j Job) (Allocation, error) {
	switch j.Kind {
	case "build":
		return Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}, nil
	case "readiness":
		r, e := s.historicalReadiness(ctx, tx, j)
		if e != nil {
			return Allocation{}, ErrUnavailable
		}
		return Allocation{MemoryMiB: int64(r.MemoryMiB), CPUMillis: int64(r.CPUMillis), MaxDurationMS: int64(r.DeadlineSeconds) * 1000}, nil
	case "execution":
		var a Allocation
		var deadline int64
		if e := tx.QueryRowContext(ctx, `SELECT (limits->>'memory_mib')::bigint,(limits->>'cpu_millis')::bigint,(limits->>'deadline_seconds')::bigint FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, j.ConfigurationID, j.ProjectID, j.Environment, j.FunctionID).Scan(&a.MemoryMiB, &a.CPUMillis, &deadline); e != nil {
			return Allocation{}, ErrUnavailable
		}
		a.MaxDurationMS = deadline * 1000
		return a, nil
	}
	return Allocation{}, ErrUnavailable
}

func (s *Store) finishWith(ctx context.Context, tx *sql.Tx, p Peer, a terminalAuthority, f Finish, recovery, unmetered bool) error {
	if unmetered && (!recovery || f.Outcome != "uncertain") {
		return ErrUnavailable
	}
	clock, err := now(ctx, tx)
	if err != nil {
		return err
	}
	if !recovery {
		// Ordinary heartbeat expiry never gains telemetry grace. Only a lease which
		// reached its absolute deadline can report timeout/cancel/uncertainty for5s.
		live := a.leaseExpiry.After(clock) && a.ControlDeadline.After(clock)
		grace := !a.ControlDeadline.After(clock) && clock.Before(a.ControlDeadline.Add(5*time.Second)) && !a.leaseExpiry.Before(a.ControlDeadline) && (f.Outcome == "timed_out" || f.Outcome == "canceled" || f.Outcome == "uncertain")
		if !live && !grace {
			return ErrStale
		}
	}
	if s.Metering == nil || s.Teardown == nil {
		return ErrUnavailable
	}
	f, err = preserveBrokerUncertainty(ctx, tx, a.Job, a.Lease, f)
	if err != nil {
		return err
	}
	if a.Job.Kind == "build" && a.Job.BuildProfile != nil {
		if err = s.historicalBuild(ctx, tx, a.Job); err != nil {
			return ErrUnavailable
		}
	}
	var allocation Allocation
	if unmetered {
		allocation, err = s.unmeteredAllocation(ctx, tx, a.Job)
	} else {
		allocation, err = s.Metering.Verify(ctx, tx, p, cloneJob(a.Job), cloneLease(a.Lease), cloneFinish(f))
	}
	if err != nil {
		return ErrUnavailable
	}
	if allocation.MemoryMiB < 1 || allocation.MemoryMiB > 65536 || allocation.CPUMillis < 1 || allocation.CPUMillis > 64000 || allocation.MaxDurationMS < 1 || allocation.MaxDurationMS > 300000 || f.DurationMS > allocation.MaxDurationMS || f.CPUMS > f.DurationMS*allocation.CPUMillis/1000 || f.PeakMemoryBytes > allocation.MemoryMiB*(1<<20) || f.DurationMS > math.MaxInt64/allocation.MemoryMiB {
		return ErrInvalid
	}
	// Initial canonical build sandbox profile is fixed. A qualifier cannot
	// redefine allocation for accounting by returning an arbitrary smaller value.
	if a.Job.Kind == "build" && (allocation.MemoryMiB != 1024 || allocation.CPUMillis != 1000 || allocation.MaxDurationMS != 300000) {
		return ErrUnavailable
	}
	if a.Job.Kind == "readiness" {
		r, e := s.historicalReadiness(ctx, tx, a.Job)
		if e != nil || allocation.MemoryMiB != int64(r.MemoryMiB) || allocation.CPUMillis != int64(r.CPUMillis) || allocation.MaxDurationMS != int64(r.DeadlineSeconds)*1000 {
			return ErrUnavailable
		}
	}
	if a.Job.Kind == "execution" {
		var memory, cpu, deadline int64
		if err = tx.QueryRowContext(ctx, `SELECT (limits->>'memory_mib')::bigint,(limits->>'cpu_millis')::bigint,(limits->>'deadline_seconds')::bigint FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, a.Job.ConfigurationID, a.Job.ProjectID, a.Job.Environment, a.Job.FunctionID).Scan(&memory, &cpu, &deadline); err != nil || allocation.MemoryMiB != memory || allocation.CPUMillis != cpu || allocation.MaxDurationMS != deadline*1000 {
			return ErrUnavailable
		}
	}
	if !unmetered {
		if err = s.Teardown.Stop(ctx, p, cloneJob(a.Job), cloneLease(a.Lease)); err != nil {
			return ErrUnavailable
		}
	}
	// Quota precedes reservation and successful object insertion/inspection.
	if _, _, err = reservationInfo(ctx, tx, a.Job); err != nil {
		return err
	}
	f, err = preserveBrokerUncertainty(ctx, tx, a.Job, a.Lease, f)
	if err != nil {
		return err
	}
	accounting := SuccessAccounting{}
	if f.Outcome == "succeeded" {
		if recovery || !a.active || !a.ControlDeadline.After(clock) || !a.leaseExpiry.After(clock) || s.Qualifications == nil || s.Successes == nil {
			return ErrUnavailable
		}
		current, err := loadJob(ctx, tx, a.Job.ID)
		if err == nil {
			err = s.attachProfiles(ctx, tx, &current)
		}
		if err != nil || !sameJob(current, a.Job) {
			return ErrStale
		}
		if s.Qualifications.Job(ctx, tx, p, cloneJob(a.Job)) != nil {
			return ErrUnavailable
		}
		accounting, err = s.Successes.Commit(ctx, tx, p, cloneJob(a.Job), cloneLease(a.Lease), cloneFinish(f))
		if err != nil {
			return ErrUnavailable
		}
		if err = validateSuccess(ctx, tx, a.Job, f, accounting); err != nil {
			return err
		}
		if unknown, e := brokerEffectsUnknown(ctx, tx, a.Job, a.Lease); e != nil || unknown {
			return ErrUnavailable
		}
	}
	if err = s.settle(ctx, tx, p, a.Job, a.Lease, f, allocation, accounting); err != nil {
		return err
	}
	// Hook work and row-lock waits cannot extend effect/deadline reporting windows.
	after, err := now(ctx, tx)
	if err != nil {
		return err
	}
	if !recovery && ((f.Outcome == "succeeded" && (!a.ControlDeadline.After(after) || !a.leaseExpiry.After(after))) || (!a.leaseExpiry.After(after) && (!a.leaseExpiry.Equal(a.ControlDeadline) || !after.Before(a.ControlDeadline.Add(5*time.Second)) || f.Outcome == "failed"))) {
		return ErrStale
	}
	return nil
}
func validateSuccess(ctx context.Context, tx *sql.Tx, j Job, f Finish, a SuccessAccounting) error {
	if a.NewStorageBytes != 0 {
		return ErrUnavailable
	}
	var valid bool
	switch j.Kind {
	case "build":
		if a.VersionID == nil || a.ResultObjectID != nil || len(a.StorageObjectIDs) != 1 || f.ArtifactID == nil || a.StorageObjectIDs[0] != *f.ArtifactID {
			return ErrUnavailable
		}
		if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_versions v JOIN functions_objects o ON o.id=v.object_id WHERE v.id=$1 AND v.project_id=$2 AND v.environment=$3 AND v.function_id=$4 AND v.build_id=$5 AND v.runtime_id=$6 AND v.object_id=$7 AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact' AND o.state='verified')`, a.VersionID, j.ProjectID, j.Environment, j.FunctionID, j.BuildID, j.RuntimeID, f.ArtifactID).Scan(&valid) != nil || !valid {
			return ErrUnavailable
		}
	case "execution":
		if a.ResultObjectID == nil || a.VersionID != nil || len(a.StorageObjectIDs) != 1 || a.StorageObjectIDs[0] != *a.ResultObjectID {
			return ErrUnavailable
		}
		if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 AND kind='result' AND state='verified')`, a.ResultObjectID, j.ProjectID, j.Environment).Scan(&valid) != nil || !valid {
			return ErrUnavailable
		}
	case "readiness":
		if a.VersionID != nil || a.ResultObjectID != nil || len(a.StorageObjectIDs) != 0 {
			return ErrUnavailable
		}
	}
	return nil
}

// A high-entropy lease token authenticates terminal replay without retaining
// claim decryption keys or exposing low-entropy result hashes in the database.
func terminalFingerprint(token string, body []byte) string {
	key := sha256.Sum256([]byte("superso.functions.finish-key/1\x00" + token))
	h := hmac.New(sha256.New, key[:])
	h.Write([]byte("superso.functions.finish/1\x00"))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}
