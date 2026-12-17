package execution

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"time"
)

// RecoveryAuthority belongs to the trusted orchestration service, not a caller's
// application principal. Missing qualification keeps automatic recovery disabled.
type RecoveryAuthority interface {
	AuthorizeRecovery(context.Context, *sql.Tx, uuid.UUID) error
}

type RecoveryResult struct{ TimedOut int }

// TimeoutUnstarted reconciles only queued, never-assigned executions after their
// absolute deadline. It settles the unused reservation at zero execution usage.
// Leased/running/retry attempts with uncertain effects are intentionally excluded.
func (s *Store) TimeoutUnstarted(ctx context.Context, qualifier RecoveryAuthority, limit int) (RecoveryResult, error) {
	var result RecoveryResult
	if s == nil || s.DB == nil {
		return result, ErrUnavailable
	}
	if qualifier == nil {
		return result, ErrUnavailable
	}
	if limit < 1 || limit > 100 {
		return result, ErrInvalid
	}
	last, after := s.RecoveryCursor.Position()
	rows, err := s.DB.QueryContext(ctx, `SELECT id,project_id,environment,deadline_at FROM functions_executions WHERE state='queued' AND attempt_count=0 AND deadline_at<=clock_timestamp() ORDER BY (deadline_at,id)<=($2::timestamptz,$3::uuid),deadline_at,id LIMIT $1`, limit, last, after)
	if err != nil {
		return result, err
	}
	type candidate struct {
		deadline    time.Time
		id, project uuid.UUID
		environment string
	}
	candidates := []candidate{}
	for rows.Next() {
		var c candidate
		if err = rows.Scan(&c.id, &c.project, &c.environment, &c.deadline); err != nil {
			rows.Close()
			return result, err
		}
		candidates = append(candidates, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	for _, c := range candidates {
		s.RecoveryCursor.Advance(c.deadline, c.id)
		changed, err := s.timeoutOne(ctx, qualifier, c.id, c.project, c.environment)
		if err != nil {
			return result, err
		}
		if changed {
			result.TimedOut++
		}
	}
	return result, nil
}
func (s *Store) timeoutOne(ctx context.Context, qualifier RecoveryAuthority, id, project uuid.UUID, environment string) (bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var current uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM projects WHERE id=$1 FOR UPDATE`, project).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err = qualifier.AuthorizeRecovery(ctx, tx, project); err != nil {
		return false, ErrUnavailable
	}
	var function uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT function_id FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 AND state='queued' AND attempt_count=0 AND deadline_at<=clock_timestamp() FOR UPDATE`, id, project, environment).Scan(&function)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Lock the unstarted physical job. Recovery never assumes a missing/previously
	// assigned job means no sandbox existed, and never retries uncertain effects.
	if _, err = unstartedJob(ctx, tx, id); err != nil {
		return false, err
	}
	if err = settleUnstartedReservation(ctx, tx, accounting.Scope{ProjectID: project, Environment: environment}, id); err != nil {
		return false, err
	}
	r, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET queued=queued-1,updated_at=clock_timestamp() WHERE project_id=$1 AND queued>0`, project)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	if err != nil || n != 1 {
		return false, ErrUnavailable
	}
	for _, q := range []string{`UPDATE functions_jobs SET state='terminal',updated_at=clock_timestamp() WHERE execution_id=$1`, `UPDATE functions_executions SET state='timed_out',error_code='TIMEOUT',terminal_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`} {
		if _, err = tx.ExecContext(ctx, q, id); err != nil {
			return false, err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata) VALUES($1,$2,'functions-reconciler','system','execution.queue_timeout',$3,$4,'succeeded','{}')`, project, environment, id, uuid.New())
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// An execution is known unstarted only with exactly one pristine job and no
// historical physical attempt/lease. A corrupted or foreign assignment must not
// be converted into zero-usage settlement by trusting execution.state alone.
func unstartedJob(ctx context.Context, tx *sql.Tx, execution uuid.UUID) (uuid.UUID, error) {
	var job uuid.UUID
	err := tx.QueryRowContext(ctx, `SELECT j.id FROM functions_jobs j WHERE j.execution_id=$1 AND j.kind='execution' AND j.state='queued' AND j.generation=0 AND j.attempt_count=0 AND j.worker_id IS NULL AND j.lease_id IS NULL AND j.attempt_id IS NULL
 AND (SELECT count(*) FROM functions_jobs WHERE execution_id=$1)=1
 AND NOT EXISTS(SELECT 1 FROM functions_attempts WHERE execution_id=$1)
 AND NOT EXISTS(SELECT 1 FROM functions_job_leases l WHERE l.job_id=j.id OR l.execution_id=$1) FOR UPDATE OF j`, execution).Scan(&job)
	if errors.Is(err, sql.ErrNoRows) {
		return job, ErrUnavailable
	}
	return job, err
}
