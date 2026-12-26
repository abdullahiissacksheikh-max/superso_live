package custody

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type Logs struct {
	DB      *sql.DB
	Objects *Objects
}

var _ logs.Reader = (*Logs)(nil)
var _ workerlogs.Publisher = (*Logs)(nil)

func (s *Logs) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}

// The engine supplies the resolved immutable binding, then revalidates it before
// commit. Custody independently refuses a closed, expired, reassigned or revoked
// physical lease. No bearer token is persisted in gateway authority.
func (s *Logs) appendAuthority(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope) error {
	if s == nil || s.DB == nil || s.Objects == nil || tx == nil {
		return ErrUnavailable
	}
	j, l := scope.Job, scope.Lease
	if j.Kind != "build" && j.Kind != "execution" || j.ID == uuid.Nil || l.JobID != j.ID || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || l.Kind != j.Kind || l.Generation < 1 {
		return ErrUnavailable
	}
	if e := (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, true); e != nil {
		return e
	}
	var ok bool
	e := tx.QueryRowContext(ctx, `SELECT coalesce(p.status='active' AND NOT p.is_archived AND p.environment::text=j.environment AND NOT EXISTS(SELECT 1 FROM functions_operations o WHERE o.project_id=p.id AND o.kind='internal_project_delete') AND w.state='active' AND w.revoked_at IS NULL AND w.pool=j.kind AND f.policy_epoch=$6 AND f.state NOT IN ('deleting','deleted') AND (j.kind!='execution' OR (f.enabled AND f.state='enabled')) AND l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.kind=j.kind AND l.execution_id IS NOT DISTINCT FROM j.execution_id AND l.execution_attempt_id IS NOT DISTINCT FROM j.attempt_id AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp(),false) FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment AND l.worker_id=j.worker_id AND l.generation=j.generation JOIN functions_workers w ON w.id=l.worker_id JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment JOIN projects p ON p.id=j.project_id WHERE j.id=$1 AND l.id=$2 AND j.project_id=$3 AND j.environment=$4 AND l.generation=$5 AND j.function_id=$7 AND j.kind=$8 AND j.build_id IS NOT DISTINCT FROM $9::uuid AND j.execution_id IS NOT DISTINCT FROM $10::uuid`, j.ID, l.LeaseID, j.ProjectID, j.Environment, l.Generation, j.PolicyEpoch, j.FunctionID, j.Kind, workerlogs.LogBuildID(j), j.ExecutionID).Scan(&ok)
	if e != nil || !ok {
		return ErrUnavailable
	}
	return nil
}
func (s *Logs) PublishLog(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope, raw []byte) (accounting.Object, error) {
	var out accounting.Object
	if len(raw) < 1 || len(raw) > 64<<10 || !utf8.Valid(raw) {
		return out, ErrUnavailable
	}
	if e := s.appendAuthority(ctx, tx, scope); e != nil {
		return out, e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	sha := digest(raw)
	ledger := accounting.Ledger{}
	var id uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='log' AND sha256=$3 FOR UPDATE`, sc.ProjectID, sc.Environment, sha).Scan(&id)
	if e == nil {
		c, e := ledger.Inspect(ctx, tx, sc, id)
		if e != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != int64(len(raw)) || c.Object.SizeBytes != int64(len(raw)) || c.Object.State != "verified" {
			return out, ErrUnavailable
		}
		if e = s.VerifyLog(ctx, tx, scope, c.Object); e != nil {
			return out, e
		}
		return c.Object, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return out, e
	}
	id = uuid.New()
	out = accounting.Object{ID: id, Kind: "log", SHA256: sha, SizeBytes: int64(len(raw)), State: "verified", StorageKey: strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "log", sha, id.String()}, "/")}
	if e = ledger.InsertUncharged(ctx, tx, sc, out); e != nil {
		return accounting.Object{}, e
	}
	if e = s.Objects.put(ctx, tx, objectSpec(sc, out), raw); e != nil {
		return accounting.Object{}, e
	}
	// A new object is not read back through custody here: its row is not yet
	// committed, so the independent observer cannot (and must not) authorize an
	// open of it. Objects.put already verified the gateway-signed receipt for
	// these exact bytes; check the same ledger/authority facts as VerifyLog.
	if e = s.VerifyNewLog(ctx, tx, scope, out); e != nil {
		return accounting.Object{}, e
	}
	return out, nil
}

// VerifyNewLog rechecks the uncharged ledger row and lease after PublishLog
// verified the signed put receipt. It cannot authorize a committed read.
func (s *Logs) VerifyNewLog(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope, obj accounting.Object) error {
	if e := s.appendAuthority(ctx, tx, scope); e != nil {
		return e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, obj.ID)
	if e != nil || c.Object != obj || obj.Kind != "log" || obj.State != "verified" || !c.Bytes.Valid || c.State != "uncharged" || c.Bytes.Int64 != 0 {
		return ErrUnavailable
	}
	return s.appendAuthority(ctx, tx, scope)
}
func (s *Logs) VerifyLog(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope, obj accounting.Object) error {
	if e := s.appendAuthority(ctx, tx, scope); e != nil {
		return e
	}
	sc := accounting.Scope{ProjectID: scope.Job.ProjectID, Environment: scope.Job.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, obj.ID)
	if e != nil || c.Object != obj || obj.Kind != "log" || obj.State != "verified" || !c.Bytes.Valid || !(c.State == "charged" && c.Bytes.Int64 == obj.SizeBytes || c.State == "uncharged" && c.Bytes.Int64 == 0) {
		return ErrUnavailable
	}
	raw, e := s.Objects.open(ctx, tx, objectSpec(sc, obj), 64<<10)
	defer clear(raw)
	if e != nil || !utf8.Valid(raw) {
		return ErrUnavailable
	}
	return s.appendAuthority(ctx, tx, scope)
}

// Read requires the current native owner and exact index/physical ancestry.
// Closed historical leases remain readable; revocation and envelope policy are
// still checked by Gateway.Open. No current worker heartbeat is fabricated.
func (s *Logs) Read(ctx context.Context, tx *sql.Tx, scope logs.Scope, obj accounting.Object) ([]byte, error) {
	if s == nil || s.DB == nil || s.Objects == nil || tx == nil || scope.Principal.DeveloperID == uuid.Nil || scope.Generation < 1 {
		return nil, ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: scope.Principal.ProjectID, Environment: scope.Environment}
	if e := (accounting.Ledger{}).LockScope(ctx, tx, sc, false); e != nil {
		return nil, e
	}
	var ok bool
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projects p JOIN admins a ON a.id=p.developer_id JOIN functions_jobs j ON j.project_id=p.id AND j.environment=p.environment::text JOIN functions_job_leases l ON l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment JOIN functions_workers hw ON hw.id=l.worker_id AND hw.pool=l.kind JOIN functions_log_chunks c ON c.lease_id=l.id AND c.project_id=l.project_id AND c.environment=l.environment WHERE p.id=$1 AND p.developer_id=$2 AND p.environment::text=$3 AND a.status='active' AND j.id=$4 AND j.function_id=$5 AND l.id=$6 AND l.worker_id=$7 AND l.generation=$8 AND l.kind=j.kind AND l.execution_id IS NOT DISTINCT FROM j.execution_id AND ((l.kind!='execution' AND l.execution_attempt_id IS NULL) OR (l.kind='execution' AND EXISTS(SELECT 1 FROM functions_attempts ca WHERE ca.id=l.execution_attempt_id AND ca.project_id=l.project_id AND ca.environment=l.environment AND ca.execution_id=l.execution_id AND ca.worker_id=l.worker_id AND ca.lease_generation=l.generation))) AND c.object_id=$9 AND c.sha256=$10 AND NOT c.truncated AND ((j.kind='build' AND $11='build' AND j.build_id=$12 AND EXISTS(SELECT 1 FROM functions_builds b WHERE b.id=j.build_id AND b.project_id=j.project_id AND b.environment=j.environment AND b.function_id=j.function_id) AND c.build_id=j.build_id AND c.attempt_id IS NULL AND c.deployment_id IS NULL) OR (j.kind='execution' AND $11='execution' AND j.execution_id=$12 AND EXISTS(SELECT 1 FROM functions_executions e WHERE e.id=j.execution_id AND e.project_id=j.project_id AND e.environment=j.environment AND e.function_id=j.function_id) AND c.attempt_id=l.execution_attempt_id AND c.build_id IS NULL AND c.deployment_id IS NULL) OR (j.kind='readiness' AND $11='deployment' AND j.deployment_id=$12 AND EXISTS(SELECT 1 FROM functions_deployments d WHERE d.id=j.deployment_id AND d.project_id=j.project_id AND d.environment=j.environment AND d.function_id=j.function_id) AND c.deployment_id=j.deployment_id AND c.build_id IS NULL AND c.attempt_id IS NULL)))`, sc.ProjectID, scope.Principal.DeveloperID, sc.Environment, scope.JobID, scope.FunctionID, scope.LeaseID, scope.WorkerID, scope.Generation, obj.ID, obj.SHA256, scope.Kind, scope.ResourceID).Scan(&ok)
	if e != nil || !ok {
		return nil, ErrUnavailable
	}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, obj.ID)
	if e != nil || c.Object != obj || obj.Kind != "log" || obj.State != "verified" || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != obj.SizeBytes {
		return nil, ErrUnavailable
	}
	raw, e := s.Objects.open(ctx, tx, objectSpec(sc, obj), 64<<10)
	if e != nil || !utf8.Valid(raw) {
		clear(raw)
		return nil, ErrUnavailable
	}
	return raw, nil
}

