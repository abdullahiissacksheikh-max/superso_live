package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"sync"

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
	UpdateStatus(ctx context.Context, projectID, id uuid.UUID, status model.IndexStatus, errMsg *string) error
	// Rename changes metadata only; managed shape/lifecycle changes use native ports.
	Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error)
	Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
	IncrementQueryCount(ctx context.Context, id uuid.UUID) error
	CountAll(ctx context.Context, projectID uuid.UUID) (int64, error)
	CountActive(ctx context.Context, projectID uuid.UUID) (int64, error)
}

type indexRepository struct {
	workerSocket     string
	workerConfigured bool
	db               *database.DB
	hooksMu          sync.RWMutex
	recorder         IndexMutationRecorder
	maintenanceAudit IndexMaintenanceAudit
}

func NewIndexRepository(db *database.DB) IndexRepository {
	path, configured := os.LookupEnv("SUPERSO_INDEX_WORKER_SOCKET")
	return &indexRepository{db: db, workerSocket: path, workerConfigured: configured}
}

func (r *indexRepository) Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at, revision, state, implementation_state, definition_fingerprint, generation, physical_verified, constraint_enforced, physical_names, supported_query_signatures, expire_after_seconds, ttl
		 FROM db_indexes WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	return r.scan(row)
}

func (r *indexRepository) GetByName(ctx context.Context, projectID uuid.UUID, collection, name string) (*model.Index, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at, revision, state, implementation_state, definition_fingerprint, generation, physical_verified, constraint_enforced, physical_names, supported_query_signatures, expire_after_seconds, ttl
		 FROM db_indexes WHERE project_id = $1 AND collection = $2 AND name = $3`,
		projectID, collection, name,
	)
	return r.scan(row)
}

func (r *indexRepository) List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at, revision, state, implementation_state, definition_fingerprint, generation, physical_verified, constraint_enforced, physical_names, supported_query_signatures, expire_after_seconds, ttl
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
		`SELECT id, project_id, collection, name, index_type, fields, status, pg_index_name, query_count, last_used_at, error_message, created_at, updated_at, revision, state, implementation_state, definition_fingerprint, generation, physical_verified, constraint_enforced, physical_names, supported_query_signatures, expire_after_seconds, ttl
		 FROM db_indexes WHERE project_id = $1 ORDER BY collection, created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanAll(rows)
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

type indexScanner interface{ Scan(...interface{}) error }

func scanIndex(row indexScanner) (*model.Index, error) {
	idx := &model.Index{}
	var fields, physical, signatures, ttl []byte
	var pgName, errMsg sql.NullString
	var used sql.NullTime
	var expiry sql.NullInt64
	err := row.Scan(&idx.ID, &idx.ProjectID, &idx.Collection, &idx.Name, &idx.IndexType, &fields, &idx.Status, &pgName, &idx.QueryCount, &used, &errMsg, &idx.CreatedAt, &idx.UpdatedAt, &idx.Revision, &idx.State, &idx.ImplementationState, &idx.Fingerprint, &idx.Generation, &idx.PhysicalVerified, &idx.ConstraintEnforced, &physical, &signatures, &expiry, &ttl)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, dbErrors.ErrIndexNotFound
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(fields, &idx.Fields); err != nil {
		return nil, err
	}
	if err = json.Unmarshal(physical, &idx.PhysicalNames); err != nil {
		return nil, err
	}
	if err = json.Unmarshal(signatures, &idx.SupportedQuerySignatures); err != nil {
		return nil, err
	}
	if len(ttl) > 0 && string(ttl) != "null" {
		idx.TTL = &model.IndexTTL{}
		if err = json.Unmarshal(ttl, idx.TTL); err != nil {
			return nil, err
		}
	}
	if expiry.Valid {
		idx.ExpireAfterSeconds = &expiry.Int64
	}
	if pgName.Valid {
		idx.PgIndexName = &pgName.String
	}
	if used.Valid {
		idx.LastUsedAt = &used.Time
	}
	if errMsg.Valid {
		idx.ErrorMessage = &errMsg.String
	}
	return idx, nil
}
func (r *indexRepository) scan(row *sql.Row) (*model.Index, error) { return scanIndex(row) }
func (r *indexRepository) scanAll(rows *sql.Rows) ([]*model.Index, error) {
	out := []*model.Index{}
	for rows.Next() {
		idx, err := scanIndex(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, idx)
	}
	return out, rows.Err()
}
