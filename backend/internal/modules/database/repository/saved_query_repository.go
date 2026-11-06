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
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

// SavedQueryRepository persists developer-saved query definitions.
type SavedQueryRepository interface {
	Create(ctx context.Context, sq *model.SavedQuery) (*model.SavedQuery, error)
	Get(ctx context.Context, projectID, id uuid.UUID) (*model.SavedQuery, error)
	List(ctx context.Context, projectID uuid.UUID) ([]*model.SavedQuery, error)
	Rename(ctx context.Context, projectID, id uuid.UUID, name string) (*model.SavedQuery, error)
	SetFavorite(ctx context.Context, projectID, id uuid.UUID, favorite bool) (*model.SavedQuery, error)
	Delete(ctx context.Context, projectID, id uuid.UUID) error
}

type savedQueryRepository struct{ db *database.DB }

// NewSavedQueryRepository constructs a PostgreSQL-backed SavedQueryRepository.
func NewSavedQueryRepository(db *database.DB) SavedQueryRepository {
	return &savedQueryRepository{db: db}
}

func (r *savedQueryRepository) Create(ctx context.Context, sq *model.SavedQuery) (*model.SavedQuery, error) {
	bodyJSON, err := json.Marshal(sq.Body)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sq.ID = uuid.New()
	sq.CreatedAt = now
	sq.UpdatedAt = now

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO db_saved_queries (id, project_id, name, collection, query, is_favorite, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		sq.ID, sq.ProjectID, sq.Name, sq.Collection, bodyJSON, sq.IsFavorite, sq.CreatedBy, now, now,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, dbErrors.ErrSavedQueryExists
		}
		return nil, fmt.Errorf("savedQueryRepository.Create: %w", err)
	}
	return sq, nil
}

func (r *savedQueryRepository) Get(ctx context.Context, projectID, id uuid.UUID) (*model.SavedQuery, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, name, collection, query, is_favorite, created_by, created_at, updated_at
		 FROM db_saved_queries WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	return r.scan(row)
}

func (r *savedQueryRepository) List(ctx context.Context, projectID uuid.UUID) ([]*model.SavedQuery, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, name, collection, query, is_favorite, created_by, created_at, updated_at
		 FROM db_saved_queries WHERE project_id = $1 ORDER BY is_favorite DESC, created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("savedQueryRepository.List: %w", err)
	}
	defer rows.Close()

	var out []*model.SavedQuery
	for rows.Next() {
		sq, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sq)
	}
	return out, rows.Err()
}

func (r *savedQueryRepository) Rename(ctx context.Context, projectID, id uuid.UUID, name string) (*model.SavedQuery, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE db_saved_queries SET name = $3, updated_at = NOW() WHERE project_id = $1 AND id = $2`,
		projectID, id, name,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, dbErrors.ErrSavedQueryExists
		}
		return nil, fmt.Errorf("savedQueryRepository.Rename: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, dbErrors.ErrSavedQueryNotFound
	}
	return r.Get(ctx, projectID, id)
}

func (r *savedQueryRepository) SetFavorite(ctx context.Context, projectID, id uuid.UUID, favorite bool) (*model.SavedQuery, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE db_saved_queries SET is_favorite = $3, updated_at = NOW() WHERE project_id = $1 AND id = $2`,
		projectID, id, favorite,
	)
	if err != nil {
		return nil, fmt.Errorf("savedQueryRepository.SetFavorite: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, dbErrors.ErrSavedQueryNotFound
	}
	return r.Get(ctx, projectID, id)
}

func (r *savedQueryRepository) Delete(ctx context.Context, projectID, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM db_saved_queries WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	if err != nil {
		return fmt.Errorf("savedQueryRepository.Delete: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return dbErrors.ErrSavedQueryNotFound
	}
	return nil
}

func (r *savedQueryRepository) scan(row *sql.Row) (*model.SavedQuery, error) {
	sq := &model.SavedQuery{}
	var bodyJSON []byte
	var createdBy sql.NullString

	err := row.Scan(&sq.ID, &sq.ProjectID, &sq.Name, &sq.Collection, &bodyJSON, &sq.IsFavorite, &createdBy, &sq.CreatedAt, &sq.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dbErrors.ErrSavedQueryNotFound
		}
		return nil, fmt.Errorf("savedQueryRepository.scan: %w", err)
	}
	if err := json.Unmarshal(bodyJSON, &sq.Body); err != nil {
		return nil, err
	}
	if createdBy.Valid {
		sq.CreatedBy = &createdBy.String
	}
	return sq, nil
}

func (r *savedQueryRepository) scanRow(rows *sql.Rows) (*model.SavedQuery, error) {
	sq := &model.SavedQuery{}
	var bodyJSON []byte
	var createdBy sql.NullString

	err := rows.Scan(&sq.ID, &sq.ProjectID, &sq.Name, &sq.Collection, &bodyJSON, &sq.IsFavorite, &createdBy, &sq.CreatedAt, &sq.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("savedQueryRepository.scanRow: %w", err)
	}
	if err := json.Unmarshal(bodyJSON, &sq.Body); err != nil {
		return nil, err
	}
	if createdBy.Valid {
		sq.CreatedBy = &createdBy.String
	}
	return sq, nil
}
