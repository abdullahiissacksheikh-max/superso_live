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

// TemplateRepository defines persistence operations for auth templates.
type TemplateRepository interface {
	Upsert(ctx context.Context, tmpl *model.AuthTemplate) (*model.AuthTemplate, error)
	FindByType(ctx context.Context, projectID uuid.UUID, templateType model.TemplateType) (*model.AuthTemplate, error)
	FindAllByProject(ctx context.Context, projectID uuid.UUID) ([]*model.AuthTemplate, error)
}

type templateRepository struct {
	db *database.DB
}

// NewTemplateRepository constructs a PostgreSQL-backed TemplateRepository.
func NewTemplateRepository(db *database.DB) TemplateRepository {
	return &templateRepository{db: db}
}

func scanTemplate(row interface{ Scan(...interface{}) error }) (*model.AuthTemplate, error) {
	t := &model.AuthTemplate{}
	var integrationID sql.NullString
	err := row.Scan(
		&t.ID, &t.ProjectID, &t.Type,
		&t.Subject, &t.Body, &t.IsCustom, &t.Enabled,
		&integrationID,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if integrationID.Valid {
		id, err := uuid.Parse(integrationID.String)
		if err == nil {
			t.IntegrationID = &id
		}
	}
	return t, nil
}

func (r *templateRepository) Upsert(ctx context.Context, tmpl *model.AuthTemplate) (*model.AuthTemplate, error) {
	now := time.Now().UTC()
	if tmpl.ID == uuid.Nil {
		tmpl.ID = uuid.New()
	}
	tmpl.UpdatedAt = now

	var integrationIDStr *string
	if tmpl.IntegrationID != nil {
		s := tmpl.IntegrationID.String()
		integrationIDStr = &s
	}

	query := `
		INSERT INTO auth_templates (id, project_id, type, subject, body, is_custom, enabled, integration_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::uuid, $9, $10)
		ON CONFLICT (project_id, type) DO UPDATE SET
			subject        = EXCLUDED.subject,
			body           = EXCLUDED.body,
			is_custom      = EXCLUDED.is_custom,
			enabled        = EXCLUDED.enabled,
			integration_id = EXCLUDED.integration_id,
			updated_at     = EXCLUDED.updated_at
		RETURNING id, project_id, type, subject, body, is_custom, enabled, integration_id, created_at, updated_at
	`

	saved, err := scanTemplate(r.db.QueryRowContext(ctx, query,
		tmpl.ID, tmpl.ProjectID, tmpl.Type,
		tmpl.Subject, tmpl.Body, true, // always mark as custom on save
		tmpl.Enabled,
		integrationIDStr,
		now, now,
	))
	if err != nil {
		return nil, fmt.Errorf("repository.Upsert template: %w", err)
	}
	return saved, nil
}

func (r *templateRepository) FindByType(ctx context.Context, projectID uuid.UUID, templateType model.TemplateType) (*model.AuthTemplate, error) {
	query := `
		SELECT id, project_id, type, subject, body, is_custom, enabled, integration_id, created_at, updated_at
		FROM auth_templates
		WHERE project_id = $1 AND type = $2
	`
	t, err := scanTemplate(r.db.QueryRowContext(ctx, query, projectID, templateType))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("repository.FindByType: %w", err)
	}
	return t, nil
}

func (r *templateRepository) FindAllByProject(ctx context.Context, projectID uuid.UUID) ([]*model.AuthTemplate, error) {
	query := `
		SELECT id, project_id, type, subject, body, is_custom, enabled, integration_id, created_at, updated_at
		FROM auth_templates
		WHERE project_id = $1
		ORDER BY type ASC
	`
	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("repository.FindAllByProject templates: %w", err)
	}
	defer rows.Close()

	var templates []*model.AuthTemplate
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("repository.FindAllByProject templates scan: %w", err)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.FindAllByProject templates rows: %w", err)
	}
	return templates, nil
}
