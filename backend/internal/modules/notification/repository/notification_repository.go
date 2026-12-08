// Package notificationrepository provides all database access for the Notification Engine.
package notificationrepository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	notificationdto "superso.io/core/internal/modules/notification/dto"
	notificationerrors "superso.io/core/internal/modules/notification/errors"
	notificationmodel "superso.io/core/internal/modules/notification/model"
)

// ── pgx-compatible TEXT[] helper ─────────────────────────────────────────────

type textArray []string

func (a *textArray) Scan(src any) error {
	if src == nil {
		*a = nil
		return nil
	}
	var raw string
	switch v := src.(type) {
	case []byte:
		raw = string(v)
	case string:
		raw = v
	default:
		return fmt.Errorf("textArray.Scan: unsupported source type %T", src)
	}
	raw = strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(raw), "}"), "{")
	if raw == "" {
		*a = []string{}
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"`)
		out = append(out, p)
	}
	*a = out
	return nil
}

func (a textArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	quoted := make([]string, len(a))
	for i, s := range a {
		quoted[i] = `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return "{" + strings.Join(quoted, ",") + "}", nil
}

// ── Interface ─────────────────────────────────────────────────────────────────

type NotificationRepository interface {
	// Settings
	GetSettings(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationSettings, error)
	UpsertSettings(ctx context.Context, s *notificationmodel.NotificationSettings) (*notificationmodel.NotificationSettings, error)

	// Templates
	CreateTemplate(ctx context.Context, t *notificationmodel.NotificationTemplate) (*notificationmodel.NotificationTemplate, error)
	GetTemplateByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationTemplate, error)
	GetTemplateBySlug(ctx context.Context, slug, channel string, projectID uuid.UUID) (*notificationmodel.NotificationTemplate, error)
	ListTemplates(ctx context.Context, projectID uuid.UUID, channel string, limit, offset int) ([]*notificationmodel.NotificationTemplate, int, error)
	UpdateTemplate(ctx context.Context, t *notificationmodel.NotificationTemplate) (*notificationmodel.NotificationTemplate, error)
	DeleteTemplate(ctx context.Context, id, projectID uuid.UUID) error

	// Logs
	CreateLog(ctx context.Context, l *notificationmodel.NotificationLog) (*notificationmodel.NotificationLog, error)
	GetLogByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationLog, error)
	ListLogs(ctx context.Context, projectID uuid.UUID, channel, status string, limit, offset int) ([]*notificationmodel.NotificationLog, int, error)
	CountLogsByStatus(ctx context.Context, projectID uuid.UUID) (map[string]int64, error)
	CountLogsByChannel(ctx context.Context, projectID uuid.UUID) (map[string]int64, error)

	// Logs (extended)
	UpdateLogStatus(ctx context.Context, id uuid.UUID, status, provider, providerID, errorMessage string, sentAt, failedAt *time.Time) error

	// Queue
	EnqueueItem(ctx context.Context, item *notificationmodel.NotificationQueue) (*notificationmodel.NotificationQueue, error)
	GetQueueItem(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationQueue, error)
	ListQueueItems(ctx context.Context, projectID uuid.UUID, filter notificationdto.QueueFilter) ([]*notificationmodel.NotificationQueue, int, error)
	UpdateQueueStatus(ctx context.Context, id uuid.UUID, fields notificationmodel.QueueUpdateFields) error
	CountQueueByStatus(ctx context.Context, projectID uuid.UUID) (map[string]int64, error)
	ClaimNextQueueItem(ctx context.Context, projectID uuid.UUID, channel string) (*notificationmodel.NotificationQueue, error)
	ListDueQueueItems(ctx context.Context, limit int) ([]*notificationmodel.NotificationQueue, int, error)
	GetQueueStatistics(ctx context.Context, projectID uuid.UUID) (*notificationmodel.QueueStatistics, error)
	ListQueueHistory(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationQueue, int, error)
	CancelQueueItem(ctx context.Context, id, projectID uuid.UUID) error

	// Analytics
	UpsertAnalytics(ctx context.Context, a *notificationmodel.NotificationAnalytics) error
	ListAnalytics(ctx context.Context, projectID uuid.UUID, channel string, days int) ([]*notificationmodel.NotificationAnalytics, error)
	GetAnalyticsSummary(ctx context.Context, projectID uuid.UUID, days int) (map[string]interface{}, error)

	// Preferences
	GetPreferences(ctx context.Context, projectID uuid.UUID, userID string) (*notificationmodel.NotificationPreferences, error)
	ListAllPreferences(ctx context.Context, projectID uuid.UUID, filter notificationdto.PreferencesFilter) ([]*notificationmodel.NotificationPreferences, int, error)
	UpsertPreferences(ctx context.Context, p *notificationmodel.NotificationPreferences) (*notificationmodel.NotificationPreferences, error)
	ResetPreferences(ctx context.Context, projectID uuid.UUID, userID string) error

	// Devices
	RegisterDevice(ctx context.Context, d *notificationmodel.NotificationDevice) (*notificationmodel.NotificationDevice, error)
	GetDeviceByToken(ctx context.Context, projectID uuid.UUID, token string) (*notificationmodel.NotificationDevice, error)
	DeviceBelongsTo(ctx context.Context, projectID, id uuid.UUID, userID string) (bool, error)
	ListDevices(ctx context.Context, projectID uuid.UUID, userID string, limit, offset int) ([]*notificationmodel.NotificationDevice, int, error)
	DeactivateDevice(ctx context.Context, id, projectID uuid.UUID) error
	UpdateDevice(ctx context.Context, id, projectID uuid.UUID, token, appVersion, deviceModel string) (*notificationmodel.NotificationDevice, error)
	ListActiveDevicesByUser(ctx context.Context, projectID uuid.UUID, userID string) ([]*notificationmodel.NotificationDevice, error)
	ListAllActiveUserIDs(ctx context.Context, projectID uuid.UUID) ([]string, error)
	ListAllAuthUserIDs(ctx context.Context, projectID uuid.UUID) ([]string, error)

	// Schedules
	CreateSchedule(ctx context.Context, s *notificationmodel.NotificationSchedule) (*notificationmodel.NotificationSchedule, error)
	GetScheduleByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationSchedule, error)
	ListSchedules(ctx context.Context, projectID uuid.UUID, status string, limit, offset int) ([]*notificationmodel.NotificationSchedule, int, error)
	UpdateSchedule(ctx context.Context, s *notificationmodel.NotificationSchedule) (*notificationmodel.NotificationSchedule, error)
	DeleteSchedule(ctx context.Context, id, projectID uuid.UUID) error
	ListDueSchedules(ctx context.Context) ([]*notificationmodel.NotificationSchedule, error)

	// Batches
	CreateBatch(ctx context.Context, b *notificationmodel.NotificationBatch) (*notificationmodel.NotificationBatch, error)
	GetBatchByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationBatch, error)
	ListBatches(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationBatch, int, error)
	UpdateBatch(ctx context.Context, b *notificationmodel.NotificationBatch) (*notificationmodel.NotificationBatch, error)

	// In-App
	CreateInApp(ctx context.Context, n *notificationmodel.NotificationInApp) (*notificationmodel.NotificationInApp, error)
	GetInAppByID(ctx context.Context, id uuid.UUID, projectID uuid.UUID) (*notificationmodel.NotificationInApp, error)
	ListInApp(ctx context.Context, projectID uuid.UUID, filter notificationdto.InboxFilter) ([]*notificationmodel.NotificationInApp, int, int, error)
	MarkInAppRead(ctx context.Context, id uuid.UUID, projectID uuid.UUID) (*notificationmodel.NotificationInApp, error)
	MarkInAppUnread(ctx context.Context, id uuid.UUID, projectID uuid.UUID) error
	MarkAllInAppRead(ctx context.Context, projectID uuid.UUID, userID string) error
	StarInApp(ctx context.Context, id, projectID uuid.UUID) error
	UnstarInApp(ctx context.Context, id, projectID uuid.UUID) error
	ArchiveInApp(ctx context.Context, id, projectID uuid.UUID) error
	ArchiveAllInApp(ctx context.Context, projectID uuid.UUID, userID string) error
	RestoreInApp(ctx context.Context, id, projectID uuid.UUID) error
	SoftDeleteInApp(ctx context.Context, id, projectID uuid.UUID) error
	PermanentDeleteInApp(ctx context.Context, id, projectID uuid.UUID) error
	DeleteAllInApp(ctx context.Context, projectID uuid.UUID, userID string) error
	GetInboxCount(ctx context.Context, projectID uuid.UUID, userID string) (total, unread int, err error)
	GetInboxCategories(ctx context.Context, projectID uuid.UUID, userID string) ([]string, error)
	GetInboxHistory(ctx context.Context, projectID uuid.UUID, userID string, limit, offset int) ([]*notificationmodel.NotificationInApp, int, error)
	SearchInbox(ctx context.Context, projectID uuid.UUID, userID, q string, limit, offset int) ([]*notificationmodel.NotificationInApp, int, error)
	TrackInAppClick(ctx context.Context, id, projectID uuid.UUID) error

	// Events
	CreateEvent(ctx context.Context, e *notificationmodel.NotificationEvent) (*notificationmodel.NotificationEvent, error)
	GetEventByKeyV2(ctx context.Context, projectID uuid.UUID, eventKey string) (*notificationmodel.NotificationEvent, error)
	GetEventByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationEvent, error)
	ListEvents(ctx context.Context, projectID uuid.UUID, filter notificationdto.EventListFilter) ([]*notificationmodel.NotificationEvent, int, error)
	UpdateEvent(ctx context.Context, e *notificationmodel.NotificationEvent) (*notificationmodel.NotificationEvent, error)
	DeleteEvent(ctx context.Context, id, projectID uuid.UUID) error
	GetEventHistory(ctx context.Context, eventID, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationQueue, int, error)

	// Event template mappings (multi-channel assignments)
	GetEventTemplates(ctx context.Context, eventID uuid.UUID) ([]notificationmodel.EventTemplateMapping, error)
	UpsertEventTemplates(ctx context.Context, eventID uuid.UUID, inputs []notificationmodel.EventTemplateMapping) ([]notificationmodel.EventTemplateMapping, error)

	// Overview
	GetOverview(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationOverview, error)

	// Push provider config (Notification-owned, not Auth)
	GetPushProvider(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationPushProvider, error)
	UpsertPushProvider(ctx context.Context, p *notificationmodel.NotificationPushProvider) (*notificationmodel.NotificationPushProvider, error)
	DeletePushProvider(ctx context.Context, projectID uuid.UUID) error
}

// ── Implementation ────────────────────────────────────────────────────────────

type postgresNotificationRepository struct {
	db *database.DB
}

func NewNotificationRepository(db *database.DB) NotificationRepository {
	return &postgresNotificationRepository{db: db}
}

// ── Settings ──────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) GetSettings(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationSettings, error) {
	s := &notificationmodel.NotificationSettings{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id,
		       inapp_enabled, push_enabled, email_enabled, sms_enabled,
		       COALESCE(email_provider,''), COALESCE(sms_provider,''), COALESCE(push_provider,''),
		       COALESCE(default_from_name,''), COALESCE(default_from_email,''), COALESCE(default_from_phone,''),
		       COALESCE(reply_to,''), COALESCE(subject_prefix,''),
		       rate_limit_per_min, rate_limit_per_hour, rate_limit_per_day,
		       queue_enabled, max_retries, retry_delay_secs,
		       created_at, updated_at
		FROM notification_settings WHERE project_id = $1`, projectID).Scan(
		&s.ID, &s.ProjectID,
		&s.InAppEnabled, &s.PushEnabled, &s.EmailEnabled, &s.SMSEnabled,
		&s.EmailProvider, &s.SMSProvider, &s.PushProvider,
		&s.DefaultFromName, &s.DefaultFromEmail, &s.DefaultFromPhone,
		&s.ReplyTo, &s.SubjectPrefix,
		&s.RateLimitPerMin, &s.RateLimitPerHour, &s.RateLimitPerDay,
		&s.QueueEnabled, &s.MaxRetries, &s.RetryDelaySecs,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return s, err
}

func (r *postgresNotificationRepository) UpsertSettings(ctx context.Context, s *notificationmodel.NotificationSettings) (*notificationmodel.NotificationSettings, error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	s.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_settings (
			id, project_id,
			inapp_enabled, push_enabled, email_enabled, sms_enabled,
			email_provider, sms_provider, push_provider,
			default_from_name, default_from_email, default_from_phone,
			reply_to, subject_prefix,
			rate_limit_per_min, rate_limit_per_hour, rate_limit_per_day,
			queue_enabled, max_retries, retry_delay_secs,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,NOW(),NOW())
		ON CONFLICT (project_id) DO UPDATE SET
			inapp_enabled      = EXCLUDED.inapp_enabled,
			push_enabled       = EXCLUDED.push_enabled,
			email_enabled      = EXCLUDED.email_enabled,
			sms_enabled        = EXCLUDED.sms_enabled,
			email_provider     = EXCLUDED.email_provider,
			sms_provider       = EXCLUDED.sms_provider,
			push_provider      = EXCLUDED.push_provider,
			default_from_name  = EXCLUDED.default_from_name,
			default_from_email = EXCLUDED.default_from_email,
			default_from_phone = EXCLUDED.default_from_phone,
			reply_to            = EXCLUDED.reply_to,
			subject_prefix      = EXCLUDED.subject_prefix,
			rate_limit_per_min  = EXCLUDED.rate_limit_per_min,
			rate_limit_per_hour = EXCLUDED.rate_limit_per_hour,
			rate_limit_per_day  = EXCLUDED.rate_limit_per_day,
			queue_enabled       = EXCLUDED.queue_enabled,
			max_retries         = EXCLUDED.max_retries,
			retry_delay_secs    = EXCLUDED.retry_delay_secs,
			updated_at          = NOW()`,
		s.ID, s.ProjectID,
		s.InAppEnabled, s.PushEnabled, s.EmailEnabled, s.SMSEnabled,
		s.EmailProvider, s.SMSProvider, s.PushProvider,
		s.DefaultFromName, s.DefaultFromEmail, s.DefaultFromPhone,
		s.ReplyTo, s.SubjectPrefix,
		s.RateLimitPerMin, s.RateLimitPerHour, s.RateLimitPerDay,
		s.QueueEnabled, s.MaxRetries, s.RetryDelaySecs,
	)
	if err != nil {
		return nil, err
	}
	return r.GetSettings(ctx, s.ProjectID)
}

// ── Templates ─────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) CreateTemplate(ctx context.Context, t *notificationmodel.NotificationTemplate) (*notificationmodel.NotificationTemplate, error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	vars, _ := json.Marshal(t.Variables)
	meta, _ := json.Marshal(t.Metadata)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_templates (id, project_id, name, slug, channel, subject, body, variables, metadata, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW(),NOW())`,
		t.ID, t.ProjectID, t.Name, t.Slug, t.Channel, t.Subject, t.Body, vars, meta, t.IsActive,
	)
	if err != nil {
		return nil, err
	}
	return r.GetTemplateByID(ctx, t.ID, t.ProjectID)
}

