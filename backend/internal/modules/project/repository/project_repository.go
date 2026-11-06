package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/project/dto"
	projectErrors "superso.io/core/internal/modules/project/errors"
	"superso.io/core/internal/modules/project/model"
)

// ProjectRepository defines all persistence operations for the project domain.
type ProjectRepository interface {
	Create(ctx context.Context, project *model.Project) (*model.Project, error)
	FindByID(ctx context.Context, id, developerID uuid.UUID) (*model.Project, error)
	FindAllByDeveloper(ctx context.Context, developerID uuid.UUID, search string) ([]*model.Project, error)
	Update(ctx context.Context, id, developerID uuid.UUID, req *dto.UpdateProjectRequest) (*model.Project, error)
	SetArchived(ctx context.Context, id, developerID uuid.UUID, isArchived bool, status string) (*model.Project, error)
	Delete(ctx context.Context, id, developerID uuid.UUID) error
	ExistsBySlugForDeveloper(ctx context.Context, slug string, developerID uuid.UUID) (bool, error)
	UpdateLastActivity(ctx context.Context, id uuid.UUID) error
}

type projectRepository struct {
	db *database.DB
}

// NewProjectRepository constructs a PostgreSQL-backed ProjectRepository.
func NewProjectRepository(db *database.DB) ProjectRepository {
	return &projectRepository{db: db}
}

// selectColumns is the canonical column list used in every SELECT query.
const selectColumns = `
	id, developer_id, name, slug, description, environment, status,
	logo_url, color, region, timezone, is_archived, last_activity_at,
	created_at, updated_at
`

// scanProject scans a single database row into a Project model.
func scanProject(row interface {
	Scan(dest ...interface{}) error
}) (*model.Project, error) {
	p := &model.Project{}
	err := row.Scan(
		&p.ID,
		&p.DeveloperID,
		&p.Name,
		&p.Slug,
		&p.Description,
		&p.Environment,
		&p.Status,
		&p.LogoURL,
		&p.Color,
		&p.Region,
		&p.Timezone,
		&p.IsArchived,
		&p.LastActivityAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	return p, err
}

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (r *projectRepository) Create(ctx context.Context, p *model.Project) (*model.Project, error) {
	query := `
		INSERT INTO projects (
			id, developer_id, name, slug, description, environment, status,
			logo_url, color, region, timezone, is_archived, last_activity_at,
			created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING ` + selectColumns

	row := r.db.QueryRowContext(ctx, query,
		p.ID, p.DeveloperID, p.Name, p.Slug, p.Description,
		p.Environment, p.Status, p.LogoURL, p.Color, p.Region,
		p.Timezone, p.IsArchived, p.LastActivityAt,
		p.CreatedAt, p.UpdatedAt,
	)

	created, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("repository.Create: %w", err)
	}
	return created, nil
}

func (r *projectRepository) FindByID(ctx context.Context, id, developerID uuid.UUID) (*model.Project, error) {
	query := `SELECT ` + selectColumns + ` FROM projects WHERE id = $1`
	p, err := scanProject(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, projectErrors.ErrProjectNotFound
		}
		return nil, fmt.Errorf("repository.FindByID: %w", err)
	}
	// Enforce ownership at the repository layer.
	if p.DeveloperID != developerID {
		return nil, projectErrors.ErrNotProjectOwner
	}
	return p, nil
}

func (r *projectRepository) FindAllByDeveloper(ctx context.Context, developerID uuid.UUID, search string) ([]*model.Project, error) {
	var (
		rows *sql.Rows
		err  error
	)

	if strings.TrimSpace(search) == "" {
		rows, err = r.db.QueryContext(ctx,
			`SELECT `+selectColumns+` FROM projects WHERE developer_id = $1 ORDER BY created_at DESC`,
			developerID,
		)
	} else {
		pattern := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		rows, err = r.db.QueryContext(ctx,
			`SELECT `+selectColumns+` FROM projects
			 WHERE developer_id = $1
			   AND (LOWER(name) LIKE $2 OR LOWER(slug) LIKE $2)
			 ORDER BY created_at DESC`,
			developerID, pattern,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("repository.FindAllByDeveloper: %w", err)
	}
	defer rows.Close()

	var projects []*model.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("repository.FindAllByDeveloper scan: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.FindAllByDeveloper rows: %w", err)
	}
	return projects, nil
}

func (r *projectRepository) Update(ctx context.Context, id, developerID uuid.UUID, req *dto.UpdateProjectRequest) (*model.Project, error) {
	query := `
		UPDATE projects
		SET name        = $1,
		    description = $2,
		    environment = $3,
		    region      = $4,
		    timezone    = $5,
		    color       = $6,
		    logo_url    = $7,
		    status      = $8,
		    is_archived = ($8::text = 'archived'),
		    updated_at  = $9
		WHERE id = $10 AND developer_id = $11
		RETURNING ` + selectColumns

	row := r.db.QueryRowContext(ctx, query,
		req.Name, req.Description, req.Environment,
		req.Region, req.Timezone, req.Color,
		req.LogoURL, req.Status,
		time.Now().UTC(),
		id, developerID,
	)

	p, err := scanProject(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, projectErrors.ErrProjectNotFound
		}
		return nil, fmt.Errorf("repository.Update: %w", err)
	}
	return p, nil
}

func (r *projectRepository) SetArchived(ctx context.Context, id, developerID uuid.UUID, isArchived bool, status string) (*model.Project, error) {
	query := `
		UPDATE projects
		SET is_archived = $1,
		    status      = $2,
		    updated_at  = $3
		WHERE id = $4 AND developer_id = $5
		RETURNING ` + selectColumns

	row := r.db.QueryRowContext(ctx, query,
		isArchived, status, time.Now().UTC(),
		id, developerID,
	)

	p, err := scanProject(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, projectErrors.ErrProjectNotFound
		}
		return nil, fmt.Errorf("repository.SetArchived: %w", err)
	}
	return p, nil
}

// Delete permanently removes a project and all of its database-owned data in
// one transaction. Every project-owned table references projects(id) with
// ON DELETE CASCADE (directly, or through live_sessions' composite keys),
// except permission_audit_log (media), which has no foreign key and is
// therefore deleted explicitly here. External resources (stored objects, live
// connections) are cleaned up by the service before this runs.
func (r *projectRepository) Delete(ctx context.Context, id, developerID uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repository.Delete begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var owned bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1 AND developer_id = $2)`, id, developerID,
	).Scan(&owned); err != nil {
		return fmt.Errorf("repository.Delete ownership: %w", err)
	}
	if !owned {
		return projectErrors.ErrProjectNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM permission_audit_log WHERE project_id = $1`, id); err != nil {
		return fmt.Errorf("repository.Delete permission_audit_log: %w", err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM projects WHERE id = $1 AND developer_id = $2`, id, developerID)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return projectErrors.ErrProjectNotFound
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repository.Delete commit: %w", err)
	}
	return nil
}

func (r *projectRepository) ExistsBySlugForDeveloper(ctx context.Context, slug string, developerID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM projects WHERE slug = $1 AND developer_id = $2)`,
		slug, developerID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("repository.ExistsBySlugForDeveloper: %w", err)
	}
	return exists, nil
}

func (r *projectRepository) UpdateLastActivity(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE projects SET last_activity_at = $1, updated_at = $2 WHERE id = $3`,
		now, now, id,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdateLastActivity: %w", err)
	}
	return nil
}
