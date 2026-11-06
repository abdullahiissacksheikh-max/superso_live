// Package repository provides database access for the realtime module.
// Only persistent state (settings, usage, audit) is stored here.
// Active connections and subscriptions live in the engine.Hub.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/realtime/model"
)

// RealtimeRepository defines all database operations for the realtime module.
type RealtimeRepository interface {
	// Settings
	GetSettings(ctx context.Context, projectID uuid.UUID) (*model.RealtimeSettings, error)
	UpsertSettings(ctx context.Context, s *model.RealtimeSettings) (*model.RealtimeSettings, error)

	// Usage
	GetUsageToday(ctx context.Context, projectID uuid.UUID) (*model.RealtimeUsageDaily, error)
	GetUsageDays(ctx context.Context, projectID uuid.UUID, days int) ([]model.RealtimeUsageDaily, error)
	IncrementUsage(ctx context.Context, projectID uuid.UUID, field string, delta int64) error
	UpdatePeakConnections(ctx context.Context, projectID uuid.UUID, current int) error

	// Audit
	CreateAudit(ctx context.Context, a *model.RealtimeAudit) error
	ListAudit(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]model.RealtimeAudit, int64, error)

	// Stored channels (dashboard-created)
	CreateChannel(ctx context.Context, ch *model.RealtimeChannel) (*model.RealtimeChannel, error)
	ListStoredChannels(ctx context.Context, projectID uuid.UUID) ([]model.RealtimeChannel, error)
}

// postgresRealtimeRepository implements RealtimeRepository against PostgreSQL.
type postgresRealtimeRepository struct {
	db *database.DB
}

// NewRealtimeRepository returns a production PostgreSQL implementation.
func NewRealtimeRepository(db *database.DB) RealtimeRepository {
	return &postgresRealtimeRepository{db: db}
}

// ── Settings ──────────────────────────────────────────────────────────────────

func (r *postgresRealtimeRepository) GetSettings(ctx context.Context, projectID uuid.UUID) (*model.RealtimeSettings, error) {
	const q = `
		SELECT id, project_id, enabled, max_connections, max_channels,
		       max_subscribers_per_channel, heartbeat_interval_sec, connection_timeout_sec,
		       presence_enabled, broadcast_enabled, offline_queue_enabled, offline_queue_ttl_sec,
		       max_message_size_kb, rate_limit_per_sec, reconnect_enabled, reconnect_max_attempts,
		       reconnect_interval_sec, audit_enabled, created_at, updated_at
		FROM rt_settings
		WHERE project_id = $1`

	s := &model.RealtimeSettings{}
	err := r.db.QueryRowContext(ctx, q, projectID).Scan(
		&s.ID, &s.ProjectID, &s.Enabled, &s.MaxConnections, &s.MaxChannels,
		&s.MaxSubscribersPerChannel, &s.HeartbeatIntervalSec, &s.ConnectionTimeoutSec,
		&s.PresenceEnabled, &s.BroadcastEnabled, &s.OfflineQueueEnabled, &s.OfflineQueueTTLSec,
		&s.MaxMessageSizeKB, &s.RateLimitPerSec, &s.ReconnectEnabled, &s.ReconnectMaxAttempts,
		&s.ReconnectIntervalSec, &s.AuditEnabled, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("rt get settings: %w", err)
	}
	return s, nil
}

