package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// ── F09 Recording consent ─────────────────────────────────────────────────────

const consentCols = `id, session_id, project_id, participant_id, user_id, consent_state, scope, created_at, updated_at`

func scanConsent(row scanner, c *model.LiveRecordingConsent) error {
	return row.Scan(&c.ID, &c.SessionID, &c.ProjectID, &c.ParticipantID, &c.UserID,
		&c.ConsentState, &c.Scope, &c.CreatedAt, &c.UpdatedAt)
}

// UpsertConsent records or updates a participant's recording consent.
func (s *Store) UpsertConsent(ctx context.Context, c *model.LiveRecordingConsent) (*model.LiveRecordingConsent, error) {
	out := &model.LiveRecordingConsent{}
	err := scanConsent(s.q.QueryRowContext(ctx, `
		INSERT INTO live_recording_consents
		    (session_id, project_id, participant_id, user_id, consent_state, scope)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (session_id, participant_id) DO UPDATE
		    SET consent_state = EXCLUDED.consent_state,
		        scope = EXCLUDED.scope,
		        updated_at = NOW()
		RETURNING `+consentCols,
		c.SessionID, c.ProjectID, c.ParticipantID, c.UserID,
		string(c.ConsentState), c.Scope), out)
	if err != nil {
		return nil, wrap("upsert consent", err)
	}
	return out, nil
}

// GetConsent returns a participant's consent for a session.
func (s *Store) GetConsent(ctx context.Context, sessionID uuid.UUID, participantID *uuid.UUID) (*model.LiveRecordingConsent, error) {
	out := &model.LiveRecordingConsent{}
	var err error
	if participantID == nil {
		err = scanConsent(s.q.QueryRowContext(ctx,
			`SELECT `+consentCols+` FROM live_recording_consents
			 WHERE session_id = $1 AND participant_id IS NULL LIMIT 1`, sessionID), out)
	} else {
		err = scanConsent(s.q.QueryRowContext(ctx,
			`SELECT `+consentCols+` FROM live_recording_consents
			 WHERE session_id = $1 AND participant_id = $2 LIMIT 1`, sessionID, participantID), out)
	}
	if err != nil {
		return nil, wrap("get consent", notFound(err))
	}
	return out, nil
}

