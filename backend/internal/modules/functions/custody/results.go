package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Results handles execution results only. Assembly must dispatch build/readiness
// success to their qualified adapters. It supplies no stop, meter or log flush.
// Commit publishes in the engine's existing transaction; the engine then charges
// its pinned reservation and commits the fenced terminal state atomically. Actual
// physical orphan holds survive SQL rollback for qualified reconciliation.
type Results struct {
	DB      *sql.DB
	Objects *Objects
}

var _ application.ResultReader = (*Results)(nil)
var _ workerengine.Successes = (*Results)(nil)

func (s *Results) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}

type resultRow struct {
	state    string
	object   uuid.NullUUID
	terminal sql.NullTime
}

func (r resultRow) expiry() time.Time { return r.terminal.Time.UTC().Add(7 * 24 * time.Hour) }
func (s *Results) readAuthority(ctx context.Context, tx *sql.Tx, p execution.Principal, e execution.Execution, op string) (resultRow, error) {
	var r resultRow
	if p.ProjectID == uuid.Nil || (p.Environment != "development" && p.Environment != "production") || e.ID == uuid.Nil || e.ProjectID != p.ProjectID || e.Environment != p.Environment || e.FunctionID == uuid.Nil || e.DeploymentID == uuid.Nil {
		return r, execution.ErrDenied
	}
	operation := "status"
	if op == "A01" {
		operation = "invoke-status"
	} else if op != "A03" {
		return r, execution.ErrDenied
	}
	var active bool
	if err := tx.QueryRowContext(ctx, `SELECT status='active' AND NOT is_archived FROM projects WHERE id=$1 AND environment::text=$2 FOR UPDATE`, p.ProjectID, p.Environment).Scan(&active); err != nil {
		return r, execution.ErrDenied
	}
	if p.OwnerID == uuid.Nil && !active {
		return r, execution.ErrDenied
	}
	if err := (nativeauth.Authority{}).Authorize(ctx, tx, p, operation); err != nil {
		return r, err
	}
	var actor string
	var key uuid.NullUUID
	var subject sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT e.state,e.result_object_id,e.terminal_at,e.actor_type,e.actor_key_id,e.subject_id FROM functions_executions e JOIN functions_functions f ON f.id=e.function_id AND f.project_id=e.project_id AND f.environment=e.environment JOIN functions_deployments d ON d.id=e.deployment_id AND d.function_id=e.function_id AND d.project_id=e.project_id AND d.environment=e.environment WHERE e.id=$1 AND e.project_id=$2 AND e.environment=$3 AND e.function_id=$4 AND e.deployment_id=$5 AND f.state NOT IN ('deleting','deleted') FOR SHARE OF e,f,d`, e.ID, p.ProjectID, p.Environment, e.FunctionID, e.DeploymentID).Scan(&r.state, &r.object, &r.terminal, &actor, &key, &subject)
	if errors.Is(err, sql.ErrNoRows) {
		return r, execution.ErrNotFound
	}
	if err != nil {
		return r, application.ErrUnavailable
	}
	if p.OwnerID == uuid.Nil && (actor != "application" || !key.Valid || key.UUID != p.KeyID || subject.String != p.SubjectID || subject.Valid != (p.SubjectID != "")) {
		return r, execution.ErrNotFound
	}
	switch r.state {
	case "queued", "leased", "running", "retry_wait":
		return r, application.ErrPending
	case "succeeded", "failed", "timed_out", "canceled", "dead_letter":
	default:
		return r, application.ErrUnavailable
	}
	now, err := clock(ctx, tx)
	if err != nil || !r.terminal.Valid || r.terminal.Time.After(now) {
		return r, application.ErrUnavailable
	}
	if !r.expiry().After(now) {
		return r, application.ErrExpired
	}
	if err := resultPhysicalAncestry(ctx, tx, e); err != nil {
		return r, err
	}
	return r, nil
}

// Terminal success/failure must resolve the actual last physical attempt. Only
// known-unstarted cancellation/timeout can have no lease or attempt history.
func resultPhysicalAncestry(ctx context.Context, tx *sql.Tx, e execution.Execution) error {
	var physical, unstarted bool
	err := tx.QueryRowContext(ctx, `SELECT
 (SELECT count(*)=1 FROM functions_jobs WHERE execution_id=e.id AND kind='execution') AND EXISTS(
 SELECT 1 FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.worker_id=j.worker_id AND l.generation=j.generation AND l.execution_id=e.id AND l.execution_attempt_id=j.attempt_id AND l.project_id=e.project_id AND l.environment=e.environment
 JOIN functions_attempts a ON a.id=l.execution_attempt_id AND a.execution_id=e.id AND a.worker_id=l.worker_id AND a.lease_generation=l.generation AND a.project_id=e.project_id AND a.environment=e.environment
 JOIN functions_deployments d ON d.id=e.deployment_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id
 JOIN functions_configurations c ON c.id=d.configuration_id AND c.project_id=e.project_id AND c.environment=e.environment AND c.function_id=e.function_id
 JOIN functions_versions v ON v.id=d.version_id AND v.project_id=e.project_id AND v.environment=e.environment AND v.function_id=e.function_id
 JOIN functions_reservations rs ON rs.execution_id=e.id AND rs.project_id=e.project_id AND rs.environment=e.environment AND rs.kind='execution' AND rs.expires_at=e.deadline_at AND rs.settled_at IS NOT NULL
 WHERE j.execution_id=e.id AND j.project_id=e.project_id AND j.environment=e.environment AND j.function_id=e.function_id AND j.kind='execution' AND j.deadline_at=e.deadline_at AND j.state='terminal' AND l.kind='execution' AND l.state=CASE WHEN e.state='dead_letter' THEN 'uncertain' ELSE e.state END AND a.state=l.state AND a.number=e.attempt_count AND j.attempt_count=e.attempt_count AND l.finished_at IS NOT NULL AND l.finished_at>=l.leased_at AND l.finished_at<=e.terminal_at AND a.completed_at IS NOT NULL AND a.completed_at>=a.created_at AND a.completed_at<=e.terminal_at
 AND NOT EXISTS(SELECT 1 FROM functions_job_leases live WHERE live.execution_id=e.id AND live.state IN ('leased','running'))),
 e.state IN ('canceled','timed_out') AND (SELECT count(*)=1 FROM functions_jobs WHERE execution_id=e.id) AND e.attempt_count=0 AND e.result_object_id IS NULL AND NOT EXISTS(SELECT 1 FROM functions_attempts a WHERE a.execution_id=e.id) AND NOT EXISTS(SELECT 1 FROM functions_job_leases l WHERE l.execution_id=e.id OR l.job_id IN (SELECT id FROM functions_jobs WHERE execution_id=e.id)) AND (SELECT count(*)=1 FROM functions_jobs j WHERE j.execution_id=e.id AND j.project_id=e.project_id AND j.environment=e.environment AND j.function_id=e.function_id AND j.kind='execution' AND j.state='terminal' AND j.generation=0 AND j.attempt_count=0 AND j.attempt_id IS NULL AND j.lease_id IS NULL AND j.worker_id IS NULL) AND EXISTS(SELECT 1 FROM functions_reservations rs WHERE rs.execution_id=e.id AND rs.project_id=e.project_id AND rs.environment=e.environment AND rs.kind='execution' AND rs.settled_at IS NOT NULL AND rs.charged_storage_bytes=0)
 FROM functions_executions e WHERE e.id=$1`, e.ID).Scan(&physical, &unstarted)
	if err != nil || (!physical && !unstarted) {
		return application.ErrUnavailable
	}
	return nil
}
func safeResultError(state string) *application.ResultError {
	switch state {
	case "failed":
		return &application.ResultError{Code: "USER_ERROR", Message: "Function execution failed"}
	case "timed_out":
		return &application.ResultError{Code: "EXECUTION_TIMED_OUT", Message: "Function execution timed out"}
	case "canceled":
		return &application.ResultError{Code: "EXECUTION_CANCELED", Message: "Function execution was canceled"}
	case "dead_letter":
		return &application.ResultError{Code: "UNCERTAIN_EFFECTS", Message: "Function execution could not be safely completed"}
	}
	return nil
}
func (s *Results) Read(ctx context.Context, p execution.Principal, e execution.Execution, op string) (application.Result, error) {
	var out application.Result
	if s == nil || s.DB == nil || s.Objects == nil || absent(s.Objects.Gateway) {
		return out, application.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, application.ErrUnavailable
	}
	defer tx.Rollback()
	r, err := s.readAuthority(ctx, tx, p, e, op)
	if err != nil {
		return out, err
	}
	out = application.Result{ExecutionID: e.ID, State: r.state, ExpiresAt: r.expiry()}
	if r.state == "succeeded" {
		if !r.object.Valid {
			return application.Result{}, application.ErrUnavailable
		}
		sc := accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}
		c, err := (accounting.Ledger{}).Inspect(ctx, tx, sc, r.object.UUID)
		if err != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.State != "verified" || c.Object.Kind != "result" || c.Object.ManifestSHA256 != nil || c.Object.SigningKeyID != nil || c.Object.StorageKey != resultStorageKey(sc, c.Object.SHA256, c.Object.ID) {
			return application.Result{}, application.ErrUnavailable
		}
		raw, err := s.Objects.open(ctx, tx, objectSpec(sc, c.Object), 256<<10)
		if err != nil {
			return application.Result{}, application.ErrUnavailable
		}
		defer clear(raw)
		b, err := canonical(raw)
		if err != nil {
			return application.Result{}, application.ErrUnavailable
		}
		defer clear(b)
		current, err := (accounting.Ledger{}).Inspect(ctx, tx, sc, r.object.UUID)
		if err != nil || !unchangedResultCharge(c, current) {
			return application.Result{}, application.ErrUnavailable
		}
		out.Output = append(json.RawMessage(nil), b...)
	} else {
		if r.object.Valid {
			return application.Result{}, application.ErrUnavailable
		}
		out.Error = safeResultError(r.state)
	}
	after, err := s.readAuthority(ctx, tx, p, e, op)
	if err != nil {
		clear(out.Output)
		return application.Result{}, err
	}
	if after != r {
		clear(out.Output)
		return application.Result{}, application.ErrUnavailable
	}
	if err = tx.Commit(); err != nil {
		clear(out.Output)
		return application.Result{}, application.ErrUnavailable
	}
	return out, nil
}

// A gateway policy can use CurrentAccess's transaction. Recheck exact logical
// metadata after IO as well as the receipt: even same-transaction metadata drift
// cannot substitute the authenticated object or manufacture a charge.
func unchangedResultCharge(a, b accounting.Charge) bool {
	return a.Object.ManifestSHA256 == nil && a.Object.SigningKeyID == nil && b.Object.ManifestSHA256 == nil && b.Object.SigningKeyID == nil && a.Object == b.Object && a.State == b.State && a.Bytes == b.Bytes && a.Origin == b.Origin && a.Reference == b.Reference && a.ChargedAt.Valid == b.ChargedAt.Valid && a.ChargedAt.Time.Equal(b.ChargedAt.Time) && a.ReleasedAt.Valid == b.ReleasedAt.Valid && a.ReleasedAt.Time.Equal(b.ReleasedAt.Time) && a.ReleaseEvidence == b.ReleaseEvidence
}
func resultStorageKey(sc accounting.Scope, sha string, id uuid.UUID) string {
	return strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "result", sha, id.String()}, "/")
}

func (s *Results) successAuthority(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) error {
	if s == nil || s.DB == nil || s.Objects == nil || absent(s.Objects.Gateway) || tx == nil || j.Kind != "execution" || p.Pool != "execution" || j.ExecutionID == nil || j.DeploymentID == nil || j.ConfigurationID == nil || j.VersionID == nil || j.ArtifactID == nil || j.RuntimeID == uuid.Nil || l.ExecutionAttemptID == nil || j.ResourceID != *j.ExecutionID || l.JobID != j.ID || l.Kind != j.Kind || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || l.Generation < 1 || len(l.LeaseToken) < 32 || len(l.LeaseToken) > 256 || f.LeaseID != l.LeaseID || f.Generation != l.Generation || f.LeaseToken != l.LeaseToken || f.Kind != "execution" || f.Outcome != "succeeded" || f.ArtifactID != nil || f.ProtocolValid != nil || f.ErrorCode != "" {
		return ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
	if err := (accounting.Ledger{}).LockScope(ctx, tx, sc, true); err != nil {
		return ErrUnavailable
	}
	var ok bool
	err := tx.QueryRowContext(ctx, `SELECT coalesce(w.state='active' AND w.revoked_at IS NULL AND w.pool='execution' AND w.certificate_fingerprint=$6 AND fn.policy_epoch=$7 AND fn.enabled AND fn.state='enabled' AND e.state IN ('leased','running') AND e.cancel_requested_at IS NULL AND e.result_object_id IS NULL AND e.terminal_at IS NULL AND e.deployment_id=$8 AND d.configuration_id=$9 AND d.version_id=$16 AND v.runtime_id=$17 AND v.object_id=$18 AND e.deadline_at=j.deadline_at AND j.deadline_at=$10 AND e.function_id=j.function_id AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.kind=j.kind AND l.execution_id=e.id AND l.execution_attempt_id=j.attempt_id AND l.execution_attempt_id=$11 AND a.execution_id=e.id AND a.worker_id=w.id AND a.lease_generation=l.generation AND a.state IN ('leased','running') AND l.lease_token_hash=$12 AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp(),false) FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment AND l.worker_id=j.worker_id AND l.generation=j.generation JOIN functions_workers w ON w.id=l.worker_id JOIN functions_functions fn ON fn.id=j.function_id AND fn.project_id=j.project_id AND fn.environment=j.environment JOIN functions_executions e ON e.id=j.execution_id AND e.project_id=j.project_id AND e.environment=j.environment JOIN functions_deployments d ON d.id=e.deployment_id AND d.function_id=e.function_id AND d.project_id=e.project_id AND d.environment=e.environment JOIN functions_configurations c ON c.id=d.configuration_id AND c.function_id=e.function_id AND c.project_id=e.project_id AND c.environment=e.environment JOIN functions_versions v ON v.id=d.version_id AND v.function_id=e.function_id AND v.project_id=e.project_id AND v.environment=e.environment JOIN functions_attempts a ON a.id=l.execution_attempt_id AND a.project_id=j.project_id AND a.environment=j.environment WHERE j.id=$1 AND l.id=$2 AND j.project_id=$3 AND j.environment=$4 AND l.generation=$5 AND l.worker_id=$13 AND j.kind='execution' AND j.function_id=$14 AND e.id=$15 FOR SHARE OF w,fn,e,d,c,v,a,j,l`, j.ID, l.LeaseID, j.ProjectID, j.Environment, l.Generation, p.CertificateFingerprint, j.PolicyEpoch, j.DeploymentID, j.ConfigurationID, j.DeadlineAt, l.ExecutionAttemptID, digest([]byte(l.LeaseToken)), p.ID, j.FunctionID, j.ExecutionID, j.VersionID, j.RuntimeID, j.ArtifactID).Scan(&ok)
	if err != nil || !ok {
		return ErrUnavailable
	}
	var actor string
	var key uuid.NullUUID
	var subject sql.NullString
	if tx.QueryRowContext(ctx, `SELECT actor_type,actor_key_id,subject_id FROM functions_executions WHERE id=$1`, j.ExecutionID).Scan(&actor, &key, &subject) != nil || actor != j.ActorType || key.Valid != (j.ActorKeyID != nil) || key.Valid && key.UUID != *j.ActorKeyID || subject.Valid != (j.SubjectID != nil) || subject.Valid && subject.String != *j.SubjectID {
		return ErrUnavailable
	}
	if actor != "owner" && actor != "application" {
		return ErrUnavailable
	}
	if actor == "application" {
		if !key.Valid {
			return ErrUnavailable
		}
		if err = (nativeauth.Authority{}).Authorize(ctx, tx, execution.Principal{ProjectID: j.ProjectID, Environment: j.Environment, KeyID: key.UUID, SubjectID: subject.String}, "invoke-status"); err != nil {
			return ErrUnavailable
		}
	} else if actor == "owner" {
		var active bool
		if tx.QueryRowContext(ctx, `SELECT a.status='active' FROM projects p JOIN admins a ON a.id=p.developer_id WHERE p.id=$1 FOR SHARE OF a`, j.ProjectID).Scan(&active) != nil || !active {
			return ErrUnavailable
		}
	}
	return nil
}
func (s *Results) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	var out workerengine.SuccessAccounting
	if err := s.successAuthority(ctx, tx, p, j, l, f); err != nil {
		return out, err
	}
	raw, err := canonical(f.Output)
	if err != nil {
		return out, ErrUnavailable
	}
	defer clear(raw)
	sc := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
	ledger := accounting.Ledger{}
	var id uuid.UUID
	var obj accounting.Object
	var expected accounting.Charge
	fresh := false
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='result' AND sha256=$3 FOR UPDATE`, j.ProjectID, j.Environment, digest(raw)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		// The read-back below enforced 1..256 KiB for every object; a new one
		// is not read back, so enforce the same bound before any cipher IO.
		if len(raw) < 1 || len(raw) > 256<<10 {
			return out, ErrUnavailable
		}
		fresh = true
		id = uuid.New()
		obj = accounting.Object{ID: id, Kind: "result", SHA256: digest(raw), StorageKey: resultStorageKey(sc, digest(raw), id), SizeBytes: int64(len(raw)), State: "verified"}
		if err = ledger.InsertUncharged(ctx, tx, sc, obj); err != nil {
			return out, ErrUnavailable
		}
		expected, err = ledger.Inspect(ctx, tx, sc, id)
		if err != nil {
			return out, ErrUnavailable
		}
		if err = s.Objects.put(ctx, tx, objectSpec(sc, obj), raw); err != nil {
			return out, ErrUnavailable
		}
	} else if err != nil {
		return out, ErrUnavailable
	} else {
		c, err := ledger.Inspect(ctx, tx, sc, id)
		if err != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != int64(len(raw)) || c.Object.SizeBytes != int64(len(raw)) || c.Object.State != "verified" || c.Object.StorageKey != resultStorageKey(sc, c.Object.SHA256, id) {
			return out, ErrUnavailable
		}
		obj = c.Object
		expected = c
	}
	// A new object is not read back through custody inside its creating,
	// uncommitted transaction: the independent observer authorizes an open
	// only for a committed object. Objects.put already verified the
	// gateway-signed receipt for exactly these canonical bytes (size and
	// SHA-256 bound to the spec); the ledger re-check and the second
	// successAuthority below are unchanged. Deduplicated (committed) objects
	// are still opened and compared.
	if !fresh {
		verified, err := s.Objects.open(ctx, tx, objectSpec(sc, obj), 256<<10)
		if err != nil {
			return out, ErrUnavailable
		}
		defer clear(verified)
		if digest(verified) != digest(raw) {
			return out, ErrUnavailable
		}
	} else if obj.SHA256 != digest(raw) || obj.SizeBytes != int64(len(raw)) {
		return out, ErrUnavailable
	}
	current, err := ledger.Inspect(ctx, tx, sc, id)
	if err != nil || !unchangedResultCharge(expected, current) {
		return out, ErrUnavailable
	}
	if err = s.successAuthority(ctx, tx, p, j, l, f); err != nil {
		return out, err
	}
	return workerengine.SuccessAccounting{StorageObjectIDs: []uuid.UUID{id}, ResultObjectID: &id}, nil
}
