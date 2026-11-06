package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/model"
)

// AuditRepository writes and queries the immutable audit log.
type AuditRepository interface {
	// Log appends a single audit entry. Errors are non-fatal — never crash on audit failure.
	Log(ctx context.Context, entry *model.AuditLog) error
	// List returns paginated audit entries for a project, narrowed by filter.
	List(ctx context.Context, projectID uuid.UUID, filter model.AuditLogFilter, limit, offset int) ([]*model.AuditLog, int64, error)
}

// UsageRepository manages the daily aggregated usage table.
type UsageRepository interface {
	// Increment atomically increments one or more counters for today.
	Increment(ctx context.Context, projectID uuid.UUID, reads, writes, deletes, queries, bytes, errors, ms int64, actorType model.ActorType) error
	// GetRange returns daily usage rows for the given date range.
	GetRange(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]*model.UsageDaily, error)
	// GetToday returns the usage record for today (or zero values if none yet).
	GetToday(ctx context.Context, projectID uuid.UUID) (*model.UsageDaily, error)
}

// SettingsRepository manages per-project database settings.
type SettingsRepository interface {
	Get(ctx context.Context, projectID uuid.UUID) (*model.Settings, error)
	Upsert(ctx context.Context, s *model.Settings) (*model.Settings, error)
}

// ── Audit ─────────────────────────────────────────────────────────────────────

type auditRepository struct{ db *database.DB }

func NewAuditRepository(db *database.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Log(ctx context.Context, entry *model.AuditLog) error {
	metaJSON, _ := json.Marshal(entry.Metadata)
	entry.ID = uuid.New()
	entry.CreatedAt = time.Now().UTC()

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO db_audit_logs
		  (id, project_id, collection, document_id, operation, actor_id, actor_type,
		   sdk_name, ip, execution_ms, docs_affected, bytes_read, write_bytes, result,
		   error_code, error_message, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,
		entry.ID, entry.ProjectID, entry.Collection, entry.DocumentID,
		string(entry.Operation), entry.ActorID, string(entry.ActorType),
		entry.SDKName, entry.IP, entry.ExecutionMs, entry.DocsAffected, entry.BytesRead, entry.WriteBytes,
		string(entry.Result), entry.ErrorCode, entry.ErrorMessage, metaJSON, entry.CreatedAt,
	)
	return err
}

func (r *auditRepository) List(ctx context.Context, projectID uuid.UUID, filter model.AuditLogFilter, limit, offset int) ([]*model.AuditLog, int64, error) {
	if limit <= 0 {
		limit = 50
	}

	args := []interface{}{projectID}
	where := "project_id = $1"
	argIdx := 2

	if filter.Collection != "" {
		where += fmt.Sprintf(" AND collection = $%d", argIdx)
		args = append(args, filter.Collection)
		argIdx++
	}
	if filter.Operation != "" {
		where += fmt.Sprintf(" AND operation = $%d", argIdx)
		args = append(args, filter.Operation)
		argIdx++
	}
	if filter.DocumentID != "" {
		where += fmt.Sprintf(" AND document_id = $%d", argIdx)
		args = append(args, filter.DocumentID)
		argIdx++
	}
	if filter.ActorID != "" {
		where += fmt.Sprintf(" AND actor_id = $%d", argIdx)
		args = append(args, filter.ActorID)
		argIdx++
	}
	if filter.From != nil {
		where += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filter.From)
		argIdx++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filter.To)
		argIdx++
	}

	var total int64
	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM db_audit_logs WHERE %s", where), args...,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		fmt.Sprintf(`SELECT id, project_id, collection, document_id, operation, actor_id, actor_type,
		             sdk_name, ip, execution_ms, docs_affected, bytes_read, write_bytes, result,
		             error_code, error_message, metadata, created_at
		             FROM db_audit_logs WHERE %s ORDER BY created_at DESC LIMIT %d OFFSET %d`,
			where, limit, offset,
		),
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*model.AuditLog
	for rows.Next() {
		e, err := r.scanRow(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

func (r *auditRepository) scanRow(rows *sql.Rows) (*model.AuditLog, error) {
	e := &model.AuditLog{}
	var metaJSON []byte
	var docID, actorID, sdkName, ip, errCode, errMsg sql.NullString

	err := rows.Scan(
		&e.ID, &e.ProjectID, &e.Collection, &docID, &e.Operation,
		&actorID, &e.ActorType, &sdkName, &ip,
		&e.ExecutionMs, &e.DocsAffected, &e.BytesRead, &e.WriteBytes, &e.Result,
		&errCode, &errMsg, &metaJSON, &e.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("auditRepository.scanRow: %w", err)
	}
	if docID.Valid {
		e.DocumentID = &docID.String
	}
	if actorID.Valid {
		e.ActorID = &actorID.String
	}
	if sdkName.Valid {
		e.SDKName = &sdkName.String
	}
	if ip.Valid {
		e.IP = &ip.String
	}
	if errCode.Valid {
		e.ErrorCode = &errCode.String
	}
	if errMsg.Valid {
		e.ErrorMessage = &errMsg.String
	}
	if len(metaJSON) > 0 {
		_ = json.Unmarshal(metaJSON, &e.Metadata)
	}
	if e.Metadata == nil {
		e.Metadata = map[string]interface{}{}
	}
	return e, nil
}

// ── Usage ─────────────────────────────────────────────────────────────────────

type usageRepository struct{ db *database.DB }

func NewUsageRepository(db *database.DB) UsageRepository {
	return &usageRepository{db: db}
}

func (r *usageRepository) Increment(ctx context.Context, projectID uuid.UUID, reads, writes, deletes, queries, bytes, errs, ms int64, actorType model.ActorType) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	sdkDelta, restDelta := int64(0), int64(0)
	switch actorType {
	case model.ActorREST:
		restDelta = reads + writes + deletes + queries
	default:
		sdkDelta = reads + writes + deletes + queries
	}
	totalRequests := reads + writes + deletes + queries

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO db_usage_daily (id, project_id, date, reads, writes, deletes, queries, bandwidth_bytes, errors, requests, total_ms, sdk_requests, rest_requests)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (project_id, date) DO UPDATE SET
		  reads           = db_usage_daily.reads + EXCLUDED.reads,
		  writes          = db_usage_daily.writes + EXCLUDED.writes,
		  deletes         = db_usage_daily.deletes + EXCLUDED.deletes,
		  queries         = db_usage_daily.queries + EXCLUDED.queries,
		  bandwidth_bytes = db_usage_daily.bandwidth_bytes + EXCLUDED.bandwidth_bytes,
		  errors          = db_usage_daily.errors + EXCLUDED.errors,
		  requests        = db_usage_daily.requests + EXCLUDED.requests,
		  total_ms        = db_usage_daily.total_ms + EXCLUDED.total_ms,
		  sdk_requests    = db_usage_daily.sdk_requests + EXCLUDED.sdk_requests,
		  rest_requests   = db_usage_daily.rest_requests + EXCLUDED.rest_requests`,
		uuid.New(), projectID, today,
		reads, writes, deletes, queries, bytes, errs, totalRequests, ms,
		sdkDelta, restDelta,
	)
	return err
}

