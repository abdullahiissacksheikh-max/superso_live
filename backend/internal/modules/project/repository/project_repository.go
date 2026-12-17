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
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("repository.Update begin: %w", err)
	}
	defer tx.Rollback()
	var environment string
	if err = tx.QueryRowContext(ctx, `SELECT environment::text FROM projects WHERE id=$1 AND developer_id=$2 FOR UPDATE`, id, developerID).Scan(&environment); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, projectErrors.ErrProjectNotFound
		}
		return nil, fmt.Errorf("repository.Update lock: %w", err)
	}
	if _, fenced, e := functionsDeletionFence(ctx, tx, id); e != nil {
		return nil, e
	} else if fenced {
		return nil, projectErrors.ErrProjectDeletionFenced
	}
	if environment != string(req.Environment) {
		var installed bool
		if err = tx.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass('public.functions_functions') IS NOT NULL`).Scan(&installed); err != nil {
			return nil, fmt.Errorf("repository.Update schema guard: %w", err)
		}
		if installed {
			var exists bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_functions WHERE project_id=$1 AND state!='deleted')`, id).Scan(&exists); err != nil {
				return nil, fmt.Errorf("repository.Update functions guard: %w", err)
			}
			if exists {
				return nil, projectErrors.ErrFunctionsPreventRelabel
			}
			var analyticsInstalled bool
			if err = tx.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass('public.functions_analytics_events') IS NOT NULL`).Scan(&analyticsInstalled); err != nil {
				return nil, fmt.Errorf("repository.Update analytics schema guard: %w", err)
			}
			if analyticsInstalled {
				if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_analytics_events WHERE project_id=$1)`, id).Scan(&exists); err != nil {
					return nil, fmt.Errorf("repository.Update analytics guard: %w", err)
				}
				if exists {
					return nil, projectErrors.ErrFunctionsPreventRelabel
				}
			}
		}
	}
	query := `
		UPDATE projects
		SET name        = $1,
		    description = $2,
		    environment = $3,
		    region      = $4,
		    timezone    = $5,
		    color       = $6,
		    logo_url    = $7,
		    status      = $8::text::project_status,
		    is_archived = ($8::text = 'archived'),
		    updated_at  = $9
		WHERE id = $10 AND developer_id = $11
		RETURNING ` + selectColumns

	row := tx.QueryRowContext(ctx, query,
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
	if req.Status != "active" {
		if err = revokeFunctionsAuthority(ctx, tx, id); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("repository.Update commit: %w", err)
	}
	return p, nil
}

func (r *projectRepository) SetArchived(ctx context.Context, id, developerID uuid.UUID, isArchived bool, status string) (*model.Project, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var found uuid.UUID
	if err = tx.QueryRowContext(ctx, `SELECT id FROM projects WHERE id=$1 AND developer_id=$2 FOR UPDATE`, id, developerID).Scan(&found); errors.Is(err, sql.ErrNoRows) {
		return nil, projectErrors.ErrProjectNotFound
	} else if err != nil {
		return nil, err
	}
	if !isArchived {
		if _, fenced, e := functionsDeletionFence(ctx, tx, id); e != nil {
			return nil, e
		} else if fenced {
			return nil, projectErrors.ErrProjectDeletionFenced
		}
	}
	query := `
		UPDATE projects
		SET is_archived = $1,
		    status      = $2,
		    updated_at  = $3
		WHERE id = $4 AND developer_id = $5
		RETURNING ` + selectColumns

	row := tx.QueryRowContext(ctx, query,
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
	if isArchived {
		if err = revokeFunctionsAuthority(ctx, tx, id); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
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

	var archived bool
	if err := tx.QueryRowContext(ctx, `SELECT is_archived AND status='archived' FROM projects WHERE id=$1 AND developer_id=$2 FOR UPDATE`, id, developerID).Scan(&archived); errors.Is(err, sql.ErrNoRows) {
		return projectErrors.ErrProjectNotFound
	} else if err != nil {
		return fmt.Errorf("repository.Delete lock: %w", err)
	}
	installed, fenced, err := functionsDeletionFence(ctx, tx, id)
	if err != nil {
		return err
	}
	if installed {
		if !archived || !fenced {
			return projectErrors.ErrProjectDeletionFenced
		}
		// Owner reads remain available during drain and may recreate only
		// private rate accounting after lifecycle erasure. Purge those counters
		// atomically here; any other leftover tenant row still blocks the FK.
		if _, err = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND operation IN ('internal_owner_rate_read','internal_owner_rate_mutation')`, id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete'`, id); err != nil {
			return err
		}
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

// Caller holds the project row lock. Only final physical deletion removes the
// private Functions fence, in the same transaction that removes the project.
func functionsDeletionFence(ctx context.Context, tx *sql.Tx, id uuid.UUID) (bool, bool, error) {
	var installed, fenced bool
	if e := tx.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass('public.functions_operations') IS NOT NULL`).Scan(&installed); e != nil {
		return false, false, e
	}
	if !installed {
		return false, false, nil
	}
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, id).Scan(&fenced)
	return true, fenced, e
}

// State transition and Functions revocation commit atomically; a concurrent
// restore cannot resurrect authority before an asynchronous lifecycle callback.
func revokeFunctionsAuthority(ctx context.Context, tx *sql.Tx, id uuid.UUID) error {
	installed, _, err := functionsDeletionFence(ctx, tx, id)
	if err != nil || !installed {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE functions_functions SET enabled=false,state=CASE WHEN state='enabled' THEN 'disabled' ELSE state END,policy_epoch=policy_epoch+1,generation=generation+1,updated_at=clock_timestamp() WHERE project_id=$1 AND enabled`, id); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE project_id=$1 AND state IN ('queued','leased','running','retry_wait')`, id)
	return err
}
