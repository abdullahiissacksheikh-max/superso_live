package storagerepository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// PurgeFile is a stored object that must be removed from its provider when
// its project is deleted.
type PurgeFile struct {
	ID         uuid.UUID
	Provider   string
	ProviderID string
	MimeType   string
}

// ListFilesForPurge returns every file row of a project — including
// soft-deleted rows, whose provider object may still exist — bounded by
// limit. Used only by project deletion.
// Keyset-paginated by id (after > afterID) so every row is visited exactly
// once per purge pass, whether or not earlier rows could be deleted.
func (r *storageRepository) ListFilesForPurge(ctx context.Context, projectID, afterID uuid.UUID, limit int) ([]PurgeFile, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, provider, provider_id, mime_type FROM storage_files
		 WHERE project_id = $1 AND id > $2 ORDER BY id LIMIT $3`,
		projectID, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("storageRepo.ListFilesForPurge: %w", err)
	}
	defer rows.Close()
	var out []PurgeFile
	for rows.Next() {
		var f PurgeFile
		if err := rows.Scan(&f.ID, &f.Provider, &f.ProviderID, &f.MimeType); err != nil {
			return nil, fmt.Errorf("storageRepo.ListFilesForPurge scan: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// HardDeleteFileRow removes one file row after its provider object was
// removed, recording purge progress so a retried project deletion does not
// repeat finished work.
func (r *storageRepository) HardDeleteFileRow(ctx context.Context, id, projectID uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM storage_files WHERE id = $1 AND project_id = $2`, id, projectID); err != nil {
		return fmt.Errorf("storageRepo.HardDeleteFileRow: %w", err)
	}
	return nil
}