func (r *postgresNotificationRepository) GetTemplateByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationTemplate, error) {
	return r.scanTemplate(r.db.QueryRowContext(ctx, `
		SELECT id, project_id, name, slug, channel, COALESCE(subject,''), body, variables, metadata, is_active, created_at, updated_at
		FROM notification_templates WHERE id=$1 AND project_id=$2`, id, projectID))
}

func (r *postgresNotificationRepository) GetTemplateBySlug(ctx context.Context, slug, channel string, projectID uuid.UUID) (*notificationmodel.NotificationTemplate, error) {
	return r.scanTemplate(r.db.QueryRowContext(ctx, `
		SELECT id, project_id, name, slug, channel, COALESCE(subject,''), body, variables, metadata, is_active, created_at, updated_at
		FROM notification_templates WHERE slug=$1 AND channel=$2 AND project_id=$3`, slug, channel, projectID))
}

func (r *postgresNotificationRepository) scanTemplate(row *sql.Row) (*notificationmodel.NotificationTemplate, error) {
	t := &notificationmodel.NotificationTemplate{}
	var vars, meta []byte
	err := row.Scan(&t.ID, &t.ProjectID, &t.Name, &t.Slug, &t.Channel, &t.Subject, &t.Body, &vars, &meta, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(vars, &t.Variables)
	_ = json.Unmarshal(meta, &t.Metadata)
	return t, nil
}

func (r *postgresNotificationRepository) ListTemplates(ctx context.Context, projectID uuid.UUID, channel string, limit, offset int) ([]*notificationmodel.NotificationTemplate, int, error) {
	var total int
	query := `SELECT COUNT(*) FROM notification_templates WHERE project_id=$1`
	args := []interface{}{projectID}
	if channel != "" {
		query += ` AND channel=$2`
		args = append(args, channel)
	}
	_ = r.db.QueryRowContext(ctx, query, args...).Scan(&total)

	listQuery := `SELECT id, project_id, name, slug, channel, COALESCE(subject,''), body, variables, metadata, is_active, created_at, updated_at
		FROM notification_templates WHERE project_id=$1`
	listArgs := []interface{}{projectID}
	argIdx := 2
	if channel != "" {
		listQuery += fmt.Sprintf(` AND channel=$%d`, argIdx)
		listArgs = append(listArgs, channel)
		argIdx++
	}
	listQuery += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	listArgs = append(listArgs, limit, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var templates []*notificationmodel.NotificationTemplate
	for rows.Next() {
		t := &notificationmodel.NotificationTemplate{}
		var vars, meta []byte
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Name, &t.Slug, &t.Channel, &t.Subject, &t.Body, &vars, &meta, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(vars, &t.Variables)
		_ = json.Unmarshal(meta, &t.Metadata)
		templates = append(templates, t)
	}
	return templates, total, rows.Err()
}

func (r *postgresNotificationRepository) UpdateTemplate(ctx context.Context, t *notificationmodel.NotificationTemplate) (*notificationmodel.NotificationTemplate, error) {
	vars, _ := json.Marshal(t.Variables)
	meta, _ := json.Marshal(t.Metadata)
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_templates SET name=$1, subject=$2, body=$3, variables=$4, metadata=$5, is_active=$6, updated_at=NOW()
		WHERE id=$7 AND project_id=$8`,
		t.Name, t.Subject, t.Body, vars, meta, t.IsActive, t.ID, t.ProjectID,
	)
	if err != nil {
		return nil, err
	}
	return r.GetTemplateByID(ctx, t.ID, t.ProjectID)
}

func (r *postgresNotificationRepository) DeleteTemplate(ctx context.Context, id, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM notification_templates WHERE id=$1 AND project_id=$2`, id, projectID)
	return err
}

// ── Logs ──────────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) CreateLog(ctx context.Context, l *notificationmodel.NotificationLog) (*notificationmodel.NotificationLog, error) {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	meta, _ := json.Marshal(l.Metadata)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_logs
			(id, project_id, template_id, batch_id, channel, provider, recipient_id, recipient_ref,
			 subject, body, status, error_message, provider_id, metadata, sent_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,NOW())`,
		l.ID, l.ProjectID, l.TemplateID, l.BatchID, l.Channel, l.Provider,
		l.RecipientID, l.RecipientRef, l.Subject, l.Body,
		l.Status, l.ErrorMessage, l.ProviderID, meta, l.SentAt,
	)
	if err != nil {
		return nil, err
	}
	return r.GetLogByID(ctx, l.ID, l.ProjectID)
}

func (r *postgresNotificationRepository) GetLogByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationLog, error) {
	l := &notificationmodel.NotificationLog{}
	var meta []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, template_id, batch_id, channel,
		       COALESCE(provider,''), COALESCE(recipient_id,''), COALESCE(recipient_ref,''),
		       COALESCE(subject,''), COALESCE(body,''), status,
		       COALESCE(error_message,''), COALESCE(provider_id,''),
		       metadata, sent_at, delivered_at, failed_at, created_at
		FROM notification_logs WHERE id=$1 AND project_id=$2`, id, projectID).Scan(
		&l.ID, &l.ProjectID, &l.TemplateID, &l.BatchID, &l.Channel,
		&l.Provider, &l.RecipientID, &l.RecipientRef,
		&l.Subject, &l.Body, &l.Status,
		&l.ErrorMessage, &l.ProviderID,
		&meta, &l.SentAt, &l.DeliveredAt, &l.FailedAt, &l.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(meta, &l.Metadata)
	return l, nil
}

func (r *postgresNotificationRepository) ListLogs(ctx context.Context, projectID uuid.UUID, channel, status string, limit, offset int) ([]*notificationmodel.NotificationLog, int, error) {
	var total int
	countQ := `SELECT COUNT(*) FROM notification_logs WHERE project_id=$1`
	countArgs := []interface{}{projectID}
	argIdx := 2
	if channel != "" {
		countQ += fmt.Sprintf(` AND channel=$%d`, argIdx)
		countArgs = append(countArgs, channel)
		argIdx++
	}
	if status != "" {
		countQ += fmt.Sprintf(` AND status=$%d`, argIdx)
		countArgs = append(countArgs, status)
		argIdx++
	}
	_ = r.db.QueryRowContext(ctx, countQ, countArgs...).Scan(&total)

	listQ := `SELECT id, project_id, template_id, batch_id, channel,
		       COALESCE(provider,''), COALESCE(recipient_id,''), COALESCE(recipient_ref,''),
		       COALESCE(subject,''), COALESCE(body,''), status,
		       COALESCE(error_message,''), COALESCE(provider_id,''),
		       metadata, sent_at, delivered_at, failed_at, created_at
		FROM notification_logs WHERE project_id=$1`
	listArgs := []interface{}{projectID}
	argIdx = 2
	if channel != "" {
		listQ += fmt.Sprintf(` AND channel=$%d`, argIdx)
		listArgs = append(listArgs, channel)
		argIdx++
	}
	if status != "" {
		listQ += fmt.Sprintf(` AND status=$%d`, argIdx)
		listArgs = append(listArgs, status)
		argIdx++
	}
	listQ += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	listArgs = append(listArgs, limit, offset)

	rows, err := r.db.QueryContext(ctx, listQ, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*notificationmodel.NotificationLog
	for rows.Next() {
		l := &notificationmodel.NotificationLog{}
		var meta []byte
		if err := rows.Scan(
			&l.ID, &l.ProjectID, &l.TemplateID, &l.BatchID, &l.Channel,
			&l.Provider, &l.RecipientID, &l.RecipientRef,
			&l.Subject, &l.Body, &l.Status,
			&l.ErrorMessage, &l.ProviderID,
			&meta, &l.SentAt, &l.DeliveredAt, &l.FailedAt, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(meta, &l.Metadata)
		logs = append(logs, l)
	}
	return logs, total, rows.Err()
}

func (r *postgresNotificationRepository) CountLogsByStatus(ctx context.Context, projectID uuid.UUID) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM notification_logs WHERE project_id=$1 GROUP BY status`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]int64{}
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		result[status] = count
	}
	return result, rows.Err()
}

func (r *postgresNotificationRepository) CountLogsByChannel(ctx context.Context, projectID uuid.UUID) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT channel, COUNT(*) FROM notification_logs WHERE project_id=$1 GROUP BY channel`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]int64{}
	for rows.Next() {
		var channel string
		var count int64
		if err := rows.Scan(&channel, &count); err != nil {
			return nil, err
		}
		result[channel] = count
	}
	return result, rows.Err()
}

