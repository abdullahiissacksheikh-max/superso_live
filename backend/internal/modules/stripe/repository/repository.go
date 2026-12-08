// Package striperepository provides all database access for the Stripe module.
package striperepository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	stripeerrors "superso.io/core/internal/modules/stripe/errors"
	stripemodel "superso.io/core/internal/modules/stripe/model"
)

// ── Interface ─────────────────────────────────────────────────────────────────

// StripeRepository defines all database operations for the Stripe module.
type StripeRepository interface {
	// Gateway
	UpsertGateway(ctx context.Context, projectID uuid.UUID, g *stripemodel.StripeGateway) error
	GetGateway(ctx context.Context, projectID uuid.UUID) (*stripemodel.StripeGateway, error)
	UpdateGatewayStatus(ctx context.Context, projectID uuid.UUID, status string) error

	// Payment Intents
	CreatePaymentIntent(ctx context.Context, pi *stripemodel.StripePaymentIntent) error
	GetPaymentIntentByStripeID(ctx context.Context, projectID uuid.UUID, stripePIID string) (*stripemodel.StripePaymentIntent, error)
	UpdatePaymentIntentStatus(ctx context.Context, projectID uuid.UUID, stripePIID, status string) error
	// ARCH-07.
	SetPaymentIntentOwner(ctx context.Context, projectID uuid.UUID, stripePIID, userID string) error
	GetPaymentIntentOwner(ctx context.Context, projectID uuid.UUID, stripePIID string) (string, error)
	// ApplyPaymentIntentEvent sets the status from a webhook event unless a
	// newer event was already applied or the status is final. Reports
	// whether the row changed.
	ApplyPaymentIntentEvent(ctx context.Context, projectID uuid.UUID, stripePIID, status string, eventCreated int64) (bool, error)
	RecordWebhookEvent(ctx context.Context, projectID uuid.UUID, eventID, eventType string) (bool, error)
	SetCustomerOwner(ctx context.Context, projectID uuid.UUID, stripeCustomerID, userID string) error
	GetCustomerOwner(ctx context.Context, projectID uuid.UUID, stripeCustomerID string) (string, error)
	ListPaymentIntents(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripePaymentIntent, error)

	// Customers
	CreateCustomer(ctx context.Context, c *stripemodel.StripeCustomer) error
	GetCustomerByStripeID(ctx context.Context, projectID uuid.UUID, stripeCustomerID string) (*stripemodel.StripeCustomer, error)
	ListCustomers(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeCustomer, error)

	// Setup Intents
	CreateSetupIntent(ctx context.Context, si *stripemodel.StripeSetupIntent) error
	GetSetupIntentByStripeID(ctx context.Context, projectID uuid.UUID, stripeSIID string) (*stripemodel.StripeSetupIntent, error)
	UpdateSetupIntentStatus(ctx context.Context, projectID uuid.UUID, stripeSIID, status string) error
	ListSetupIntents(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeSetupIntent, error)

	// Checkout Sessions
	CreateCheckoutSession(ctx context.Context, cs *stripemodel.StripeCheckoutSession) error
	GetCheckoutSessionByStripeID(ctx context.Context, projectID uuid.UUID, stripeCSID string) (*stripemodel.StripeCheckoutSession, error)
	UpdateCheckoutSessionStatus(ctx context.Context, projectID uuid.UUID, stripeCSID, status string) error
	ListCheckoutSessions(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeCheckoutSession, error)

	// Refunds
	CreateRefund(ctx context.Context, r *stripemodel.StripeRefund) error
	GetRefundByStripeID(ctx context.Context, projectID uuid.UUID, stripeRefundID string) (*stripemodel.StripeRefund, error)
	ListRefunds(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeRefund, error)
}

// ── Implementation ────────────────────────────────────────────────────────────

type postgresStripeRepository struct {
	db *database.DB
}

// New returns a PostgreSQL-backed StripeRepository.
func New(db *database.DB) StripeRepository {
	return &postgresStripeRepository{db: db}
}

// ── JSONB helper ──────────────────────────────────────────────────────────────

// stringMap scans JSONB columns into map[string]string.
type stringMap map[string]string

func (m *stringMap) Scan(src interface{}) error {
	if src == nil {
		*m = nil
		return nil
	}
	var b []byte
	switch v := src.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return fmt.Errorf("stringMap.Scan: unsupported type %T", src)
	}
	return json.Unmarshal(b, m)
}

func marshalStringMap(v map[string]string) ([]byte, error) {
	if v == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(v)
}

// ── Gateway ───────────────────────────────────────────────────────────────────

