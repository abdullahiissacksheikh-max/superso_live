package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/model"
)

// NotificationPolicyRepository manages per-project, per-event notification settings.
type NotificationPolicyRepository interface {
	// ListAll returns all notification policy rows for the project.
	// If rows are missing for some events, defaults are returned (not persisted).
	ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.NotificationPolicy, error)
	// GetByEvent returns the policy for one event type.
	// Returns the default policy (not persisted) if not found.
	GetByEvent(ctx context.Context, projectID uuid.UUID, eventType string) (*model.NotificationPolicy, error)
	// Upsert creates or updates a single event policy row.
	Upsert(ctx context.Context, p *model.NotificationPolicy) (*model.NotificationPolicy, error)
	// UpsertBulk creates or updates multiple policy rows in one operation.
	UpsertBulk(ctx context.Context, policies []*model.NotificationPolicy) error
	// EnsureDefaults inserts default rows for all events that don't yet have a row.
	EnsureDefaults(ctx context.Context, projectID uuid.UUID) error
}

type notificationPolicyRepository struct {
	db *database.DB
}

// NewNotificationPolicyRepository constructs a NotificationPolicyRepository.
func NewNotificationPolicyRepository(db *database.DB) NotificationPolicyRepository {
	return &notificationPolicyRepository{db: db}
}

const notifPolicyColumns = `id, project_id, event_type, send_email, send_sms, send_push, send_webhook, created_at, updated_at`

func (r *notificationPolicyRepository) scanRow(row *sql.Row) (*model.NotificationPolicy, error) {
	p := &model.NotificationPolicy{}
	err := row.Scan(&p.ID, &p.ProjectID, &p.EventType, &p.SendEmail, &p.SendSMS, &p.SendPush, &p.SendWebhook, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *notificationPolicyRepository) scanRows(rows *sql.Rows) ([]*model.NotificationPolicy, error) {
	var result []*model.NotificationPolicy
	for rows.Next() {
		p := &model.NotificationPolicy{}
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.EventType, &p.SendEmail, &p.SendSMS, &p.SendPush, &p.SendWebhook, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *notificationPolicyRepository) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.NotificationPolicy, error) {
	// Ensure all default rows exist first.
	if err := r.EnsureDefaults(ctx, projectID); err != nil {
		return nil, err
	}
	q := fmt.Sprintf(`SELECT %s FROM auth_notification_policy WHERE project_id = $1 ORDER BY event_type`, notifPolicyColumns)
	rows, err := r.db.QueryContext(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("notifPolicyRepo.ListAll: %w", err)
	}
	defer rows.Close()
	return r.scanRows(rows)
}

func (r *notificationPolicyRepository) GetByEvent(ctx context.Context, projectID uuid.UUID, eventType string) (*model.NotificationPolicy, error) {
	q := fmt.Sprintf(`SELECT %s FROM auth_notification_policy WHERE project_id = $1 AND event_type = $2`, notifPolicyColumns)
	row := r.db.QueryRowContext(ctx, q, projectID, eventType)
	p, err := r.scanRow(row)
	if err == sql.ErrNoRows {
		// Return default (not persisted).
		return &model.NotificationPolicy{
			ProjectID: projectID,
			EventType: eventType,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("notifPolicyRepo.GetByEvent: %w", err)
	}
	return p, nil
}

func (r *notificationPolicyRepository) Upsert(ctx context.Context, p *model.NotificationPolicy) (*model.NotificationPolicy, error) {
	now := time.Now().UTC()
	q := fmt.Sprintf(`
		INSERT INTO auth_notification_policy
		    (project_id, event_type, send_email, send_sms, send_push, send_webhook, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (project_id, event_type) DO UPDATE SET
		    send_email=$3, send_sms=$4, send_push=$5, send_webhook=$6, updated_at=$8
		RETURNING %s`, notifPolicyColumns)
	row := r.db.QueryRowContext(ctx, q, p.ProjectID, p.EventType, p.SendEmail, p.SendSMS, p.SendPush, p.SendWebhook, now, now)
	updated, err := r.scanRow(row)
	if err != nil {
		return nil, fmt.Errorf("notifPolicyRepo.Upsert: %w", err)
	}
	return updated, nil
}

func (r *notificationPolicyRepository) UpsertBulk(ctx context.Context, policies []*model.NotificationPolicy) error {
	for _, p := range policies {
		if _, err := r.Upsert(ctx, p); err != nil {
			return err
		}
	}
	return nil
}

func (r *notificationPolicyRepository) EnsureDefaults(ctx context.Context, projectID uuid.UUID) error {
	defaults := model.DefaultNotificationPolicies(projectID)
	for _, p := range defaults {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO auth_notification_policy
			    (project_id, event_type, send_email, send_sms, send_push, send_webhook)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (project_id, event_type) DO NOTHING`,
			p.ProjectID, p.EventType, p.SendEmail, p.SendSMS, p.SendPush, p.SendWebhook,
		)
		if err != nil {
			return fmt.Errorf("notifPolicyRepo.EnsureDefaults: %w", err)
		}
	}
	return nil
}