// ── Log update ────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) UpdateLogStatus(ctx context.Context, id uuid.UUID, status, provider, providerID, errorMessage string, sentAt, failedAt *time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_logs
		SET status=$1,
		    provider      = CASE WHEN $2 <> '' THEN $2 ELSE provider END,
		    provider_id   = CASE WHEN $3 <> '' THEN $3 ELSE provider_id END,
		    error_message = CASE WHEN $4 <> '' THEN $4 ELSE error_message END,
		    sent_at       = CASE WHEN $5::TIMESTAMPTZ IS NOT NULL THEN $5 ELSE sent_at END,
		    failed_at     = CASE WHEN $6::TIMESTAMPTZ IS NOT NULL THEN $6 ELSE failed_at END
		WHERE id=$7`,
		status, provider, providerID, errorMessage, sentAt, failedAt, id,
	)
	return err
}

// ── Queue ─────────────────────────────────────────────────────────────────────

// queueColumns is the canonical column list for scanning notification_queue rows.
// ORDER must match scanQueueRow.
const queueColumns = `
	id, project_id, log_id, channel, COALESCE(provider,''), recipient_ref,
	COALESCE(recipient_id,''), template_id, COALESCE(template_name,''), COALESCE(template_slug,''),
	event_id, COALESCE(event_key,''), schedule_id, broadcast_id,
	COALESCE(source,'api'), COALESCE(subject,''), body, payload, metadata,
	status, attempts, max_attempts, next_attempt_at, COALESCE(last_error,''), scheduled_for,
	started_at, completed_at, COALESCE(worker_id,''), execution_time_ms,
	COALESCE(provider_response,''), retry_delay_secs,
	created_at, updated_at`

// scanQueueRow scans a row produced by a queueColumns SELECT into a NotificationQueue struct.
func scanQueueRow(row interface {
	Scan(dest ...any) error
}) (*notificationmodel.NotificationQueue, error) {
	q := &notificationmodel.NotificationQueue{}
	var meta, payload []byte
	var execMs sql.NullInt64
	err := row.Scan(
		&q.ID, &q.ProjectID, &q.LogID, &q.Channel, &q.Provider, &q.RecipientRef,
		&q.RecipientID, &q.TemplateID, &q.TemplateName, &q.TemplateSlug,
		&q.EventID, &q.EventKey, &q.ScheduleID, &q.BroadcastID,
		&q.Source, &q.Subject, &q.Body, &payload, &meta,
		&q.Status, &q.Attempts, &q.MaxAttempts, &q.NextAttemptAt, &q.LastError, &q.ScheduledFor,
		&q.StartedAt, &q.CompletedAt, &q.WorkerID, &execMs,
		&q.ProviderResponse, &q.RetryDelaySecs,
		&q.CreatedAt, &q.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(meta, &q.Metadata)
	_ = json.Unmarshal(payload, &q.Payload)
	if execMs.Valid {
		ms := execMs.Int64
		q.ExecutionTimeMs = &ms
	}
	return q, nil
}

func (r *postgresNotificationRepository) EnqueueItem(ctx context.Context, item *notificationmodel.NotificationQueue) (*notificationmodel.NotificationQueue, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	meta, _ := json.Marshal(item.Metadata)
	payload, _ := json.Marshal(item.Payload)
	source := item.Source
	if source == "" {
		source = notificationmodel.QueueSourceAPI
	}
	retryDelay := item.RetryDelaySecs
	if retryDelay <= 0 {
		retryDelay = 60
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_queue (
			id, project_id, log_id, channel, provider, recipient_ref, recipient_id,
			template_id, template_name, template_slug,
			event_id, event_key, schedule_id, broadcast_id,
			source, subject, body, payload, metadata,
			status, attempts, max_attempts, next_attempt_at, scheduled_for,
			retry_delay_secs, created_at, updated_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,
			$8,$9,$10,
			$11,$12,$13,$14,
			$15,$16,$17,$18,$19,
			$20,$21,$22,$23,$24,
			$25,NOW(),NOW()
		)`,
		item.ID, item.ProjectID, item.LogID, item.Channel, item.Provider, item.RecipientRef, item.RecipientID,
		item.TemplateID, item.TemplateName, item.TemplateSlug,
		item.EventID, item.EventKey, item.ScheduleID, item.BroadcastID,
		source, item.Subject, item.Body, payload, meta,
		item.Status, item.Attempts, item.MaxAttempts, item.NextAttemptAt, item.ScheduledFor,
		retryDelay,
	)
	if err != nil {
		return nil, err
	}
	return r.GetQueueItem(ctx, item.ID, item.ProjectID)
}

func (r *postgresNotificationRepository) GetQueueItem(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationQueue, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+queueColumns+` FROM notification_queue WHERE id=$1 AND project_id=$2`,
		id, projectID)
	q, err := scanQueueRow(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return q, err
}

func (r *postgresNotificationRepository) ListQueueItems(ctx context.Context, projectID uuid.UUID, filter notificationdto.QueueFilter) ([]*notificationmodel.NotificationQueue, int, error) {
	// Build WHERE clause dynamically
	where := `project_id=$1`
	args := []interface{}{projectID}
	idx := 2

	if filter.Status != "" {
		where += fmt.Sprintf(` AND status=$%d`, idx)
		args = append(args, filter.Status)
		idx++
	}
	if filter.Channel != "" {
		where += fmt.Sprintf(` AND channel=$%d`, idx)
		args = append(args, filter.Channel)
		idx++
	}
	if filter.Source != "" {
		where += fmt.Sprintf(` AND source=$%d`, idx)
		args = append(args, filter.Source)
		idx++
	}
	if filter.Provider != "" {
		where += fmt.Sprintf(` AND provider=$%d`, idx)
		args = append(args, filter.Provider)
		idx++
	}
	if filter.TemplateID != "" {
		where += fmt.Sprintf(` AND template_id=$%d`, idx)
		args = append(args, filter.TemplateID)
		idx++
	}
	if filter.Search != "" {
		where += fmt.Sprintf(` AND (subject ILIKE $%d OR body ILIKE $%d OR recipient_ref ILIKE $%d)`, idx, idx, idx)
		args = append(args, "%"+filter.Search+"%")
		idx++
	}
	if filter.DateFrom != nil {
		where += fmt.Sprintf(` AND created_at >= $%d`, idx)
		args = append(args, filter.DateFrom)
		idx++
	}
	if filter.DateTo != nil {
		where += fmt.Sprintf(` AND created_at <= $%d`, idx)
		args = append(args, filter.DateTo)
		idx++
	}

	var total int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_queue WHERE `+where, args...).Scan(&total)

	// Sorting
	sortBy := "created_at"
	switch filter.SortBy {
	case "next_attempt_at", "status", "channel", "source", "attempts",
		"created_at", "updated_at", "started_at", "completed_at":
		sortBy = filter.SortBy
	}
	sortDir := "DESC"
	if strings.ToUpper(filter.SortDir) == "ASC" {
		sortDir = "ASC"
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	listQ := `SELECT ` + queueColumns + ` FROM notification_queue WHERE ` + where +
		fmt.Sprintf(` ORDER BY %s %s LIMIT $%d OFFSET $%d`, sortBy, sortDir, idx, idx+1)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*notificationmodel.NotificationQueue
	for rows.Next() {
		q, err := scanQueueRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, q)
	}
	return items, total, rows.Err()
}

// UpdateQueueStatus atomically updates mutable queue state. It always writes
// Status, Attempts, and updated_at. Optional fields are written only when
// non-zero / non-nil. NextAttemptAt defaults to NOW()+60s when nil and the
// status is pending.
func (r *postgresNotificationRepository) UpdateQueueStatus(ctx context.Context, id uuid.UUID, fields notificationmodel.QueueUpdateFields) error {
	// Compute next_attempt_at
	var nextAttempt time.Time
	if fields.NextAttemptAt != nil {
		nextAttempt = *fields.NextAttemptAt
	} else if fields.Status == notificationmodel.QueueStatusPending {
		nextAttempt = time.Now().Add(60 * time.Second)
	} else {
		nextAttempt = time.Now()
	}

	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_queue SET
			status            = $1,
			last_error        = $2,
			attempts          = $3,
			next_attempt_at   = $4,
			worker_id         = CASE WHEN $5 <> '' THEN $5 ELSE worker_id END,
			started_at        = CASE WHEN $6::TIMESTAMPTZ IS NOT NULL THEN $6 ELSE started_at END,
			completed_at      = CASE WHEN $7::TIMESTAMPTZ IS NOT NULL THEN $7 ELSE completed_at END,
			execution_time_ms = CASE WHEN $8::BIGINT IS NOT NULL THEN $8 ELSE execution_time_ms END,
			provider_response = CASE WHEN $9 <> '' THEN $9 ELSE provider_response END,
			provider          = CASE WHEN $10 <> '' THEN $10 ELSE provider END,
			updated_at        = NOW()
		WHERE id = $11`,
		fields.Status, fields.LastError, fields.Attempts, nextAttempt,
		fields.WorkerID, fields.StartedAt, fields.CompletedAt, fields.ExecutionTimeMs,
		fields.ProviderResponse, fields.Provider, id,
	)
	return err
}

func (r *postgresNotificationRepository) CountQueueByStatus(ctx context.Context, projectID uuid.UUID) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM notification_queue WHERE project_id=$1 GROUP BY status`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]int64{}
	for rows.Next() {
		var s string
		var c int64
		if err := rows.Scan(&s, &c); err != nil {
			return nil, err
		}
		result[s] = c
	}
	return result, rows.Err()
}

func (r *postgresNotificationRepository) ClaimNextQueueItem(ctx context.Context, projectID uuid.UUID, channel string) (*notificationmodel.NotificationQueue, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE notification_queue
		SET status='processing', started_at=NOW(), updated_at=NOW()
		WHERE id = (
			SELECT id FROM notification_queue
			WHERE project_id=$1 AND channel=$2 AND status='pending'
			  AND next_attempt_at <= NOW()
			  AND attempts < max_attempts
			ORDER BY next_attempt_at ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING `+queueColumns, projectID, channel)
	q, err := scanQueueRow(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return q, err
}

// ListDueQueueItems returns up to limit pending queue items whose
// next_attempt_at has passed. Cross-project — used by the background worker.
func (r *postgresNotificationRepository) ListDueQueueItems(ctx context.Context, limit int) ([]*notificationmodel.NotificationQueue, int, error) {
	var total int
	_ = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM notification_queue
		WHERE status='pending' AND next_attempt_at <= NOW() AND attempts < max_attempts`).Scan(&total)

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+queueColumns+` FROM notification_queue
		WHERE status='pending' AND next_attempt_at <= NOW() AND attempts < max_attempts
		ORDER BY next_attempt_at ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*notificationmodel.NotificationQueue
	for rows.Next() {
		q, err := scanQueueRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, q)
	}
	return items, total, rows.Err()
}

// GetQueueStatistics aggregates queue item counts across statuses, channels,
// sources, and providers for a project.
func (r *postgresNotificationRepository) GetQueueStatistics(ctx context.Context, projectID uuid.UUID) (*notificationmodel.QueueStatistics, error) {
	stats := &notificationmodel.QueueStatistics{
		ByChannel:  map[string]int64{},
		BySource:   map[string]int64{},
		ByProvider: map[string]int64{},
	}

	// Status counts
	statusRows, err := r.db.QueryContext(ctx,
		`SELECT status, COUNT(*) FROM notification_queue WHERE project_id=$1 GROUP BY status`, projectID)
	if err != nil {
		return nil, err
	}
	defer statusRows.Close()
	for statusRows.Next() {
		var s string
		var c int64
		if err := statusRows.Scan(&s, &c); err != nil {
			return nil, err
		}
		stats.Total += c
		switch s {
		case notificationmodel.QueueStatusPending:
			stats.Pending = c
		case notificationmodel.QueueStatusProcessing:
			stats.Processing = c
		case notificationmodel.QueueStatusCompleted:
			stats.Completed = c
		case notificationmodel.QueueStatusFailed:
			stats.Failed = c
		case notificationmodel.QueueStatusCancelled:
			stats.Cancelled = c
		}
	}
	if err := statusRows.Err(); err != nil {
		return nil, err
	}

	// Channel counts
	chRows, err := r.db.QueryContext(ctx,
		`SELECT channel, COUNT(*) FROM notification_queue WHERE project_id=$1 GROUP BY channel`, projectID)
	if err != nil {
		return nil, err
	}
	defer chRows.Close()
	for chRows.Next() {
		var ch string
		var c int64
		if err := chRows.Scan(&ch, &c); err != nil {
			return nil, err
		}
		stats.ByChannel[ch] = c
	}
	if err := chRows.Err(); err != nil {
		return nil, err
	}

	// Source counts
	srcRows, err := r.db.QueryContext(ctx,
		`SELECT source, COUNT(*) FROM notification_queue WHERE project_id=$1 GROUP BY source`, projectID)
	if err != nil {
		return nil, err
	}
	defer srcRows.Close()
	for srcRows.Next() {
		var src string
		var c int64
		if err := srcRows.Scan(&src, &c); err != nil {
			return nil, err
		}
		stats.BySource[src] = c
	}
	if err := srcRows.Err(); err != nil {
		return nil, err
	}

	// Provider counts
	prvRows, err := r.db.QueryContext(ctx,
		`SELECT COALESCE(provider,'unknown'), COUNT(*) FROM notification_queue WHERE project_id=$1 GROUP BY provider`, projectID)
	if err != nil {
		return nil, err
	}
	defer prvRows.Close()
	for prvRows.Next() {
		var prv string
		var c int64
		if err := prvRows.Scan(&prv, &c); err != nil {
			return nil, err
		}
		stats.ByProvider[prv] = c
	}
	return stats, prvRows.Err()
}

