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

// IndexRepository manages index definitions in the database.
type IndexRepository interface {
	Create(ctx context.Context, idx *model.Index) (*model.Index, error)
	Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error)
	GetByName(ctx context.Context, projectID uuid.UUID, collection, name string) (*model.Index, error)
	List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error)
	ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Index, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.IndexStatus, errMsg *string) error
	// Rename changes only an index's developer-facing name — fields,
	// index_type, and collection are immutable here since changing them
	// would require rebuilding the underlying Postgres index, which this
	// engine does not yet build/manage (see index_service.go's Create:
	// "we don't build PG indexes here yet").
	Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error)
	Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
	IncrementQueryCount(ctx context.Context, id uuid.UUID) error
	CountAll(ctx context.Context, projectID uuid.UUID) (int64, error)
	CountActive(ctx context.Context, projectID uuid.UUID) (int64, error)
}

type indexRepository struct{ db *database.DB }

func NewIndexRepository(db *database.DB) IndexRepository {
	return &indexRepository{db: db}
}

func (r *indexRepository) Create(ctx context.Context, idx *model.Index) (*model.Index, error) {
	fieldsJSON, err := json.Marshal(idx.Fields)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	idx.ID = uuid.New()
	idx.CreatedAt = now
	idx.UpdatedAt = now

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO db_indexes (id, project_id, collection, name, index_type, fields, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		idx.ID, idx.ProjectID, idx.Collection, idx.Name,
		string(idx.IndexType), fieldsJSON, string(idx.Status), now, now,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, dbErrors.ErrIndexExists
		}
		return nil, fmt.Errorf("indexRepository.Create: %w", err)
	}
	return idx, nil
}

func (r *indexRepository) Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at
		 FROM db_indexes WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	return r.scan(row)
}

func (r *indexRepository) GetByName(ctx context.Context, projectID uuid.UUID, collection, name string) (*model.Index, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at
		 FROM db_indexes WHERE project_id = $1 AND collection = $2 AND name = $3`,
		projectID, collection, name,
	)
	return r.scan(row)
}

func (r *indexRepository) List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at
		 FROM db_indexes WHERE project_id = $1 AND collection = $2 ORDER BY created_at DESC`,
		projectID, collection,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanAll(rows)
}

func (r *indexRepository) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Index, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at
		 FROM db_indexes WHERE project_id = $1 ORDER BY collection, created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanAll(rows)
}

func (r *indexRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status model.IndexStatus, errMsg *string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE db_indexes SET status = $2, error_message = $3, updated_at = NOW() WHERE id = $1`,
		id, string(status), errMsg,
	)
	return err
}

func (r *indexRepository) Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE db_indexes SET name = $3, updated_at = NOW() WHERE project_id = $1 AND id = $2`,
		projectID, id, name,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, dbErrors.ErrIndexExists
		}
		return nil, fmt.Errorf("indexRepository.Rename: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, dbErrors.ErrIndexNotFound
	}
	return r.Get(ctx, projectID, id)
}

func (r *indexRepository) Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM db_indexes WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return dbErrors.ErrIndexNotFound
	}
	return nil
}

func (r *indexRepository) IncrementQueryCount(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE db_indexes SET query_count = query_count + 1, last_used_at = NOW() WHERE id = $1`,
		id,
	)
	return err
}

func (r *indexRepository) CountAll(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_indexes WHERE project_id = $1`, projectID,
	).Scan(&n)
	return n, err
}

func (r *indexRepository) CountActive(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_indexes WHERE project_id = $1 AND status = 'ready'`, projectID,
	).Scan(&n)
	return n, err
}

func (r *indexRepository) scan(row *sql.Row) (*model.Index, error) {
	idx := &model.Index{}
	var fieldsJSON []byte
	var pgName, errMsg sql.NullString
	var lastUsed sql.NullTime

	err := row.Scan(
		&idx.ID, &idx.ProjectID, &idx.Collection, &idx.Name,
		&idx.IndexType, &fieldsJSON, &idx.Status,
		&pgName, &idx.QueryCount, &lastUsed, &errMsg,
		&idx.CreatedAt, &idx.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dbErrors.ErrIndexNotFound
		}
		return nil, fmt.Errorf("indexRepository.scan: %w", err)
	}
	if err := json.Unmarshal(fieldsJSON, &idx.Fields); err != nil {
		return nil, err
	}
	if pgName.Valid {
		idx.PgIndexName = &pgName.String
	}
	if lastUsed.Valid {
		t := lastUsed.Time
		idx.LastUsedAt = &t
	}
	if errMsg.Valid {
		idx.ErrorMessage = &errMsg.String
	}
	return idx, nil
}

func (r *indexRepository) scanAll(rows *sql.Rows) ([]*model.Index, error) {
	var out []*model.Index
	for rows.Next() {
		idx := &model.Index{}
		var fieldsJSON []byte
		var pgName, errMsg sql.NullString
		var lastUsed sql.NullTime

		err := rows.Scan(
			&idx.ID, &idx.ProjectID, &idx.Collection, &idx.Name,
			&idx.IndexType, &fieldsJSON, &idx.Status,
			&pgName, &idx.QueryCount, &lastUsed, &errMsg,
			&idx.CreatedAt, &idx.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("indexRepository.scanAll: %w", err)
		}
		if err := json.Unmarshal(fieldsJSON, &idx.Fields); err != nil {
			return nil, err
		}
		if pgName.Valid {
			idx.PgIndexName = &pgName.String
		}
		if lastUsed.Valid {
			t := lastUsed.Time
			idx.LastUsedAt = &t
		}
		if errMsg.Valid {
			idx.ErrorMessage = &errMsg.String
		}
		out = append(out, idx)
	}
	return out, rows.Err()
}
