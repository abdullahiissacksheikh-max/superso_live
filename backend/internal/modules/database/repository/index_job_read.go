package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
)

// IndexJobsTx reads durable operation bindings in the activation transaction.
// Lifecycle writers keep the actual metadata/physical fencing responsibility.
func IndexJobsTx(ctx context.Context, tx *sql.Tx, project, operation uuid.UUID) ([]model.IndexJob, error) {
	rows, err := tx.QueryContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2 ORDER BY id`, project, operation)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []model.IndexJob{}
	for rows.Next() {
		job, err := scanIndexJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, *job)
	}
	return jobs, rows.Err()
}