// ListQueueHistory returns completed, failed, and cancelled queue items
// ordered by completed_at DESC (most recently finished first).
func (r *postgresNotificationRepository) ListQueueHistory(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationQueue, int, error) {
	const historyWhere = `project_id=$1 AND status IN ('completed','failed','cancelled')`
	var total int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_queue WHERE `+historyWhere, projectID).Scan(&total)

	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+queueColumns+` FROM notification_queue WHERE `+historyWhere+
			fmt.Sprintf(` ORDER BY COALESCE(completed_at, updated_at) DESC LIMIT $2 OFFSET $3`),
		projectID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*notificationmodel.NotificationQueue
	for rows.Next() {
		q, err := scanQueueRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, q)
	}
	return items, total, rows.Err()
}

// GetEventHistory returns every queue item (i.e. every delivery attempt,
// across every channel and every trigger call) produced by a specific event,
// newest first. notification_queue is the single record Trigger writes for
// each channel it fires — Channel, RecipientID/RecipientRef, Status,
// TemplateID/TemplateSlug, LogID (once the worker creates the notification_logs
// row), and every timestamp (created_at/started_at/completed_at) already live
// on this row. Reusing queueColumns/scanQueueRow (the exact same read path as
// ListQueue/ListQueueHistory) means event history is guaranteed to reflect the
// same source of truth Trigger actually writes to — no separate/duplicated
// history table, no denormalized copy that could drift.
func (r *postgresNotificationRepository) GetEventHistory(ctx context.Context, eventID, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationQueue, int, error) {
	const historyWhere = `event_id=$1 AND project_id=$2`
	var total int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_queue WHERE `+historyWhere, eventID, projectID).Scan(&total)

	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+queueColumns+` FROM notification_queue WHERE `+historyWhere+
			` ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		eventID, projectID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*notificationmodel.NotificationQueue
	for rows.Next() {
		q, err := scanQueueRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, q)
	}
	if items == nil {
		items = []*notificationmodel.NotificationQueue{}
	}
	return items, total, rows.Err()
}

// CancelQueueItem sets a pending queue item to cancelled. It is a no-op if
// the item is already in a terminal state (completed/failed/cancelled).
func (r *postgresNotificationRepository) CancelQueueItem(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE notification_queue SET status='cancelled', updated_at=NOW()
		WHERE id=$1 AND project_id=$2 AND status='pending'`, id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// Already cancelled/completed/failed or not found — fetch to distinguish
		return nil // idempotent
	}
	return nil
}

// ── Analytics ─────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) UpsertAnalytics(ctx context.Context, a *notificationmodel.NotificationAnalytics) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_analytics
			(id, project_id, date, channel, sent_count, delivered_count, failed_count, opened_count, clicked_count, bounced_count, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW(),NOW())
		ON CONFLICT (project_id, date, channel) DO UPDATE SET
			sent_count      = notification_analytics.sent_count      + EXCLUDED.sent_count,
			delivered_count = notification_analytics.delivered_count + EXCLUDED.delivered_count,
			failed_count    = notification_analytics.failed_count    + EXCLUDED.failed_count,
			opened_count    = notification_analytics.opened_count    + EXCLUDED.opened_count,
			clicked_count   = notification_analytics.clicked_count   + EXCLUDED.clicked_count,
			bounced_count   = notification_analytics.bounced_count   + EXCLUDED.bounced_count,
			updated_at      = NOW()`,
		a.ID, a.ProjectID, a.Date, a.Channel, a.SentCount, a.DeliveredCount, a.FailedCount, a.OpenedCount, a.ClickedCount, a.BouncedCount,
	)
	return err
}

// ListAnalytics aggregates delivery data directly from notification_logs — the
// single source of truth for all notification history. The notification_analytics
// table (a pre-computed cache) is intentionally bypassed so that analytics
// counts are always consistent with the actual log records.
//
// Column mapping from notification_logs:
//   sent_count     — rows with status IN ('sent', 'delivered', 'skipped')
//   delivered_count — rows with status = 'delivered'
//   failed_count   — rows with status IN ('failed', 'bounced')
//   opened_count   — 0 (no per-log open tracking yet)
//   clicked_count  — 0 (no per-log click tracking yet; tracked via inbox click events)
//   bounced_count  — rows with status = 'bounced'
func (r *postgresNotificationRepository) ListAnalytics(ctx context.Context, projectID uuid.UUID, channel string, days int) ([]*notificationmodel.NotificationAnalytics, error) {
	channelFilter := ""
	args := []interface{}{projectID, days}
	if channel != "" {
		channelFilter = ` AND channel=$3`
		args = append(args, channel)
	}

	query := `
		SELECT
			date_trunc('day', created_at)                                              AS date,
			channel,
			COUNT(*) FILTER (WHERE status IN ('sent','delivered','skipped'))            AS sent_count,
			COUNT(*) FILTER (WHERE status = 'delivered')                               AS delivered_count,
			COUNT(*) FILTER (WHERE status IN ('failed','bounced'))                     AS failed_count,
			0::BIGINT                                                                   AS opened_count,
			0::BIGINT                                                                   AS clicked_count,
			COUNT(*) FILTER (WHERE status = 'bounced')                                 AS bounced_count
		FROM notification_logs
		WHERE project_id = $1
		  AND created_at >= NOW() - ($2::int * INTERVAL '1 day')` + channelFilter + `
		GROUP BY date, channel
		ORDER BY date DESC, channel`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*notificationmodel.NotificationAnalytics
	for rows.Next() {
		a := &notificationmodel.NotificationAnalytics{
			ProjectID: projectID,
		}
		if err := rows.Scan(&a.Date, &a.Channel,
			&a.SentCount, &a.DeliveredCount, &a.FailedCount,
			&a.OpenedCount, &a.ClickedCount, &a.BouncedCount,
		); err != nil {
			return nil, err
		}
		results = append(results, a)
	}
	return results, rows.Err()
}

func (r *postgresNotificationRepository) GetAnalyticsSummary(ctx context.Context, projectID uuid.UUID, days int) (map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT channel,
		       SUM(sent_count) AS sent,
		       SUM(delivered_count) AS delivered,
		       SUM(failed_count) AS failed,
		       SUM(opened_count) AS opened,
		       SUM(clicked_count) AS clicked
		FROM notification_analytics
		WHERE project_id=$1 AND date >= NOW() - ($2::int * INTERVAL '1 day')
		GROUP BY channel`, projectID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := map[string]interface{}{}
	for rows.Next() {
		var ch string
		var sent, delivered, failed, opened, clicked int64
		if err := rows.Scan(&ch, &sent, &delivered, &failed, &opened, &clicked); err != nil {
			return nil, err
		}
		result[ch] = map[string]int64{
			"sent": sent, "delivered": delivered, "failed": failed, "opened": opened, "clicked": clicked,
		}
	}
	return result, rows.Err()
}

// ── Preferences ───────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) GetPreferences(ctx context.Context, projectID uuid.UUID, userID string) (*notificationmodel.NotificationPreferences, error) {
	p := &notificationmodel.NotificationPreferences{}
	var cats, emailPrefs, smsPrefs, pushPrefs, devOverrides []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, user_id,
		       COALESCE(receive_notifications, TRUE),
		       inapp_enabled, push_enabled, email_enabled, sms_enabled,
		       categories,
		       COALESCE(quiet_hours_enabled, FALSE),
		       COALESCE(quiet_hours_start, '22:00'),
		       COALESCE(quiet_hours_end,   '07:00'),
		       COALESCE(timezone, 'UTC'),
		       COALESCE(delivery_frequency, 'immediately'),
		       COALESCE(preferred_language, 'en'),
		       COALESCE(email_preferences, '{"marketing":true,"security":true,"invoices":true,"receipts":true,"otp":true,"newsletter":true}'),
		       COALESCE(sms_preferences,   '{"otp":true,"security":true,"transactions":true,"marketing":true}'),
		       COALESCE(push_preferences,  '{"critical_alerts":true,"normal_notifications":true,"promotions":true,"reminders":true}'),
		       COALESCE(sound_settings, 'default'),
		       COALESCE(badge_enabled, TRUE),
		       COALESCE(device_overrides, '{}'),
		       COALESCE(updated_by, ''),
		       created_at, updated_at
		FROM notification_preferences
		WHERE project_id=$1 AND user_id=$2`, projectID, userID).Scan(
		&p.ID, &p.ProjectID, &p.UserID,
		&p.ReceiveNotifications,
		&p.InAppEnabled, &p.PushEnabled, &p.EmailEnabled, &p.SMSEnabled,
		&cats,
		&p.QuietHoursEnabled, &p.QuietHoursStart, &p.QuietHoursEnd, &p.Timezone,
		&p.DeliveryFrequency, &p.PreferredLanguage,
		&emailPrefs, &smsPrefs, &pushPrefs,
		&p.SoundSettings, &p.BadgeEnabled, &devOverrides,
		&p.UpdatedBy,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(cats, &p.Categories)
	_ = json.Unmarshal(emailPrefs, &p.EmailPreferences)
	_ = json.Unmarshal(smsPrefs, &p.SMSPreferences)
	_ = json.Unmarshal(pushPrefs, &p.PushPreferences)
	_ = json.Unmarshal(devOverrides, &p.DeviceOverrides)
	return p, nil
}

func (r *postgresNotificationRepository) UpsertPreferences(ctx context.Context, p *notificationmodel.NotificationPreferences) (*notificationmodel.NotificationPreferences, error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	cats, _ := json.Marshal(p.Categories)
	emailPrefs, _ := json.Marshal(p.EmailPreferences)
	smsPrefs, _ := json.Marshal(p.SMSPreferences)
	pushPrefs, _ := json.Marshal(p.PushPreferences)
	devOverrides, _ := json.Marshal(p.DeviceOverrides)

	updatedBy := p.UpdatedBy
	var updatedByArg interface{}
	if updatedBy != "" {
		updatedByArg = updatedBy
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_preferences (
			id, project_id, user_id,
			receive_notifications,
			inapp_enabled, push_enabled, email_enabled, sms_enabled,
			categories,
			quiet_hours_enabled, quiet_hours_start, quiet_hours_end, timezone,
			delivery_frequency, preferred_language,
			email_preferences, sms_preferences, push_preferences,
			sound_settings, badge_enabled, device_overrides,
			updated_by,
			created_at, updated_at
		) VALUES (
			$1,$2,$3,
			$4,
			$5,$6,$7,$8,
			$9,
			$10,$11,$12,$13,
			$14,$15,
			$16,$17,$18,
			$19,$20,$21,
			$22,
			NOW(),NOW()
		)
		ON CONFLICT (project_id, user_id) DO UPDATE SET
			receive_notifications = EXCLUDED.receive_notifications,
			inapp_enabled         = EXCLUDED.inapp_enabled,
			push_enabled          = EXCLUDED.push_enabled,
			email_enabled         = EXCLUDED.email_enabled,
			sms_enabled           = EXCLUDED.sms_enabled,
			categories            = EXCLUDED.categories,
			quiet_hours_enabled   = EXCLUDED.quiet_hours_enabled,
			quiet_hours_start     = EXCLUDED.quiet_hours_start,
			quiet_hours_end       = EXCLUDED.quiet_hours_end,
			timezone              = EXCLUDED.timezone,
			delivery_frequency    = EXCLUDED.delivery_frequency,
			preferred_language    = EXCLUDED.preferred_language,
			email_preferences     = EXCLUDED.email_preferences,
			sms_preferences       = EXCLUDED.sms_preferences,
			push_preferences      = EXCLUDED.push_preferences,
			sound_settings        = EXCLUDED.sound_settings,
			badge_enabled         = EXCLUDED.badge_enabled,
			device_overrides      = EXCLUDED.device_overrides,
			updated_by            = EXCLUDED.updated_by,
			updated_at            = NOW()`,
		p.ID, p.ProjectID, p.UserID,
		p.ReceiveNotifications,
		p.InAppEnabled, p.PushEnabled, p.EmailEnabled, p.SMSEnabled,
		cats,
		p.QuietHoursEnabled, p.QuietHoursStart, p.QuietHoursEnd, p.Timezone,
		p.DeliveryFrequency, p.PreferredLanguage,
		emailPrefs, smsPrefs, pushPrefs,
		p.SoundSettings, p.BadgeEnabled, devOverrides,
		updatedByArg,
	)
	if err != nil {
		return nil, err
	}
	return r.GetPreferences(ctx, p.ProjectID, p.UserID)
}