// VerifyRetainedLog runs after the lease was fenced by terminal settlement.
// It does not grant append authority or rely on a still-live lease heartbeat.
func (s *Logs) VerifyRetainedLog(ctx context.Context, tx *sql.Tx, b workerlogs.FlushBinding, obj accounting.Object) error {
	if s == nil || s.DB == nil || s.Objects == nil || tx == nil || obj.Kind != "log" || obj.State != "verified" || b.Generation < 1 {
		return ErrUnavailable
	}
	var ok bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM functions_job_leases l JOIN functions_log_chunks c
 ON (c.lease_id,c.project_id,c.environment)=(l.id,l.project_id,l.environment)
 JOIN functions_jobs j ON (j.id,j.project_id,j.environment)=(l.job_id,l.project_id,l.environment)
 WHERE l.id=$1 AND l.job_id=$2 AND l.project_id=$3 AND l.environment=$4
 AND l.worker_id=$5 AND l.generation=$6 AND l.kind=$7 AND j.kind=l.kind
 AND l.state IN ('leased','running') AND c.object_id=$8 AND c.sha256=$9 AND NOT c.truncated
 AND c.attempt_id IS NOT DISTINCT FROM l.execution_attempt_id
 AND c.build_id IS NOT DISTINCT FROM j.build_id AND c.deployment_id IS NULL)`,
		b.LeaseID, b.JobID, b.ProjectID, b.Environment, b.WorkerID, b.Generation, b.Kind, obj.ID, obj.SHA256).Scan(&ok)
	if err != nil || !ok {
		return ErrUnavailable
	}
	scope := accounting.Scope{ProjectID: b.ProjectID, Environment: b.Environment}
	c, err := (accounting.Ledger{}).Inspect(ctx, tx, scope, obj.ID)
	if err != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != obj.SizeBytes ||
		c.Object.ID != obj.ID || c.Object.Kind != "log" || c.Object.State != "verified" || c.Object.SizeBytes != obj.SizeBytes || c.Object.SHA256 != obj.SHA256 || c.Object.StorageKey != obj.StorageKey {
		return ErrUnavailable
	}
	raw, err := s.Objects.open(ctx, tx, objectSpec(scope, c.Object), 64<<10)
	defer clear(raw)
	if err != nil || !utf8.Valid(raw) {
		return ErrUnavailable
	}
	return nil
}