func (r *postgresStripeRepository) UpsertGateway(ctx context.Context, projectID uuid.UUID, g *stripemodel.StripeGateway) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO stripe_gateways (
			project_id, status, environment,
			restricted_key_encrypted, publishable_key,
			webhook_secret_encrypted, api_version, currency
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (project_id) DO UPDATE SET
			status                    = EXCLUDED.status,
			environment               = EXCLUDED.environment,
			restricted_key_encrypted  = CASE WHEN EXCLUDED.restricted_key_encrypted = '' THEN stripe_gateways.restricted_key_encrypted ELSE EXCLUDED.restricted_key_encrypted END,
			publishable_key           = CASE WHEN EXCLUDED.publishable_key = '' THEN stripe_gateways.publishable_key ELSE EXCLUDED.publishable_key END,
			webhook_secret_encrypted  = CASE WHEN EXCLUDED.webhook_secret_encrypted = '' THEN stripe_gateways.webhook_secret_encrypted ELSE EXCLUDED.webhook_secret_encrypted END,
			api_version               = EXCLUDED.api_version,
			currency                  = EXCLUDED.currency,
			updated_at                = NOW()`,
		projectID,
		g.Status,
		g.Environment,
		g.RestrictedKeyEncrypted,
		g.PublishableKey,
		g.WebhookSecretEncrypted,
		g.APIVersion,
		g.Currency,
	)
	return err
}

func (r *postgresStripeRepository) GetGateway(ctx context.Context, projectID uuid.UUID) (*stripemodel.StripeGateway, error) {
	g := &stripemodel.StripeGateway{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, status, environment,
		       restricted_key_encrypted, publishable_key,
		       webhook_secret_encrypted, api_version, currency,
		       created_at, updated_at
		FROM stripe_gateways
		WHERE project_id = $1`, projectID,
	).Scan(
		&g.ID, &g.ProjectID, &g.Status, &g.Environment,
		&g.RestrictedKeyEncrypted, &g.PublishableKey,
		&g.WebhookSecretEncrypted, &g.APIVersion, &g.Currency,
		&g.CreatedAt, &g.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, stripeerrors.ErrGatewayNotFound
	}
	return g, err
}

func (r *postgresStripeRepository) UpdateGatewayStatus(ctx context.Context, projectID uuid.UUID, status string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE stripe_gateways SET status = $1, updated_at = NOW() WHERE project_id = $2`,
		status, projectID,
	)
	if err != nil {
		return fmt.Errorf("stripe: update gateway status: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return stripeerrors.ErrGatewayNotFound
	}
	return nil
}

// ── Payment Intents ───────────────────────────────────────────────────────────

func (r *postgresStripeRepository) CreatePaymentIntent(ctx context.Context, pi *stripemodel.StripePaymentIntent) error {
	meta, err := marshalStringMap(pi.Metadata)
	if err != nil {
		return fmt.Errorf("stripe: marshal pi metadata: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO stripe_payment_intents (
			project_id, stripe_pi_id, stripe_customer_id, order_id,
			amount_minor, currency, status, capture_method,
			client_secret, description, metadata
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (project_id, stripe_pi_id) DO NOTHING`,
		pi.ProjectID, pi.StripePIID, pi.StripeCustomerID, pi.OrderID,
		pi.AmountMinor, pi.Currency, pi.Status, pi.CaptureMethod,
		pi.ClientSecret, pi.Description, meta,
	)
	return err
}

func (r *postgresStripeRepository) GetPaymentIntentByStripeID(ctx context.Context, projectID uuid.UUID, stripePIID string) (*stripemodel.StripePaymentIntent, error) {
	pi := &stripemodel.StripePaymentIntent{}
	var meta stringMap
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, stripe_pi_id, stripe_customer_id, order_id,
		       amount_minor, currency, status, capture_method,
		       client_secret, description, metadata, created_at, updated_at
		FROM stripe_payment_intents
		WHERE project_id = $1 AND stripe_pi_id = $2`, projectID, stripePIID,
	).Scan(
		&pi.ID, &pi.ProjectID, &pi.StripePIID, &pi.StripeCustomerID, &pi.OrderID,
		&pi.AmountMinor, &pi.Currency, &pi.Status, &pi.CaptureMethod,
		&pi.ClientSecret, &pi.Description, &meta, &pi.CreatedAt, &pi.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, stripeerrors.ErrPaymentIntentNotFound
	}
	if err != nil {
		return nil, err
	}
	pi.Metadata = map[string]string(meta)
	return pi, nil
}

func (r *postgresStripeRepository) UpdatePaymentIntentStatus(ctx context.Context, projectID uuid.UUID, stripePIID, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE stripe_payment_intents SET status = $1, updated_at = NOW()
		 WHERE project_id = $2 AND stripe_pi_id = $3`,
		status, projectID, stripePIID,
	)
	return err
}