func (r *postgresNotificationRepository) ResetPreferences(ctx context.Context, projectID uuid.UUID, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM notification_preferences WHERE project_id=$1 AND user_id=$2`,
		projectID, userID,
	)
	return err
}

// ListAllPreferences returns all users' preferences for a project with optional filtering.
func (r *postgresNotificationRepository) ListAllPreferences(ctx context.Context, projectID uuid.UUID, filter notificationdto.PreferencesFilter) ([]*notificationmodel.NotificationPreferences, int, error) {
	args := []interface{}{projectID}
	conds := []string{`project_id=$1`}

	if filter.Search != "" {
		args = append(args, "%"+strings.ToLower(filter.Search)+"%")
		conds = append(conds, fmt.Sprintf(`LOWER(user_id) LIKE $%d`, len(args)))
	}

	// Channel filter: optionally filter by whether a specific channel is enabled or disabled.
	if filter.Channel != "" && filter.Enabled != nil {
		var col string
		switch filter.Channel {
		case "inapp":
			col = "inapp_enabled"
		case "email":
			col = "email_enabled"
		case "sms":
			col = "sms_enabled"
		case "push":
			col = "push_enabled"
		}
		if col != "" {
			args = append(args, *filter.Enabled)
			conds = append(conds, fmt.Sprintf(`%s=$%d`, col, len(args)))
		}
	}

	where := strings.Join(conds, " AND ")

	var total int
	_ = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notification_preferences WHERE `+where, args...).Scan(&total)

	args = append(args, filter.Limit, filter.Offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, project_id, user_id,
		       COALESCE(receive_notifications, TRUE),
		       inapp_enabled, push_enabled, email_enabled, sms_enabled,
		       categories,
		       COALESCE(quiet_hours_enabled, FALSE),
		       COALESCE(quiet_hours_start, '22:00'),
		       COALESCE(quiet_hours_end,   '07:00'),
		       COALESCE(timezone, 'UTC'),
		       COALESCE(delivery_frequency, 'immediately'),
		       COALESCE(preferred_language, 'en'),
		       COALESCE(email_preferences, '{"marketing":true,"security":true,"invoices":true,"receipts":true,"otp":true,"newsletter":true}'),
		       COALESCE(sms_preferences,   '{"otp":true,"security":true,"transactions":true,"marketing":true}'),
		       COALESCE(push_preferences,  '{"critical_alerts":true,"normal_notifications":true,"promotions":true,"reminders":true}'),
		       COALESCE(sound_settings, 'default'),
		       COALESCE(badge_enabled, TRUE),
		       COALESCE(device_overrides, '{}'),
		       COALESCE(updated_by, ''),
		       created_at, updated_at
		FROM notification_preferences
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, where, limitIdx, offsetIdx), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*notificationmodel.NotificationPreferences
	for rows.Next() {
		p := &notificationmodel.NotificationPreferences{}
		var cats, emailPrefs, smsPrefs, pushPrefs, devOverrides []byte
		if err := rows.Scan(
			&p.ID, &p.ProjectID, &p.UserID,
			&p.ReceiveNotifications,
			&p.InAppEnabled, &p.PushEnabled, &p.EmailEnabled, &p.SMSEnabled,
			&cats,
			&p.QuietHoursEnabled, &p.QuietHoursStart, &p.QuietHoursEnd, &p.Timezone,
			&p.DeliveryFrequency, &p.PreferredLanguage,
			&emailPrefs, &smsPrefs, &pushPrefs,
			&p.SoundSettings, &p.BadgeEnabled, &devOverrides,
			&p.UpdatedBy,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(cats, &p.Categories)
		_ = json.Unmarshal(emailPrefs, &p.EmailPreferences)
		_ = json.Unmarshal(smsPrefs, &p.SMSPreferences)
		_ = json.Unmarshal(pushPrefs, &p.PushPreferences)
		_ = json.Unmarshal(devOverrides, &p.DeviceOverrides)
		list = append(list, p)
	}
	return list, total, rows.Err()
}

// ── Devices ───────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) RegisterDevice(ctx context.Context, d *notificationmodel.NotificationDevice) (*notificationmodel.NotificationDevice, error) {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_devices (id, project_id, user_id, device_token, platform, provider, app_version, device_model, is_active, last_seen_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW(),NOW(),NOW())
		ON CONFLICT (project_id, device_token) DO UPDATE SET
			user_id      = EXCLUDED.user_id,
			platform     = EXCLUDED.platform,
			provider     = EXCLUDED.provider,
			app_version  = EXCLUDED.app_version,
			device_model = EXCLUDED.device_model,
			is_active    = TRUE,
			last_seen_at = NOW(),
			updated_at   = NOW()`,
		d.ID, d.ProjectID, d.UserID, d.DeviceToken, d.Platform, d.Provider, d.AppVersion, d.DeviceModel, d.IsActive,
	)
	if err != nil {
		return nil, err
	}
	return r.GetDeviceByToken(ctx, d.ProjectID, d.DeviceToken)
}

func (r *postgresNotificationRepository) GetDeviceByToken(ctx context.Context, projectID uuid.UUID, token string) (*notificationmodel.NotificationDevice, error) {
	d := &notificationmodel.NotificationDevice{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, user_id, device_token, platform, provider,
		       COALESCE(app_version,''), COALESCE(device_model,''), is_active, last_seen_at, created_at, updated_at
		FROM notification_devices WHERE project_id=$1 AND device_token=$2`, projectID, token).Scan(
		&d.ID, &d.ProjectID, &d.UserID, &d.DeviceToken, &d.Platform, &d.Provider,
		&d.AppVersion, &d.DeviceModel, &d.IsActive, &d.LastSeenAt, &d.CreatedAt, &d.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return d, err
}

// DeviceBelongsTo reports whether device id of the project belongs to userID.
func (r *postgresNotificationRepository) DeviceBelongsTo(ctx context.Context, projectID, id uuid.UUID, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM notification_devices WHERE project_id=$1 AND id=$2 AND user_id=$3)`, projectID, id, userID).Scan(&ok)
	return ok, err
}

func (r *postgresNotificationRepository) ListDevices(ctx context.Context, projectID uuid.UUID, userID string, limit, offset int) ([]*notificationmodel.NotificationDevice, int, error) {
	var total int
	countQ := `SELECT COUNT(*) FROM notification_devices WHERE project_id=$1`
	countArgs := []interface{}{projectID}
	if userID != "" {
		countQ += ` AND user_id=$2`
		countArgs = append(countArgs, userID)
	}
	_ = r.db.QueryRowContext(ctx, countQ, countArgs...).Scan(&total)

	listQ := `SELECT id, project_id, user_id, device_token, platform, provider,
		       COALESCE(app_version,''), COALESCE(device_model,''), is_active, last_seen_at, created_at, updated_at
		FROM notification_devices WHERE project_id=$1`
	listArgs := []interface{}{projectID}
	argIdx := 2
	if userID != "" {
		listQ += fmt.Sprintf(` AND user_id=$%d`, argIdx)
		listArgs = append(listArgs, userID)
		argIdx++
	}
	listQ += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	listArgs = append(listArgs, limit, offset)

	rows, err := r.db.QueryContext(ctx, listQ, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var devices []*notificationmodel.NotificationDevice
	for rows.Next() {
		d := &notificationmodel.NotificationDevice{}
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.UserID, &d.DeviceToken, &d.Platform, &d.Provider, &d.AppVersion, &d.DeviceModel, &d.IsActive, &d.LastSeenAt, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, 0, err
		}
		devices = append(devices, d)
	}
	return devices, total, rows.Err()
}

func (r *postgresNotificationRepository) DeactivateDevice(ctx context.Context, id, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notification_devices SET is_active=FALSE, updated_at=NOW() WHERE id=$1 AND project_id=$2`, id, projectID)
	return err
}

func (r *postgresNotificationRepository) ListActiveDevicesByUser(ctx context.Context, projectID uuid.UUID, userID string) ([]*notificationmodel.NotificationDevice, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, user_id, device_token, platform, provider,
		       COALESCE(app_version,''), COALESCE(device_model,''), is_active, last_seen_at, created_at, updated_at
		FROM notification_devices WHERE project_id=$1 AND user_id=$2 AND is_active=TRUE`, projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*notificationmodel.NotificationDevice
	for rows.Next() {
		d := &notificationmodel.NotificationDevice{}
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.UserID, &d.DeviceToken, &d.Platform, &d.Provider, &d.AppVersion, &d.DeviceModel, &d.IsActive, &d.LastSeenAt, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// ListAllActiveUserIDs returns the distinct user IDs of every active push device
// registered for the project. Used by Broadcast All Users to resolve recipients
// without requiring the caller to supply explicit recipient_ids.
// Filters: is_active=TRUE and non-empty device_token (valid push registration only).
func (r *postgresNotificationRepository) ListAllActiveUserIDs(ctx context.Context, projectID uuid.UUID) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT user_id
		FROM notification_devices
		WHERE project_id=$1
		  AND is_active=TRUE
		  AND device_token <> ''
		  AND user_id <> ''
		ORDER BY user_id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, uid)
	}
	return userIDs, rows.Err()
}

// ListAllAuthUserIDs returns the UUID strings of every active, non-disabled
// auth_user for the project. Used by Broadcast (target_mode=auth_users) to
// resolve recipients directly from the Auth module, independent of whether
// users have registered push devices.
//
// Filters applied:
//   - deleted_at IS NULL   — hard-deleted users excluded
//   - disabled = FALSE     — suspended accounts excluded
func (r *postgresNotificationRepository) ListAllAuthUserIDs(ctx context.Context, projectID uuid.UUID) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text
		FROM auth_users
		WHERE project_id = $1
		  AND deleted_at IS NULL
		  AND disabled   = FALSE
		ORDER BY created_at ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, uid)
	}
	return userIDs, rows.Err()
}

// ── Schedules ─────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) CreateSchedule(ctx context.Context, s *notificationmodel.NotificationSchedule) (*notificationmodel.NotificationSchedule, error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.Timezone == "" {
		s.Timezone = "UTC"
	}
	vars, _ := json.Marshal(s.Variables)
	meta, _ := json.Marshal(s.Metadata)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_schedules
			(id, project_id, template_id, name, channel, recipient_type, recipient_ref, variables,
			 schedule_type, cron_expression, next_run_at, max_runs, status, metadata, timezone, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,NOW(),NOW())`,
		s.ID, s.ProjectID, s.TemplateID, s.Name, s.Channel, s.RecipientType, s.RecipientRef, vars,
		s.ScheduleType, s.CronExpression, s.NextRunAt, s.MaxRuns, s.Status, meta, s.Timezone,
	)
	if err != nil {
		return nil, err
	}
	return r.GetScheduleByID(ctx, s.ID, s.ProjectID)
}