// ListConsents returns all consents for a session.
func (s *Store) ListConsents(ctx context.Context, sessionID uuid.UUID) ([]model.LiveRecordingConsent, error) {
	rows, err := s.q.QueryContext(ctx,
		`SELECT `+consentCols+` FROM live_recording_consents WHERE session_id = $1 ORDER BY created_at`, sessionID)
	if err != nil {
		return nil, wrap("list consents", err)
	}
	defer rows.Close()
	var out []model.LiveRecordingConsent
	for rows.Next() {
		var c model.LiveRecordingConsent
		if err := scanConsent(rows, &c); err != nil {
			return nil, wrap("scan consent", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SessionHasConsent returns true if at least one participant has granted consent.
func (s *Store) SessionHasConsent(ctx context.Context, sessionID uuid.UUID) (bool, error) {
	var n int
	err := s.q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM live_recording_consents
		 WHERE session_id = $1 AND consent_state = 'granted'
         AND jsonb_typeof(scope)='array'
         AND scope <@ '["audio","camera","video","screen","live_audio","live_camera","sip_audio"]'::jsonb
         AND (scope='[]'::jsonb OR scope ?| ARRAY['audio','camera','video','screen'])`, sessionID).Scan(&n)
	return n > 0, wrap("session has consent", err)
}

// ── F09 Processing jobs ───────────────────────────────────────────────────────

const jobCols = `id, session_id, project_id, job_type, state, source_ref, output_profile,
	worker_id, claimed_at, progress_pct, result_ref, error_message,
	retry_count, max_retries, created_at, updated_at, started_at, finished_at, deleted_at`

// nullableJSON wraps json.RawMessage to handle NULL JSONB columns.
type nullableJSON struct{ v *json.RawMessage }

func (n *nullableJSON) Scan(src interface{}) error {
	if src == nil {
		*n.v = nil
		return nil
	}
	switch b := src.(type) {
	case []byte:
		raw := make(json.RawMessage, len(b))
		copy(raw, b)
		*n.v = raw
	case string:
		raw := json.RawMessage(b)
		*n.v = raw
	}
	return nil
}

func scanJob(row scanner, j *model.LiveProcessingJob) error {
	return row.Scan(
		&j.ID, &j.SessionID, &j.ProjectID, &j.JobType, &j.State,
		&j.SourceRef, &j.OutputProfile,
		&j.WorkerID, &j.ClaimedAt, &j.ProgressPct, &nullableJSON{&j.ResultRef}, &j.ErrorMessage,
		&j.RetryCount, &j.MaxRetries,
		&j.CreatedAt, &j.UpdatedAt, &j.StartedAt, &j.FinishedAt, &j.DeletedAt,
	)
}

// CreateJob inserts a new processing job in pending state.
func (s *Store) CreateJob(ctx context.Context, j *model.LiveProcessingJob) (*model.LiveProcessingJob, error) {
	if j.SourceRef == nil {
		j.SourceRef = json.RawMessage("{}")
	}
	if j.OutputProfile == nil {
		j.OutputProfile = json.RawMessage("{}")
	}
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		INSERT INTO live_processing_jobs
		    (session_id, project_id, job_type, state, source_ref, output_profile, max_retries)
		VALUES ($1, $2, $3, 'pending', $4, $5, $6)
		RETURNING `+jobCols,
		j.SessionID, j.ProjectID, string(j.JobType),
		j.SourceRef, j.OutputProfile, j.MaxRetries), out)
	if err != nil {
		return nil, wrap("create job", err)
	}
	return out, nil
}

// ClaimJob atomically transitions a pending job to claimed by a worker.
// Returns ErrNotFound if the job is not in pending state.
func (s *Store) ClaimJob(ctx context.Context, jobID uuid.UUID, workerID string) (*model.LiveProcessingJob, error) {
	now := time.Now()
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		UPDATE live_processing_jobs
		SET state = 'claimed', worker_id = $2, claimed_at = $3, updated_at = $3
		WHERE id = $1 AND state = 'pending' AND deleted_at IS NULL
		RETURNING `+jobCols, jobID, workerID, now), out)
	if err != nil {
		return nil, wrap("claim job", notFound(err))
	}
	return out, nil
}

// StartJob transitions a claimed job to running.
func (s *Store) StartJob(ctx context.Context, jobID uuid.UUID, workerID string) (*model.LiveProcessingJob, error) {
	now := time.Now()
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		UPDATE live_processing_jobs
		SET state = 'running', started_at = $3, updated_at = $3
		WHERE id = $1 AND worker_id = $2 AND state = 'claimed'
		RETURNING `+jobCols, jobID, workerID, now), out)
	if err != nil {
		return nil, wrap("start job", notFound(err))
	}
	return out, nil
}

// FinishJob marks a job as done with an artifact result reference.
func (s *Store) FinishJob(ctx context.Context, jobID uuid.UUID, workerID string, resultRef json.RawMessage) (*model.LiveProcessingJob, error) {
	now := time.Now()
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		UPDATE live_processing_jobs
		SET state = 'done', result_ref = $3, finished_at = $4, updated_at = $4, progress_pct = 100
		WHERE id = $1 AND worker_id = $2 AND state = 'running'
		RETURNING `+jobCols, jobID, workerID, resultRef, now), out)
	if err != nil {
		return nil, wrap("finish job", notFound(err))
	}
	return out, nil
}

// FailJob marks a job as failed, incrementing the retry count.
// If retries are exhausted (retry_count >= max_retries), state stays 'failed'.
func (s *Store) FailJob(ctx context.Context, jobID uuid.UUID, workerID, errMsg string) (*model.LiveProcessingJob, error) {
	now := time.Now()
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		UPDATE live_processing_jobs
		SET state = CASE
			WHEN retry_count + 1 < max_retries THEN 'pending'
			ELSE 'failed'
		    END,
		    retry_count = retry_count + 1,
		    error_message = $3,
		    worker_id = NULL,
		    claimed_at = NULL,
		    finished_at = $4,
		    updated_at = $4
		WHERE id = $1 AND worker_id = $2 AND state IN ('claimed','running')
		RETURNING `+jobCols, jobID, workerID, errMsg, now), out)
	if err != nil {
		return nil, wrap("fail job", notFound(err))
	}
	return out, nil
}

