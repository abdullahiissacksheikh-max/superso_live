package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
)

// MessageLogRepository defines persistence operations for outgoing message logs.
type MessageLogRepository interface {
	// Create inserts a new message log record and returns the saved entry.
	Create(ctx context.Context, log *model.MessageLog) (*model.MessageLog, error)
	// UpdateStatus sets the status, provider_message_id, error, and delivered_at of an existing log.
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.MessageStatus, providerMsgID, errMsg *string) error
	// FindByID returns a single log entry by primary key.
	FindByID(ctx context.Context, id uuid.UUID) (*model.MessageLog, error)
	// FindByProject returns all message logs for a project, most recent first.
	FindByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*model.MessageLog, error)
}

type messageLogRepository struct {
	db *database.DB
}

// NewMessageLogRepository constructs a PostgreSQL-backed MessageLogRepository.
func NewMessageLogRepository(db *database.DB) MessageLogRepository {
	return &messageLogRepository{db: db}
}

const msgLogColumns = `id, project_id, integration_id, provider, message_type, template_type, user_id, recipient, message, status, provider_message_id, error, created_at, delivered_at`

func scanMessageLog(row interface{ Scan(...interface{}) error }) (*model.MessageLog, error) {
	l := &model.MessageLog{}

	var integrationID sql.NullString
	var userID sql.NullString
	var templateType sql.NullString
	var providerMsgID sql.NullString
	var errMsg sql.NullString
	var deliveredAt sql.NullTime

	err := row.Scan(
		&l.ID, &l.ProjectID,
		&integrationID,
		&l.Provider, &l.MessageType,
		&templateType,
		&userID,
		&l.Recipient, &l.Message, &l.Status,
		&providerMsgID, &errMsg,
		&l.CreatedAt, &deliveredAt,
	)
	if err != nil {
		return nil, err
	}

	if integrationID.Valid {
		id, _ := uuid.Parse(integrationID.String)
		l.IntegrationID = &id
	}
	if userID.Valid {
		id, _ := uuid.Parse(userID.String)
		l.UserID = &id
	}
	if templateType.Valid {
		l.TemplateType = &templateType.String
	}
	if providerMsgID.Valid {
		l.ProviderMessageID = &providerMsgID.String
	}
	if errMsg.Valid {
		l.Error = &errMsg.String
	}
	if deliveredAt.Valid {
		t := deliveredAt.Time
		l.DeliveredAt = &t
	}
	return l, nil
}

func (r *messageLogRepository) Create(ctx context.Context, l *model.MessageLog) (*model.MessageLog, error) {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now().UTC()
	}
	if l.Status == "" {
		l.Status = model.MessageStatusPending
	}

	query := `
		INSERT INTO message_logs (
			id, project_id, integration_id, provider, message_type, template_type,
			user_id, recipient, message, status, provider_message_id, error, created_at, delivered_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING ` + msgLogColumns

	var integrationID interface{} = nil
	if l.IntegrationID != nil {
		integrationID = l.IntegrationID.String()
	}
	var userID interface{} = nil
	if l.UserID != nil {
		userID = l.UserID.String()
	}

	row := r.db.QueryRowContext(ctx, query,
		l.ID, l.ProjectID,
		integrationID,
		l.Provider, l.MessageType,
		l.TemplateType,
		userID,
		l.Recipient, l.Message, string(l.Status),
		l.ProviderMessageID, l.Error,
		l.CreatedAt, l.DeliveredAt,
	)
	saved, err := scanMessageLog(row)
	if err != nil {
		return nil, fmt.Errorf("messageLogRepository.Create: %w", err)
	}
	return saved, nil
}

func (r *messageLogRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status model.MessageStatus, providerMsgID, errMsg *string) error {
	var deliveredAt interface{} = nil
	if status == model.MessageStatusDelivered || status == model.MessageStatusSent {
		now := time.Now().UTC()
		deliveredAt = now
	}

	query := `
		UPDATE message_logs
		SET status = $1, provider_message_id = $2, error = $3, delivered_at = $4
		WHERE id = $5`
	result, err := r.db.ExecContext(ctx, query, string(status), providerMsgID, errMsg, deliveredAt, id)
	if err != nil {
		return fmt.Errorf("messageLogRepository.UpdateStatus: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return authErrors.ErrNotFound
	}
	return nil
}

func (r *messageLogRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.MessageLog, error) {
	query := `SELECT ` + msgLogColumns + ` FROM message_logs WHERE id = $1`
	l, err := scanMessageLog(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrNotFound
		}
		return nil, fmt.Errorf("messageLogRepository.FindByID: %w", err)
	}
	return l, nil
}

func (r *messageLogRepository) FindByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*model.MessageLog, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `SELECT ` + msgLogColumns + `
		FROM message_logs
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, query, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("messageLogRepository.FindByProject: %w", err)
	}
	defer rows.Close()

	var logs []*model.MessageLog
	for rows.Next() {
		l, err := scanMessageLog(rows)
		if err != nil {
			return nil, fmt.Errorf("messageLogRepository.FindByProject scan: %w", err)
		}
		logs = append(logs, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("messageLogRepository.FindByProject rows: %w", err)
	}
	return logs, nil
}