func (r *postgresNotificationRepository) GetScheduleByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationSchedule, error) {
	s := &notificationmodel.NotificationSchedule{}
	var vars, meta []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, template_id, name, channel, recipient_type, COALESCE(recipient_ref,''),
		       variables, schedule_type, COALESCE(cron_expression,''), next_run_at, last_run_at,
		       run_count, max_runs, status, metadata, COALESCE(timezone,'UTC'), created_at, updated_at
		FROM notification_schedules WHERE id=$1 AND project_id=$2`, id, projectID).Scan(
		&s.ID, &s.ProjectID, &s.TemplateID, &s.Name, &s.Channel, &s.RecipientType, &s.RecipientRef,
		&vars, &s.ScheduleType, &s.CronExpression, &s.NextRunAt, &s.LastRunAt,
		&s.RunCount, &s.MaxRuns, &s.Status, &meta, &s.Timezone, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(vars, &s.Variables)
	_ = json.Unmarshal(meta, &s.Metadata)
	// RunAt mirrors NextRunAt so clients that read "run_at" receive the correct value.
	s.RunAt = s.NextRunAt
	return s, nil
}

func (r *postgresNotificationRepository) ListSchedules(ctx context.Context, projectID uuid.UUID, status string, limit, offset int) ([]*notificationmodel.NotificationSchedule, int, error) {
	var total int
	countQ := `SELECT COUNT(*) FROM notification_schedules WHERE project_id=$1`
	countArgs := []interface{}{projectID}
	if status != "" {
		countQ += ` AND status=$2`
		countArgs = append(countArgs, status)
	}
	_ = r.db.QueryRowContext(ctx, countQ, countArgs...).Scan(&total)

	listQ := `SELECT id, project_id, template_id, name, channel, recipient_type, COALESCE(recipient_ref,''),
		       variables, schedule_type, COALESCE(cron_expression,''), next_run_at, last_run_at,
		       run_count, max_runs, status, metadata, COALESCE(timezone,'UTC'), created_at, updated_at
		FROM notification_schedules WHERE project_id=$1`
	listArgs := []interface{}{projectID}
	argIdx := 2
	if status != "" {
		listQ += fmt.Sprintf(` AND status=$%d`, argIdx)
		listArgs = append(listArgs, status)
		argIdx++
	}
	listQ += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	listArgs = append(listArgs, limit, offset)

	rows, err := r.db.QueryContext(ctx, listQ, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var schedules []*notificationmodel.NotificationSchedule
	for rows.Next() {
		s := &notificationmodel.NotificationSchedule{}
		var vars, meta []byte
		if err := rows.Scan(
			&s.ID, &s.ProjectID, &s.TemplateID, &s.Name, &s.Channel, &s.RecipientType, &s.RecipientRef,
			&vars, &s.ScheduleType, &s.CronExpression, &s.NextRunAt, &s.LastRunAt,
			&s.RunCount, &s.MaxRuns, &s.Status, &meta, &s.Timezone, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(vars, &s.Variables)
		_ = json.Unmarshal(meta, &s.Metadata)
		s.RunAt = s.NextRunAt
		schedules = append(schedules, s)
	}
	return schedules, total, rows.Err()
}

func (r *postgresNotificationRepository) UpdateSchedule(ctx context.Context, s *notificationmodel.NotificationSchedule) (*notificationmodel.NotificationSchedule, error) {
	if s.Timezone == "" {
		s.Timezone = "UTC"
	}
	vars, _ := json.Marshal(s.Variables)
	meta, _ := json.Marshal(s.Metadata)
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_schedules SET name=$1, cron_expression=$2, next_run_at=$3, last_run_at=$4,
		       run_count=$5, max_runs=$6, status=$7, variables=$8, metadata=$9, timezone=$10, updated_at=NOW()
		WHERE id=$11 AND project_id=$12`,
		s.Name, s.CronExpression, s.NextRunAt, s.LastRunAt,
		s.RunCount, s.MaxRuns, s.Status, vars, meta, s.Timezone, s.ID, s.ProjectID,
	)
	if err != nil {
		return nil, err
	}
	return r.GetScheduleByID(ctx, s.ID, s.ProjectID)
}

func (r *postgresNotificationRepository) DeleteSchedule(ctx context.Context, id, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM notification_schedules WHERE id=$1 AND project_id=$2`, id, projectID)
	return err
}

func (r *postgresNotificationRepository) ListDueSchedules(ctx context.Context) ([]*notificationmodel.NotificationSchedule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, template_id, name, channel, recipient_type, COALESCE(recipient_ref,''),
		       variables, schedule_type, COALESCE(cron_expression,''), next_run_at, last_run_at,
		       run_count, max_runs, status, metadata, COALESCE(timezone,'UTC'), created_at, updated_at
		FROM notification_schedules
		WHERE status='active' AND next_run_at <= NOW()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*notificationmodel.NotificationSchedule
	for rows.Next() {
		s := &notificationmodel.NotificationSchedule{}
		var vars, meta []byte
		if err := rows.Scan(
			&s.ID, &s.ProjectID, &s.TemplateID, &s.Name, &s.Channel, &s.RecipientType, &s.RecipientRef,
			&vars, &s.ScheduleType, &s.CronExpression, &s.NextRunAt, &s.LastRunAt,
			&s.RunCount, &s.MaxRuns, &s.Status, &meta, &s.Timezone, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(vars, &s.Variables)
		_ = json.Unmarshal(meta, &s.Metadata)
		s.RunAt = s.NextRunAt
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

// ── Batches ───────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) CreateBatch(ctx context.Context, b *notificationmodel.NotificationBatch) (*notificationmodel.NotificationBatch, error) {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	meta, _ := json.Marshal(b.Metadata)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_batches (id, project_id, template_id, name, channel, status, total_count, sent_count, failed_count, metadata, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW(),NOW())`,
		b.ID, b.ProjectID, b.TemplateID, b.Name, b.Channel, b.Status, b.TotalCount, b.SentCount, b.FailedCount, meta,
	)
	if err != nil {
		return nil, err
	}
	return r.GetBatchByID(ctx, b.ID, b.ProjectID)
}

func (r *postgresNotificationRepository) GetBatchByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationBatch, error) {
	b := &notificationmodel.NotificationBatch{}
	var meta []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, template_id, name, channel, status, total_count, sent_count, failed_count, metadata, started_at, completed_at, created_at, updated_at
		FROM notification_batches WHERE id=$1 AND project_id=$2`, id, projectID).Scan(
		&b.ID, &b.ProjectID, &b.TemplateID, &b.Name, &b.Channel, &b.Status, &b.TotalCount, &b.SentCount, &b.FailedCount, &meta, &b.StartedAt, &b.CompletedAt, &b.CreatedAt, &b.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(meta, &b.Metadata)
	return b, nil
}

func (r *postgresNotificationRepository) ListBatches(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationBatch, int, error) {
	var total int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_batches WHERE project_id=$1`, projectID).Scan(&total)

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, template_id, name, channel, status, total_count, sent_count, failed_count, metadata, started_at, completed_at, created_at, updated_at
		FROM notification_batches WHERE project_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var batches []*notificationmodel.NotificationBatch
	for rows.Next() {
		b := &notificationmodel.NotificationBatch{}
		var meta []byte
		if err := rows.Scan(&b.ID, &b.ProjectID, &b.TemplateID, &b.Name, &b.Channel, &b.Status, &b.TotalCount, &b.SentCount, &b.FailedCount, &meta, &b.StartedAt, &b.CompletedAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(meta, &b.Metadata)
		batches = append(batches, b)
	}
	return batches, total, rows.Err()
}

func (r *postgresNotificationRepository) UpdateBatch(ctx context.Context, b *notificationmodel.NotificationBatch) (*notificationmodel.NotificationBatch, error) {
	meta, _ := json.Marshal(b.Metadata)
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_batches SET status=$1, total_count=$2, sent_count=$3, failed_count=$4, metadata=$5, started_at=$6, completed_at=$7, updated_at=NOW()
		WHERE id=$8 AND project_id=$9`,
		b.Status, b.TotalCount, b.SentCount, b.FailedCount, meta, b.StartedAt, b.CompletedAt, b.ID, b.ProjectID,
	)
	if err != nil {
		return nil, err
	}
	return r.GetBatchByID(ctx, b.ID, b.ProjectID)
}

// ── In-App ────────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) CreateInApp(ctx context.Context, n *notificationmodel.NotificationInApp) (*notificationmodel.NotificationInApp, error) {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	if n.Priority == "" {
		n.Priority = "normal"
	}
	meta, _ := json.Marshal(n.Metadata)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_inbox
			(id, project_id, user_id, log_id, batch_id, title, body, action_url, image_url,
			 icon, category, priority, is_read, is_archived, metadata, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,NOW(),NOW())`,
		n.ID, n.ProjectID, n.UserID, n.LogID, n.BatchID, n.Title, n.Body,
		n.ActionURL, n.ImageURL, n.Icon, n.Category, n.Priority,
		n.IsRead, n.IsArchived, meta,
	)
	if err != nil {
		return nil, err
	}
	return n, nil
}

// scanInApp reads a full notification_inbox row (all columns after migration 010).
func scanInApp(row interface {
	Scan(dest ...interface{}) error
}, n *notificationmodel.NotificationInApp) error {
	var meta []byte
	return row.Scan(
		&n.ID, &n.ProjectID, &n.UserID, &n.LogID, &n.BatchID, &n.Title, &n.Body,
		&n.ActionURL, &n.ImageURL, &n.Icon, &n.Category, &n.Priority,
		&n.IsRead, &n.ReadAt, &n.IsArchived, &n.ArchivedAt,
		&n.IsStarred, &n.StarredAt, &n.Clicked, &n.ClickedAt, &n.DeletedAt,
		&meta, &n.CreatedAt, &n.UpdatedAt,
	)
}

// scanInAppMeta unmarshals the metadata JSON after a successful scan.
// The scan itself must have already populated the raw bytes via scanInApp.
// This is a no-op wrapper kept for clarity; actual usage is inline below.

const inappSelectCols = `
	id, project_id, user_id, log_id, batch_id, title, body,
	COALESCE(action_url,''), COALESCE(image_url,''), COALESCE(icon,''), COALESCE(category,''),
	COALESCE(priority,'normal'),
	is_read, read_at, is_archived, archived_at,
	is_starred, starred_at, clicked, clicked_at, deleted_at,
	metadata, created_at, updated_at`