func (r *postgresStripeRepository) ListPaymentIntents(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripePaymentIntent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, stripe_pi_id, stripe_customer_id, order_id,
		       amount_minor, currency, status, capture_method,
		       client_secret, description, metadata, created_at, updated_at
		FROM stripe_payment_intents
		WHERE project_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("stripe: list payment intents: %w", err)
	}
	defer rows.Close()

	var out []*stripemodel.StripePaymentIntent
	for rows.Next() {
		pi := &stripemodel.StripePaymentIntent{}
		var meta stringMap
		if err := rows.Scan(
			&pi.ID, &pi.ProjectID, &pi.StripePIID, &pi.StripeCustomerID, &pi.OrderID,
			&pi.AmountMinor, &pi.Currency, &pi.Status, &pi.CaptureMethod,
			&pi.ClientSecret, &pi.Description, &meta, &pi.CreatedAt, &pi.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("stripe: scan payment intent: %w", err)
		}
		pi.Metadata = map[string]string(meta)
		out = append(out, pi)
	}
	return out, rows.Err()
}

// ── Customers ─────────────────────────────────────────────────────────────────

func (r *postgresStripeRepository) CreateCustomer(ctx context.Context, c *stripemodel.StripeCustomer) error {
	meta, err := marshalStringMap(c.Metadata)
	if err != nil {
		return fmt.Errorf("stripe: marshal customer metadata: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO stripe_customers (
			project_id, stripe_customer_id, internal_user_id,
			email, name, metadata
		) VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (project_id, stripe_customer_id) DO NOTHING`,
		c.ProjectID, c.StripeCustomerID, c.InternalUserID,
		c.Email, c.Name, meta,
	)
	return err
}

func (r *postgresStripeRepository) GetCustomerByStripeID(ctx context.Context, projectID uuid.UUID, stripeCustomerID string) (*stripemodel.StripeCustomer, error) {
	cust := &stripemodel.StripeCustomer{}
	var meta stringMap
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, stripe_customer_id, internal_user_id,
		       email, name, metadata, created_at, updated_at
		FROM stripe_customers
		WHERE project_id = $1 AND stripe_customer_id = $2`, projectID, stripeCustomerID,
	).Scan(
		&cust.ID, &cust.ProjectID, &cust.StripeCustomerID, &cust.InternalUserID,
		&cust.Email, &cust.Name, &meta, &cust.CreatedAt, &cust.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, stripeerrors.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	cust.Metadata = map[string]string(meta)
	return cust, nil
}

func (r *postgresStripeRepository) ListCustomers(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeCustomer, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, stripe_customer_id, internal_user_id,
		       email, name, metadata, created_at, updated_at
		FROM stripe_customers
		WHERE project_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("stripe: list customers: %w", err)
	}
	defer rows.Close()

	var out []*stripemodel.StripeCustomer
	for rows.Next() {
		cust := &stripemodel.StripeCustomer{}
		var meta stringMap
		if err := rows.Scan(
			&cust.ID, &cust.ProjectID, &cust.StripeCustomerID, &cust.InternalUserID,
			&cust.Email, &cust.Name, &meta, &cust.CreatedAt, &cust.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("stripe: scan customer: %w", err)
		}
		cust.Metadata = map[string]string(meta)
		out = append(out, cust)
	}
	return out, rows.Err()
}

// ── Setup Intents ─────────────────────────────────────────────────────────────

func (r *postgresStripeRepository) CreateSetupIntent(ctx context.Context, si *stripemodel.StripeSetupIntent) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO stripe_setup_intents (
			project_id, stripe_si_id, stripe_customer_id,
			status, client_secret, usage
		) VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (project_id, stripe_si_id) DO NOTHING`,
		si.ProjectID, si.StripeSIID, si.StripeCustomerID,
		si.Status, si.ClientSecret, si.Usage,
	)
	return err
}

func (r *postgresStripeRepository) GetSetupIntentByStripeID(ctx context.Context, projectID uuid.UUID, stripeSIID string) (*stripemodel.StripeSetupIntent, error) {
	si := &stripemodel.StripeSetupIntent{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, stripe_si_id, stripe_customer_id,
		       status, client_secret, usage, created_at, updated_at
		FROM stripe_setup_intents
		WHERE project_id = $1 AND stripe_si_id = $2`, projectID, stripeSIID,
	).Scan(
		&si.ID, &si.ProjectID, &si.StripeSIID, &si.StripeCustomerID,
		&si.Status, &si.ClientSecret, &si.Usage, &si.CreatedAt, &si.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, stripeerrors.ErrSetupIntentNotFound
	}
	return si, err
}

