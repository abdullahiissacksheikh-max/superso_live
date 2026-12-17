package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const aiJobCols = `id, session_id, project_id, purpose, provider, state, result_ref, error_message, started_at, finished_at, metadata, created_at, updated_at`

func scanAIJob(row scanner, j *model.LiveAIJob) error {
	var resultRef, metadata []byte
	err := row.Scan(
		&j.ID, &j.SessionID, &j.ProjectID, &j.Purpose, &j.Provider, &j.State,
		&resultRef, &j.ErrorMessage, &j.StartedAt, &j.FinishedAt,
		&metadata, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if resultRef != nil {
		j.ResultRef = json.RawMessage(resultRef)
	}
	if metadata != nil {
		j.Metadata = json.RawMessage(metadata)
	} else {
		j.Metadata = json.RawMessage("{}")
	}
	return nil
}

// CreateAIJob inserts a new AI pipeline job in pending state.
func (s *Store) CreateAIJob(ctx context.Context, j *model.LiveAIJob) (*model.LiveAIJob, error) {
	if j.Metadata == nil {
		j.Metadata = json.RawMessage("{}")
	}
	if j.Provider == "" {
		j.Provider = "internal"
	}
	out := &model.LiveAIJob{}
	err := scanAIJob(s.q.QueryRowContext(ctx, `
		INSERT INTO live_ai_jobs (session_id, project_id, purpose, provider, state, metadata)
		VALUES ($1, $2, $3, $4, 'pending', $5)
		RETURNING `+aiJobCols,
		j.SessionID, j.ProjectID, string(j.Purpose), j.Provider, j.Metadata), out)
	if err != nil {
		return nil, wrap("create ai job", err)
	}
	return out, nil
}

// GetAIJob returns a single AI job by ID.
func (s *Store) GetAIJob(ctx context.Context, id uuid.UUID) (*model.LiveAIJob, error) {
	out := &model.LiveAIJob{}
	err := scanAIJob(s.q.QueryRowContext(ctx,
		`SELECT `+aiJobCols+` FROM live_ai_jobs WHERE id = $1`, id), out)
	if err != nil {
		return nil, wrap("get ai job", notFound(err))
	}
	return out, nil
}

// ListAIJobs returns AI jobs for a session, optionally filtered by state.
func (s *Store) ListAIJobs(ctx context.Context, sessionID uuid.UUID, state *model.AIJobState) ([]*model.LiveAIJob, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if state != nil {
		rows, err = s.q.QueryContext(ctx,
			`SELECT `+aiJobCols+` FROM live_ai_jobs WHERE session_id = $1 AND state = $2 ORDER BY created_at`,
			sessionID, string(*state))
	} else {
		rows, err = s.q.QueryContext(ctx,
			`SELECT `+aiJobCols+` FROM live_ai_jobs WHERE session_id = $1 ORDER BY created_at`,
			sessionID)
	}
	if err != nil {
		return nil, wrap("list ai jobs", err)
	}
	defer rows.Close()
	var out []*model.LiveAIJob
	for rows.Next() {
		j := &model.LiveAIJob{}
		if err := scanAIJob(rows, j); err != nil {
			return nil, wrap("scan ai job", err)
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// CancelAIJob transitions a pending job to cancelled.
// Returns ErrNotFound if the job is not in pending state.
func (s *Store) CancelAIJob(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	res, err := s.q.ExecContext(ctx, `
		UPDATE live_ai_jobs SET state = 'cancelled', updated_at = $2
		WHERE id = $1 AND state = 'pending'`,
		id, now)
	if err != nil {
		return wrap("cancel ai job", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ClaimAIJob transitions a pending job to processing, setting started_at.
// Returns ErrNotFound if the job is not in pending state (already claimed or cancelled).
func (s *Store) ClaimAIJob(ctx context.Context, id uuid.UUID) (*model.LiveAIJob, error) {
	now := time.Now()
	out := &model.LiveAIJob{}
	err := scanAIJob(s.q.QueryRowContext(ctx, `
		UPDATE live_ai_jobs SET state = 'processing', started_at = $2, updated_at = $2
		WHERE id = $1 AND state = 'pending'
		RETURNING `+aiJobCols,
		id, now), out)
	if err != nil {
		return nil, wrap("claim ai job", notFound(err))
	}
	return out, nil
}

// CompleteAIJob sets state to completed with result_ref and finished_at.
func (s *Store) CompleteAIJob(ctx context.Context, id uuid.UUID, resultRef json.RawMessage) error {
	now := time.Now()
	res, err := s.q.ExecContext(ctx, `
		UPDATE live_ai_jobs SET state = 'completed', result_ref = $2, finished_at = $3, updated_at = $3
		WHERE id = $1 AND state = 'processing'`,
		id, []byte(resultRef), now)
	if err != nil {
		return wrap("complete ai job", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// FailAIJob sets state to failed with an error message and finished_at.
func (s *Store) FailAIJob(ctx context.Context, id uuid.UUID, errMsg string) error {
	now := time.Now()
	res, err := s.q.ExecContext(ctx, `
		UPDATE live_ai_jobs SET state = 'failed', error_message = $2, finished_at = $3, updated_at = $3
		WHERE id = $1 AND state = 'processing'`,
		id, errMsg, now)
	if err != nil {
		return wrap("fail ai job", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
