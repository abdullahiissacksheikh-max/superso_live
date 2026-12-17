// Package orchestration owns durable private-worker and trigger primitives. It
// does not authenticate workers, admit public invocations or run source code.
package orchestration

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"superso.io/core/internal/modules/functions/persistence"
)

var ErrInvalid = errors.New("functions orchestration request invalid")
var ErrUnqualified = errors.New("functions orchestration contract unqualified")

type Scheduler struct{ DB *sql.DB }
type LeaseStatus struct {
	ExpiresAt       time.Time `json:"expires_at"`
	CancelRequested bool      `json:"cancel_requested"`
	PolicyEpoch     int64     `json:"policy_epoch"`
}

// Heartbeat extends only an unexpired current lease, by 15 seconds at most and
// never beyond the owning absolute deadline. Identity is supplied by mTLS auth.
func (s *Scheduler) Heartbeat(ctx context.Context, identity persistence.LeaseIdentity, token []byte, phase string) (LeaseStatus, error) {
	var out LeaseStatus
	if phase != "leased" && phase != "running" {
		return out, ErrInvalid
	}
	err := persistence.New(s.DB).WithLease(ctx, identity, token, func(tx *sql.Tx) error {
		// Recheck old expiry inside the extension statement itself: an expired lease
		// must never regain authority due to delay between validation and mutation.
		err := tx.QueryRowContext(ctx, `UPDATE functions_job_leases l SET
   lease_expires_at=least(clock_timestamp()+interval '15 seconds',j.deadline_at,coalesce(e.deadline_at,j.deadline_at),coalesce(b.deadline_at,j.deadline_at)),
   state=CASE WHEN $3='running' THEN 'running' ELSE l.state END,updated_at=clock_timestamp()
   FROM functions_jobs j LEFT JOIN functions_executions e ON e.id=j.execution_id LEFT JOIN functions_builds b ON b.id=j.build_id
   WHERE l.id=$1 AND j.id=$2 AND j.lease_id=l.id AND l.lease_expires_at>clock_timestamp()
   AND j.lease_expires_at>clock_timestamp() AND j.deadline_at>clock_timestamp()
   RETURNING l.lease_expires_at`, identity.LeaseID, identity.JobID, phase).Scan(&out.ExpiresAt)
		if errors.Is(err, sql.ErrNoRows) {
			return persistence.ErrLeaseLost
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_jobs SET lease_expires_at=$2,state=CASE WHEN $3='running' THEN 'running' ELSE state END,updated_at=clock_timestamp() WHERE id=$1`, identity.JobID, out.ExpiresAt, phase)
		if err != nil {
			return err
		}
		// Resources do not regress from running back to leased on an old heartbeat.
		switch identity.Kind {
		case "build":
			_, err = tx.ExecContext(ctx, `UPDATE functions_builds SET state=CASE WHEN $2='running' THEN 'running' ELSE state END,updated_at=clock_timestamp() WHERE id=(SELECT build_id FROM functions_jobs WHERE id=$1)`, identity.JobID, phase)
		case "execution":
			_, err = tx.ExecContext(ctx, `UPDATE functions_executions SET state=CASE WHEN $2='running' THEN 'running' ELSE state END,updated_at=clock_timestamp() WHERE id=(SELECT execution_id FROM functions_jobs WHERE id=$1)`, identity.JobID, phase)
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, `UPDATE functions_attempts SET state=CASE WHEN $2='running' THEN 'running' ELSE state END,started_at=CASE WHEN $2='running' THEN coalesce(started_at,clock_timestamp()) ELSE started_at END,updated_at=clock_timestamp() WHERE id=(SELECT attempt_id FROM functions_jobs WHERE id=$1)`, identity.JobID, phase)
		}
		if err != nil {
			return err
		}
		out.PolicyEpoch = identity.PolicyEpoch
		return nil
	})
	return out, err
}