func (r *postgresRealtimeRepository) UpsertSettings(ctx context.Context, s *model.RealtimeSettings) (*model.RealtimeSettings, error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	now := time.Now().UTC()
	s.UpdatedAt = now

	const q = `
		INSERT INTO rt_settings (
			id, project_id, enabled, max_connections, max_channels,
			max_subscribers_per_channel, heartbeat_interval_sec, connection_timeout_sec,
			presence_enabled, broadcast_enabled, offline_queue_enabled, offline_queue_ttl_sec,
			max_message_size_kb, rate_limit_per_sec, reconnect_enabled, reconnect_max_attempts,
			reconnect_interval_sec, audit_enabled, created_at, updated_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20
		)
		ON CONFLICT (project_id) DO UPDATE SET
			enabled                    = EXCLUDED.enabled,
			max_connections            = EXCLUDED.max_connections,
			max_channels               = EXCLUDED.max_channels,
			max_subscribers_per_channel= EXCLUDED.max_subscribers_per_channel,
			heartbeat_interval_sec     = EXCLUDED.heartbeat_interval_sec,
			connection_timeout_sec     = EXCLUDED.connection_timeout_sec,
			presence_enabled           = EXCLUDED.presence_enabled,
			broadcast_enabled          = EXCLUDED.broadcast_enabled,
			offline_queue_enabled      = EXCLUDED.offline_queue_enabled,
			offline_queue_ttl_sec      = EXCLUDED.offline_queue_ttl_sec,
			max_message_size_kb        = EXCLUDED.max_message_size_kb,
			rate_limit_per_sec         = EXCLUDED.rate_limit_per_sec,
			reconnect_enabled          = EXCLUDED.reconnect_enabled,
			reconnect_max_attempts     = EXCLUDED.reconnect_max_attempts,
			reconnect_interval_sec     = EXCLUDED.reconnect_interval_sec,
			audit_enabled              = EXCLUDED.audit_enabled,
			updated_at                 = EXCLUDED.updated_at
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, q,
		s.ID, s.ProjectID, s.Enabled, s.MaxConnections, s.MaxChannels,
		s.MaxSubscribersPerChannel, s.HeartbeatIntervalSec, s.ConnectionTimeoutSec,
		s.PresenceEnabled, s.BroadcastEnabled, s.OfflineQueueEnabled, s.OfflineQueueTTLSec,
		s.MaxMessageSizeKB, s.RateLimitPerSec, s.ReconnectEnabled, s.ReconnectMaxAttempts,
		s.ReconnectIntervalSec, s.AuditEnabled, now, now,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("rt upsert settings: %w", err)
	}
	return s, nil
}

// ── Usage ─────────────────────────────────────────────────────────────────────

func (r *postgresRealtimeRepository) GetUsageToday(ctx context.Context, projectID uuid.UUID) (*model.RealtimeUsageDaily, error) {
	const q = `
		SELECT id, project_id, date, total_connections, peak_connections,
		       total_messages, total_broadcasts, total_subscriptions,
		       total_bandwidth_bytes, total_reconnects, total_errors, updated_at
		FROM rt_usage_daily
		WHERE project_id = $1 AND date = CURRENT_DATE`

	u := &model.RealtimeUsageDaily{}
	err := r.db.QueryRowContext(ctx, q, projectID).Scan(
		&u.ID, &u.ProjectID, &u.Date, &u.TotalConnections, &u.PeakConnections,
		&u.TotalMessages, &u.TotalBroadcasts, &u.TotalSubscriptions,
		&u.TotalBandwidthBytes, &u.TotalReconnects, &u.TotalErrors, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return &model.RealtimeUsageDaily{ProjectID: projectID, Date: time.Now().UTC()}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("rt get usage today: %w", err)
	}
	return u, nil
}

func (r *postgresRealtimeRepository) GetUsageDays(ctx context.Context, projectID uuid.UUID, days int) ([]model.RealtimeUsageDaily, error) {
	if days <= 0 || days > 90 {
		days = 30
	}
	const q = `
		SELECT id, project_id, date, total_connections, peak_connections,
		       total_messages, total_broadcasts, total_subscriptions,
		       total_bandwidth_bytes, total_reconnects, total_errors, updated_at
		FROM rt_usage_daily
		WHERE project_id = $1 AND date >= CURRENT_DATE - ($2::int - 1)
		ORDER BY date DESC`

	rows, err := r.db.QueryContext(ctx, q, projectID, days)
	if err != nil {
		return nil, fmt.Errorf("rt get usage days: %w", err)
	}
	defer rows.Close()

	var out []model.RealtimeUsageDaily
	for rows.Next() {
		u := model.RealtimeUsageDaily{}
		if err := rows.Scan(
			&u.ID, &u.ProjectID, &u.Date, &u.TotalConnections, &u.PeakConnections,
			&u.TotalMessages, &u.TotalBroadcasts, &u.TotalSubscriptions,
			&u.TotalBandwidthBytes, &u.TotalReconnects, &u.TotalErrors, &u.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("rt scan usage row: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// IncrementUsage atomically increments a usage counter for today.
// field must be one of the columns in rt_usage_daily (e.g. "total_messages").
func (r *postgresRealtimeRepository) IncrementUsage(ctx context.Context, projectID uuid.UUID, field string, delta int64) error {
	// Allowlist to prevent SQL injection.
	allowed := map[string]bool{
		"total_connections": true, "total_messages": true, "total_broadcasts": true,
		"total_subscriptions": true, "total_bandwidth_bytes": true,
		"total_reconnects": true, "total_errors": true,
	}
	if !allowed[field] {
		return fmt.Errorf("rt increment usage: unknown field %q", field)
	}

	q := fmt.Sprintf(`
		INSERT INTO rt_usage_daily (id, project_id, date, %s, updated_at)
		VALUES (gen_random_uuid(), $1, CURRENT_DATE, $2, NOW())
		ON CONFLICT (project_id, date) DO UPDATE
		SET %s = rt_usage_daily.%s + EXCLUDED.%s, updated_at = NOW()`,
		field, field, field, field)

	_, err := r.db.ExecContext(ctx, q, projectID, delta)
	if err != nil {
		return fmt.Errorf("rt increment usage: %w", err)
	}
	return nil
}

// UpdatePeakConnections bumps peak_connections if current exceeds the stored value.
func (r *postgresRealtimeRepository) UpdatePeakConnections(ctx context.Context, projectID uuid.UUID, current int) error {
	const q = `
		INSERT INTO rt_usage_daily (id, project_id, date, peak_connections, updated_at)
		VALUES (gen_random_uuid(), $1, CURRENT_DATE, $2, NOW())
		ON CONFLICT (project_id, date) DO UPDATE
		SET peak_connections = GREATEST(rt_usage_daily.peak_connections, EXCLUDED.peak_connections),
		    updated_at = NOW()`

	_, err := r.db.ExecContext(ctx, q, projectID, current)
	if err != nil {
		return fmt.Errorf("rt update peak connections: %w", err)
	}
	return nil
}

// ── Audit ─────────────────────────────────────────────────────────────────────

func (r *postgresRealtimeRepository) CreateAudit(ctx context.Context, a *model.RealtimeAudit) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	a.CreatedAt = time.Now().UTC()

	meta, _ := json.Marshal(a.Metadata)
	if meta == nil {
		meta = []byte("{}")
	}

	const q = `
		INSERT INTO rt_audit
		  (id, project_id, event_type, actor_id, actor_type, channel,
		   ip_address, user_agent, result, message, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`

	_, err := r.db.ExecContext(ctx, q,
		a.ID, a.ProjectID, a.EventType, a.ActorID, a.ActorType, a.Channel,
		a.IPAddress, a.UserAgent, a.Result, a.Message, meta, a.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("rt create audit: %w", err)
	}
	return nil
}

func (r *postgresRealtimeRepository) ListAudit(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]model.RealtimeAudit, int64, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	const countQ = `SELECT COUNT(*) FROM rt_audit WHERE project_id = $1`
	var total int64
	if err := r.db.QueryRowContext(ctx, countQ, projectID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("rt count audit: %w", err)
	}

	const q = `
		SELECT id, project_id, event_type, actor_id, actor_type, channel,
		       ip_address, user_agent, result, message, metadata, created_at
		FROM rt_audit
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, q, projectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("rt list audit: %w", err)
	}
	defer rows.Close()

	var out []model.RealtimeAudit
	for rows.Next() {
		a := model.RealtimeAudit{}
		var meta []byte
		if err := rows.Scan(
			&a.ID, &a.ProjectID, &a.EventType, &a.ActorID, &a.ActorType, &a.Channel,
			&a.IPAddress, &a.UserAgent, &a.Result, &a.Message, &meta, &a.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("rt scan audit row: %w", err)
		}
		if len(meta) > 0 {
			_ = json.Unmarshal(meta, &a.Metadata)
		}
		if a.Metadata == nil {
			a.Metadata = map[string]interface{}{}
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

// ── Stored channels (dashboard-created) ──────────────────────────────────────

func (r *postgresRealtimeRepository) CreateChannel(ctx context.Context, ch *model.RealtimeChannel) (*model.RealtimeChannel, error) {
	if ch.ID == uuid.Nil {
		ch.ID = uuid.New()
	}
	ch.CreatedAt = time.Now().UTC()
	const q = `
		INSERT INTO rt_channels (id, project_id, name, description, visibility, persistence, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (project_id, name) DO UPDATE
			SET description = EXCLUDED.description,
			    visibility   = EXCLUDED.visibility,
			    persistence  = EXCLUDED.persistence
		RETURNING id, project_id, name, description, visibility, persistence, created_at`
	err := r.db.QueryRowContext(ctx, q,
		ch.ID, ch.ProjectID, ch.Name, ch.Description, ch.Visibility, ch.Persistence, ch.CreatedAt,
	).Scan(&ch.ID, &ch.ProjectID, &ch.Name, &ch.Description, &ch.Visibility, &ch.Persistence, &ch.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("rt create channel: %w", err)
	}
	return ch, nil
}

func (r *postgresRealtimeRepository) ListStoredChannels(ctx context.Context, projectID uuid.UUID) ([]model.RealtimeChannel, error) {
	const q = `
		SELECT id, project_id, name, description, visibility, persistence, created_at
		FROM rt_channels
		WHERE project_id = $1
		ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("rt list stored channels: %w", err)
	}
	defer rows.Close()
	var out []model.RealtimeChannel
	for rows.Next() {
		var ch model.RealtimeChannel
		if err := rows.Scan(
			&ch.ID, &ch.ProjectID, &ch.Name, &ch.Description,
			&ch.Visibility, &ch.Persistence, &ch.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("rt scan channel: %w", err)
		}
		out = append(out, ch)
	}
	return out, rows.Err()
}
