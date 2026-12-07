// Package paymentrepository provides all database access for the Payment Gateways module.
package paymentrepository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
)

// ── Interface ─────────────────────────────────────────────────────────────────

// PaymentRepository defines all database operations for the Payment Gateways module.
type PaymentRepository interface {
	// Gateway configuration
	UpsertGateway(ctx context.Context, g *paymentmodel.PaymentGateway) (*paymentmodel.PaymentGateway, error)
	GetGatewayByProject(ctx context.Context, projectID uuid.UUID, gateway string) (*paymentmodel.PaymentGateway, error)
	ListGateways(ctx context.Context, projectID uuid.UUID) ([]*paymentmodel.PaymentGateway, error)
	UpdateGatewayStatus(ctx context.Context, id, projectID uuid.UUID, status string) error
	UpdateGatewayHealth(ctx context.Context, id uuid.UUID, health, message string) error
	DeleteGateway(ctx context.Context, id, projectID uuid.UUID) error

	// Transactions
	CreateTransaction(ctx context.Context, t *paymentmodel.PaymentTransaction) (*paymentmodel.PaymentTransaction, error)
	GetTransactionByID(ctx context.Context, id, projectID uuid.UUID) (*paymentmodel.PaymentTransaction, error)
	GetTransactionByReference(ctx context.Context, projectID uuid.UUID, referenceID string) (*paymentmodel.PaymentTransaction, error)
	GetTransactionByWaafiID(ctx context.Context, projectID uuid.UUID, transactionID string) (*paymentmodel.PaymentTransaction, error)
	ListTransactions(ctx context.Context, projectID uuid.UUID, operation, status string, limit, offset int) ([]*paymentmodel.PaymentTransaction, int, error)

	// Payment logs (outbound audit)
	CreateLog(ctx context.Context, l *paymentmodel.PaymentLog) (*paymentmodel.PaymentLog, error)
	ListLogs(ctx context.Context, projectID uuid.UUID, operation, status string, limit, offset int) ([]*paymentmodel.PaymentLog, int, error)

	// Analytics
	GetAnalytics(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentAnalytics, error)
}

// ── Implementation ────────────────────────────────────────────────────────────

type postgresPaymentRepository struct {
	db *database.DB
}

// New returns a PostgreSQL-backed PaymentRepository.
func New(db *database.DB) PaymentRepository {
	return &postgresPaymentRepository{db: db}
}

// ── jsonMap helpers ───────────────────────────────────────────────────────────

// jsonMap is a scan-friendly wrapper for JSONB columns.
type jsonMap map[string]interface{}

func (m *jsonMap) Scan(src interface{}) error {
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
		return fmt.Errorf("jsonMap.Scan: unsupported type %T", src)
	}
	return json.Unmarshal(b, m)
}

func marshalJSON(v interface{}) ([]byte, error) {
	if v == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(v)
}

// ── Gateway ───────────────────────────────────────────────────────────────────

func (r *postgresPaymentRepository) UpsertGateway(ctx context.Context, g *paymentmodel.PaymentGateway) (*paymentmodel.PaymentGateway, error) {
	query := `
		INSERT INTO payment_gateways (
			project_id, gateway, status, environment,
			merchant_uid, api_user_id, api_key_encrypted, api_url,
			store_id, hpp_key_encrypted, currency
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (project_id, gateway) DO UPDATE SET
			status              = EXCLUDED.status,
			environment         = EXCLUDED.environment,
			merchant_uid        = EXCLUDED.merchant_uid,
			api_user_id         = EXCLUDED.api_user_id,
			api_key_encrypted   = EXCLUDED.api_key_encrypted,
			api_url             = EXCLUDED.api_url,
			store_id            = EXCLUDED.store_id,
			hpp_key_encrypted   = EXCLUDED.hpp_key_encrypted,
			currency            = EXCLUDED.currency,
			-- New configuration: the previous health result no longer applies.
			health_status       = 'unknown',
			health_message      = '',
			last_health_check   = NULL,
			updated_at          = NOW()
		RETURNING id, project_id, gateway, status, environment,
		          merchant_uid, api_user_id, api_key_encrypted, api_url,
		          store_id, hpp_key_encrypted, currency,
		          health_status, last_health_check, health_message,
		          created_at, updated_at`

	row := r.db.QueryRowContext(ctx, query,
		g.ProjectID, g.Gateway, g.Status, g.Environment,
		g.MerchantUID, g.APIUserID, g.APIKeyEncrypted, g.APIURL,
		g.StoreID, g.HPPKeyEncrypted, g.Currency,
	)
	return scanGateway(row)
}

