package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
)

// OwnerRetry requests a new owner execution, never a resend or impersonation of
// the original application actor. Its explicit acknowledgement is mandatory.
type OwnerRetry struct {
	FunctionID, ExecutionID, IdempotencyKey uuid.UUID
	AcknowledgeDuplicateRisk                bool
}
type retrySource struct {
	deployment, input uuid.UUID
	state             string
	terminal          sql.NullTime
	attempts          int
	deadline          time.Time
}

func retryHash(req OwnerRetry) string {
	b, _ := json.Marshal(struct {
		Function, Source uuid.UUID
		Acknowledge      bool
	}{req.FunctionID, req.ExecutionID, req.AcknowledgeDuplicateRisk})
	return digest(b)
}
func (s *Store) retryScope(ctx context.Context, tx *sql.Tx, p Principal, req OwnerRetry) (retrySource, error) {
	var source retrySource
	if !owner(p) {
		return source, ErrDenied
	}
	if err := s.inputScope(ctx, tx, p, req.FunctionID); err != nil {
		return source, err
	}
	err := tx.QueryRowContext(ctx, `SELECT deployment_id,input_object_id,state,terminal_at,attempt_count,deadline_at FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR UPDATE`, req.ExecutionID, p.ProjectID, p.Environment, req.FunctionID).Scan(&source.deployment, &source.input, &source.state, &source.terminal, &source.attempts, &source.deadline)
	if errors.Is(err, sql.ErrNoRows) {
		return source, ErrNotFound
	}
	if err != nil {
		return source, ErrUnavailable
	}
	var bound bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_deployments d JOIN functions_configurations c ON c.id=d.configuration_id AND c.project_id=d.project_id AND c.environment=d.environment AND c.function_id=d.function_id WHERE d.id=$1 AND d.project_id=$2 AND d.environment=$3 AND d.function_id=$4)`, source.deployment, p.ProjectID, p.Environment, req.FunctionID).Scan(&bound) != nil || !bound {
		return source, ErrUnavailable
	}
	return source, nil
}
func retryCache(ctx context.Context, tx *sql.Tx, p Principal, req OwnerRetry, source retrySource) (*Accepted, error) {
	if _, err := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M38' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, p.Environment, actor(p), req.IdempotencyKey); err != nil {
		return nil, err
	}
	var fid uuid.UUID
	var hash string
	var raw []byte
	var status int
	err := tx.QueryRowContext(ctx, `SELECT function_id,request_hash,response_status,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M38' AND key=$4 AND expires_at>clock_timestamp()`, p.ProjectID, p.Environment, actor(p), req.IdempotencyKey).Scan(&fid, &hash, &status, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if fid != req.FunctionID || hash != retryHash(req) {
		return nil, ErrConflict
	}
	var a Accepted
	if status != 202 || exactInputJSON(raw, &a, []string{"kind", "execution"}) != nil || decodeAcceptedCache(raw, &a) != nil || !acceptedFor(a, p, req.FunctionID) || a.Execution.ID == req.ExecutionID {
		return nil, ErrUnavailable
	}
	var bound bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 AND deployment_id=$5 AND input_object_id=$6 AND retry_of=$7 AND actor_type='owner' AND actor_key_id IS NULL AND subject_id IS NULL AND created_at=$8 AND deadline_at=$9)`, a.Execution.ID, p.ProjectID, p.Environment, req.FunctionID, a.Execution.DeploymentID, source.input, req.ExecutionID, a.Execution.CreatedAt, a.Execution.DeadlineAt).Scan(&bound)
	if err != nil || !bound {
		return nil, ErrUnavailable
	}
	return &a, nil
}
func retryEligible(ctx context.Context, tx *sql.Tx, p Principal, req OwnerRetry, s retrySource) error {
	switch s.state {
	case "failed", "timed_out", "canceled", "dead_letter":
	default:
		return ErrConflict
	}
	clock, err := nowInput(ctx, tx)
	if err != nil {
		return err
	}
	if !s.terminal.Valid || s.terminal.Time.After(clock) || !s.terminal.Time.Add(7*24*time.Hour).After(clock) {
		return ErrConflict
	}
	var budget []byte
	var charged int64
	var settled bool
	err = tx.QueryRowContext(ctx, `SELECT budget,charged_storage_bytes,settled_at IS NOT NULL AND settled_at<=clock_timestamp() AND expires_at=$4 FROM functions_reservations WHERE execution_id=$1 AND project_id=$2 AND environment=$3 AND kind='execution' FOR UPDATE`, req.ExecutionID, p.ProjectID, p.Environment, s.deadline).Scan(&budget, &charged, &settled)
	if err != nil || !settled {
		return ErrConflict
	}
	known, err := checkedReservation(ctx, tx, req.ExecutionID, budget)
	if err != nil || charged < 0 || charged > known.StorageBytes {
		return ErrUnavailable
	}
	var physical, pristine bool
	err = tx.QueryRowContext(ctx, `SELECT
 e.attempt_count>0 AND (SELECT count(*) FROM functions_attempts a WHERE a.execution_id=e.id)=e.attempt_count AND (SELECT count(*) FROM functions_job_leases l WHERE l.execution_id=e.id OR l.job_id IN (SELECT id FROM functions_jobs WHERE execution_id=e.id))=e.attempt_count
 AND (SELECT count(*) FROM functions_jobs j WHERE j.execution_id=e.id)=1 AND EXISTS(SELECT 1 FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.worker_id=j.worker_id AND l.generation=j.generation AND l.execution_attempt_id=j.attempt_id AND l.execution_id=e.id WHERE j.execution_id=e.id AND j.project_id=e.project_id AND j.environment=e.environment AND j.function_id=e.function_id AND j.kind='execution' AND j.state='terminal' AND j.deadline_at=e.deadline_at AND j.attempt_count=e.attempt_count AND j.generation=e.attempt_count AND l.state=CASE WHEN e.state='dead_letter' THEN 'uncertain' ELSE e.state END)
 AND NOT EXISTS(SELECT 1 FROM functions_job_leases l LEFT JOIN functions_attempts a ON a.id=l.execution_attempt_id WHERE (l.execution_id=e.id OR l.job_id IN (SELECT id FROM functions_jobs WHERE execution_id=e.id)) AND NOT coalesce(l.execution_id=e.id AND EXISTS(SELECT 1 FROM functions_jobs hj WHERE hj.id=l.job_id AND hj.execution_id=e.id AND hj.project_id=e.project_id AND hj.environment=e.environment AND hj.function_id=e.function_id AND hj.kind='execution') AND l.project_id=e.project_id AND l.environment=e.environment AND l.kind='execution' AND l.state IN ('succeeded','failed','canceled','timed_out','uncertain') AND l.finished_at IS NOT NULL AND l.finished_at>=l.leased_at AND l.finished_at<=e.terminal_at AND l.logs_closed_at IS NOT NULL AND l.logs_incomplete IS NOT NULL AND a.execution_id=e.id AND a.project_id=e.project_id AND a.environment=e.environment AND a.worker_id=l.worker_id AND a.lease_generation=l.generation AND a.state=l.state AND a.completed_at IS NOT NULL AND a.completed_at<=e.terminal_at AND l.duration_ms>=0 AND l.cold_start_ms>=0 AND l.cpu_ms>=0 AND l.memory_mib_ms>=0 AND l.usage_rollup_meters=jsonb_build_object('duration_ms',l.duration_ms,'cold_start_ms',l.cold_start_ms,'cpu_ms',l.cpu_ms,'memory_mib_ms',l.memory_mib_ms),false)),
 e.state IN ('canceled','timed_out') AND e.attempt_count=0 AND e.result_object_id IS NULL AND (SELECT count(*) FROM functions_jobs WHERE execution_id=e.id)=1 AND NOT EXISTS(SELECT 1 FROM functions_attempts WHERE execution_id=e.id) AND NOT EXISTS(SELECT 1 FROM functions_job_leases WHERE execution_id=e.id OR job_id IN (SELECT id FROM functions_jobs WHERE execution_id=e.id)) AND EXISTS(SELECT 1 FROM functions_jobs j WHERE j.execution_id=e.id AND j.project_id=e.project_id AND j.environment=e.environment AND j.function_id=e.function_id AND j.kind='execution' AND j.state='terminal' AND j.generation=0 AND j.attempt_count=0 AND j.worker_id IS NULL AND j.lease_id IS NULL AND j.attempt_id IS NULL AND j.deadline_at=e.deadline_at)
 FROM functions_executions e WHERE e.id=$1`, req.ExecutionID).Scan(&physical, &pristine)
	if err != nil || !physical && !(pristine && charged == 0) {
		return ErrConflict
	}
	return nil
}
func retryInput(ctx context.Context, tx *sql.Tx, p Principal, id uuid.UUID) (accounting.Charge, error) {
	c, err := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, id)
	if err != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.Kind != "input" || c.Object.State != "verified" || c.Object.SizeBytes < 1 || c.Object.SizeBytes > 256<<10 {
		return c, ErrUnavailable
	}
	return c, nil
}
func (s *Store) retryAttempt(ctx context.Context, p Principal, req OwnerRetry) (*Accepted, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	source, err := s.retryScope(ctx, tx, p, req)
	if err != nil {
		return nil, err
	}
	cached, err := retryCache(ctx, tx, p, req, source)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return cached, tx.Commit()
	}
	if err = retryEligible(ctx, tx, p, req, source); err != nil {
		return nil, err
	}
	a, err := deployment(ctx, tx, p, req.FunctionID)
	if err != nil {
		return nil, err
	}
	if err = invocationPolicy(ctx, tx, p, a.Configuration.InvocationPolicy); err != nil {
		return nil, err
	}
	budget, err := expectedReservation(a.Configuration.Limits, a.Configuration.RetryPolicy)
	if err != nil {
		return nil, err
	}
	if err = inputCapacity(ctx, tx, p, budget.StorageBytes, 0); err != nil {
		return nil, err
	}
	if _, err = retryInput(ctx, tx, p, source.input); err != nil {
		return nil, err
	}
	if err = inputAttempts(ctx, tx, p, req.FunctionID, a.Configuration.InvocationPolicy.MaxPerMinute); err != nil {
		return nil, err
	}
	return nil, tx.Commit()
}

// RetryOwner returns a new durable accepted handle. Cipher verification consumes
// only retained charged input under the new owner's scope; it never publishes
// another plaintext/cipher input or resumes the original execution.
func (s *Store) RetryOwner(ctx context.Context, p Principal, req OwnerRetry) (out Accepted, retErr error) {
	defer func() {
		if retErr != nil {
			out = Accepted{}
		}
	}()
	if req.FunctionID == uuid.Nil || req.ExecutionID == uuid.Nil || req.IdempotencyKey == uuid.Nil || !req.AcknowledgeDuplicateRisk {
		return out, ErrInvalid
	}
	if !owner(p) {
		return out, ErrDenied
	}
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cached, err := s.retryAttempt(ctx, p, req)
	if err != nil {
		return out, err
	}
	if cached != nil {
		return *cached, nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1398097486,1793)`); err != nil {
		return out, err
	}
	source, err := s.retryScope(ctx, tx, p, req)
	if err != nil {
		return out, err
	}
	cached, err = retryCache(ctx, tx, p, req, source)
	if err != nil {
		return out, err
	}
	if cached != nil {
		return *cached, tx.Commit()
	}
	if err = retryEligible(ctx, tx, p, req, source); err != nil {
		return out, err
	}
	a, budget, err := s.admissionChecks(ctx, tx, p, req.FunctionID, 0)
	if err != nil {
		return out, err
	}
	before, err := retryInput(ctx, tx, p, source.input)
	if err != nil {
		return out, err
	}
	quota, err := retryQuotaSnapshot(ctx, tx, p)
	if err != nil {
		return out, err
	}
	verified, err := s.InputPublisher.VerifyInputAtKey(ctx, tx, InputScope{p, req.FunctionID}, source.input, "")
	if err != nil || !validDigest(verified.RequestFingerprint) || int64(verified.PlaintextBytes) != before.Object.SizeBytes {
		return out, ErrUnavailable
	}
	after, err := retryInput(ctx, tx, p, source.input)
	if err != nil || !reflect.DeepEqual(before, after) {
		return out, ErrUnavailable
	}
	currentQuota, err := retryQuotaSnapshot(ctx, tx, p)
	if err != nil || !reflect.DeepEqual(quota, currentQuota) {
		return out, ErrUnavailable
	}
	currentSource, err := s.retryScope(ctx, tx, p, req)
	if err != nil || currentSource != source {
		return out, ErrUnavailable
	}
	if err = retryEligible(ctx, tx, p, req, currentSource); err != nil {
		return out, err
	}
	fresh, err := deployment(ctx, tx, p, req.FunctionID)
	if err != nil {
		return out, err
	}
	fresh.DeadlineAt = a.DeadlineAt
	if !reflect.DeepEqual(a, fresh) || s.Authority.Qualify(ctx, tx, p, fresh) != nil {
		return out, ErrUnavailable
	}
	clock, err := nowInput(ctx, tx)
	if err != nil || !a.DeadlineAt.After(clock) {
		return out, ErrUnavailable
	}
	out, err = insertAdmissionFor(ctx, tx, p, Admission{FunctionID: req.FunctionID, InputObjectID: source.input, IdempotencyKey: req.IdempotencyKey, Mode: "async"}, a, budget, retryHash(req), "", "M38")
	if err != nil {
		return out, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE functions_executions SET retry_of=$2 WHERE id=$1 AND retry_of IS NULL`, out.Execution.ID, req.ExecutionID); err != nil {
		return out, err
	}
	return out, tx.Commit()
}

// Retained-input verification is read-only in the native logical ledger.
func retryQuotaSnapshot(ctx context.Context, tx *sql.Tx, p Principal) ([]byte, error) {
	var raw []byte
	err := tx.QueryRowContext(ctx, `SELECT jsonb_build_object('storage',storage_bytes,'reserved',reserved_storage_bytes,'queued',queued,'running',running,'max_queue',max_queue,'max_concurrency',max_concurrency,'max_storage',max_storage_bytes,'revision',revision,'environment',environment,'policy',policy) FROM functions_quotas WHERE project_id=$1 FOR UPDATE`, p.ProjectID).Scan(&raw)
	if err != nil {
		return nil, ErrUnavailable
	}
	return raw, nil
}
