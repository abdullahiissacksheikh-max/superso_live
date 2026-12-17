package custody

import (
	"context"
	"database/sql"
	"reflect"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Assigned serves only the original source/artifact resolved by the native
// engine. Request paths cannot select an object ID or another tenant's bytes.
type Assigned struct {
	DB      *sql.DB
	Objects *Objects
}

func (s *Assigned) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}

func assignedLive(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
	if l.LeaseID == uuid.Nil || l.Generation < 1 || len(l.LeaseToken) < 32 || len(l.LeaseToken) > 256 {
		return ErrUnavailable
	}
	var ok bool
	e := tx.QueryRowContext(ctx, `SELECT coalesce(p.status='active' AND NOT p.is_archived AND p.environment::text=j.environment AND NOT EXISTS(SELECT 1 FROM functions_operations op WHERE op.project_id=p.id AND op.kind='internal_project_delete') AND f.policy_epoch=$6 AND f.state NOT IN ('deleting','deleted') AND (j.kind!='execution' OR (f.enabled AND f.state='enabled')) AND w.state='active' AND w.revoked_at IS NULL AND w.pool=j.kind AND r.status='qualified' AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL AND l.kind=j.kind AND l.execution_id IS NOT DISTINCT FROM j.execution_id AND l.execution_attempt_id IS NOT DISTINCT FROM j.attempt_id AND l.lease_token_hash=$7 AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp() AND (b.id IS NULL OR (b.cancel_requested_at IS NULL AND b.state IN ('leased','running') AND b.deadline_at>clock_timestamp())) AND (e.id IS NULL OR (e.cancel_requested_at IS NULL AND e.state IN ('leased','running') AND e.deadline_at>clock_timestamp())) AND (j.kind!='readiness' OR (d.cancel_requested_at IS NULL AND d.state='preparing')),false)
 FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment AND l.worker_id=j.worker_id AND l.generation=j.generation JOIN projects p ON p.id=j.project_id JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment JOIN functions_workers w ON w.id=l.worker_id JOIN functions_runtimes r ON r.id=$8 LEFT JOIN functions_builds b ON b.id=j.build_id LEFT JOIN functions_executions e ON e.id=j.execution_id LEFT JOIN functions_deployments d ON d.id=coalesce(j.deployment_id,e.deployment_id)
 WHERE j.id=$1 AND l.id=$2 AND j.project_id=$3 AND j.environment=$4 AND j.function_id=$5 AND l.generation=$9`, j.ID, l.LeaseID, j.ProjectID, j.Environment, j.FunctionID, j.PolicyEpoch, digest([]byte(l.LeaseToken)), j.RuntimeID, l.Generation).Scan(&ok)
	if e != nil || !ok {
		return ErrUnavailable
	}
	return nil
}
func (s *Assigned) object(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, kind string) (accounting.Charge, error) {
	var out accounting.Charge
	if s == nil || s.DB == nil || s.Objects == nil || tx == nil || j.ID == uuid.Nil || l.JobID != j.ID || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.Kind != j.Kind || l.ResourceID != j.ResourceID {
		return out, ErrUnavailable
	}
	if e := assignedLive(ctx, tx, j, l); e != nil {
		return out, e
	}
	var id uuid.UUID
	var ok bool
	var e error
	switch kind {
	case "source":
		if j.Kind != "build" || j.BuildID == nil || j.SourceID == nil || j.SourceObjectID == nil {
			return out, ErrUnavailable
		}
		e = tx.QueryRowContext(ctx, `SELECT s.object_id,s.state='validated' AND b.source_id=s.id AND b.runtime_id=$6 FROM functions_sources s JOIN functions_builds b ON b.source_id=s.id AND b.project_id=s.project_id AND b.environment=s.environment AND b.function_id=s.function_id WHERE b.id=$1 AND s.id=$2 AND s.project_id=$3 AND s.environment=$4 AND s.function_id=$5`, j.BuildID, j.SourceID, j.ProjectID, j.Environment, j.FunctionID, j.RuntimeID).Scan(&id, &ok)
		if e != nil || !ok || id != *j.SourceObjectID {
			return out, ErrUnavailable
		}
	case "artifact":
		if j.Kind != "execution" && j.Kind != "readiness" || j.DeploymentID == nil || j.VersionID == nil || j.ArtifactID == nil {
			return out, ErrUnavailable
		}
		e = tx.QueryRowContext(ctx, `SELECT v.object_id,v.runtime_id=$6 AND d.version_id=v.id FROM functions_deployments d JOIN functions_versions v ON v.id=d.version_id AND v.project_id=d.project_id AND v.environment=d.environment AND v.function_id=d.function_id WHERE d.id=$1 AND v.id=$2 AND d.project_id=$3 AND d.environment=$4 AND d.function_id=$5`, j.DeploymentID, j.VersionID, j.ProjectID, j.Environment, j.FunctionID, j.RuntimeID).Scan(&id, &ok)
		if e != nil || !ok || id != *j.ArtifactID {
			return out, ErrUnavailable
		}
	default:
		return out, ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, id)
	if e != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.Kind != kind || c.Object.State != "verified" || c.Object.SizeBytes < 1 {
		return out, ErrUnavailable
	}
	if kind == "artifact" && (c.Object.ManifestSHA256 == nil || !validDigest(*c.Object.ManifestSHA256) || c.Object.SigningKeyID == nil || *c.Object.SigningKeyID == "") {
		return out, ErrUnavailable
	}
	return c, nil
}
func (s *Assigned) ReadAssigned(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, kind string) ([]byte, error) {
	o, e := s.object(ctx, tx, j, l, kind)
	if e != nil {
		return nil, e
	}
	limit := int64(10 << 20)
	if kind == "artifact" {
		limit = 100 << 20
	}
	b, e := s.Objects.open(ctx, tx, objectSpec(accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, o.Object), limit)
	if e != nil {
		return nil, e
	}
	after, e := s.object(ctx, tx, j, l, kind)
	if e != nil || !reflect.DeepEqual(o, after) {
		clear(b)
		return nil, ErrUnavailable
	}
	return b, nil
}
