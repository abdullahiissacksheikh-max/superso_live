package workerengine

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/deployments"
)

// PreparationExpiry is a separate purpose from both execution timeout and
// recovery of a physical guest. An expiry never establishes teardown.
type PreparationExpiry struct {
	ProjectID, FunctionID, ResourceID, JobID uuid.UUID
	Environment, Kind                        string
	Deadline                                 time.Time
}

func (v PreparationExpiry) Valid() bool {
	return v.ProjectID != uuid.Nil && v.FunctionID != uuid.Nil && v.JobID != uuid.Nil && v.ResourceID != uuid.Nil && !v.Deadline.IsZero() && (v.Environment == "development" || v.Environment == "production") && (v.Kind == "build" || v.Kind == "readiness")
}

type PreparationAuthority interface {
	AuthorizePreparation(context.Context, PreparationExpiry) error
}

// TimeoutPreparations closes only pristine queued builds and import probes.
// No lease means no usage event. A missing job is never proof of no lease.
func (s *Store) TimeoutPreparations(ctx context.Context, authority PreparationAuthority, limit int) (RecoveryResult, error) {
	var out RecoveryResult
	if s == nil || s.DB == nil || authority == nil {
		return out, ErrUnavailable
	}
	if limit < 1 || limit > 100 {
		return out, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	last, after := s.PreparationCursor.Position()
	rows, e := s.DB.QueryContext(ctx, `SELECT project_id,function_id,coalesce(build_id,deployment_id),id,environment,kind,deadline_at
 FROM functions_jobs WHERE environment IN ('development','production') AND kind IN ('build','readiness') AND state='queued' AND deadline_at<=clock_timestamp()
 ORDER BY (deadline_at,id)<=($2::timestamptz,$3::uuid),deadline_at,id LIMIT $1`, limit, last, after)
	if e != nil {
		return out, e
	}
	var items []PreparationExpiry
	for rows.Next() {
		var v PreparationExpiry
		if e = rows.Scan(&v.ProjectID, &v.FunctionID, &v.ResourceID, &v.JobID, &v.Environment, &v.Kind, &v.Deadline); e != nil {
			rows.Close()
			return out, e
		}
		v.Deadline = v.Deadline.UTC()
		items = append(items, v)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return out, e
	}
	for _, v := range items {
		s.PreparationCursor.Advance(v.Deadline, v.JobID)
		changed, e := s.timeoutPreparation(ctx, authority, v)
		if errors.Is(e, ErrUnavailable) {
			out.Blocked++
			continue
		}
		if e != nil {
			return out, e
		}
		if changed {
			out.Settled++
		}
	}
	return out, nil
}

func (s *Store) timeoutPreparation(ctx context.Context, authority PreparationAuthority, v PreparationExpiry) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	// Serialize with claim/cancel and lock the parent before the unique-job
	// proof. FK checks then cannot insert a sibling or lease behind this sweep.
	var one int
	for i, q := range []string{`SELECT 1 FROM projects WHERE id=$1 AND environment::text=$2 FOR UPDATE`,
		`SELECT 1 FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3 FOR UPDATE`} {
		args := []any{v.ProjectID, v.Environment}
		if i == 1 {
			args = append(args, v.FunctionID)
		}
		if e = tx.QueryRowContext(ctx, q, args...).Scan(&one); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return false, ErrUnavailable
			}
			return false, e
		}
	}
	var rid uuid.UUID
	switch v.Kind {
	case "build":
		var runtime uuid.UUID
		e = tx.QueryRowContext(ctx, `SELECT runtime_id FROM functions_builds WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4
 AND state='queued' AND deadline_at=$5 AND cancel_requested_at IS NULL FOR UPDATE`, v.ResourceID, v.ProjectID, v.Environment, v.FunctionID, v.Deadline).Scan(&runtime)
		if errors.Is(e, sql.ErrNoRows) {
			return false, s.absentPreparation(ctx, tx, v)
		}
		if e != nil {
			return false, e
		}
		p, _, e := buildplane.RecordedProfile(ctx, tx, v.ResourceID, s.BuildPolicyKeys)
		if e != nil || p.Policy.Runtime.RuntimeID != runtime {
			return false, ErrUnavailable
		}
		j := Job{ProjectID: v.ProjectID, Environment: v.Environment, Kind: v.Kind, ResourceID: v.ResourceID, DeadlineAt: v.Deadline}
		rid, _, e = reservationInfo(ctx, tx, j)
		if e != nil {
			return false, ErrUnavailable
		}
		var unused bool
		e = tx.QueryRowContext(ctx, `SELECT charged_storage_bytes=0
 AND NOT EXISTS(SELECT FROM functions_versions WHERE build_id=$2)
 AND NOT EXISTS(SELECT FROM functions_log_chunks WHERE build_id=$2)
 AND NOT EXISTS(SELECT FROM functions_usage_records WHERE build_id=$2)
 FROM functions_reservations WHERE id=$1 AND build_id=$2`, rid, v.ResourceID).Scan(&unused)
		if e != nil || !unused {
			return false, ErrUnavailable
		}
	case "readiness":
		var version, configuration uuid.UUID
		var generation int64
		var raw []byte
		var hash string
		e = tx.QueryRowContext(ctx, `SELECT version_id,configuration_id,expected_generation,readiness_profile,readiness_profile_digest
 FROM functions_deployments WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 AND state='preparing'
 AND activation_generation IS NULL AND cancel_requested_at IS NULL FOR UPDATE`, v.ResourceID, v.ProjectID, v.Environment, v.FunctionID).Scan(&version, &configuration, &generation, &raw, &hash)
		if errors.Is(e, sql.ErrNoRows) {
			return false, s.absentPreparation(ctx, tx, v)
		}
		if e != nil {
			return false, e
		}
		p, e := deployments.ParseRecordedProfile(raw, hash, s.ReadinessKeys)
		c := p.Candidate
		if e != nil || c.JobID != v.JobID || c.DeploymentID != v.ResourceID || c.ProjectID != v.ProjectID || c.Environment != v.Environment ||
			c.FunctionID != v.FunctionID || c.ConfigurationID != configuration || c.VersionID != version || c.Generation != generation || !c.DeadlineAt.Equal(v.Deadline) {
			return false, ErrUnavailable
		}
	default:
		return false, ErrUnavailable
	}
	e = tx.QueryRowContext(ctx, `SELECT 1 FROM functions_jobs j
 WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 AND kind=$5 AND coalesce(build_id,deployment_id)=$6
 AND state='queued' AND deadline_at=$7 AND deadline_at<=clock_timestamp() AND generation=0 AND attempt_count=0
 AND worker_id IS NULL AND lease_id IS NULL AND lease_expires_at IS NULL AND attempt_id IS NULL FOR UPDATE`, v.JobID, v.ProjectID, v.Environment, v.FunctionID, v.Kind, v.ResourceID, v.Deadline).Scan(&one)
	if errors.Is(e, sql.ErrNoRows) {
		return false, ErrUnavailable
	}
	if e != nil {
		return false, e
	}
	var pristine bool
	e = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT FROM functions_job_leases WHERE job_id=$1)
 AND (SELECT count(*) FROM functions_jobs WHERE build_id=$2 OR deployment_id=$2)=1
 AND NOT EXISTS(SELECT FROM functions_log_chunks WHERE deployment_id=$2)`, v.JobID, v.ResourceID).Scan(&pristine)
	if e != nil {
		return false, e
	}
	if !pristine || !v.Valid() || authority.AuthorizePreparation(ctx, v) != nil {
		return false, ErrUnavailable
	}
	update := `UPDATE functions_deployments SET state='failed',error_code='TIMEOUT',updated_at=clock_timestamp() WHERE id=$1 AND state='preparing'`
	if v.Kind == "build" {
		ledger := accounting.Ledger{Reservations: nativeReservationValidator{}}
		delta, e := ledger.SettleReservation(ctx, tx, accounting.Scope{ProjectID: v.ProjectID, Environment: v.Environment}, rid)
		if e != nil || delta <= 0 {
			return false, ErrUnavailable
		}
		update = `UPDATE functions_builds SET state='timed_out',error_code='TIMEOUT',updated_at=clock_timestamp() WHERE id=$1 AND state='queued'`
	}
	for _, item := range []struct {
		sql string
		id  uuid.UUID
	}{{update, v.ResourceID}, {`UPDATE functions_jobs SET state='terminal',updated_at=clock_timestamp() WHERE id=$1 AND state='queued'`, v.JobID}} {
		result, e := tx.ExecContext(ctx, item.sql, item.id)
		if e != nil {
			return false, e
		}
		if n, e := result.RowsAffected(); e != nil || n != 1 {
			return false, ErrUnavailable
		}
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata)
 VALUES($1,$2,'functions-reconciler','system',$3,$4,$5,'succeeded','{}')`, v.ProjectID, v.Environment, v.Kind+".queue_timeout", v.ResourceID, uuid.New()); e != nil {
		return false, e
	}
	if e = tx.Commit(); e != nil {
		return false, e
	}
	return true, nil
}

func (s *Store) absentPreparation(ctx context.Context, tx *sql.Tx, v PreparationExpiry) error {
	var pending bool
	if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_jobs WHERE id=$1 AND state='queued')`, v.JobID).Scan(&pending); e != nil {
		return e
	}
	if pending {
		return ErrUnavailable
	}
	return nil
}
