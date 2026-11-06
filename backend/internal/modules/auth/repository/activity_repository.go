package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/model"
)

// ActivityRepository manages the immutable authentication audit log.
type ActivityRepository interface {
	// Create inserts a new activity entry. Non-blocking — errors logged by caller.
	Create(ctx context.Context, a *model.AuthActivity) error
	// ListByUser returns activity entries for a user in a project, newest first.
	ListByUser(ctx context.Context, userID, projectID uuid.UUID, limit, offset int) ([]*model.AuthActivity, int, error)
}

type activityRepository struct{ db *database.DB }

// NewActivityRepository constructs a PostgreSQL-backed ActivityRepository.
func NewActivityRepository(db *database.DB) ActivityRepository {
	return &activityRepository{db: db}
}

func (r *activityRepository) Create(ctx context.Context, a *model.AuthActivity) error {
	var meta interface{}
	if len(a.Metadata) > 0 {
		meta = a.Metadata
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO auth_activity (user_id, project_id, event_type, ip_address, user_agent, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		a.UserID, a.ProjectID, string(a.EventType), a.IPAddress, a.UserAgent, meta,
	)
	if err != nil {
		return fmt.Errorf("activityRepository.Create: %w", err)
	}
	return nil
}

func (r *activityRepository) ListByUser(ctx context.Context, userID, projectID uuid.UUID, limit, offset int) ([]*model.AuthActivity, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var total int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_activity WHERE user_id = $1 AND project_id = $2`,
		userID, projectID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("activityRepository.ListByUser count: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, project_id, event_type, ip_address, user_agent, metadata, created_at
		FROM auth_activity
		WHERE user_id = $1 AND project_id = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`,
		userID, projectID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("activityRepository.ListByUser query: %w", err)
	}
	defer rows.Close()

	var activities []*model.AuthActivity
	for rows.Next() {
		a := &model.AuthActivity{}
		var meta sql.NullString
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.ProjectID, &a.EventType,
			&a.IPAddress, &a.UserAgent, &meta, &a.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("activityRepository.ListByUser scan: %w", err)
		}
		if meta.Valid && meta.String != "" {
			a.Metadata = json.RawMessage(meta.String)
		}
		activities = append(activities, a)
	}
	return activities, total, rows.Err()
}