func (r *postgresNotificationRepository) ListInApp(ctx context.Context, projectID uuid.UUID, filter notificationdto.InboxFilter) ([]*notificationmodel.NotificationInApp, int, int, error) {
	var total, unread int

	// Build the base condition set — user_id is optional (empty = all users).
	countArgs := []interface{}{projectID}
	countConds := []string{`project_id=$1`, `deleted_at IS NULL`}
	if filter.UserID != "" {
		countArgs = append(countArgs, filter.UserID)
		countConds = append(countConds, fmt.Sprintf(`user_id=$%d`, len(countArgs)))
	}
	if filter.Archived {
		countConds = append(countConds, `is_archived=TRUE`)
	} else {
		countConds = append(countConds, `is_archived=FALSE`)
	}
	countWhere := strings.Join(countConds, " AND ")

	_ = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notification_inbox WHERE `+countWhere, countArgs...).Scan(&total)
	_ = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notification_inbox WHERE `+countWhere+` AND is_read=FALSE`, countArgs...).Scan(&unread)

	// Build the full list query.
	args := []interface{}{projectID}
	conds := []string{`project_id=$1`, `deleted_at IS NULL`}
	if filter.UserID != "" {
		args = append(args, filter.UserID)
		conds = append(conds, fmt.Sprintf(`user_id=$%d`, len(args)))
	}
	if filter.Archived {
		conds = append(conds, `is_archived=TRUE`)
	} else {
		conds = append(conds, `is_archived=FALSE`)
	}
	if filter.UnreadOnly {
		conds = append(conds, `is_read=FALSE`)
	}
	if filter.Starred {
		conds = append(conds, `is_starred=TRUE`)
	}
	if filter.Category != "" {
		args = append(args, filter.Category)
		conds = append(conds, fmt.Sprintf(`category=$%d`, len(args)))
	}
	if filter.Search != "" {
		args = append(args, "%"+strings.ToLower(filter.Search)+"%")
		idx := len(args)
		conds = append(conds, fmt.Sprintf(`(LOWER(title) LIKE $%d OR LOWER(body) LIKE $%d)`, idx, idx))
	}
	if filter.CreatedAfter != nil {
		args = append(args, *filter.CreatedAfter)
		conds = append(conds, fmt.Sprintf(`created_at >= $%d`, len(args)))
	}
	if filter.CreatedBefore != nil {
		args = append(args, *filter.CreatedBefore)
		conds = append(conds, fmt.Sprintf(`created_at <= $%d`, len(args)))
	}

	where := strings.Join(conds, " AND ")

	// Resolve ORDER BY clause.
	orderBy := `created_at DESC` // default
	switch filter.Sort {
	case "created_at_asc":
		orderBy = `created_at ASC`
	case "priority_desc":
		// Treat: urgent > high > normal > low
		orderBy = `CASE priority WHEN 'urgent' THEN 0 WHEN 'high' THEN 1 WHEN 'normal' THEN 2 WHEN 'low' THEN 3 ELSE 4 END ASC, created_at DESC`
	case "priority_asc":
		orderBy = `CASE priority WHEN 'low' THEN 0 WHEN 'normal' THEN 1 WHEN 'high' THEN 2 WHEN 'urgent' THEN 3 ELSE 4 END ASC, created_at DESC`
	}

	args = append(args, filter.Limit, filter.Offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	query := fmt.Sprintf(`SELECT %s FROM notification_inbox WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		inappSelectCols, where, orderBy, limitIdx, offsetIdx)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	var items []*notificationmodel.NotificationInApp
	for rows.Next() {
		n := &notificationmodel.NotificationInApp{}
		var meta []byte
		if err := rows.Scan(
			&n.ID, &n.ProjectID, &n.UserID, &n.LogID, &n.BatchID, &n.Title, &n.Body,
			&n.ActionURL, &n.ImageURL, &n.Icon, &n.Category, &n.Priority,
			&n.IsRead, &n.ReadAt, &n.IsArchived, &n.ArchivedAt,
			&n.IsStarred, &n.StarredAt, &n.Clicked, &n.ClickedAt, &n.DeletedAt,
			&meta, &n.CreatedAt, &n.UpdatedAt,
		); err != nil {
			return nil, 0, 0, err
		}
		_ = json.Unmarshal(meta, &n.Metadata)
		items = append(items, n)
	}
	return items, total, unread, rows.Err()
}

func (r *postgresNotificationRepository) GetInAppByID(ctx context.Context, id uuid.UUID, projectID uuid.UUID) (*notificationmodel.NotificationInApp, error) {
	n := &notificationmodel.NotificationInApp{}
	var meta []byte
	err := r.db.QueryRowContext(ctx,
		`SELECT `+inappSelectCols+` FROM notification_inbox WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID).Scan(
		&n.ID, &n.ProjectID, &n.UserID, &n.LogID, &n.BatchID, &n.Title, &n.Body,
		&n.ActionURL, &n.ImageURL, &n.Icon, &n.Category, &n.Priority,
		&n.IsRead, &n.ReadAt, &n.IsArchived, &n.ArchivedAt,
		&n.IsStarred, &n.StarredAt, &n.Clicked, &n.ClickedAt, &n.DeletedAt,
		&meta, &n.CreatedAt, &n.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, notificationerrors.ErrInAppNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(meta, &n.Metadata)
	return n, nil
}

func (r *postgresNotificationRepository) MarkInAppRead(ctx context.Context, id uuid.UUID, projectID uuid.UUID) (*notificationmodel.NotificationInApp, error) {
	var readAt time.Time
	err := r.db.QueryRowContext(ctx,
		`UPDATE notification_inbox SET is_read=TRUE, read_at=NOW() WHERE id=$1 AND project_id=$2 RETURNING read_at`,
		id, projectID).Scan(&readAt)
	if err != nil {
		return nil, err
	}
	return &notificationmodel.NotificationInApp{
		ID:     id,
		IsRead: true,
		ReadAt: &readAt,
	}, nil
}

func (r *postgresNotificationRepository) MarkAllInAppRead(ctx context.Context, projectID uuid.UUID, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notification_inbox SET is_read=TRUE, read_at=NOW() WHERE project_id=$1 AND user_id=$2 AND is_read=FALSE`, projectID, userID)
	return err
}

// ── Events ────────────────────────────────────────────────────────────────────

// eventWithTemplatesQuery is the canonical SELECT that loads an event with all
// its channel→template mappings via LEFT JOIN. It aggregates mappings into a
// JSON array using json_agg so callers receive a fully-populated struct in one
// round trip.
const eventWithTemplatesQuery = `
SELECT
    e.id, e.project_id, e.name, e.event_key,
    COALESCE(e.description, ''), COALESCE(e.category, ''),
    e.is_active, e.metadata, e.created_at, e.updated_at,
    COALESCE(
        json_agg(
            json_build_object(
                'id',                   t.id,
                'event_id',             t.event_id,
                'channel',              t.channel,
                'template_slug',        t.template_slug,
                'template_id',          t.template_id,
                'template_name',        COALESCE(tmpl.name, ''),
                'is_template_active',   COALESCE(tmpl.is_active, false)
            ) ORDER BY t.channel
        ) FILTER (WHERE t.id IS NOT NULL),
        '[]'::json
    ) AS templates
FROM notification_events e
LEFT JOIN notification_event_templates t    ON t.event_id = e.id
LEFT JOIN notification_templates       tmpl ON tmpl.id   = t.template_id`

// scanEventWithTemplates scans one row produced by eventWithTemplatesQuery.
func scanEventWithTemplates(row interface {
	Scan(dest ...any) error
}) (*notificationmodel.NotificationEvent, error) {
	e := &notificationmodel.NotificationEvent{}
	var meta, templatesJSON []byte
	if err := row.Scan(
		&e.ID, &e.ProjectID, &e.Name, &e.EventKey,
		&e.Description, &e.Category,
		&e.IsActive, &meta, &e.CreatedAt, &e.UpdatedAt,
		&templatesJSON,
	); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(meta, &e.Metadata)
	if len(templatesJSON) > 0 {
		_ = json.Unmarshal(templatesJSON, &e.Templates)
	}
	if e.Templates == nil {
		e.Templates = []notificationmodel.EventTemplateMapping{}
	}
	return e, nil
}

func (r *postgresNotificationRepository) CreateEvent(ctx context.Context, e *notificationmodel.NotificationEvent) (*notificationmodel.NotificationEvent, error) {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	meta, _ := json.Marshal(e.Metadata)
	// channel and template_id are NULL for new multi-channel events.
	// Legacy rows retain their values; new rows use notification_event_templates.
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_events
		    (id, project_id, name, event_key, description, category, is_active, metadata, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW(),NOW())`,
		e.ID, e.ProjectID, e.Name, e.EventKey,
		e.Description, e.Category, e.IsActive, meta,
	)
	if err != nil {
		return nil, err
	}
	// Persist template mappings if provided.
	if len(e.Templates) > 0 {
		saved, err := r.UpsertEventTemplates(ctx, e.ID, e.Templates)
		if err != nil {
			return nil, err
		}
		e.Templates = saved
	}
	return e, nil
}

// GetEventByKeyV2 loads an event by key (project-scoped) with all template mappings.
// This is the preferred lookup for the multi-channel trigger pipeline.
func (r *postgresNotificationRepository) GetEventByKeyV2(ctx context.Context, projectID uuid.UUID, eventKey string) (*notificationmodel.NotificationEvent, error) {
	q := eventWithTemplatesQuery + `
WHERE e.project_id = $1 AND e.event_key = $2
GROUP BY e.id`
	e, err := scanEventWithTemplates(r.db.QueryRowContext(ctx, q, projectID, eventKey))
	if err == sql.ErrNoRows {
		return nil, notificationerrors.ErrEventNotFound
	}
	return e, err
}

// ListEvents returns events for a project, optionally filtered by is_active
// and/or category (docs/notification.md "List Events" query parameters —
// previously accepted by neither this method's signature nor the handlers
// that call it, so the dashboard's own Active/Inactive and category filter
// dropdowns silently did nothing; every event was always returned regardless
// of the selected filter). Paginated the same way every other list endpoint
// in this module is (limit default 50, max 200).
func (r *postgresNotificationRepository) ListEvents(ctx context.Context, projectID uuid.UUID, filter notificationdto.EventListFilter) ([]*notificationmodel.NotificationEvent, int, error) {
	// Built as two parallel clauses (bare column names for the COUNT query
	// against notification_events directly; e.-prefixed for the joined query)
	// rather than one clause with a find/replace, so each is unambiguous and
	// independently correct.
	countWhere := `project_id = $1`
	listWhere := `e.project_id = $1`
	args := []interface{}{projectID}
	idx := 2
	if filter.IsActive != nil {
		countWhere += fmt.Sprintf(` AND is_active = $%d`, idx)
		listWhere += fmt.Sprintf(` AND e.is_active = $%d`, idx)
		args = append(args, *filter.IsActive)
		idx++
	}
	if filter.Category != "" {
		countWhere += fmt.Sprintf(` AND category = $%d`, idx)
		listWhere += fmt.Sprintf(` AND e.category = $%d`, idx)
		args = append(args, filter.Category)
		idx++
	}

	var total int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_events WHERE `+countWhere, args...).Scan(&total)

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	q := eventWithTemplatesQuery + `
WHERE ` + listWhere + `
GROUP BY e.id
ORDER BY e.created_at DESC
LIMIT $` + fmt.Sprint(idx) + ` OFFSET $` + fmt.Sprint(idx+1)
	args = append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var events []*notificationmodel.NotificationEvent
	for rows.Next() {
		e, err := scanEventWithTemplates(rows)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, e)
	}
	if events == nil {
		events = []*notificationmodel.NotificationEvent{}
	}
	return events, total, rows.Err()
}

func (r *postgresNotificationRepository) UpdateEvent(ctx context.Context, e *notificationmodel.NotificationEvent) (*notificationmodel.NotificationEvent, error) {
	meta, _ := json.Marshal(e.Metadata)
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_events
		SET name=$1, description=$2, category=$3, is_active=$4, metadata=$5, updated_at=NOW()
		WHERE id=$6 AND project_id=$7`,
		e.Name, e.Description, e.Category, e.IsActive, meta, e.ID, e.ProjectID,
	)
	if err != nil {
		return nil, err
	}
	// Replace template mappings if provided.
	if e.Templates != nil {
		saved, err := r.UpsertEventTemplates(ctx, e.ID, e.Templates)
		if err != nil {
			return nil, err
		}
		e.Templates = saved
	}
	return e, nil
}

