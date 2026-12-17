package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/authz"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
)

// PurgeOwned is the dashboard-only permanent deletion contract. The SDK's
// existing soft-delete operation remains separate. A single PostgreSQL bulk
// delete has no SDK batch limit, and document history is removed by its FK
// cascade. All changes, including the content-free audit record, commit together.
func purgeOwner(ctx context.Context, tx *sql.Tx, projectID, developerID uuid.UUID) error {
	if developerID == uuid.Nil {
		return dbErrors.ErrAccessDenied
	}
	var owner uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1 FOR SHARE`, projectID).Scan(&owner)
	if errors.Is(e, sql.ErrNoRows) {
		return dbErrors.ErrAccessDenied
	}
	if e != nil {
		return e
	}
	if owner != developerID {
		return dbErrors.ErrAccessDenied
	}
	return nil
}
func purgeLimits(ctx context.Context, tx *sql.Tx) error {
	if _, e := tx.ExecContext(ctx, `SET LOCAL lock_timeout='5s';SET LOCAL statement_timeout='60s'`); e != nil {
		return e
	}
	return nil
}
func (r *collectionRepository) PurgeOwned(ctx context.Context, projectID, developerID uuid.UUID, path, confirmationName string) error {
	tx, e := r.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = purgeLimits(ctx, tx); e != nil {
		return e
	}
	if e = purgeOwner(ctx, tx, projectID, developerID); e != nil {
		return e
	}
	if e = LockRuleProject(ctx, tx, projectID); e != nil {
		return e
	}
	ctx = authz.WithMutationDetails(ctx, developerID.String(), "collections.purge", path)
	if e = r.RecordMutationTx(ctx, tx, projectID, "collections.purge", path, func() error { return r.PurgeOwnedTx(ctx, tx, projectID, developerID, path, confirmationName) }); e != nil {
		return e
	}
	return tx.Commit()
}

// Caller must establish owner identity before the graph fence. This method
// shares the caller's transaction and never runs a nested recorder or DDL.
func (r *collectionRepository) PurgeOwnedTx(ctx context.Context, tx *sql.Tx, projectID, developerID uuid.UUID, path, confirmationName string) error {
	if e := purgeLimits(ctx, tx); e != nil {
		return e
	}
	if e := purgeOwner(ctx, tx, projectID, developerID); e != nil {
		return e
	}
	if e := LockRuleProject(ctx, tx, projectID); e != nil {
		return e
	}
	if e := r.GuardTx(ctx, tx, projectID, path); e != nil {
		return NormalizeCollectionError(e)
	}
	var dependencies bool
	if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM db_indexes WHERE project_id=$1 AND (collection=$2 OR left(collection,length($2)+1)=$2||'/') AND (physical_verified OR constraint_enforced OR pg_index_name IS NOT NULL OR jsonb_array_length(physical_names)>0 OR (implementation_state<>'legacy_definition' AND state<>'deleted')))`, projectID, path).Scan(&dependencies); e != nil {
		return e
	}
	if dependencies {
		return &dbErrors.DatabaseError{Code: "COLLECTION_DEPENDENCY", Message: "retire managed index dependencies before permanently deleting the collection", StatusCode: 409}
	}
	// SQL writers acquire a relation lock before their trigger's graph guard.
	// Never wait for their table lock while holding the exclusive graph fence.
	if _, e := tx.ExecContext(ctx, `LOCK TABLE db_collections,db_documents,db_document_history IN SHARE ROW EXCLUSIVE MODE NOWAIT`); e != nil {
		var pg *pgconn.PgError
		if errors.As(e, &pg) && pg.Code == "55P03" {
			return &dbErrors.DatabaseError{Code: "COLLECTION_BUSY", Message: "collection is busy; retry after active writes complete", StatusCode: 409}
		}
		return e
	}
	var name string
	err := tx.QueryRowContext(ctx, `SELECT name FROM db_collections WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE`, projectID, path).Scan(&name)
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
	return nil
}