func (r *postgresStripeRepository) UpdateSetupIntentStatus(ctx context.Context, projectID uuid.UUID, stripeSIID, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE stripe_setup_intents SET status = $1, updated_at = NOW()
		 WHERE project_id = $2 AND stripe_si_id = $3`,
		status, projectID, stripeSIID,
	)
	return err
}

func (r *postgresStripeRepository) ListSetupIntents(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeSetupIntent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, stripe_si_id, stripe_customer_id,
		       status, client_secret, usage, created_at, updated_at
		FROM stripe_setup_intents
		WHERE project_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("stripe: list setup intents: %w", err)
	}
	defer rows.Close()

	var out []*stripemodel.StripeSetupIntent
	for rows.Next() {
		si := &stripemodel.StripeSetupIntent{}
		if err := rows.Scan(
			&si.ID, &si.ProjectID, &si.StripeSIID, &si.StripeCustomerID,
			&si.Status, &si.ClientSecret, &si.Usage, &si.CreatedAt, &si.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("stripe: scan setup intent: %w", err)
		}
		out = append(out, si)
	}
	return out, rows.Err()
}

// ── Checkout Sessions ─────────────────────────────────────────────────────────

func (r *postgresStripeRepository) CreateCheckoutSession(ctx context.Context, cs *stripemodel.StripeCheckoutSession) error {
	meta, err := marshalStringMap(cs.Metadata)
	if err != nil {
		return fmt.Errorf("stripe: marshal cs metadata: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO stripe_checkout_sessions (
			project_id, stripe_cs_id, stripe_pi_id, stripe_customer_id,
			mode, status, amount_total, currency, url,
			success_url, cancel_url, metadata
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (project_id, stripe_cs_id) DO NOTHING`,
		cs.ProjectID, cs.StripeCSID, cs.StripePIID, cs.StripeCustomerID,
		cs.Mode, cs.Status, cs.AmountTotal, cs.Currency, cs.URL,
		cs.SuccessURL, cs.CancelURL, meta,
	)
	return err
}

func (r *postgresStripeRepository) GetCheckoutSessionByStripeID(ctx context.Context, projectID uuid.UUID, stripeCSID string) (*stripemodel.StripeCheckoutSession, error) {
	cs := &stripemodel.StripeCheckoutSession{}
	var meta stringMap
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, stripe_cs_id, stripe_pi_id, stripe_customer_id,
		       mode, status, amount_total, currency, url,
		       success_url, cancel_url, metadata, created_at, updated_at
		FROM stripe_checkout_sessions
		WHERE project_id = $1 AND stripe_cs_id = $2`, projectID, stripeCSID,
	).Scan(
		&cs.ID, &cs.ProjectID, &cs.StripeCSID, &cs.StripePIID, &cs.StripeCustomerID,
		&cs.Mode, &cs.Status, &cs.AmountTotal, &cs.Currency, &cs.URL,
		&cs.SuccessURL, &cs.CancelURL, &meta, &cs.CreatedAt, &cs.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, stripeerrors.ErrCheckoutSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	cs.Metadata = map[string]string(meta)
	return cs, nil
}

func (r *postgresStripeRepository) UpdateCheckoutSessionStatus(ctx context.Context, projectID uuid.UUID, stripeCSID, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE stripe_checkout_sessions SET status = $1, updated_at = NOW()
		 WHERE project_id = $2 AND stripe_cs_id = $3`,
		status, projectID, stripeCSID,
	)
	return err
}

func (r *postgresStripeRepository) ListCheckoutSessions(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeCheckoutSession, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, stripe_cs_id, stripe_pi_id, stripe_customer_id,
		       mode, status, amount_total, currency, url,
		       success_url, cancel_url, metadata, created_at, updated_at
		FROM stripe_checkout_sessions
		WHERE project_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("stripe: list checkout sessions: %w", err)
	}
	defer rows.Close()

	var out []*stripemodel.StripeCheckoutSession
	for rows.Next() {
		cs := &stripemodel.StripeCheckoutSession{}
		var meta stringMap
		if err := rows.Scan(
			&cs.ID, &cs.ProjectID, &cs.StripeCSID, &cs.StripePIID, &cs.StripeCustomerID,
			&cs.Mode, &cs.Status, &cs.AmountTotal, &cs.Currency, &cs.URL,
			&cs.SuccessURL, &cs.CancelURL, &meta, &cs.CreatedAt, &cs.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("stripe: scan checkout session: %w", err)
		}
		cs.Metadata = map[string]string(meta)
		out = append(out, cs)
	}
	return out, rows.Err()
}