func (r *postgresPaymentRepository) GetGatewayByProject(ctx context.Context, projectID uuid.UUID, gateway string) (*paymentmodel.PaymentGateway, error) {
	query := `
		SELECT id, project_id, gateway, status, environment,
		       merchant_uid, api_user_id, api_key_encrypted, api_url,
		       store_id, hpp_key_encrypted, currency,
		       health_status, last_health_check, health_message,
		       created_at, updated_at
		FROM payment_gateways
		WHERE project_id = $1 AND gateway = $2`

	row := r.db.QueryRowContext(ctx, query, projectID, gateway)
	g, err := scanGateway(row)
	if err == sql.ErrNoRows {
		return nil, paymenterrors.ErrGatewayNotFound
	}
	return g, err
}

func (r *postgresPaymentRepository) ListGateways(ctx context.Context, projectID uuid.UUID) ([]*paymentmodel.PaymentGateway, error) {
	query := `
		SELECT id, project_id, gateway, status, environment,
		       merchant_uid, api_user_id, api_key_encrypted, api_url,
		       store_id, hpp_key_encrypted, currency,
		       health_status, last_health_check, health_message,
		       created_at, updated_at
		FROM payment_gateways
		WHERE project_id = $1
		ORDER BY created_at ASC`

	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("payment: list gateways: %w", err)
	}
	defer rows.Close()

	var out []*paymentmodel.PaymentGateway
	for rows.Next() {
		g, err := scanGatewayRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *postgresPaymentRepository) UpdateGatewayStatus(ctx context.Context, id, projectID uuid.UUID, status string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE payment_gateways SET status = $1, updated_at = NOW()
		 WHERE id = $2 AND project_id = $3`,
		status, id, projectID,
	)
	if err != nil {
		return fmt.Errorf("payment: update gateway status: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return paymenterrors.ErrGatewayNotFound
	}
	return nil
}

func (r *postgresPaymentRepository) UpdateGatewayHealth(ctx context.Context, id uuid.UUID, health, message string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE payment_gateways
		 SET health_status = $1, health_message = $2, last_health_check = NOW(), updated_at = NOW()
		 WHERE id = $3`,
		health, message, id,
	)
	return err
}

