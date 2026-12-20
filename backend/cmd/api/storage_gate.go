package main

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
)

// Keep the project teardown fence even when the provider is deliberately
// unavailable. Never cascade away evidence needed for external cleanup.
func requireEmptyStorage(ctx context.Context, db *sql.DB, project uuid.UUID) error {
	var empty bool
	if db == nil || project == uuid.Nil {
		return errors.New("storage cleanup unavailable")
	}
	err := db.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT FROM public.storage_files WHERE project_id=$1)
 AND NOT EXISTS(SELECT FROM public.storage_uploads WHERE project_id=$1)
 AND NOT EXISTS(SELECT FROM public.storage_upload_intents WHERE project_id=$1)`, project).Scan(&empty)
	if err != nil || !empty {
		return errors.New("storage cleanup unavailable")
	}
	return nil
}
