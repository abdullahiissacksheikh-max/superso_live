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

// IntegrationRepository defines persistence operations for auth integrations.
type IntegrationRepository interface {
	// Upsert creates or fully replaces an integration for a project+provider.
	Upsert(ctx context.Context, i *model.AuthIntegration) (*model.AuthIntegration, error)
	// FindByID returns an integration by primary key.
	// Returns ErrIntegrationNotFound if no row exists.
	FindByID(ctx context.Context, id uuid.UUID) (*model.AuthIntegration, error)
	// FindByProvider returns the integration for a specific provider.
	// Returns ErrIntegrationNotFound if no row exists.
	FindByProvider(ctx context.Context, projectID uuid.UUID, provider model.IntegrationProvider) (*model.AuthIntegration, error)
	// FindEnabledByType returns the project's active integration for a channel
	// (email/sms/oauth) — i.e. whichever provider row is currently enabled.
	// Used as the fallback when a specific template has no integration_id of
	// its own assigned ("use provider default" in the dashboard). If more
	// than one enabled integration exists for the same type, the most
	// recently updated one wins. Returns ErrIntegrationNotFound if none is
	// enabled for that type.
	FindEnabledByType(ctx context.Context, projectID uuid.UUID, integrationType model.IntegrationType) (*model.AuthIntegration, error)
	// FindAllByProject returns all integrations for a project.
	FindAllByProject(ctx context.Context, projectID uuid.UUID) ([]*model.AuthIntegration, error)
	// Delete removes an integration permanently.
	Delete(ctx context.Context, id uuid.UUID, projectID uuid.UUID) error
}

type integrationRepository struct {
	db *database.DB
}

// NewIntegrationRepository constructs a PostgreSQL-backed IntegrationRepository.
func NewIntegrationRepository(db *database.DB) IntegrationRepository {
	return &integrationRepository{db: db}
}

const integrationColumns = `id, project_id, type, provider, credentials, enabled, status, created_at, updated_at`

// scanIntegration reads a single row into an AuthIntegration.
func scanIntegration(row interface{ Scan(...interface{}) error }) (*model.AuthIntegration, error) {
	i := &model.AuthIntegration{}
	var credJSON []byte
	var status string
	err := row.Scan(
		&i.ID, &i.ProjectID, &i.Type, &i.Provider,
		&credJSON, &i.Enabled, &status,
		&i.CreatedAt, &i.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(credJSON) > 0 {
		_ = json.Unmarshal(credJSON, &i.Credentials)
	}
	if i.Credentials == nil {
		i.Credentials = model.IntegrationCredentials{}
	}
	if status == "" {
		status = string(model.IntegrationStatusActive)
	}
	i.Status = model.IntegrationStatus(status)
	return i, nil
}

func (r *integrationRepository) Upsert(ctx context.Context, i *model.AuthIntegration) (*model.AuthIntegration, error) {
	now := time.Now().UTC()
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	i.CreatedAt = now
	i.UpdatedAt = now
	if i.Status == "" {
		i.Status = model.IntegrationStatusActive
	}

	credJSON, _ := json.Marshal(i.Credentials)

	query := `
		INSERT INTO auth_integrations (id, project_id, type, provider, credentials, enabled, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $9)
		ON CONFLICT (project_id, provider) DO UPDATE SET
			credentials = EXCLUDED.credentials,
			enabled     = EXCLUDED.enabled,
			status      = EXCLUDED.status,
			updated_at  = EXCLUDED.updated_at
		RETURNING ` + integrationColumns

	row := r.db.QueryRowContext(ctx, query,
		i.ID, i.ProjectID, i.Type, i.Provider,
		string(credJSON), i.Enabled, string(i.Status),
		i.CreatedAt, i.UpdatedAt,
	)
	saved, err := scanIntegration(row)
	if err != nil {
		return nil, fmt.Errorf("integrationRepository.Upsert: %w", err)
	}
	return saved, nil
}

func (r *integrationRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.AuthIntegration, error) {
	query := `SELECT ` + integrationColumns + ` FROM auth_integrations WHERE id = $1`
	i, err := scanIntegration(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrIntegrationNotFound
		}
		return nil, fmt.Errorf("integrationRepository.FindByID: %w", err)
	}
	return i, nil
}

func (r *integrationRepository) FindByProvider(ctx context.Context, projectID uuid.UUID, provider model.IntegrationProvider) (*model.AuthIntegration, error) {
	query := `SELECT ` + integrationColumns + ` FROM auth_integrations WHERE project_id = $1 AND provider = $2`
	i, err := scanIntegration(r.db.QueryRowContext(ctx, query, projectID, provider))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrIntegrationNotFound
		}
		return nil, fmt.Errorf("integrationRepository.FindByProvider: %w", err)
	}
	return i, nil
}

func (r *integrationRepository) FindEnabledByType(ctx context.Context, projectID uuid.UUID, integrationType model.IntegrationType) (*model.AuthIntegration, error) {
	query := `
		SELECT ` + integrationColumns + `
		FROM auth_integrations
		WHERE project_id = $1 AND type = $2 AND enabled = TRUE
		ORDER BY updated_at DESC
		LIMIT 1`
	i, err := scanIntegration(r.db.QueryRowContext(ctx, query, projectID, integrationType))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrIntegrationNotFound
		}
		return nil, fmt.Errorf("integrationRepository.FindEnabledByType: %w", err)
	}
	return i, nil
}

func (r *integrationRepository) FindAllByProject(ctx context.Context, projectID uuid.UUID) ([]*model.AuthIntegration, error) {
	query := `SELECT ` + integrationColumns + ` FROM auth_integrations WHERE project_id = $1 ORDER BY type ASC, provider ASC`
	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("integrationRepository.FindAllByProject: %w", err)
	}
	defer rows.Close()

	var integrations []*model.AuthIntegration
	for rows.Next() {
		i, err := scanIntegration(rows)
		if err != nil {
			return nil, fmt.Errorf("integrationRepository.FindAllByProject scan: %w", err)
		}
		integrations = append(integrations, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("integrationRepository.FindAllByProject rows: %w", err)
	}
	return integrations, nil
}

func (r *integrationRepository) Delete(ctx context.Context, id uuid.UUID, projectID uuid.UUID) error {
	query := `DELETE FROM auth_integrations WHERE id = $1 AND project_id = $2`
	result, err := r.db.ExecContext(ctx, query, id, projectID)
	if err != nil {
		return fmt.Errorf("integrationRepository.Delete: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return authErrors.ErrIntegrationNotFound
	}
	return nil
}