// ── Refunds ───────────────────────────────────────────────────────────────────

func (r *postgresStripeRepository) CreateRefund(ctx context.Context, rf *stripemodel.StripeRefund) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO stripe_refunds (
			project_id, stripe_refund_id, stripe_pi_id,
			amount_minor, currency, status, reason
		) VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (project_id, stripe_refund_id) DO NOTHING`,
		rf.ProjectID, rf.StripeRefundID, rf.StripePIID,
		rf.AmountMinor, rf.Currency, rf.Status, rf.Reason,
	)
	return err
}

func (r *postgresStripeRepository) GetRefundByStripeID(ctx context.Context, projectID uuid.UUID, stripeRefundID string) (*stripemodel.StripeRefund, error) {
	rf := &stripemodel.StripeRefund{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, stripe_refund_id, stripe_pi_id,
		       amount_minor, currency, status, reason, created_at, updated_at
		FROM stripe_refunds
		WHERE project_id = $1 AND stripe_refund_id = $2`, projectID, stripeRefundID,
	).Scan(
		&rf.ID, &rf.ProjectID, &rf.StripeRefundID, &rf.StripePIID,
		&rf.AmountMinor, &rf.Currency, &rf.Status, &rf.Reason, &rf.CreatedAt, &rf.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, stripeerrors.ErrRefundNotFound
	}
	return rf, err
}

func (r *postgresStripeRepository) ListRefunds(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*stripemodel.StripeRefund, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, stripe_refund_id, stripe_pi_id,
		       amount_minor, currency, status, reason, created_at, updated_at
		FROM stripe_refunds
		WHERE project_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("stripe: list refunds: %w", err)
	}
	defer rows.Close()

	var out []*stripemodel.StripeRefund
	for rows.Next() {
		rf := &stripemodel.StripeRefund{}
		if err := rows.Scan(
			&rf.ID, &rf.ProjectID, &rf.StripeRefundID, &rf.StripePIID,
			&rf.AmountMinor, &rf.Currency, &rf.Status, &rf.Reason, &rf.CreatedAt, &rf.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("stripe: scan refund: %w", err)
		}
		out = append(out, rf)
	}
	return out, rows.Err()
}

// ── ARCH-07 ──────────────────────────────────────────────────────────────────

func (r *postgresStripeRepository) SetPaymentIntentOwner(ctx context.Context, projectID uuid.UUID, stripePIID, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE stripe_payment_intents SET user_id = NULLIF($3,'') WHERE project_id = $1 AND stripe_pi_id = $2`, projectID, stripePIID, userID)
	return err
}

func (r *postgresStripeRepository) GetPaymentIntentOwner(ctx context.Context, projectID uuid.UUID, stripePIID string) (string, error) {
	var owner string
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(user_id,'') FROM stripe_payment_intents WHERE project_id = $1 AND stripe_pi_id = $2`, projectID, stripePIID).Scan(&owner)
	return owner, err
}

func (r *postgresStripeRepository) ApplyPaymentIntentEvent(ctx context.Context, projectID uuid.UUID, stripePIID, status string, eventCreated int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE stripe_payment_intents
		SET status = $3, last_event_created = $4, updated_at = NOW()
		WHERE project_id = $1 AND stripe_pi_id = $2
		  AND last_event_created <= $4
		  AND status NOT IN ('succeeded','canceled')
		  AND status <> $3`, projectID, stripePIID, status, eventCreated)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// RecordWebhookEvent stores a processed event id; false when already seen.
func (r *postgresStripeRepository) RecordWebhookEvent(ctx context.Context, projectID uuid.UUID, eventID, eventType string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO stripe_webhook_events (project_id, stripe_event_id, event_type) VALUES ($1,$2,$3) ON CONFLICT (project_id, stripe_event_id) DO NOTHING`, projectID, eventID, eventType)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

func (r *postgresStripeRepository) SetCustomerOwner(ctx context.Context, projectID uuid.UUID, stripeCustomerID, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE stripe_customers SET user_id = NULLIF($3,'') WHERE project_id = $1 AND stripe_customer_id = $2`, projectID, stripeCustomerID, userID)
	return err
}

func (r *postgresStripeRepository) GetCustomerOwner(ctx context.Context, projectID uuid.UUID, stripeCustomerID string) (string, error) {
	var owner string
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(user_id,'') FROM stripe_customers WHERE project_id = $1 AND stripe_customer_id = $2`, projectID, stripeCustomerID).Scan(&owner)
	return owner, err
}
