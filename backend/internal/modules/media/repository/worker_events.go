package repository

import (
	"context"
	"github.com/google/uuid"
)

// WorkerEvent omits private artifact and error details.
type WorkerEvent struct {
	Sequence              int64
	Project, Session, Job uuid.UUID
	Kind, State           string
	Retry                 int
}

// DrainWorkerEvents serializes dispatch across API instances. Publishing
// precedes commit: after a crash the consumer can deduplicate on event_id.
func (s *Store) DrainWorkerEvents(ctx context.Context, node uuid.UUID, publish func(WorkerEvent) error) error {
	return s.Tx(ctx, func(tx *Store) error {
		var leader bool
		if err := tx.q.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(561028,32)`).Scan(&leader); err != nil || !leader {
			return err
		}
		// Each incarnation receives events generated during its lifetime.
		// Embedded mode uses one durable recipient across restarts.
		if _, err := tx.q.ExecContext(ctx, `DELETE FROM media_worker_events WHERE seq IN
 (SELECT seq FROM media_worker_events WHERE created_at<now()-interval '24 hours' AND
 (cardinality(acks)>0 OR ($1::uuid<>'00000000-0000-0000-0000-000000000000'
 AND NOT EXISTS (SELECT 1 FROM media_nodes n WHERE n.external_id LIKE 'sfu:%'
 AND n.created_at<=media_worker_events.created_at AND n.state IN ('active','draining')
 AND n.last_seen_at>now()-interval '15 seconds')))
 LIMIT 512)`, node); err != nil {
			return err
		}
		rows, err := tx.q.QueryContext(ctx, `
 WITH batch AS (
     UPDATE media_worker_events SET acks=array_append(acks,$1::uuid) WHERE seq IN (
 SELECT seq FROM media_worker_events WHERE NOT ($1::uuid=ANY(acks))
 AND ($1::uuid='00000000-0000-0000-0000-000000000000' OR created_at >= (SELECT created_at FROM media_nodes WHERE id=$1))
 ORDER BY seq LIMIT 128
     ) RETURNING *
 )
 SELECT b.seq, j.project_id,j.session_id,j.id,j.job_type,b.state,b.retry_count
 FROM batch b JOIN live_processing_jobs j ON j.id=b.job_id
 WHERE j.deleted_at IS NULL ORDER BY b.seq`, node)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e WorkerEvent
			if err := rows.Scan(&e.Sequence, &e.Project, &e.Session, &e.Job, &e.Kind, &e.State, &e.Retry); err != nil {
				return err
			}
			if err := publish(e); err != nil {
				return err
			}
		}
		return rows.Err()
	})
}

func (s *Store) RenewWorkerClaim(ctx context.Context, job uuid.UUID, worker string) (bool, error) {
	r, err := s.q.ExecContext(ctx, `UPDATE live_processing_jobs SET claimed_at=now()
 WHERE id=$1 AND worker_id=$2 AND state='running' AND deleted_at IS NULL`, job, worker)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}
