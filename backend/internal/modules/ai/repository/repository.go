// Package airepository implements the persistence layer for the AI Gateway module.
package airepository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	aidto "superso.io/core/internal/modules/ai/dto"
	aimodel "superso.io/core/internal/modules/ai/model"
)

// AIRepository defines all persistence operations for the AI Gateway module.
type AIRepository interface {
	// Providers
	UpsertProvider(ctx context.Context, p *aimodel.AIProvider) error
	GetProvider(ctx context.Context, projectID uuid.UUID, providerName string) (*aimodel.AIProvider, bool, error)
	GetProviderWithKey(ctx context.Context, projectID uuid.UUID, providerName string) (*aimodel.AIProvider, bool, error)
	ListProviders(ctx context.Context, projectID uuid.UUID) ([]*aimodel.AIProvider, error)
	UpdateProviderStatus(ctx context.Context, projectID uuid.UUID, providerName string, enabled bool) error
	UpdateProviderHealth(ctx context.Context, projectID uuid.UUID, providerName string, healthy bool, latencyMs int, version string) error
	DeleteProvider(ctx context.Context, projectID uuid.UUID, providerName string) error

	// Usage limits
	UpsertLimits(ctx context.Context, projectID uuid.UUID, lim *aimodel.AIUsageLimits) error
	GetLimits(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageLimits, bool, error)

	// Usage logs
	InsertUsageLog(ctx context.Context, log *aimodel.AIUsageLog) error
	ListUsageLogs(ctx context.Context, projectID uuid.UUID, f aidto.UsageLogFilter) ([]*aimodel.AIUsageLog, int, error)

	// Analytics
	GetAnalytics(ctx context.Context, projectID uuid.UUID, since time.Time) (*aimodel.AIAnalytics, error)
	GetUsageSummary(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageSummary, error)

	// Limit enforcement
	CountTokensSince(ctx context.Context, projectID uuid.UUID, since time.Time) (int64, error)
	CountRequestsSince(ctx context.Context, projectID uuid.UUID, since time.Time) (int64, error)
}

// ── Implementation ────────────────────────────────────────────────────────────

type aiRepo struct {
	db *database.DB
}

// New creates an AIRepository backed by the shared database connection.
func New(db *database.DB) AIRepository {
	return &aiRepo{db: db}
}

// ── Provider CRUD ─────────────────────────────────────────────────────────────

func (r *aiRepo) UpsertProvider(ctx context.Context, p *aimodel.AIProvider) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ai_providers (
			id, project_id, provider_name, enabled,
			api_key_encrypted, base_url, org_id, project_field,
			default_model, temperature, max_tokens, timeout_seconds,
			retry_count, streaming_enabled, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12,
			$13, $14, now(), now()
		)
		ON CONFLICT (project_id, provider_name) DO UPDATE SET
			enabled           = EXCLUDED.enabled,
			api_key_encrypted = CASE WHEN EXCLUDED.api_key_encrypted = '' THEN ai_providers.api_key_encrypted ELSE EXCLUDED.api_key_encrypted END,
			base_url          = EXCLUDED.base_url,
			org_id            = EXCLUDED.org_id,
			project_field     = EXCLUDED.project_field,
			default_model     = EXCLUDED.default_model,
			temperature       = EXCLUDED.temperature,
			max_tokens        = EXCLUDED.max_tokens,
			timeout_seconds   = EXCLUDED.timeout_seconds,
			retry_count       = EXCLUDED.retry_count,
			streaming_enabled = EXCLUDED.streaming_enabled,
			updated_at        = now()
	`,
		p.ID, p.ProjectID, p.ProviderName, p.Enabled,
		p.APIKeyEncrypted, p.BaseURL, p.OrgID, p.ProjectField,
		p.DefaultModel, p.Temperature, p.MaxTokens, p.TimeoutSeconds,
		p.RetryCount, p.StreamingEnabled,
	)
	return err
}

func (r *aiRepo) GetProvider(ctx context.Context, projectID uuid.UUID, providerName string) (*aimodel.AIProvider, bool, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, provider_name, enabled,
		       api_key_encrypted, base_url, org_id, project_field,
		       default_model, temperature, max_tokens, timeout_seconds,
		       retry_count, streaming_enabled,
		       health_status, last_success, last_failure, last_latency_ms, provider_version,
		       created_at, updated_at
		FROM ai_providers
		WHERE project_id = $1 AND provider_name = $2
	`, projectID, providerName)
	p, err := scanProvider(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return p, true, nil
}

