package repository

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
	"superso.io/core/internal/modules/auth/model"
)

// ── pgx-compatible TEXT[] helpers ─────────────────────────────────────────────
// pgx/v5/stdlib represents PostgreSQL TEXT[] as a Go []string when scanned
// through a type that implements sql.Scanner. We avoid github.com/lib/pq
// since the project driver is pgx/v5.

// textArray wraps []string to implement sql.Scanner and driver.Valuer
// for PostgreSQL text[] columns via the pgx stdlib adapter.
type textArray []string

// Scan reads a PostgreSQL array literal (e.g. {a,b,c}) into a []string.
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
	// Strip surrounding braces.
	raw = strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(raw), "}"), "{")
	if raw == "" {
		*a = []string{}
		return nil
	}
	// Split on commas. Elements may be quoted; strip surrounding double-quotes.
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

// Value formats a []string as a PostgreSQL array literal for driver params.
func (a textArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	quoted := make([]string, len(a))
	for i, s := range a {
		// Escape inner double-quotes.
		quoted[i] = `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return "{" + strings.Join(quoted, ",") + "}", nil
}

// WebhookRepository manages auth webhook endpoints and delivery logs.
type WebhookRepository interface {
	// List returns all webhooks for a project.
	List(ctx context.Context, projectID uuid.UUID) ([]*model.AuthWebhook, error)
	// ListActive returns only enabled webhooks that subscribe to the given event type.
	ListActive(ctx context.Context, projectID uuid.UUID, eventType string) ([]*model.AuthWebhook, error)
	// Get returns one webhook by ID.
	Get(ctx context.Context, id, projectID uuid.UUID) (*model.AuthWebhook, error)
	// Create inserts a new webhook.
	Create(ctx context.Context, w *model.AuthWebhook) (*model.AuthWebhook, error)
	// Update persists changes to a webhook.
	Update(ctx context.Context, w *model.AuthWebhook) (*model.AuthWebhook, error)
	// Delete removes a webhook.
	Delete(ctx context.Context, id, projectID uuid.UUID) error

	// LogDelivery inserts a delivery record.
	LogDelivery(ctx context.Context, d *model.WebhookDelivery) (*model.WebhookDelivery, error)
	// UpdateDelivery updates the status of a delivery record.
	UpdateDelivery(ctx context.Context, id uuid.UUID, status model.WebhookDeliveryStatus, responseStatus *int, responseBody *string) error
	// ListDeliveries returns recent deliveries for a webhook.
	ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]*model.WebhookDelivery, error)
}

type webhookRepository struct {
	db *database.DB
}

// NewWebhookRepository constructs a WebhookRepository.
func NewWebhookRepository(db *database.DB) WebhookRepository {
	return &webhookRepository{db: db}
}

const webhookColumns = `id, project_id, url, secret, events, enabled, description, created_at, updated_at`

func (r *webhookRepository) scanWebhook(row *sql.Row) (*model.AuthWebhook, error) {
	w := &model.AuthWebhook{}
	var events textArray
	err := row.Scan(&w.ID, &w.ProjectID, &w.URL, &w.Secret, &events, &w.Enabled, &w.Description, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	w.Events = []string(events)
	return w, nil
}

func (r *webhookRepository) scanWebhookRow(rows *sql.Rows) (*model.AuthWebhook, error) {
	w := &model.AuthWebhook{}
	var events textArray
	err := rows.Scan(&w.ID, &w.ProjectID, &w.URL, &w.Secret, &events, &w.Enabled, &w.Description, &w.CreatedAt, &w.UpdatedAt)
	w.Events = []string(events)
	return w, err
}

func (r *webhookRepository) List(ctx context.Context, projectID uuid.UUID) ([]*model.AuthWebhook, error) {
	q := fmt.Sprintf(`SELECT %s FROM auth_webhooks WHERE project_id=$1 ORDER BY created_at DESC`, webhookColumns)
	rows, err := r.db.QueryContext(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("webhookRepo.List: %w", err)
	}
	defer rows.Close()
	var result []*model.AuthWebhook
	for rows.Next() {
		w, err := r.scanWebhookRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}

func (r *webhookRepository) ListActive(ctx context.Context, projectID uuid.UUID, eventType string) ([]*model.AuthWebhook, error) {
	q := fmt.Sprintf(`SELECT %s FROM auth_webhooks WHERE project_id=$1 AND enabled=TRUE AND $2=ANY(events)`, webhookColumns)
	rows, err := r.db.QueryContext(ctx, q, projectID, eventType)
	if err != nil {
		return nil, fmt.Errorf("webhookRepo.ListActive: %w", err)
	}
	defer rows.Close()
	var result []*model.AuthWebhook
	for rows.Next() {
		w, err := r.scanWebhookRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}

func (r *webhookRepository) Get(ctx context.Context, id, projectID uuid.UUID) (*model.AuthWebhook, error) {
	q := fmt.Sprintf(`SELECT %s FROM auth_webhooks WHERE id=$1 AND project_id=$2`, webhookColumns)
	row := r.db.QueryRowContext(ctx, q, id, projectID)
	w, err := r.scanWebhook(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("webhook not found")
	}
	return w, err
}

func (r *webhookRepository) Create(ctx context.Context, w *model.AuthWebhook) (*model.AuthWebhook, error) {
	q := fmt.Sprintf(`
		INSERT INTO auth_webhooks (project_id, url, secret, events, enabled, description)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING %s`, webhookColumns)
	row := r.db.QueryRowContext(ctx, q, w.ProjectID, w.URL, w.Secret, textArray(w.Events), w.Enabled, w.Description)
	return r.scanWebhook(row)
}

func (r *webhookRepository) Update(ctx context.Context, w *model.AuthWebhook) (*model.AuthWebhook, error) {
	q := fmt.Sprintf(`
		UPDATE auth_webhooks SET url=$1, secret=$2, events=$3, enabled=$4, description=$5, updated_at=$6
		WHERE id=$7 AND project_id=$8 RETURNING %s`, webhookColumns)
	row := r.db.QueryRowContext(ctx, q, w.URL, w.Secret, textArray(w.Events), w.Enabled, w.Description, time.Now().UTC(), w.ID, w.ProjectID)
	return r.scanWebhook(row)
}

func (r *webhookRepository) Delete(ctx context.Context, id, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM auth_webhooks WHERE id=$1 AND project_id=$2`, id, projectID)
	return err
}

