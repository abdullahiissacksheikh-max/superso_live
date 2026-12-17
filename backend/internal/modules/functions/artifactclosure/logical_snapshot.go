package artifactclosure

import (
	"context"
	"database/sql"
	"reflect"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
)

// External custody/scanner/sealer/policy providers must not rewrite Core's
// logical accounting state. These snapshots remain private and are never passed
// to the providers. Native authority/profile guards are rechecked separately.
type logicalQuota struct {
	ID, ProjectID                                                                                            uuid.UUID
	CreatedAt, UpdatedAt                                                                                     time.Time
	Environment                                                                                              string
	Revision, MaxConcurrency, MaxQueue, MaxStorageBytes, Running, Queued, ReservedStorageBytes, StorageBytes int64
	Policy                                                                                                   []byte
}
type logicalSnapshot struct {
	Source, Artifact                                           accounting.Charge
	HasArtifact                                                bool
	Quota                                                      logicalQuota
	Reservation                                                accounting.Reservation
	ReservationCreated, ReservationUpdated, ReservationExpires time.Time
}

func (s *Store) logical(ctx context.Context, tx *sql.Tx, sc Scope, target *uuid.UUID) (logicalSnapshot, error) {
	var out logicalSnapshot
	if e := s.current(ctx, tx, sc); e != nil {
		return out, e
	}
	scope := accounting.Scope{ProjectID: sc.Job.ProjectID, Environment: sc.Job.Environment}
	ledger := accounting.Ledger{}
	var e error
	out.Source, e = ledger.Inspect(ctx, tx, scope, *sc.Job.SourceObjectID)
	if e != nil || out.Source.Object.Kind != "source" || out.Source.Object.State != "verified" || out.Source.State != "charged" || !out.Source.Bytes.Valid || out.Source.Bytes.Int64 != out.Source.Object.SizeBytes {
		return logicalSnapshot{}, ErrUnavailable
	}
	if target != nil {
		out.Artifact, e = ledger.Inspect(ctx, tx, scope, *target)
		if e != nil || out.Artifact.Object.Kind != "artifact" || (out.Artifact.Object.State != "quarantined" && out.Artifact.Object.State != "verified") || out.Artifact.State != "uncharged" || !out.Artifact.Bytes.Valid || out.Artifact.Bytes.Int64 != 0 {
			return logicalSnapshot{}, ErrUnavailable
		}
		out.HasArtifact = true
	}
	q := &out.Quota
	e = tx.QueryRowContext(ctx, `SELECT id,created_at,updated_at,project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,running,queued,reserved_storage_bytes,policy,storage_bytes FROM functions_quotas WHERE project_id=$1 AND environment=$2 FOR UPDATE`, scope.ProjectID, scope.Environment).Scan(&q.ID, &q.CreatedAt, &q.UpdatedAt, &q.ProjectID, &q.Environment, &q.Revision, &q.MaxConcurrency, &q.MaxQueue, &q.MaxStorageBytes, &q.Running, &q.Queued, &q.ReservedStorageBytes, &q.Policy, &q.StorageBytes)
	if e != nil {
		return logicalSnapshot{}, ErrUnavailable
	}
	r := &out.Reservation
	e = tx.QueryRowContext(ctx, `SELECT id,created_at,updated_at,project_id,environment,execution_id,build_id,kind,budget,expires_at,settled_at,charged_storage_bytes FROM functions_reservations WHERE build_id=$1 AND kind='build' AND project_id=$2 AND environment=$3 FOR UPDATE`, sc.Job.BuildID, scope.ProjectID, scope.Environment).Scan(&r.ID, &out.ReservationCreated, &out.ReservationUpdated, &r.Scope.ProjectID, &r.Scope.Environment, &r.ExecutionID, &r.BuildID, &r.Kind, &r.Budget, &out.ReservationExpires, &r.SettledAt, &r.ChargedBytes)
	if e != nil {
		return logicalSnapshot{}, ErrUnavailable
	}
	return out, nil
}
func (s *Store) unchangedLogical(ctx context.Context, tx *sql.Tx, sc Scope, target *uuid.UUID, before logicalSnapshot) error {
	after, e := s.logical(ctx, tx, sc, target)
	if e != nil || !reflect.DeepEqual(before, after) {
		return ErrUnavailable
	}
	return nil
}