// CancelJob cancels a pending or claimed job (not running).
func (s *Store) CancelJob(ctx context.Context, jobID uuid.UUID) (*model.LiveProcessingJob, error) {
	now := time.Now()
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		UPDATE live_processing_jobs
		SET state = 'cancelled', finished_at = $2, updated_at = $2
		WHERE id = $1 AND state IN ('pending', 'claimed')
		RETURNING `+jobCols, jobID, now), out)
	if err != nil {
		return nil, wrap("cancel job", notFound(err))
	}
	return out, nil
}

// GetJob returns a job by ID.
func (s *Store) GetJob(ctx context.Context, jobID uuid.UUID) (*model.LiveProcessingJob, error) {
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx,
		`SELECT `+jobCols+` FROM live_processing_jobs WHERE id = $1`, jobID), out)
	if err != nil {
		return nil, wrap("get job", notFound(err))
	}
	return out, nil
}

// ListJobs returns jobs for a session, filtered by state if non-empty.
func (s *Store) ListJobs(ctx context.Context, sessionID uuid.UUID, state model.JobState) ([]model.LiveProcessingJob, error) {
	q := `SELECT ` + jobCols + ` FROM live_processing_jobs WHERE session_id = $1 AND deleted_at IS NULL`
	args := []interface{}{sessionID}
	if state != "" {
		q += ` AND state = $2`
		args = append(args, string(state))
	}
	q += ` ORDER BY created_at`
	rows, err := s.q.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, wrap("list jobs", err)
	}
	defer rows.Close()
	var out []model.LiveProcessingJob
	for rows.Next() {
		var j model.LiveProcessingJob
		if err := scanJob(rows, &j); err != nil {
			return nil, wrap("scan job", err)
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// SoftDeleteJob tombstones a job and its artifacts.
func (s *Store) SoftDeleteJob(ctx context.Context, jobID uuid.UUID) error {
	now := time.Now()
	_, err := s.q.ExecContext(ctx,
		`UPDATE live_processing_jobs SET deleted_at = $2 WHERE id = $1`, jobID, now)
	return wrap("soft delete job", err)
}

// ClaimNextPendingJob atomically claims the oldest pending job of a given type
// for a worker. Returns ErrNotFound when no pending jobs exist.
func (s *Store) ClaimNextPendingJob(ctx context.Context, jobType model.JobType, workerID string, projectID *uuid.UUID) (*model.LiveProcessingJob, error) {
	now := time.Now()
	out := &model.LiveProcessingJob{}
	err := scanJob(s.q.QueryRowContext(ctx, `
		UPDATE live_processing_jobs
		SET state = 'claimed', worker_id = $2, claimed_at = $3, updated_at = $3
		WHERE id = (
		    SELECT id FROM live_processing_jobs
		    WHERE job_type = $1 AND state = 'pending' AND deleted_at IS NULL
		      AND ($4::uuid IS NULL OR project_id = $4)
		    ORDER BY created_at
		    LIMIT 1
		    FOR UPDATE SKIP LOCKED
		)
		RETURNING `+jobCols, string(jobType), workerID, now, projectID), out)
	if err != nil {
		return nil, wrap("claim next job", notFound(err))
	}
	return out, nil
}

// RequeueStaleJobs returns jobs whose worker disappeared to the queue, or
// fails them once their retries are used up.
func (s *Store) RequeueStaleJobs(ctx context.Context, claimedBefore time.Time) (int64, error) {
	now := time.Now()
	res, err := s.q.ExecContext(ctx, `
		UPDATE live_processing_jobs
		SET state = CASE WHEN retry_count + 1 < max_retries THEN 'pending' ELSE 'failed' END,
		    retry_count = retry_count + 1,
		    error_message = 'worker stopped without reporting a result',
		    worker_id = NULL, claimed_at = NULL, updated_at = $2
		WHERE state IN ('claimed','running') AND deleted_at IS NULL
 AND ((worker_id LIKE 'binary:%' AND claimed_at < $1) OR (worker_id NOT LIKE 'binary:%' AND claimed_at < $2::timestamptz - interval '2 hours'))`, claimedBefore, now)
	if err != nil {
		return 0, wrap("requeue stale jobs", err)
	}
	return res.RowsAffected()
}
