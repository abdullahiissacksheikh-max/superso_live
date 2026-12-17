package workerengine

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
)

type nativeReservationValidator struct{}

func (nativeReservationValidator) Validate(ctx context.Context, tx *sql.Tx, r accounting.Reservation) (int64, error) {
	switch r.Kind {
	case "build":
		return (buildplane.BuildReservationValidator{}).Validate(ctx, tx, r)
	case "execution":
		return (execution.ExecutionReservationValidator{}).Validate(ctx, tx, r)
	}
	return 0, accounting.ErrUnknown
}
func reservationInfo(ctx context.Context, tx *sql.Tx, j Job) (uuid.UUID, int64, error) {
	if j.Kind == "readiness" {
		return uuid.Nil, 0, nil
	}
	scope := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
	ledger := accounting.Ledger{Reservations: nativeReservationValidator{}}
	if err := ledger.LockScope(ctx, tx, scope, false); err != nil {
		return uuid.Nil, 0, ErrUnavailable
	}
	r := accounting.Reservation{Scope: scope}
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT id,kind,execution_id,build_id,budget,charged_storage_bytes,settled_at,expires_at=$4 FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND kind=$3 AND (($3='build' AND build_id=$5) OR ($3='execution' AND execution_id=$5)) FOR UPDATE`, j.ProjectID, j.Environment, j.Kind, j.DeadlineAt, j.ResourceID).Scan(&r.ID, &r.Kind, &r.ExecutionID, &r.BuildID, &r.Budget, &r.ChargedBytes, &r.SettledAt, &valid)
	if err != nil || !valid || r.SettledAt.Valid {
		return uuid.Nil, 0, ErrUnavailable
	}
	total, err := ledger.Reservations.Validate(ctx, tx, r)
	if err != nil || r.ChargedBytes < 0 || r.ChargedBytes > total {
		return uuid.Nil, 0, ErrUnavailable
	}
	return r.ID, total, nil
}
func reservationBytes(ctx context.Context, tx *sql.Tx, j Job) (int64, error) {
	_, total, err := reservationInfo(ctx, tx, j)
	return total, err
}
func (s *Store) settle(ctx context.Context, tx *sql.Tx, p Peer, j Job, l Lease, f Finish, allocation Allocation, a SuccessAccounting) error {
	rid, _, err := reservationInfo(ctx, tx, j)
	if err != nil {
		return err
	}
	if j.Kind != "readiness" {
		ledger := accounting.Ledger{Reservations: nativeReservationValidator{}}
		scope := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
		if len(a.StorageObjectIDs) > 0 {
			if _, err = ledger.ChargeReserved(ctx, tx, scope, rid, a.StorageObjectIDs); err != nil {
				if errors.Is(err, accounting.ErrQuota) {
					return ErrQuota
				}
				return ErrUnavailable
			}
		}
		if _, err = ledger.SettleReservation(ctx, tx, scope, rid); err != nil {
			return ErrUnavailable
		}
		if j.Kind == "execution" {
			result, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET running=running-1,updated_at=clock_timestamp() WHERE project_id=$1 AND running>0`, j.ProjectID)
			if e != nil {
				return e
			}
			n, e := result.RowsAffected()
			if e != nil || n != 1 {
				return ErrUnavailable
			}
		}
	}
	memory := allocation.MemoryMiB * f.DurationMS
	for _, meter := range []struct {
		name     string
		quantity int64
	}{{"duration_ms", f.DurationMS}, {"cold_start_ms", f.ColdStartMS}, {"cpu_ms", f.CPUMS}, {"memory_mib_ms", memory}} {
		var build *uuid.UUID
		if j.Kind == "build" {
			build = j.BuildID
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO functions_usage_records(project_id,environment,attempt_id,build_id,meter,quantity,occurred_at,lease_id,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,clock_timestamp(),$7,clock_timestamp(),clock_timestamp())`, j.ProjectID, j.Environment, l.ExecutionAttemptID, build, meter.name, meter.quantity, l.LeaseID)
		if err != nil {
			return err
		}
	}
	incomplete, err := s.logClosure(ctx, tx, p, j, l, f)
	if err != nil {
		return err
	}
	if unknown, e := brokerEffectsUnknown(ctx, tx, j, l); e != nil || (unknown && f.Outcome != "uncertain") {
		return ErrUnavailable
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_job_leases SET state=$2,claim_reply_sealed=NULL,claim_reply_key_id=NULL,claim_reply_expires_at=NULL,finished_at=clock_timestamp(),duration_ms=$3,cold_start_ms=$4,cpu_ms=$5,peak_memory_bytes=$6,memory_mib_ms=$7,logs_closed_at=coalesce(logs_closed_at,clock_timestamp()),logs_incomplete=CASE WHEN logs_incomplete IS TRUE THEN true ELSE $8 END,updated_at=clock_timestamp() WHERE id=$1`, l.LeaseID, f.Outcome, f.DurationMS, f.ColdStartMS, f.CPUMS, f.PeakMemoryBytes, memory, incomplete)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_jobs SET state='terminal',updated_at=clock_timestamp() WHERE id=$1`, j.ID)
	if err != nil {
		return err
	}
	switch j.Kind {
	case "build":
		state := f.Outcome
		if state == "uncertain" {
			state = "failed"
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_builds SET state=$2,error_code=nullif($3,''),logs_incomplete=logs_incomplete OR $4,updated_at=clock_timestamp() WHERE id=$1`, j.BuildID, state, f.ErrorCode, incomplete)
	case "execution":
		effects := "none"
		if f.Outcome == "uncertain" {
			effects = "uncertain"
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_attempts SET state=$2,completed_at=clock_timestamp(),duration_ms=$3,cpu_ms=$4,peak_memory_bytes=$5,side_effect_state=$6,updated_at=clock_timestamp() WHERE id=$1`, l.ExecutionAttemptID, f.Outcome, f.DurationMS, f.CPUMS, f.PeakMemoryBytes, effects)
		if err != nil {
			return err
		}
		state := f.Outcome
		if state == "uncertain" {
			state = "dead_letter"
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_executions SET state=$2,result_object_id=$3,error_code=nullif($4,''),logs_incomplete=logs_incomplete OR $5,terminal_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, j.ExecutionID, state, a.ResultObjectID, f.ErrorCode, incomplete)
		if err != nil {
			return err
		}
		if state == "dead_letter" {
			_, err = tx.ExecContext(ctx, `INSERT INTO functions_dead_letters(project_id,environment,execution_id,reason,last_attempt_id) VALUES($1,$2,$3,'UNCERTAIN_EFFECTS',$4)`, j.ProjectID, j.Environment, j.ExecutionID, l.ExecutionAttemptID)
		}
	case "readiness":
		state := "failed"
		if f.Outcome == "succeeded" {
			state = "ready"
		} else if f.Outcome == "canceled" {
			state = "canceled"
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_deployments SET state=$2,error_code=nullif($3,''),updated_at=clock_timestamp() WHERE id=$1`, j.DeploymentID, state, f.ErrorCode)
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,$2,$3,'worker','job.complete',$4,$5,$6,'{}')`, j.ProjectID, j.Environment, p.ID.String(), j.ResourceID, l.LeaseID, f.Outcome)
	return err
}