func (r *aiRepo) ListProviders(ctx context.Context, projectID uuid.UUID) ([]*aimodel.AIProvider, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, provider_name, enabled,
		       api_key_encrypted, base_url, org_id, project_field,
		       default_model, temperature, max_tokens, timeout_seconds,
		       retry_count, streaming_enabled,
		       health_status, last_success, last_failure, last_latency_ms, provider_version,
		       created_at, updated_at
		FROM ai_providers
		WHERE project_id = $1
		ORDER BY provider_name
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*aimodel.AIProvider
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *aiRepo) UpdateProviderStatus(ctx context.Context, projectID uuid.UUID, providerName string, enabled bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE ai_providers SET enabled = $1, updated_at = now() WHERE project_id = $2 AND provider_name = $3`,
		enabled, projectID, providerName,
	)
	return err
}

func (r *aiRepo) UpdateProviderHealth(ctx context.Context, projectID uuid.UUID, providerName string, healthy bool, latencyMs int, version string) error {
	status := aimodel.HealthUnhealthy
	if healthy {
		status = aimodel.HealthHealthy
	}
	now := time.Now()
	if healthy {
		_, err := r.db.ExecContext(ctx, `
			UPDATE ai_providers
			SET health_status = $1, last_success = $2, last_latency_ms = $3, provider_version = $4, updated_at = now()
			WHERE project_id = $5 AND provider_name = $6
		`, status, now, latencyMs, version, projectID, providerName)
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE ai_providers
		SET health_status = $1, last_failure = $2, last_latency_ms = $3, updated_at = now()
		WHERE project_id = $4 AND provider_name = $5
	`, status, now, latencyMs, projectID, providerName)
	return err
}

func (r *aiRepo) DeleteProvider(ctx context.Context, projectID uuid.UUID, providerName string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM ai_providers WHERE project_id = $1 AND provider_name = $2`,
		projectID, providerName,
	)
	return err
}

// ── Usage limits ──────────────────────────────────────────────────────────────

func (r *aiRepo) UpsertLimits(ctx context.Context, projectID uuid.UUID, lim *aimodel.AIUsageLimits) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ai_usage_limits (
			id, project_id,
			daily_token_limit, weekly_token_limit, monthly_token_limit,
			request_limit, streaming_limit, image_limit, audio_limit, embedding_limit,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now(), now())
		ON CONFLICT (project_id) DO UPDATE SET
			daily_token_limit   = EXCLUDED.daily_token_limit,
			weekly_token_limit  = EXCLUDED.weekly_token_limit,
			monthly_token_limit = EXCLUDED.monthly_token_limit,
			request_limit       = EXCLUDED.request_limit,
			streaming_limit     = EXCLUDED.streaming_limit,
			image_limit         = EXCLUDED.image_limit,
			audio_limit         = EXCLUDED.audio_limit,
			embedding_limit     = EXCLUDED.embedding_limit,
			updated_at          = now()
	`,
		lim.ID, projectID,
		lim.DailyTokenLimit, lim.WeeklyTokenLimit, lim.MonthlyTokenLimit,
		lim.RequestLimit, lim.StreamingLimit, lim.ImageLimit, lim.AudioLimit, lim.EmbeddingLimit,
	)
	return err
}

func (r *aiRepo) GetLimits(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageLimits, bool, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id,
		       daily_token_limit, weekly_token_limit, monthly_token_limit,
		       request_limit, streaming_limit, image_limit, audio_limit, embedding_limit,
		       created_at, updated_at
		FROM ai_usage_limits
		WHERE project_id = $1
	`, projectID)
	var lim aimodel.AIUsageLimits
	err := row.Scan(
		&lim.ID, &lim.ProjectID,
		&lim.DailyTokenLimit, &lim.WeeklyTokenLimit, &lim.MonthlyTokenLimit,
		&lim.RequestLimit, &lim.StreamingLimit, &lim.ImageLimit, &lim.AudioLimit, &lim.EmbeddingLimit,
		&lim.CreatedAt, &lim.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &lim, true, nil
}

// ── Usage logs ────────────────────────────────────────────────────────────────

func (r *aiRepo) InsertUsageLog(ctx context.Context, log *aimodel.AIUsageLog) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ai_usage_logs (
			id, project_id, provider, model,
			tokens_in, tokens_out, total_tokens, cost_usd,
			latency_ms, success, error_message,
			user_id, ip_address, app_version, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, now())
	`,
		log.ID, log.ProjectID, log.Provider, log.Model,
		log.TokensIn, log.TokensOut, log.TotalTokens, log.CostUSD,
		log.LatencyMs, log.Success, log.ErrorMessage,
		log.UserID, log.IPAddress, log.AppVersion,
	)
	return err
}