func (r *postgresNotificationRepository) DeleteEvent(ctx context.Context, id, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM notification_events WHERE id=$1 AND project_id=$2`, id, projectID)
	return err
}

// GetEventTemplates returns all template mappings for an event.
func (r *postgresNotificationRepository) GetEventTemplates(ctx context.Context, eventID uuid.UUID) ([]notificationmodel.EventTemplateMapping, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.event_id, t.channel, t.template_slug, t.template_id,
		       COALESCE(tmpl.name, ''), COALESCE(tmpl.is_active, false), t.created_at
		FROM notification_event_templates t
		LEFT JOIN notification_templates tmpl ON tmpl.id = t.template_id
		WHERE t.event_id = $1
		ORDER BY t.channel`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mappings []notificationmodel.EventTemplateMapping
	for rows.Next() {
		var m notificationmodel.EventTemplateMapping
		if err := rows.Scan(
			&m.ID, &m.EventID, &m.Channel, &m.TemplateSlug, &m.TemplateID,
			&m.TemplateName, &m.IsTemplateActive, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		mappings = append(mappings, m)
	}
	if mappings == nil {
		mappings = []notificationmodel.EventTemplateMapping{}
	}
	return mappings, rows.Err()
}

// UpsertEventTemplates replaces all template mappings for an event.
// It deletes existing mappings first, then inserts the new set.
func (r *postgresNotificationRepository) UpsertEventTemplates(ctx context.Context, eventID uuid.UUID, inputs []notificationmodel.EventTemplateMapping) ([]notificationmodel.EventTemplateMapping, error) {
	// Delete existing mappings for this event.
	if _, err := r.db.ExecContext(ctx,
		`DELETE FROM notification_event_templates WHERE event_id = $1`, eventID); err != nil {
		return nil, err
	}
	if len(inputs) == 0 {
		return []notificationmodel.EventTemplateMapping{}, nil
	}
	// Insert new mappings.
	now := time.Now()
	saved := make([]notificationmodel.EventTemplateMapping, 0, len(inputs))
	for _, inp := range inputs {
		m := notificationmodel.EventTemplateMapping{
			ID:           uuid.New(),
			EventID:      eventID,
			Channel:      inp.Channel,
			TemplateSlug: inp.TemplateSlug,
			TemplateID:   inp.TemplateID,
			TemplateName: inp.TemplateName,
			IsTemplateActive: inp.IsTemplateActive,
			CreatedAt:    now,
		}
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO notification_event_templates
			    (id, event_id, channel, template_slug, template_id, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$6)`,
			m.ID, m.EventID, m.Channel, m.TemplateSlug, m.TemplateID, now,
		)
		if err != nil {
			return nil, err
		}
		saved = append(saved, m)
	}
	return saved, nil
}

// ── Overview ──────────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) GetOverview(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationOverview, error) {
	overview := &notificationmodel.NotificationOverview{ProjectID: projectID}

	// Settings
	settings, _ := r.GetSettings(ctx, projectID)
	overview.Settings = settings

	// Total counts
	statusCounts, _ := r.CountLogsByStatus(ctx, projectID)
	for status, count := range statusCounts {
		switch status {
		case "sent", "delivered":
			overview.TotalSent += count
		case "failed", "bounced":
			overview.TotalFailed += count
		}
	}
	if v, ok := statusCounts["delivered"]; ok {
		overview.TotalDelivered = v
	}

	queueCounts, _ := r.CountQueueByStatus(ctx, projectID)
	overview.TotalQueued = queueCounts["pending"] + queueCounts["processing"]

	// Counts
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_templates WHERE project_id=$1`, projectID).Scan(&overview.TemplateCount)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_devices WHERE project_id=$1 AND is_active=TRUE`, projectID).Scan(&overview.DeviceCount)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_schedules WHERE project_id=$1 AND status='active'`, projectID).Scan(&overview.ScheduleCount)

	// Channel breakdown
	channelCounts, _ := r.CountLogsByChannel(ctx, projectID)
	overview.ChannelBreakdown = map[string]notificationmodel.ChannelStats{}
	for _, ch := range []string{"inapp", "push", "email", "sms"} {
		stats := notificationmodel.ChannelStats{}
		if c, ok := channelCounts[ch]; ok {
			stats.Sent = c
		}
		if settings != nil {
			switch ch {
			case "inapp":
				stats.Enabled = settings.InAppEnabled
			case "push":
				stats.Enabled = settings.PushEnabled
			case "email":
				stats.Enabled = settings.EmailEnabled
			case "sms":
				stats.Enabled = settings.SMSEnabled
			}
		}
		overview.ChannelBreakdown[ch] = stats
	}

	// Recent logs (last 10)
	recentLogs, _, _ := r.ListLogs(ctx, projectID, "", "", 10, 0)
	for _, l := range recentLogs {
		overview.RecentLogs = append(overview.RecentLogs, *l)
	}

	return overview, nil
}

// ── Push provider config ──────────────────────────────────────────────────────

func (r *postgresNotificationRepository) GetPushProvider(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationPushProvider, error) {
	p := &notificationmodel.NotificationPushProvider{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, provider,
		       fcm_project_id_enc, client_email_enc, private_key_enc, token_uri_enc,
		       is_active, last_validated_at, created_at, updated_at
		FROM notification_push_providers WHERE project_id = $1`, projectID).Scan(
		&p.ID, &p.ProjectID, &p.Provider,
		&p.FCMProjectIDEnc, &p.ClientEmailEnc, &p.PrivateKeyEnc, &p.TokenURIEnc,
		&p.IsActive, &p.LastValidatedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (r *postgresNotificationRepository) UpsertPushProvider(ctx context.Context, p *notificationmodel.NotificationPushProvider) (*notificationmodel.NotificationPushProvider, error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	now := time.Now()
	p.UpdatedAt = now
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO notification_push_providers (
			id, project_id, provider,
			fcm_project_id_enc, client_email_enc, private_key_enc, token_uri_enc,
			is_active, last_validated_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW(),NOW())
		ON CONFLICT (project_id) DO UPDATE SET
			provider            = EXCLUDED.provider,
			fcm_project_id_enc  = EXCLUDED.fcm_project_id_enc,
			client_email_enc    = EXCLUDED.client_email_enc,
			private_key_enc     = EXCLUDED.private_key_enc,
			token_uri_enc       = EXCLUDED.token_uri_enc,
			is_active           = EXCLUDED.is_active,
			last_validated_at   = EXCLUDED.last_validated_at,
			updated_at          = NOW()
		RETURNING id, project_id, provider,
		          fcm_project_id_enc, client_email_enc, private_key_enc, token_uri_enc,
		          is_active, last_validated_at, created_at, updated_at`,
		p.ID, p.ProjectID, p.Provider,
		p.FCMProjectIDEnc, p.ClientEmailEnc, p.PrivateKeyEnc, p.TokenURIEnc,
		p.IsActive, p.LastValidatedAt,
	).Scan(
		&p.ID, &p.ProjectID, &p.Provider,
		&p.FCMProjectIDEnc, &p.ClientEmailEnc, &p.PrivateKeyEnc, &p.TokenURIEnc,
		&p.IsActive, &p.LastValidatedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

func (r *postgresNotificationRepository) DeletePushProvider(ctx context.Context, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM notification_push_providers WHERE project_id = $1`, projectID)
	return err
}

// ── In-App archive ────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) ArchiveInApp(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET is_archived=TRUE, archived_at=NOW(), updated_at=NOW() WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) MarkInAppUnread(ctx context.Context, id uuid.UUID, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET is_read=FALSE, read_at=NULL, updated_at=NOW() WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) StarInApp(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET is_starred=TRUE, starred_at=NOW(), updated_at=NOW() WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) UnstarInApp(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET is_starred=FALSE, starred_at=NULL, updated_at=NOW() WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) ArchiveAllInApp(ctx context.Context, projectID uuid.UUID, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET is_archived=TRUE, archived_at=NOW(), updated_at=NOW()
		 WHERE project_id=$1 AND user_id=$2 AND is_archived=FALSE AND deleted_at IS NULL`,
		projectID, userID)
	return err
}

func (r *postgresNotificationRepository) RestoreInApp(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET is_archived=FALSE, archived_at=NULL, updated_at=NOW() WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) SoftDeleteInApp(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET deleted_at=NOW(), updated_at=NOW() WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) PermanentDeleteInApp(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM notification_inbox WHERE id=$1 AND project_id=$2`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notificationerrors.ErrInAppNotFound
	}
	return nil
}

func (r *postgresNotificationRepository) DeleteAllInApp(ctx context.Context, projectID uuid.UUID, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET deleted_at=NOW(), updated_at=NOW() WHERE project_id=$1 AND user_id=$2 AND deleted_at IS NULL`,
		projectID, userID)
	return err
}

func (r *postgresNotificationRepository) GetInboxCount(ctx context.Context, projectID uuid.UUID, userID string) (int, int, error) {
	var total, unread int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COUNT(*) FILTER (WHERE is_read=FALSE)
		 FROM notification_inbox
		 WHERE project_id=$1 AND user_id=$2 AND is_archived=FALSE AND deleted_at IS NULL`,
		projectID, userID).Scan(&total, &unread)
	return total, unread, err
}

func (r *postgresNotificationRepository) GetInboxCategories(ctx context.Context, projectID uuid.UUID, userID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT category FROM notification_inbox
		 WHERE project_id=$1 AND user_id=$2 AND category <> '' AND deleted_at IS NULL
		 ORDER BY category`,
		projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (r *postgresNotificationRepository) GetInboxHistory(ctx context.Context, projectID uuid.UUID, userID string, limit, offset int) ([]*notificationmodel.NotificationInApp, int, error) {
	var total int
	_ = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notification_inbox WHERE project_id=$1 AND user_id=$2`,
		projectID, userID).Scan(&total)

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+inappSelectCols+`
		 FROM notification_inbox WHERE project_id=$1 AND user_id=$2
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		projectID, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []*notificationmodel.NotificationInApp
	for rows.Next() {
		n := &notificationmodel.NotificationInApp{}
		var meta []byte
		if err := rows.Scan(
			&n.ID, &n.ProjectID, &n.UserID, &n.LogID, &n.BatchID, &n.Title, &n.Body,
			&n.ActionURL, &n.ImageURL, &n.Icon, &n.Category, &n.Priority,
			&n.IsRead, &n.ReadAt, &n.IsArchived, &n.ArchivedAt,
			&n.IsStarred, &n.StarredAt, &n.Clicked, &n.ClickedAt, &n.DeletedAt,
			&meta, &n.CreatedAt, &n.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(meta, &n.Metadata)
		items = append(items, n)
	}
	return items, total, rows.Err()
}

func (r *postgresNotificationRepository) SearchInbox(ctx context.Context, projectID uuid.UUID, userID, q string, limit, offset int) ([]*notificationmodel.NotificationInApp, int, error) {
	pattern := "%" + strings.ToLower(q) + "%"
	var total int
	_ = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notification_inbox
		 WHERE project_id=$1 AND user_id=$2 AND deleted_at IS NULL
		   AND (LOWER(title) LIKE $3 OR LOWER(body) LIKE $3)`,
		projectID, userID, pattern).Scan(&total)

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+inappSelectCols+`
		 FROM notification_inbox
		 WHERE project_id=$1 AND user_id=$2 AND deleted_at IS NULL
		   AND (LOWER(title) LIKE $3 OR LOWER(body) LIKE $3)
		 ORDER BY created_at DESC LIMIT $4 OFFSET $5`,
		projectID, userID, pattern, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []*notificationmodel.NotificationInApp
	for rows.Next() {
		n := &notificationmodel.NotificationInApp{}
		var meta []byte
		if err := rows.Scan(
			&n.ID, &n.ProjectID, &n.UserID, &n.LogID, &n.BatchID, &n.Title, &n.Body,
			&n.ActionURL, &n.ImageURL, &n.Icon, &n.Category, &n.Priority,
			&n.IsRead, &n.ReadAt, &n.IsArchived, &n.ArchivedAt,
			&n.IsStarred, &n.StarredAt, &n.Clicked, &n.ClickedAt, &n.DeletedAt,
			&meta, &n.CreatedAt, &n.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(meta, &n.Metadata)
		items = append(items, n)
	}
	return items, total, rows.Err()
}

func (r *postgresNotificationRepository) TrackInAppClick(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notification_inbox SET clicked=TRUE, clicked_at=NOW(), updated_at=NOW()
		 WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL AND clicked=FALSE`,
		id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// either not found or already clicked — both are acceptable
		return nil
	}
	return nil
}

// ── Event by ID ───────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) GetEventByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationEvent, error) {
	q := eventWithTemplatesQuery + `
WHERE e.id = $1 AND e.project_id = $2
GROUP BY e.id`
	e, err := scanEventWithTemplates(r.db.QueryRowContext(ctx, q, id, projectID))
	if err == sql.ErrNoRows {
		return nil, notificationerrors.ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

// ── Device update ─────────────────────────────────────────────────────────────

func (r *postgresNotificationRepository) UpdateDevice(ctx context.Context, id, projectID uuid.UUID, token, appVersion, deviceModel string) (*notificationmodel.NotificationDevice, error) {
	d := &notificationmodel.NotificationDevice{}
	err := r.db.QueryRowContext(ctx, `
		UPDATE notification_devices SET
			device_token = CASE WHEN $3 <> '' THEN $3 ELSE device_token END,
			app_version  = CASE WHEN $4 <> '' THEN $4 ELSE app_version  END,
			device_model = CASE WHEN $5 <> '' THEN $5 ELSE device_model END,
			last_seen_at = NOW(),
			updated_at   = NOW()
		WHERE id=$1 AND project_id=$2
		RETURNING id, project_id, user_id, device_token, platform, provider,
		          COALESCE(app_version,''), COALESCE(device_model,''), is_active, last_seen_at, created_at, updated_at`,
		id, projectID, token, appVersion, deviceModel).Scan(
		&d.ID, &d.ProjectID, &d.UserID, &d.DeviceToken, &d.Platform, &d.Provider,
		&d.AppVersion, &d.DeviceModel, &d.IsActive, &d.LastSeenAt, &d.CreatedAt, &d.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, notificationerrors.ErrDeviceNotFound
	}
	return d, err
}
