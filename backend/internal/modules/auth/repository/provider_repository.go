package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
)

// ProviderRepository defines persistence operations for auth provider configs.
type ProviderRepository interface {
	// Upsert creates or fully replaces a provider config for a project.
	Upsert(ctx context.Context, cfg *model.AuthProviderConfig) (*model.AuthProviderConfig, error)
	// UpsertGuarded serializes project provider writes and requires explicit
	// confirmation before removing the final enabled login method.
	UpsertGuarded(ctx context.Context, cfg *model.AuthProviderConfig, confirmLockout bool) (*model.AuthProviderConfig, error)
	// FindByProvider returns the config for a specific provider in a project.
	// Returns ErrProviderNotFound if no row exists yet.
	FindByProvider(ctx context.Context, projectID uuid.UUID, provider model.ProviderType) (*model.AuthProviderConfig, error)
	// FindAllByProject returns all provider configs for a project.
	FindAllByProject(ctx context.Context, projectID uuid.UUID) ([]*model.AuthProviderConfig, error)
}

type providerRepository struct {
	db *database.DB
}

// NewProviderRepository constructs a PostgreSQL-backed ProviderRepository.
func NewProviderRepository(db *database.DB) ProviderRepository {
	return &providerRepository{db: db}
}

// scanProvider reads a single row into an AuthProviderConfig.
func scanProvider(row interface{ Scan(...interface{}) error }) (*model.AuthProviderConfig, error) {
	p := &model.AuthProviderConfig{}
	var configJSON []byte
	var integrationID sql.NullString
	err := row.Scan(
		&p.ID, &p.ProjectID, &p.Provider,
		&p.IsEnabled, &configJSON, &integrationID,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(configJSON) > 0 {
		_ = json.Unmarshal(configJSON, &p.Config)
	}
	if p.Config == nil {
		p.Config = model.ProviderConfigMap{}
	}
	if integrationID.Valid {
		id, err := uuid.Parse(integrationID.String)
		if err == nil {
			p.IntegrationID = &id
		}
	}
	return p, nil
}

func (r *providerRepository) Upsert(ctx context.Context, cfg *model.AuthProviderConfig) (*model.AuthProviderConfig, error) {
	return upsertProvider(ctx, r.db, cfg)
}

type providerQueryRower interface {
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}

func upsertProvider(ctx context.Context, q providerQueryRower, cfg *model.AuthProviderConfig) (*model.AuthProviderConfig, error) {
	now := time.Now().UTC()
	if cfg.ID == uuid.Nil {
		cfg.ID = uuid.New()
	}
	cfg.CreatedAt = now
	cfg.UpdatedAt = now

	configJSON, _ := json.Marshal(cfg.Config)

	// Convert *uuid.UUID to *string for SQL.
	var integrationIDStr *string
	if cfg.IntegrationID != nil {
		s := cfg.IntegrationID.String()
		integrationIDStr = &s
	}

	query := `
		INSERT INTO auth_provider_configs (id, project_id, provider, is_enabled, config, integration_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6::uuid, $7, $8)
		ON CONFLICT (project_id, provider) DO UPDATE SET
			is_enabled     = EXCLUDED.is_enabled,
			config         = EXCLUDED.config,
			integration_id = EXCLUDED.integration_id,
			updated_at     = EXCLUDED.updated_at
		RETURNING id, project_id, provider, is_enabled, config, integration_id, created_at, updated_at
	`

	row := q.QueryRowContext(ctx, query,
		cfg.ID, cfg.ProjectID, cfg.Provider,
		cfg.IsEnabled,
		string(configJSON),
		integrationIDStr,
		cfg.CreatedAt, cfg.UpdatedAt,
	)

	saved, err := scanProvider(row)
	if err != nil {
		return nil, fmt.Errorf("repository.Upsert: %w", err)
	}
	return saved, nil
}

func (r *providerRepository) UpsertGuarded(ctx context.Context, cfg *model.AuthProviderConfig, confirmLockout bool) (*model.AuthProviderConfig, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// A transaction-scoped advisory lock covers missing rows as well as existing
	// rows; FOR UPDATE alone would not protect the first provider insert.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, cfg.ProjectID.String()); err != nil {
		return nil, err
	}
	if !confirmLockout {
		var currentEnabled bool
		var currentAllowsLogin bool
		err := tx.QueryRowContext(ctx, `SELECT is_enabled, COALESCE((config->>'allow_login')::boolean, true)
			FROM auth_provider_configs WHERE project_id=$1 AND provider=$2`, cfg.ProjectID, cfg.Provider).Scan(&currentEnabled, &currentAllowsLogin)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		wasViable := currentEnabled && (cfg.Provider != model.ProviderEmail || currentAllowsLogin)
		willBeViable := cfg.IsEnabled && (cfg.Provider != model.ProviderEmail || cfg.Config["allow_login"] != false)
		if wasViable && !willBeViable {
			var otherCount int
			err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM auth_provider_configs
				WHERE project_id=$1 AND provider<>$2 AND is_enabled=TRUE
				AND (provider<>'email' OR COALESCE((config->>'allow_login')::boolean, true))`, cfg.ProjectID, cfg.Provider).Scan(&otherCount)
			if err != nil {
				return nil, err
			}
			if otherCount == 0 {
				return nil, authErrors.ErrLastLoginMethod
			}
		}
	}
	saved, err := upsertProvider(ctx, tx, cfg)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return saved, nil
}

func (r *providerRepository) FindByProvider(ctx context.Context, projectID uuid.UUID, provider model.ProviderType) (*model.AuthProviderConfig, error) {
	query := `
		SELECT id, project_id, provider, is_enabled, config, integration_id, created_at, updated_at
		FROM auth_provider_configs
		WHERE project_id = $1 AND provider = $2
	`
	p, err := scanProvider(r.db.QueryRowContext(ctx, query, projectID, provider))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrProviderNotFound
		}
		return nil, fmt.Errorf("repository.FindByProvider: %w", err)
	}
	return p, nil
}

func (r *providerRepository) FindAllByProject(ctx context.Context, projectID uuid.UUID) ([]*model.AuthProviderConfig, error) {
	query := `
		SELECT id, project_id, provider, is_enabled, config, integration_id, created_at, updated_at
		FROM auth_provider_configs
		WHERE project_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("repository.FindAllByProject: %w", err)
	}
	defer rows.Close()

	var providers []*model.AuthProviderConfig
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			return nil, fmt.Errorf("repository.FindAllByProject scan: %w", err)
		}
		providers = append(providers, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.FindAllByProject rows: %w", err)
	}
	return providers, nil
}