func (r *postgresPaymentRepository) DeleteGateway(ctx context.Context, id, projectID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM payment_gateways WHERE id = $1 AND project_id = $2`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("payment: delete gateway: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return paymenterrors.ErrGatewayNotFound
	}
	return nil
}

// scanGateway scans a single gateway from a *sql.Row.
func scanGateway(row *sql.Row) (*paymentmodel.PaymentGateway, error) {
	g := &paymentmodel.PaymentGateway{}
	err := row.Scan(
		&g.ID, &g.ProjectID, &g.Gateway, &g.Status, &g.Environment,
		&g.MerchantUID, &g.APIUserID, &g.APIKeyEncrypted, &g.APIURL,
		&g.StoreID, &g.HPPKeyEncrypted, &g.Currency,
		&g.HealthStatus, &g.LastHealthCheck, &g.HealthMessage,
		&g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return g, nil
}

// scanGatewayRow scans a single gateway from *sql.Rows.
func scanGatewayRow(rows *sql.Rows) (*paymentmodel.PaymentGateway, error) {
	g := &paymentmodel.PaymentGateway{}
	err := rows.Scan(
		&g.ID, &g.ProjectID, &g.Gateway, &g.Status, &g.Environment,
		&g.MerchantUID, &g.APIUserID, &g.APIKeyEncrypted, &g.APIURL,
		&g.StoreID, &g.HPPKeyEncrypted, &g.Currency,
		&g.HealthStatus, &g.LastHealthCheck, &g.HealthMessage,
		&g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("payment: scan gateway: %w", err)
	}
	return g, nil
}

// ── Transactions ──────────────────────────────────────────────────────────────

func (r *postgresPaymentRepository) CreateTransaction(ctx context.Context, t *paymentmodel.PaymentTransaction) (*paymentmodel.PaymentTransaction, error) {
	rawResp, err := marshalJSON(t.RawResponse)
	if err != nil {
		return nil, fmt.Errorf("payment: marshal raw_response: %w", err)
	}

	query := `
		INSERT INTO payment_transactions (
			project_id, gateway_id, gateway, operation,
			reference_id, transaction_id, order_id,
			amount, currency, phone, description,
			status, error_code, error_message, raw_response
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING id, project_id, gateway_id, gateway, operation,
		          reference_id, transaction_id, order_id,
		          amount, currency, phone, description,
		          status, error_code, error_message, raw_response, created_at`

	row := r.db.QueryRowContext(ctx, query,
		t.ProjectID, t.GatewayID, t.Gateway, t.Operation,
		t.ReferenceID, t.TransactionID, t.OrderID,
		t.Amount, t.Currency, t.Phone, t.Description,
		t.Status, t.ErrorCode, t.ErrorMessage, rawResp,
	)
	return scanTransaction(row)
}

func (r *postgresPaymentRepository) GetTransactionByID(ctx context.Context, id, projectID uuid.UUID) (*paymentmodel.PaymentTransaction, error) {
	query := `
		SELECT id, project_id, gateway_id, gateway, operation,
		       reference_id, transaction_id, order_id,
		       amount, currency, phone, description,
		       status, error_code, error_message, raw_response, created_at
		FROM payment_transactions
		WHERE id = $1 AND project_id = $2`

	row := r.db.QueryRowContext(ctx, query, id, projectID)
	t, err := scanTransaction(row)
	if err == sql.ErrNoRows {
		return nil, paymenterrors.ErrTransactionNotFound
	}
	return t, err
}

func (r *postgresPaymentRepository) GetTransactionByReference(ctx context.Context, projectID uuid.UUID, referenceID string) (*paymentmodel.PaymentTransaction, error) {
	query := `
		SELECT id, project_id, gateway_id, gateway, operation,
		       reference_id, transaction_id, order_id,
		       amount, currency, phone, description,
		       status, error_code, error_message, raw_response, created_at
		FROM payment_transactions
		WHERE project_id = $1 AND reference_id = $2
		ORDER BY created_at DESC LIMIT 1`

	row := r.db.QueryRowContext(ctx, query, projectID, referenceID)
	t, err := scanTransaction(row)
	if err == sql.ErrNoRows {
		return nil, paymenterrors.ErrTransactionNotFound
	}
	return t, err
}

func (r *postgresPaymentRepository) GetTransactionByWaafiID(ctx context.Context, projectID uuid.UUID, transactionID string) (*paymentmodel.PaymentTransaction, error) {
	query := `
		SELECT id, project_id, gateway_id, gateway, operation,
		       reference_id, transaction_id, order_id,
		       amount, currency, phone, description,
		       status, error_code, error_message, raw_response, created_at
		FROM payment_transactions
		WHERE project_id = $1 AND transaction_id = $2
		ORDER BY created_at DESC LIMIT 1`

	row := r.db.QueryRowContext(ctx, query, projectID, transactionID)
	t, err := scanTransaction(row)
	if err == sql.ErrNoRows {
		return nil, paymenterrors.ErrTransactionNotFound
	}
	return t, err
}

func (r *postgresPaymentRepository) ListTransactions(ctx context.Context, projectID uuid.UUID, operation, status string, limit, offset int) ([]*paymentmodel.PaymentTransaction, int, error) {
	args := []interface{}{projectID}
	where := "project_id = $1"
	idx := 2

	if operation != "" {
		where += fmt.Sprintf(" AND operation = $%d", idx)
		args = append(args, operation)
		idx++
	}
	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, status)
		idx++
	}

	var total int
	if err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM payment_transactions WHERE %s", where),
		args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("payment: count transactions: %w", err)
	}

	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, project_id, gateway_id, gateway, operation,
		       reference_id, transaction_id, order_id,
		       amount, currency, phone, description,
		       status, error_code, error_message, raw_response, created_at
		FROM payment_transactions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, where, idx, idx+1),
		args...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("payment: list transactions: %w", err)
	}
	defer rows.Close()

	var out []*paymentmodel.PaymentTransaction
	for rows.Next() {
		t, err := scanTransactionRow(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

func scanTransaction(row *sql.Row) (*paymentmodel.PaymentTransaction, error) {
	t := &paymentmodel.PaymentTransaction{}
	var raw jsonMap
	err := row.Scan(
		&t.ID, &t.ProjectID, &t.GatewayID, &t.Gateway, &t.Operation,
		&t.ReferenceID, &t.TransactionID, &t.OrderID,
		&t.Amount, &t.Currency, &t.Phone, &t.Description,
		&t.Status, &t.ErrorCode, &t.ErrorMessage, &raw, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.RawResponse = raw
	return t, nil
}

func scanTransactionRow(rows *sql.Rows) (*paymentmodel.PaymentTransaction, error) {
	t := &paymentmodel.PaymentTransaction{}
	var raw jsonMap
	err := rows.Scan(
		&t.ID, &t.ProjectID, &t.GatewayID, &t.Gateway, &t.Operation,
		&t.ReferenceID, &t.TransactionID, &t.OrderID,
		&t.Amount, &t.Currency, &t.Phone, &t.Description,
		&t.Status, &t.ErrorCode, &t.ErrorMessage, &raw, &t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("payment: scan transaction: %w", err)
	}
	t.RawResponse = raw
	return t, nil
}

// ── Payment logs ──────────────────────────────────────────────────────────────

func (r *postgresPaymentRepository) CreateLog(ctx context.Context, l *paymentmodel.PaymentLog) (*paymentmodel.PaymentLog, error) {
	reqData, err := marshalJSON(l.RequestData)
	if err != nil {
		return nil, fmt.Errorf("payment: marshal request_data: %w", err)
	}
	respData, err := marshalJSON(l.ResponseData)
	if err != nil {
		return nil, fmt.Errorf("payment: marshal response_data: %w", err)
	}

	query := `
		INSERT INTO payment_logs (
			project_id, gateway, operation, status,
			request_data, response_data, duration_ms, error
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, project_id, gateway, operation, status,
		          request_data, response_data, duration_ms, error, created_at`

	row := r.db.QueryRowContext(ctx, query,
		l.ProjectID, l.Gateway, l.Operation, l.Status,
		reqData, respData, l.DurationMs, l.Error,
	)
	return scanPaymentLog(row)
}

func (r *postgresPaymentRepository) ListLogs(ctx context.Context, projectID uuid.UUID, operation, status string, limit, offset int) ([]*paymentmodel.PaymentLog, int, error) {
	args := []interface{}{projectID}
	where := "project_id = $1"
	idx := 2

	if operation != "" {
		where += fmt.Sprintf(" AND operation = $%d", idx)
		args = append(args, operation)
		idx++
	}
	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, status)
		idx++
	}

	var total int
	if err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM payment_logs WHERE %s", where),
		args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("payment: count logs: %w", err)
	}

	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, project_id, gateway, operation, status,
		       request_data, response_data, duration_ms, error, created_at
		FROM payment_logs
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, where, idx, idx+1),
		args...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("payment: list logs: %w", err)
	}
	defer rows.Close()

	var out []*paymentmodel.PaymentLog
	for rows.Next() {
		l, err := scanPaymentLogRow(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, l)
	}
	return out, total, rows.Err()
}

func scanPaymentLog(row *sql.Row) (*paymentmodel.PaymentLog, error) {
	l := &paymentmodel.PaymentLog{}
	var req, resp jsonMap
	err := row.Scan(
		&l.ID, &l.ProjectID, &l.Gateway, &l.Operation, &l.Status,
		&req, &resp, &l.DurationMs, &l.Error, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	l.RequestData = req
	l.ResponseData = resp
	return l, nil
}

func scanPaymentLogRow(rows *sql.Rows) (*paymentmodel.PaymentLog, error) {
	l := &paymentmodel.PaymentLog{}
	var req, resp jsonMap
	err := rows.Scan(
		&l.ID, &l.ProjectID, &l.Gateway, &l.Operation, &l.Status,
		&req, &resp, &l.DurationMs, &l.Error, &l.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("payment: scan payment log: %w", err)
	}
	l.RequestData = req
	l.ResponseData = resp
	return l, nil
}

// ── Analytics ─────────────────────────────────────────────────────────────────

func (r *postgresPaymentRepository) GetAnalytics(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentAnalytics, error) {
	a := &paymentmodel.PaymentAnalytics{}

	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*)                                                  AS total_transactions,
			COALESCE(SUM(CASE WHEN status = 'approved' THEN COALESCE(amount, 0) ELSE 0 END), 0) AS total_revenue,
			COUNT(*) FILTER (WHERE status = 'approved')               AS approved,
			COUNT(*) FILTER (WHERE status = 'declined')               AS declined,
			COUNT(*) FILTER (WHERE status = 'failed')                 AS failed,
			COUNT(*) FILTER (WHERE status = 'pending')                AS pending,
			COUNT(*) FILTER (WHERE status = 'cancelled')              AS cancelled,
			COUNT(*) FILTER (WHERE status = 'expired')                AS expired,
			COUNT(*) FILTER (WHERE status = 'timeout')                AS timeout,
			COUNT(*) FILTER (WHERE operation IN ('refund','hpp_refund'))  AS refunds,
			COUNT(*) FILTER (WHERE operation = 'reversal')            AS reversals
		FROM payment_transactions
		WHERE project_id = $1`, projectID,
	).Scan(
		&a.TotalTransactions,
		&a.TotalRevenue,
		&a.Approved,
		&a.Declined,
		&a.Failed,
		&a.Pending,
		&a.Cancelled,
		&a.Expired,
		&a.Timeout,
		&a.Refunds,
		&a.Reversals,
	)
	if err != nil {
		return nil, fmt.Errorf("payment: get analytics: %w", err)
	}
	return a, nil
}

