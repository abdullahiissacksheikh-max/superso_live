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

// maxQueryHistoryPerProject bounds db_query_history's growth. Older entries
// beyond this count are pruned on every Record() call, so this table never
// needs a separate cleanup job/cron.
const maxQueryHistoryPerProject = 200

// QueryHistoryRepository persists Query History entries.
type QueryHistoryRepository interface {
	Record(ctx context.Context, entry *model.QueryHistoryEntry) error
	List(ctx context.Context, projectID uuid.UUID, limit int) ([]*model.QueryHistoryEntry, error)
	Get(ctx context.Context, projectID, id uuid.UUID) (*model.QueryHistoryEntry, error)
}

type queryHistoryRepository struct{ db *database.DB }

// NewQueryHistoryRepository constructs a PostgreSQL-backed QueryHistoryRepository.
func NewQueryHistoryRepository(db *database.DB) QueryHistoryRepository {
	return &queryHistoryRepository{db: db}
}

func (r *queryHistoryRepository) Record(ctx context.Context, entry *model.QueryHistoryEntry) error {
	bodyJSON, err := json.Marshal(entry.Body)
	if err != nil {
		return err
	}
	entry.ID = uuid.New()
	entry.CreatedAt = time.Now().UTC()

	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO db_query_history (id, project_id, collection, query, result_count, execution_ms, executed_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		entry.ID, entry.ProjectID, entry.Collection, bodyJSON, entry.ResultCount, entry.ExecutionMs, entry.ExecutedBy, entry.CreatedAt,
	); err != nil {
		return fmt.Errorf("queryHistoryRepository.Record: %w", err)
	}

	// Best-effort prune down to the cap — never fails the write itself, and
	// runs on the same (already backgrounded, per query_handler.go) call so
	// it never adds latency to the query response the developer is waiting on.
	_, _ = r.db.ExecContext(ctx, `
		DELETE FROM db_query_history
		WHERE project_id = $1 AND id NOT IN (
			SELECT id FROM db_query_history WHERE project_id = $1 ORDER BY created_at DESC LIMIT $2
		)`,
		entry.ProjectID, maxQueryHistoryPerProject,
	)
	return nil
}

func (r *queryHistoryRepository) List(ctx context.Context, projectID uuid.UUID, limit int) ([]*model.QueryHistoryEntry, error) {
	if limit <= 0 || limit > maxQueryHistoryPerProject {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, collection, query, result_count, execution_ms, executed_by, created_at
		 FROM db_query_history WHERE project_id = $1 ORDER BY created_at DESC LIMIT $2`,
		projectID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("queryHistoryRepository.List: %w", err)
	}
	defer rows.Close()

	var out []*model.QueryHistoryEntry
	for rows.Next() {
		e, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *queryHistoryRepository) Get(ctx context.Context, projectID, id uuid.UUID) (*model.QueryHistoryEntry, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, collection, query, result_count, execution_ms, executed_by, created_at
		 FROM db_query_history WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	return r.scan(row)
}

func (r *queryHistoryRepository) scan(row *sql.Row) (*model.QueryHistoryEntry, error) {
	e := &model.QueryHistoryEntry{}
	var bodyJSON []byte
	var executedBy sql.NullString

	err := row.Scan(&e.ID, &e.ProjectID, &e.Collection, &bodyJSON, &e.ResultCount, &e.ExecutionMs, &executedBy, &e.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dbErrors.ErrQueryHistoryNotFound
		}
		return nil, fmt.Errorf("queryHistoryRepository.scan: %w", err)
	}
	if err := json.Unmarshal(bodyJSON, &e.Body); err != nil {
		return nil, err
	}
	if executedBy.Valid {
		e.ExecutedBy = &executedBy.String
	}
	return e, nil
}

func (r *queryHistoryRepository) scanRow(rows *sql.Rows) (*model.QueryHistoryEntry, error) {
	e := &model.QueryHistoryEntry{}
	var bodyJSON []byte
	var executedBy sql.NullString

	err := rows.Scan(&e.ID, &e.ProjectID, &e.Collection, &bodyJSON, &e.ResultCount, &e.ExecutionMs, &executedBy, &e.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("queryHistoryRepository.scanRow: %w", err)
	}
	if err := json.Unmarshal(bodyJSON, &e.Body); err != nil {
		return nil, err
	}
	if executedBy.Valid {
		e.ExecutedBy = &executedBy.String
	}
	return e, nil
}