func (r *usageRepository) GetToday(ctx context.Context, projectID uuid.UUID) (*model.UsageDaily, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	rows, err := r.GetRange(ctx, projectID, today, today)
	if err != nil || len(rows) == 0 {
		return &model.UsageDaily{ProjectID: projectID, Date: today}, err
	}
	return rows[0], nil
}

func (r *usageRepository) GetRange(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]*model.UsageDaily, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, date, reads, writes, deletes, queries, bandwidth_bytes, storage_bytes, requests, errors, total_ms, sdk_requests, rest_requests
		FROM db_usage_daily
		WHERE project_id = $1 AND date >= $2 AND date <= $3
		ORDER BY date ASC`,
		projectID, from.Truncate(24*time.Hour), to.Truncate(24*time.Hour),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.UsageDaily
	for rows.Next() {
		u := &model.UsageDaily{}
		err := rows.Scan(
			&u.ID, &u.ProjectID, &u.Date,
			&u.Reads, &u.Writes, &u.Deletes, &u.Queries,
			&u.BandwidthBytes, &u.StorageBytes, &u.Requests,
			&u.Errors, &u.TotalMs, &u.SDKRequests, &u.RESTRequests,
		)
		if err != nil {
			return nil, fmt.Errorf("usageRepository.GetRange: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ── Settings ──────────────────────────────────────────────────────────────────

type settingsRepository struct{ db *database.DB }

func NewSettingsRepository(db *database.DB) SettingsRepository {
	return &settingsRepository{db: db}
}

func (r *settingsRepository) Get(ctx context.Context, projectID uuid.UUID) (*model.Settings, error) {
	s := &model.Settings{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, default_id_type, max_document_size_kb, max_collection_size,
		       audit_enabled, history_enabled, history_max_versions, realtime_enabled, offline_enabled,
		       created_at, updated_at
		FROM db_settings WHERE project_id = $1`,
		projectID,
	).Scan(
		&s.ID, &s.ProjectID, &s.DefaultIDType, &s.MaxDocumentSizeKB, &s.MaxCollectionSize,
		&s.AuditEnabled, &s.HistoryEnabled, &s.HistoryMaxVersions, &s.RealtimeEnabled, &s.OfflineEnabled,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			// Return defaults
			return &model.Settings{
				ProjectID:          projectID,
				DefaultIDType:      model.IDTypeUUID,
				MaxDocumentSizeKB:  1024,
				MaxCollectionSize:  0,
				AuditEnabled:       true,
				HistoryEnabled:     true,
				HistoryMaxVersions: 50,
				RealtimeEnabled:    false,
				OfflineEnabled:     false,
			}, nil
		}
		return nil, fmt.Errorf("settingsRepository.Get: %w", err)
	}
	return s, nil
}

func (r *settingsRepository) Upsert(ctx context.Context, s *model.Settings) (*model.Settings, error) {
	now := time.Now().UTC()
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO db_settings
		  (id, project_id, default_id_type, max_document_size_kb, max_collection_size,
		   audit_enabled, history_enabled, history_max_versions, realtime_enabled, offline_enabled,
		   created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (project_id) DO UPDATE SET
		  default_id_type        = EXCLUDED.default_id_type,
		  max_document_size_kb   = EXCLUDED.max_document_size_kb,
		  max_collection_size    = EXCLUDED.max_collection_size,
		  audit_enabled          = EXCLUDED.audit_enabled,
		  history_enabled        = EXCLUDED.history_enabled,
		  history_max_versions   = EXCLUDED.history_max_versions,
		  realtime_enabled       = EXCLUDED.realtime_enabled,
		  offline_enabled        = EXCLUDED.offline_enabled,
		  updated_at             = $12`,
		s.ID, s.ProjectID, string(s.DefaultIDType), s.MaxDocumentSizeKB, s.MaxCollectionSize,
		s.AuditEnabled, s.HistoryEnabled, s.HistoryMaxVersions, s.RealtimeEnabled, s.OfflineEnabled,
		now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("settingsRepository.Upsert: %w", err)
	}
	s.UpdatedAt = now
	return s, nil
}
