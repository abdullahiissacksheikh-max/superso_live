package artifactclosure

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
)

func available(v any) bool {
	if v == nil {
		return false
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func:
		return !r.IsNil()
	}
	return true
}
func cloneID(id *uuid.UUID) *uuid.UUID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}
func cleanScope(p workerengine.Peer, j workerengine.Job, l workerengine.Lease) Scope {
	l.LeaseToken = ""
	j.BuildID = cloneID(j.BuildID)
	j.SourceID = cloneID(j.SourceID)
	j.SourceObjectID = cloneID(j.SourceObjectID)
	j.ActorKeyID = cloneID(j.ActorKeyID)
	j.ArtifactID = cloneID(j.ArtifactID)
	j.VersionID = cloneID(j.VersionID)
	j.ExecutionID = cloneID(j.ExecutionID)
	j.DeploymentID = cloneID(j.DeploymentID)
	j.ConfigurationID = cloneID(j.ConfigurationID)
	if j.SubjectID != nil {
		v := *j.SubjectID
		j.SubjectID = &v
	}
	l.SourceID = cloneID(l.SourceID)
	l.ArtifactID = cloneID(l.ArtifactID)
	l.ExecutionAttemptID = cloneID(l.ExecutionAttemptID)
	if j.BuildProfile != nil {
		c := buildplane.CloneRecordedBuildProfile(*j.BuildProfile)
		j.BuildProfile = &c
	}
	j.Runtime.Capabilities = append([]byte(nil), j.Runtime.Capabilities...)
	j.WorkerCapabilities = append([]byte(nil), j.WorkerCapabilities...)
	return Scope{p, j, l}
}

// CheckCurrent is defense in depth for transactional custody callbacks. It is
// not a replacement for Engine.WithArtifactAuthority's mTLS/token verification.
func CheckCurrent(ctx context.Context, tx *sql.Tx, s Scope) error {
	j, l, p := s.Job, s.Lease, s.Peer
	if tx == nil || ctx.Err() != nil || p.ID == uuid.Nil || p.Pool != "build" || !validDigest(p.CertificateFingerprint) || j.Kind != "build" || j.ID == uuid.Nil || j.BuildID == nil || j.SourceID == nil || j.SourceObjectID == nil || l.Kind != "build" || l.JobID != j.ID || l.ResourceID != *j.BuildID || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.Generation < 1 || !l.DeadlineAt.Equal(j.DeadlineAt) || j.BuildProfile == nil {
		return ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
	if e := (accounting.Ledger{}).LockScope(ctx, tx, sc, true); e != nil {
		return ErrUnavailable
	}
	var valid bool
	e := tx.QueryRowContext(ctx, `SELECT p.status='active' AND NOT p.is_archived AND p.environment::text=j.environment AND NOT EXISTS(SELECT 1 FROM functions_operations op WHERE op.project_id=p.id AND op.kind='internal_project_delete') AND f.policy_epoch=$7 AND f.state NOT IN ('deleting','deleted') AND w.state='active' AND w.revoked_at IS NULL AND w.pool='build' AND w.certificate_fingerprint=$8 AND j.kind='build' AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.kind='build' AND j.worker_id=l.worker_id AND j.generation=l.generation AND j.generation=$6 AND b.state IN ('leased','running') AND b.cancel_requested_at IS NULL AND b.deadline_at=j.deadline_at AND j.deadline_at=$12 AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp() AND s.object_id=$11 AND s.state='validated' AND o.kind='source' AND o.state='verified'
 FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment JOIN functions_builds b ON b.id=j.build_id AND b.project_id=j.project_id AND b.environment=j.environment AND b.function_id=j.function_id JOIN functions_sources s ON s.id=b.source_id AND s.project_id=b.project_id AND s.environment=b.environment AND s.function_id=b.function_id JOIN functions_objects o ON o.id=s.object_id AND o.project_id=s.project_id AND o.environment=s.environment JOIN functions_workers w ON w.id=l.worker_id JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment JOIN projects p ON p.id=j.project_id WHERE j.id=$1 AND l.id=$2 AND w.id=$3 AND j.project_id=$4 AND j.environment=$5 AND b.id=$9 AND s.id=$10`, j.ID, l.LeaseID, p.ID, j.ProjectID, j.Environment, l.Generation, j.PolicyEpoch, p.CertificateFingerprint, j.BuildID, j.SourceID, j.SourceObjectID, j.DeadlineAt).Scan(&valid)
	if e != nil || !valid {
		return ErrUnavailable
	}
	var r accounting.Reservation
	var settled sql.NullTime
	r.Scope = sc
	r.Kind = "build"
	r.BuildID = uuid.NullUUID{UUID: *j.BuildID, Valid: true}
	e = tx.QueryRowContext(ctx, `SELECT id,budget,charged_storage_bytes,settled_at FROM functions_reservations WHERE build_id=$1 AND kind='build' AND project_id=$2 AND environment=$3 AND expires_at=$4 FOR UPDATE`, j.BuildID, j.ProjectID, j.Environment, j.DeadlineAt).Scan(&r.ID, &r.Budget, &r.ChargedBytes, &settled)
	if e != nil || settled.Valid || r.ChargedBytes < 0 || r.ChargedBytes > 1<<20 {
		return ErrUnavailable
	}
	total, e := (buildplane.BuildReservationValidator{}).Validate(ctx, tx, r)
	var budget struct {
		Schema string `json:"schema"`
	}
	_ = json.Unmarshal(r.Budget, &budget)
	if e != nil || budget.Schema != "superso.functions.build-reservation/3" || total != 101<<20 {
		return ErrUnavailable
	}
	var room bool
	e = tx.QueryRowContext(ctx, `SELECT storage_bytes>=0 AND reserved_storage_bytes>=$2 AND max_storage_bytes>=storage_bytes AND max_storage_bytes-storage_bytes>=reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, j.ProjectID, total-r.ChargedBytes).Scan(&room)
	if e != nil || !room {
		return ErrQuota
	}
	return nil
}
func (s *Store) current(ctx context.Context, tx *sql.Tx, sc Scope) error {
	if e := CheckCurrent(ctx, tx, sc); e != nil {
		return e
	}
	p, h, e := buildplane.RecordedProfile(ctx, tx, *sc.Job.BuildID, s.Engine.BuildPolicyKeys)
	if e != nil || h != sc.Job.BuildProfileDigest {
		return ErrUnavailable
	}
	a, _ := json.Marshal(p.Receipt)
	b, _ := json.Marshal(sc.Job.BuildProfile.Receipt)
	if string(a) != string(b) {
		return ErrUnavailable
	}
	return nil
}
func (s *Store) ready() bool {
	return s != nil && s.DB != nil && s.Engine != nil && s.Engine.DB == s.DB && available(s.Publisher) && s.Publisher.Database() == s.DB && available(s.Transfers)
}
func dbNow(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var t time.Time
	if tx == nil {
		return t, ErrUnavailable
	}
	e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&t)
	return t, e
}
