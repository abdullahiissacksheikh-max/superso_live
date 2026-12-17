package workerengine

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"sort"
	"time"
)

var errCandidateDeferred = errors.New("worker candidate deferred")

type deferredCandidate struct {
	job     uuid.UUID
	durable bool
}

func (d deferredCandidate) Error() string { return errCandidateDeferred.Error() }
func (d deferredCandidate) Unwrap() error { return errCandidateDeferred }

// Claim bounds semantic eligibility work and releases all candidate locks before
// inspecting another project. Deferral never executes or retries a function.
func (s *Store) Claim(ctx context.Context, p Peer, req ClaimRequest) (*Lease, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	skipped := []uuid.UUID{}
	for i := 0; i < 8; i++ {
		lease, err := s.claimOne(ctx, p, req, skipped)
		var deferred deferredCandidate
		if !errors.As(err, &deferred) {
			return lease, err
		}
		if !deferred.durable {
			if err = s.deferFresh(ctx, p, deferred.job); err != nil {
				return nil, err
			}
		}
		skipped = append(skipped, deferred.job)
	}
	return nil, nil
}
func deferCandidate(ctx context.Context, tx *sql.Tx, job uuid.UUID) (*Lease, error) {
	result, err := tx.ExecContext(ctx, `UPDATE functions_jobs SET available_at=greatest(available_at,least(deadline_at,clock_timestamp()+interval '30 seconds')),updated_at=clock_timestamp() WHERE id=$1 AND state IN ('queued','retry_wait')`, job)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrStale
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) SELECT project_id,environment,'functions-scheduler','system','job.claim_deferred',id,$2,'failed',jsonb_build_object('reason','QUALIFICATION_UNAVAILABLE','pool',kind) FROM functions_jobs WHERE id=$1`, job, uuid.New())
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return nil, deferredCandidate{job: job, durable: true}
}
func (s *Store) claimOne(ctx context.Context, p Peer, req ClaimRequest, skipped []uuid.UUID) (out *Lease, retErr error) {
	defer func() {
		if retErr != nil {
			out = nil
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if !kind(req.Pool) || req.Pool != p.Pool || req.ClaimRequestID == uuid.Nil || len(req.RuntimeIDs) < 1 || len(req.RuntimeIDs) > 20 {
		return nil, ErrInvalid
	}
	req.RuntimeIDs = append([]string{}, req.RuntimeIDs...)
	sort.Strings(req.RuntimeIDs)
	for i, key := range req.RuntimeIDs {
		if !runtimePattern.MatchString(key) || i > 0 && key == req.RuntimeIDs[i-1] {
			return nil, ErrInvalid
		}
	}
	if s == nil || s.DB == nil {
		return nil, ErrUnavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err = peer(ctx, tx, p, false); err != nil {
		return nil, err
	}
	if s.Cipher == nil || s.Qualifications == nil || s.Assignments == nil || s.PoolSlots[p.Pool] < 1 || s.PoolSlots[p.Pool] > 1024 {
		return nil, ErrUnavailable
	}
	if err = s.Qualifications.Peer(ctx, tx, p, req.RuntimeIDs); err != nil {
		return nil, ErrUnavailable
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1398097486,$1)`, poolOrdinal(p.Pool)); err != nil {
		return nil, err
	}
	canonical, _ := json.Marshal(req)
	hash := digest(canonical)
	var existing uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_job_leases WHERE worker_id=$1 AND claim_request_id=$2`, p.ID, req.ClaimRequestID).Scan(&existing)
	if err == nil {
		lease, err := s.replay(ctx, tx, p, existing, hash)
		if err != nil {
			return nil, err
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return &lease, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	var running int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_job_leases WHERE kind=$1 AND state IN ('leased','running')`, p.Pool).Scan(&running); err != nil {
		return nil, err
	}
	if running >= s.PoolSlots[p.Pool] {
		return nil, tx.Commit()
	}
	var projectID uuid.UUID
	var environment string
	var jobID uuid.UUID
	// Project-first SKIP LOCKED selection skips blocked tenants instead of repeatedly
	// inspecting a fixed first page. Last physical lease implements initial equal
	// weight round-robin; earliest eligible job wins within the chosen project.
	err = tx.QueryRowContext(ctx, `SELECT p.id,p.environment::text,candidate.id FROM projects p
 JOIN LATERAL(SELECT j.id,j.created_at FROM functions_jobs j JOIN functions_functions f ON f.id=j.function_id
 LEFT JOIN functions_builds b ON b.id=j.build_id LEFT JOIN functions_executions e ON e.id=j.execution_id
 LEFT JOIN functions_deployments d ON d.id=coalesce(j.deployment_id,e.deployment_id)
 LEFT JOIN functions_versions v ON v.id=d.version_id JOIN functions_runtimes r ON r.id=coalesce(b.runtime_id,v.runtime_id)
 WHERE j.project_id=p.id AND j.environment=p.environment::text AND j.kind=$1 AND j.state IN ('queued','retry_wait')
 AND NOT(j.id=ANY($3::uuid[])) AND j.available_at<=clock_timestamp() AND j.deadline_at>clock_timestamp() AND r.status='qualified' AND r.runtime_key=ANY($2::text[])
 AND f.state NOT IN ('deleting','deleted') AND ($1!='execution' OR (f.enabled AND f.state='enabled' AND e.cancel_requested_at IS NULL AND e.state IN ('queued','retry_wait')))
 AND ($1!='build' OR (b.cancel_requested_at IS NULL AND b.state IN ('queued','retry_wait')))
 AND ($1!='readiness' OR (d.cancel_requested_at IS NULL AND d.state='preparing')) ORDER BY j.created_at,j.id LIMIT 1)candidate ON true
 LEFT JOIN LATERAL(SELECT greatest(
 (SELECT l.leased_at FROM functions_job_leases l WHERE l.project_id=p.id AND l.kind=$1 ORDER BY l.leased_at DESC LIMIT 1),
 (SELECT a.created_at FROM functions_audit a WHERE a.project_id=p.id AND a.action='job.claim_deferred' AND a.actor_type='system' AND a.metadata->>'pool'=$1 ORDER BY a.created_at DESC LIMIT 1)
 )AS last_lease)history ON true
 LEFT JOIN functions_quotas q ON q.project_id=p.id
 WHERE p.status='active' AND NOT p.is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=p.id AND kind='internal_project_delete') AND (($1='execution' AND q.running<q.max_concurrency AND q.queued>0)
 OR ($1!='execution' AND (SELECT count(*) FROM functions_job_leases l WHERE l.project_id=p.id AND l.kind=$1 AND l.state IN ('leased','running'))<1))
 ORDER BY history.last_lease NULLS FIRST,candidate.created_at,p.id FOR UPDATE OF p SKIP LOCKED LIMIT 1`, p.Pool, req.RuntimeIDs, skipped).Scan(&projectID, &environment, &jobID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, tx.Commit()
	}
	if err != nil {
		return nil, err
	}
	job, err := loadJob(ctx, tx, jobID)
	if err == nil {
		err = s.attachProfiles(ctx, tx, &job)
	}
	if err != nil {
		if errors.Is(err, ErrStale) || errors.Is(err, ErrDenied) || errors.Is(err, ErrUnavailable) {
			return deferCandidate(ctx, tx, jobID)
		}
		return nil, err
	}
	caps, err := peer(ctx, tx, p, true)
	if err != nil {
		return nil, err
	}
	job.WorkerCapabilities = caps
	if job.ProjectID != projectID || job.Environment != environment || job.Kind != p.Pool {
		return nil, ErrStale
	}
	if _, err = reservationBytes(ctx, tx, job); err != nil {
		if errors.Is(err, ErrUnavailable) {
			return deferCandidate(ctx, tx, jobID)
		}
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `SAVEPOINT worker_candidate_qualification`); err != nil {
		return nil, err
	}
	qualificationCtx, qualificationCancel := context.WithTimeout(ctx, 250*time.Millisecond)
	err = s.Qualifications.Job(qualificationCtx, tx, p, cloneJob(job))
	if err == nil && job.Kind == "execution" && job.ActorType == "trigger" {
		err = s.verifyTrigger(qualificationCtx, tx, job)
	}
	if err == nil {
		err = qualificationCtx.Err()
	}
	qualificationCancel()
	if err != nil {
		// The parent request retains time to undo any failed verification query
		// and durably defer the candidate. No detached background work is used.
		if _, rollbackErr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT worker_candidate_qualification`); rollbackErr != nil {
			return nil, deferredCandidate{job: jobID}
		}
		if _, releaseErr := tx.ExecContext(ctx, `RELEASE SAVEPOINT worker_candidate_qualification`); releaseErr != nil {
			return nil, deferredCandidate{job: jobID}
		}
		return deferCandidate(ctx, tx, jobID)
	}
	if _, err = tx.ExecContext(ctx, `RELEASE SAVEPOINT worker_candidate_qualification`); err != nil {
		return nil, err
	}
	var generation int64
	var attempts int
	err = tx.QueryRowContext(ctx, `SELECT generation,attempt_count FROM functions_jobs WHERE id=$1 AND state IN ('queued','retry_wait') AND available_at<=clock_timestamp() AND deadline_at>clock_timestamp() FOR UPDATE`, jobID).Scan(&generation, &attempts)
	if err != nil {
		return nil, ErrStale
	}
	if generation < 0 || generation == int64(^uint64(0)>>1) || attempts < 0 || attempts >= 3 {
		return nil, ErrUnavailable
	}
	generation++
	clock, err := now(ctx, tx)
	if err != nil {
		return nil, err
	}
	if !job.DeadlineAt.After(clock) {
		return nil, ErrStale
	}
	expires := clock.Add(15 * time.Second)
	if job.DeadlineAt.Before(expires) {
		expires = job.DeadlineAt
	}
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	clear(raw)
	lease := Lease{JobID: job.ID, LeaseID: uuid.New(), Kind: job.Kind, ProjectID: job.ProjectID, Environment: job.Environment, FunctionID: job.FunctionID, ResourceID: job.ResourceID, Generation: generation, LeaseToken: token, ExpiresAt: expires, DeadlineAt: job.DeadlineAt, SourceID: job.SourceID, ArtifactID: job.ArtifactID}
	if job.Kind == "execution" {
		result, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET running=running+1,queued=queued-1,updated_at=clock_timestamp() WHERE project_id=$1 AND running<max_concurrency AND queued>0`, job.ProjectID)
		if err != nil {
			return nil, err
		}
		n, err := result.RowsAffected()
		if err != nil || n != 1 {
			return nil, ErrQuota
		}
		var number int
		err = tx.QueryRowContext(ctx, `SELECT attempt_count+1 FROM functions_executions WHERE id=$1`, job.ExecutionID).Scan(&number)
		if err != nil || number < 1 || number > 3 {
			return nil, ErrUnavailable
		}
		attemptID := uuid.New()
		lease.ExecutionAttemptID = &attemptID
		_, err = tx.ExecContext(ctx, `INSERT INTO functions_attempts(id,project_id,environment,execution_id,number,worker_id,lease_generation,state,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,'leased',clock_timestamp(),clock_timestamp())`, attemptID, job.ProjectID, job.Environment, job.ExecutionID, number, p.ID, generation)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_executions SET state='leased',attempt_count=$2,updated_at=clock_timestamp() WHERE id=$1`, job.ExecutionID, number)
		if err != nil {
			return nil, err
		}
	} else if job.Kind == "build" {
		if _, err = tx.ExecContext(ctx, `UPDATE functions_builds SET state='leased',updated_at=clock_timestamp() WHERE id=$1`, job.BuildID); err != nil {
			return nil, err
		}
	}
	context := envelope{Lease: lease, Job: job, PolicyEpoch: job.PolicyEpoch, RuntimeKey: job.RuntimeKey, RequestHash: hash, ControlDeadline: job.DeadlineAt}
	encoded, err := json.Marshal(context)
	if err != nil {
		return nil, err
	}
	defer clear(encoded)
	// Every replay consumer decodes at most16KiB. Enforce this at the native
	// boundary even if an injected cipher accepts a larger plaintext envelope.
	if len(encoded) == 0 || len(encoded) > 16<<10 {
		return nil, ErrUnavailable
	}
	keyID, sealed, err := s.Cipher.Seal(ctx, ClaimBinding{p.ID, req.ClaimRequestID, lease.LeaseID}, encoded)
	if err != nil || keyID == "" || len(keyID) > 128 || len(sealed) == 0 {
		return nil, ErrUnavailable
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_job_leases(id,project_id,environment,job_id,worker_id,generation,kind,execution_id,execution_attempt_id,claim_request_id,lease_token_hash,claim_reply_sealed,claim_reply_key_id,claim_reply_expires_at,lease_expires_at,leased_at,state) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$14,$15,'leased')`, lease.LeaseID, job.ProjectID, job.Environment, job.ID, p.ID, generation, job.Kind, job.ExecutionID, lease.ExecutionAttemptID, req.ClaimRequestID, digest([]byte(token)), sealed, keyID, expires, clock)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_jobs SET state='leased',generation=$2,worker_id=$3,lease_id=$4,attempt_id=$5,lease_expires_at=$6,attempt_count=attempt_count+1,updated_at=clock_timestamp() WHERE id=$1`, job.ID, generation, p.ID, lease.LeaseID, lease.ExecutionAttemptID, expires)
	if err != nil {
		return nil, err
	}
	var valid bool
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()<$1`, expires).Scan(&valid); err != nil {
		return nil, err
	}
	if !valid {
		return nil, ErrStale
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &lease, nil
}

// A canceled SQL verification can render its transaction unusable. The fresh
// transaction records a logical scheduling turn before another candidate is
// inspected, preserving fairness without inventing execution/lease history.
func (s *Store) deferFresh(ctx context.Context, p Peer, jobID uuid.UUID) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = peer(ctx, tx, p, false); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1398097486,$1)`, poolOrdinal(p.Pool)); err != nil {
		return err
	}
	var projectID uuid.UUID
	var env, jobKind, state string
	if err = tx.QueryRowContext(ctx, `SELECT project_id,environment,kind,state FROM functions_jobs WHERE id=$1`, jobID).Scan(&projectID, &env, &jobKind, &state); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	if jobKind != p.Pool {
		return ErrStale
	}
	if state != "queued" && state != "retry_wait" {
		return nil
	}
	if err = project(ctx, tx, projectID, env); errors.Is(err, ErrStale) {
		return nil
	} else if err != nil {
		return err
	}
	if _, err = peer(ctx, tx, p, true); err != nil {
		return err
	}
	_, err = deferCandidate(ctx, tx, jobID)
	if errors.Is(err, errCandidateDeferred) || errors.Is(err, ErrStale) {
		return nil
	}
	return err
}
