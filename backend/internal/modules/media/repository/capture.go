package repository

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// The spool ID is also the processing job ID. A crash after COMMIT and
// before scratch cleanup must never result in a second composite.
func (s *Store) EnqueueCapture(ctx context.Context, id, session, project uuid.UUID, source json.RawMessage) (*model.LiveProcessingJob, error) {
	job := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `INSERT INTO live_processing_jobs
 (id,session_id,project_id,job_type,state,source_ref,output_profile,max_retries)
 VALUES($1,$2,$3,'record_composite','pending',$4,'{}',3)
 RETURNING `+jobCols, id, session, project, source), job)
	if err != nil {
		return nil, wrap("enqueue capture", err)
	}
	return job, nil
}

// ExpiredCaptures only considers recordings produced by the capture pipeline.
func (s *Store) ExpiredCaptures(ctx context.Context, days int) ([]model.LiveProcessingJob, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+jobCols+` FROM live_processing_jobs
 WHERE deleted_at IS NULL AND state IN ('done','failed','cancelled')
 AND (output_profile ? 'removing' OR ($1::int>0 AND (source_ref->>'capture_id'=id::text OR job_type='record_individual') AND updated_at<NOW()-$1*INTERVAL '1 day'))
 ORDER BY updated_at LIMIT 100`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []model.LiveProcessingJob
	for rows.Next() {
		var j model.LiveProcessingJob
		if err := scanJob(rows, &j); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// LockExportParent serializes export insertion against the start of removal.
func (s *Store) LockExportParent(ctx context.Context, id, session, project uuid.UUID) error {
	var found uuid.UUID
	return notFound(s.q.QueryRowContext(ctx, `SELECT id FROM live_processing_jobs
 WHERE id=$1 AND session_id=$2 AND project_id=$3 AND deleted_at IS NULL
 AND NOT(output_profile ? 'removing') FOR UPDATE`, id, session, project).Scan(&found))
}

// BeginCaptureRemoval commits the deletion intent before external Storage I/O.
// Return busy without changing anything if an encoder is still writing.
func (s *Store) BeginCaptureRemoval(ctx context.Context, parent *model.LiveProcessingJob) ([]uuid.UUID, bool, error) {
	var ids []uuid.UUID
	busy := false
	err := s.Tx(ctx, func(tx *Store) error {
		var exists uuid.UUID
		if err := tx.q.QueryRowContext(ctx, `SELECT id FROM live_processing_jobs WHERE id=$1 AND session_id=$2 AND project_id=$3 AND deleted_at IS NULL FOR UPDATE`, parent.ID, parent.SessionID, parent.ProjectID).Scan(&exists); err != nil {
			return err
		}
		rows, err := tx.q.QueryContext(ctx, `SELECT id,state FROM live_processing_jobs
 WHERE session_id=$1 AND project_id=$2 AND job_type='record_individual'
 AND source_ref->>'capture_id'=$3 AND deleted_at IS NULL ORDER BY id FOR UPDATE`, parent.SessionID, parent.ProjectID, parent.ID.String())
		if err != nil {
			return err
		}
		defer rows.Close()
		var cancel []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			var state model.JobState
			if err := rows.Scan(&id, &state); err != nil {
				return err
			}
			if state == model.JobStateRunning {
				busy = true
				return nil
			}
			if !state.IsTerminal() {
				cancel = append(cancel, id)
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, id := range cancel {
			if _, err := tx.CancelJob(ctx, id); err != nil {
				return err
			}
		}
		_, err = tx.q.ExecContext(ctx, `UPDATE live_processing_jobs SET output_profile=output_profile || '{"removing":true}'::jsonb WHERE id=$1`, parent.ID)
		return err
	})
	return ids, busy, err
}
