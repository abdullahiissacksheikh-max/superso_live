package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
)

// PurgeOwned is the dashboard-only permanent deletion contract. The SDK's
// existing soft-delete operation remains separate. A single PostgreSQL bulk
// delete has no SDK batch limit, and document history is removed by its FK
// cascade. All changes, including the content-free audit record, commit together.
func (r *collectionRepository) PurgeOwned(ctx context.Context, projectID, developerID uuid.UUID, path, confirmationName string) error {
	if developerID == uuid.Nil {
		return dbErrors.ErrAccessDenied
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL lock_timeout = '5s'`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `SET LOCAL statement_timeout = '60s'`); err != nil {
		return err
	}
	var owner uuid.UUID
	// SHARE prevents ownership changes/deletion while remaining compatible
	// with the KEY SHARE locks taken by ordinary document foreign-key checks.
	err = tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id = $1 FOR SHARE`, projectID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return dbErrors.ErrAccessDenied
	}
	if err != nil {
		return err
	}
	if owner != developerID {
		return dbErrors.ErrAccessDenied
	}

	// Existing SDK batch writes bypass collection services. Table write locks
	// therefore protect the entire deletion from concurrent descendant inserts
	// through every current writer. Reads continue; lock waits fail truthfully.
	if _, err = tx.ExecContext(ctx, `LOCK TABLE db_collections, db_documents, db_document_history IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return err
	}
	var name string
	err = tx.QueryRowContext(ctx, `SELECT name FROM db_collections WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE`, projectID, path).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return dbErrors.ErrCollectionNotFound
	}
	if err != nil {
		return err
	}
	if confirmationName == "" || confirmationName != name {
		return &dbErrors.DatabaseError{Code: "COLLECTION_CONFIRMATION_REQUIRED", Message: "type the exact collection name to permanently delete this collection", StatusCode: 400}
	}
	// left(...)=prefix performs literal matching: underscores in valid collection
	// names must never act as LIKE wildcards and delete a sibling collection.
	result, err := tx.ExecContext(ctx, `DELETE FROM db_documents WHERE project_id = $1 AND (collection = $2 OR left(collection, length($2) + 1) = $2 || '/')`, projectID, path)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM db_collections WHERE project_id = $1 AND (path = $2 OR left(path, length($2) + 1) = $2 || '/')`, projectID, path); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO db_audit_logs (project_id, collection, operation, actor_id, actor_type, docs_affected, result, metadata) VALUES ($1, $2, 'delete', $3, 'dashboard', $4, 'success', '{"permanent":true,"recursive":true}'::jsonb)`, projectID, path, developerID.String(), count); err != nil {
		return err
	}
	return tx.Commit()
}