func (r *aiRepo) ListUsageLogs(ctx context.Context, projectID uuid.UUID, f aidto.UsageLogFilter) ([]*aimodel.AIUsageLog, int, error) {
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	args := []interface{}{projectID}
	where := "WHERE project_id = $1"
	n := 2
	if f.Provider != "" {
		where += fmt.Sprintf(" AND provider = $%d", n)
		args = append(args, f.Provider)
		n++
	}
	if f.Model != "" {
		where += fmt.Sprintf(" AND model = $%d", n)
		args = append(args, f.Model)
		n++
	}
	if f.Success != nil {
		where += fmt.Sprintf(" AND success = $%d", n)
		args = append(args, *f.Success)
		n++
	}

	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ai_usage_logs "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, project_id, provider, model,
		       tokens_in, tokens_out, total_tokens, cost_usd,
		       latency_ms, success, error_message,
		       user_id, ip_address, app_version, created_at
		FROM ai_usage_logs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, n, n+1)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*aimodel.AIUsageLog
	for rows.Next() {
		var l aimodel.AIUsageLog
		if err := rows.Scan(
			&l.ID, &l.ProjectID, &l.Provider, &l.Model,
			&l.TokensIn, &l.TokensOut, &l.TotalTokens, &l.CostUSD,
			&l.LatencyMs, &l.Success, &l.ErrorMessage,
			&l.UserID, &l.IPAddress, &l.AppVersion, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, &l)
	}
	return out, total, rows.Err()
}

// ── Analytics ─────────────────────────────────────────────────────────────────

func (r *aiRepo) GetAnalytics(ctx context.Context, projectID uuid.UUID, since time.Time) (*aimodel.AIAnalytics, error) {
	a := &aimodel.AIAnalytics{}

	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*)                                                  AS total,
			COUNT(*) FILTER (WHERE success = true)                    AS success_count,
			COUNT(*) FILTER (WHERE success = false)                   AS failed_count,
			COALESCE(SUM(tokens_in), 0)                               AS tok_in,
			COALESCE(SUM(tokens_out), 0)                              AS tok_out,
			COALESCE(SUM(total_tokens), 0)                            AS total_tok,
			COALESCE(SUM(cost_usd), 0)                                AS total_cost,
			COALESCE(AVG(latency_ms) FILTER (WHERE success = true), 0) AS avg_lat
		FROM ai_usage_logs
		WHERE project_id = $1 AND created_at >= $2
	`, projectID, since).Scan(
		&a.TotalRequests, &a.SuccessRequests, &a.FailedRequests,
		&a.TotalTokensIn, &a.TotalTokensOut, &a.TotalTokens,
		&a.TotalCostUSD, &a.AvgLatencyMs,
	)
	if err != nil {
		return nil, err
	}
	if a.TotalRequests > 0 {
		a.SuccessRate = float64(a.SuccessRequests) / float64(a.TotalRequests) * 100
	}

	pRows, err := r.db.QueryContext(ctx, `
		SELECT provider, COUNT(*), COALESCE(SUM(total_tokens),0), COALESCE(SUM(cost_usd),0),
		       COALESCE(AVG(latency_ms) FILTER (WHERE success=true), 0)
		FROM ai_usage_logs
		WHERE project_id = $1 AND created_at >= $2
		GROUP BY provider ORDER BY COUNT(*) DESC
	`, projectID, since)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()
	for pRows.Next() {
		var ps aimodel.ProviderStats
		if err := pRows.Scan(&ps.Provider, &ps.Requests, &ps.TotalTokens, &ps.CostUSD, &ps.AvgLatencyMs); err != nil {
			return nil, err
		}
		a.ByProvider = append(a.ByProvider, ps)
	}
	if err := pRows.Err(); err != nil {
		return nil, err
	}

	mRows, err := r.db.QueryContext(ctx, `
		SELECT model, provider, COUNT(*), COALESCE(SUM(total_tokens),0), COALESCE(SUM(cost_usd),0)
		FROM ai_usage_logs
		WHERE project_id = $1 AND created_at >= $2
		GROUP BY model, provider ORDER BY COUNT(*) DESC LIMIT 20
	`, projectID, since)
	if err != nil {
		return nil, err
	}
	defer mRows.Close()
	for mRows.Next() {
		var ms aimodel.ModelStats
		if err := mRows.Scan(&ms.Model, &ms.Provider, &ms.Requests, &ms.TotalTokens, &ms.CostUSD); err != nil {
			return nil, err
		}
		a.ByModel = append(a.ByModel, ms)
	}
	return a, mRows.Err()
}

func (r *aiRepo) GetUsageSummary(ctx context.Context, projectID uuid.UUID) (*aimodel.AIUsageSummary, error) {
	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := dayStart.AddDate(0, 0, -int(now.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	type row struct{ tokens, requests int64 }
	scan := func(since time.Time) (row, error) {
		var rw row
		err := r.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(total_tokens), 0), COUNT(*)
			FROM ai_usage_logs WHERE project_id = $1 AND created_at >= $2
		`, projectID, since).Scan(&rw.tokens, &rw.requests)
		return rw, err
	}

	daily, err := scan(dayStart)
	if err != nil {
		return nil, err
	}
	weekly, err := scan(weekStart)
	if err != nil {
		return nil, err
	}
	monthly, err := scan(monthStart)
	if err != nil {
		return nil, err
	}

	return &aimodel.AIUsageSummary{
		Daily:   aimodel.PeriodUsage{Tokens: daily.tokens, Requests: daily.requests},
		Weekly:  aimodel.PeriodUsage{Tokens: weekly.tokens, Requests: weekly.requests},
		Monthly: aimodel.PeriodUsage{Tokens: monthly.tokens, Requests: monthly.requests},
	}, nil
}