// ── Deliveries ────────────────────────────────────────────────────────────────

func (r *webhookRepository) LogDelivery(ctx context.Context, d *model.WebhookDelivery) (*model.WebhookDelivery, error) {
	payloadJSON, err := json.Marshal(d.Payload)
	if err != nil {
		return nil, fmt.Errorf("webhookRepo.LogDelivery marshal: %w", err)
	}
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO auth_webhook_deliveries (webhook_id, event_type, payload, status, attempt_count)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, webhook_id, event_type, payload, status, response_status, response_body, attempt_count, delivered_at, created_at`,
		d.WebhookID, d.EventType, payloadJSON, string(d.Status), d.AttemptCount,
	)
	return r.scanDelivery(row)
}

func (r *webhookRepository) UpdateDelivery(ctx context.Context, id uuid.UUID, status model.WebhookDeliveryStatus, responseStatus *int, responseBody *string) error {
	var deliveredAt *time.Time
	if status == model.WebhookDeliveryDelivered {
		now := time.Now().UTC()
		deliveredAt = &now
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE auth_webhook_deliveries
		SET status=$1, response_status=$2, response_body=$3, delivered_at=$4, attempt_count=attempt_count+1
		WHERE id=$5`,
		string(status), responseStatus, responseBody, deliveredAt, id,
	)
	return err
}

func (r *webhookRepository) ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]*model.WebhookDelivery, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, webhook_id, event_type, payload, status, response_status, response_body, attempt_count, delivered_at, created_at
		FROM auth_webhook_deliveries WHERE webhook_id=$1 ORDER BY created_at DESC LIMIT $2`,
		webhookID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("webhookRepo.ListDeliveries: %w", err)
	}
	defer rows.Close()
	var result []*model.WebhookDelivery
	for rows.Next() {
		d, err := r.scanDeliveryRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (r *webhookRepository) scanDelivery(row *sql.Row) (*model.WebhookDelivery, error) {
	d := &model.WebhookDelivery{}
	var payloadJSON []byte
	var status string
	err := row.Scan(&d.ID, &d.WebhookID, &d.EventType, &payloadJSON, &status, &d.ResponseStatus, &d.ResponseBody, &d.AttemptCount, &d.DeliveredAt, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	d.Status = model.WebhookDeliveryStatus(status)
	_ = json.Unmarshal(payloadJSON, &d.Payload)
	return d, nil
}

func (r *webhookRepository) scanDeliveryRow(rows *sql.Rows) (*model.WebhookDelivery, error) {
	d := &model.WebhookDelivery{}
	var payloadJSON []byte
	var status string
	err := rows.Scan(&d.ID, &d.WebhookID, &d.EventType, &payloadJSON, &status, &d.ResponseStatus, &d.ResponseBody, &d.AttemptCount, &d.DeliveredAt, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	d.Status = model.WebhookDeliveryStatus(status)
	_ = json.Unmarshal(payloadJSON, &d.Payload)
	return d, nil
}
