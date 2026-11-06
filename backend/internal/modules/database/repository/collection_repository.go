// Package repository provides PostgreSQL-backed storage for the database module.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

// CollectionRepository manages collection metadata records.
type CollectionRepository interface {
	// Upsert creates or updates the collection metadata row for a given path.
	Upsert(ctx context.Context, projectID uuid.UUID, path, name string, parentPath *string) (*model.Collection, error)
	// Get returns a collection by exact path.
	Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Collection, error)
	// List returns all top-level (or child of parentPath) collections.
	List(ctx context.Context, projectID uuid.UUID, parentPath *string) ([]*model.Collection, error)
	// Delete soft-deletes a collection and all its subcollections.
	Delete(ctx context.Context, projectID uuid.UUID, path string) error
	// PurgeOwned permanently removes a collection tree after checking dashboard ownership and confirmation.
	PurgeOwned(ctx context.Context, projectID, developerID uuid.UUID, path, confirmationName string) error
	// UpdateCounts recalculates document_count and size_bytes for a collection.
	UpdateCounts(ctx context.Context, projectID uuid.UUID, path string) error
	// CountAll returns the total number of active collections for a project.
	CountAll(ctx context.Context, projectID uuid.UUID) (int64, error)
}

type collectionRepository struct{ db *database.DB }

// NewCollectionRepository constructs a PostgreSQL-backed CollectionRepository.
func NewCollectionRepository(db *database.DB) CollectionRepository {
	return &collectionRepository{db: db}
}

func (r *collectionRepository) Upsert(ctx context.Context, projectID uuid.UUID, path, name string, parentPath *string) (*model.Collection, error) {
	now := time.Now().UTC()
	id := uuid.New()

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO db_collections (id, project_id, path, name, parent_path, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (project_id, path) DO UPDATE
		  SET name = EXCLUDED.name,
		      parent_path = EXCLUDED.parent_path,
		      is_deleted = FALSE,
		      updated_at = $7`,
		id, projectID, path, name, parentPath, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("collectionRepository.Upsert: %w", err)
	}
	return r.Get(ctx, projectID, path)
}

func (r *collectionRepository) Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Collection, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, path, name, parent_path, document_count, size_bytes, is_deleted, created_at, updated_at
		FROM db_collections
		WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE`,
		projectID, path,
	)
	return r.scan(row)
}

func (r *collectionRepository) List(ctx context.Context, projectID uuid.UUID, parentPath *string) ([]*model.Collection, error) {
	var rows *sql.Rows
	var err error

	if parentPath == nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, project_id, path, name, parent_path, document_count, size_bytes, is_deleted, created_at, updated_at
			FROM db_collections
			WHERE project_id = $1 AND parent_path IS NULL AND is_deleted = FALSE
			ORDER BY name ASC`,
			projectID,
		)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, project_id, path, name, parent_path, document_count, size_bytes, is_deleted, created_at, updated_at
			FROM db_collections
			WHERE project_id = $1 AND parent_path = $2 AND is_deleted = FALSE
			ORDER BY name ASC`,
			projectID, *parentPath,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("collectionRepository.List: %w", err)
	}
	defer rows.Close()

	var out []*model.Collection
	for rows.Next() {
		c, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *collectionRepository) Delete(ctx context.Context, projectID uuid.UUID, path string) error {
	// Soft-delete the collection itself and any descendant paths.
	_, err := r.db.ExecContext(ctx, `
		UPDATE db_collections
		SET is_deleted = TRUE, updated_at = NOW()
		WHERE project_id = $1 AND (path = $2 OR path LIKE $3)`,
		projectID, path, path+"/%",
	)
	return err
}

func (r *collectionRepository) UpdateCounts(ctx context.Context, projectID uuid.UUID, path string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE db_collections c
		SET document_count = (
		    SELECT COUNT(*) FROM db_documents
		    WHERE project_id = $1 AND collection = $2 AND is_deleted = FALSE
		),
		size_bytes = (
		    SELECT COALESCE(SUM(size_bytes), 0) FROM db_documents
		    WHERE project_id = $1 AND collection = $2 AND is_deleted = FALSE
		),
		updated_at = NOW()
		WHERE c.project_id = $1 AND c.path = $2`,
		projectID, path,
	)
	return err
}

func (r *collectionRepository) CountAll(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_collections WHERE project_id = $1 AND is_deleted = FALSE`,
		projectID,
	).Scan(&n)
	return n, err
}

// ── scanners ──────────────────────────────────────────────────────────────────

func (r *collectionRepository) scan(row *sql.Row) (*model.Collection, error) {
	c := &model.Collection{}
	var parentPath sql.NullString
	err := row.Scan(
		&c.ID, &c.ProjectID, &c.Path, &c.Name,
		&parentPath, &c.DocumentCount, &c.SizeBytes,
		&c.IsDeleted, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dbErrors.ErrCollectionNotFound
		}
		return nil, fmt.Errorf("collectionRepository.scan: %w", err)
	}
	if parentPath.Valid {
		c.ParentPath = &parentPath.String
	}
	return c, nil
}

func (r *collectionRepository) scanRow(rows *sql.Rows) (*model.Collection, error) {
	c := &model.Collection{}
	var parentPath sql.NullString
	err := rows.Scan(
		&c.ID, &c.ProjectID, &c.Path, &c.Name,
		&parentPath, &c.DocumentCount, &c.SizeBytes,
		&c.IsDeleted, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("collectionRepository.scanRow: %w", err)
	}
	if parentPath.Valid {
		c.ParentPath = &parentPath.String
	}
	return c, nil
}