func (r *aiRepo) CountTokensSince(ctx context.Context, projectID uuid.UUID, since time.Time) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(total_tokens), 0) FROM ai_usage_logs WHERE project_id = $1 AND created_at >= $2`,
		projectID, since,
	).Scan(&n)
	return n, err
}

func (r *aiRepo) CountRequestsSince(ctx context.Context, projectID uuid.UUID, since time.Time) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM ai_usage_logs WHERE project_id = $1 AND created_at >= $2`,
		projectID, since,
	).Scan(&n)
	return n, err
}

// ── Helpers ───────────────────────────────────────────────────────────────────

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanProvider(row scanner) (*aimodel.AIProvider, error) {
	var p aimodel.AIProvider
	err := row.Scan(
		&p.ID, &p.ProjectID, &p.ProviderName, &p.Enabled,
		&p.APIKeyEncrypted, &p.BaseURL, &p.OrgID, &p.ProjectField,
		&p.DefaultModel, &p.Temperature, &p.MaxTokens, &p.TimeoutSeconds,
		&p.RetryCount, &p.StreamingEnabled,
		&p.HealthStatus, &p.LastSuccess, &p.LastFailure, &p.LastLatencyMs, &p.ProviderVersion,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.HasAPIKey = p.APIKeyEncrypted != ""
	// Clear encrypted key — never leak it through the model
	p.APIKeyEncrypted = ""
	return &p, nil
}

// scanProviderWithKey is like scanProvider but preserves the encrypted key for internal use.
func scanProviderWithKey(row scanner) (*aimodel.AIProvider, error) {
	var p aimodel.AIProvider
	err := row.Scan(
		&p.ID, &p.ProjectID, &p.ProviderName, &p.Enabled,
		&p.APIKeyEncrypted, &p.BaseURL, &p.OrgID, &p.ProjectField,
		&p.DefaultModel, &p.Temperature, &p.MaxTokens, &p.TimeoutSeconds,
		&p.RetryCount, &p.StreamingEnabled,
		&p.HealthStatus, &p.LastSuccess, &p.LastFailure, &p.LastLatencyMs, &p.ProviderVersion,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.HasAPIKey = p.APIKeyEncrypted != ""
	return &p, nil
}

// GetProviderWithKey retrieves the provider row including the encrypted key (for service use only).
func (r *aiRepo) GetProviderWithKey(ctx context.Context, projectID uuid.UUID, providerName string) (*aimodel.AIProvider, bool, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, provider_name, enabled,
		       api_key_encrypted, base_url, org_id, project_field,
		       default_model, temperature, max_tokens, timeout_seconds,
		       retry_count, streaming_enabled,
		       health_status, last_success, last_failure, last_latency_ms, provider_version,
		       created_at, updated_at
		FROM ai_providers
		WHERE project_id = $1 AND provider_name = $2
	`, projectID, providerName)
	p, err := scanProviderWithKey(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return p, true, nil
}
