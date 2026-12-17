package storagerepository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

// ReadFileMetadata checks both independent tenant foreign keys in one native
// query. Bounds apply in PostgreSQL before returning text; unrelated JSONB,
// provider identifiers and URLs are not selected or decoded.
func (r *storageRepository) ReadFileMetadata(ctx context.Context, id, projectID uuid.UUID, maxTextBytes int) (*storagemodel.FileMetadata, error) {
	if r == nil || r.db == nil || id == uuid.Nil || projectID == uuid.Nil || maxTextBytes < 1 || maxTextBytes > 256<<10 {
		return nil, sql.ErrNoRows
	}
	return readFileMetadata(ctx, r.db, id, projectID, maxTextBytes)
}

func (r *storageRepository) MetadataDatabase() *sql.DB {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.DB
}

func (r *storageRepository) ReadFileMetadataInTransaction(ctx context.Context, tx *sql.Tx, id, projectID uuid.UUID, maxTextBytes int) (*storagemodel.FileMetadata, error) {
	if r.MetadataDatabase() == nil || tx == nil || id == uuid.Nil || projectID == uuid.Nil || maxTextBytes < 1 || maxTextBytes > 256<<10 {
		return nil, sql.ErrNoRows
	}
	return readFileMetadata(ctx, tx, id, projectID, maxTextBytes)
}

type metadataQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readFileMetadata(ctx context.Context, query metadataQuery, id, projectID uuid.UUID, maxTextBytes int) (*storagemodel.FileMetadata, error) {
	var out storagemodel.FileMetadata
	err := query.QueryRowContext(ctx, `SELECT f.id,f.project_id,f.bucket_id,f.name,f.mime_type,f.size_bytes
	 FROM storage_files f JOIN storage_buckets b ON b.id=f.bucket_id AND b.project_id=f.project_id
	 WHERE f.id=$1 AND f.project_id=$2 AND NOT f.is_deleted AND f.deleted_at IS NULL
	 AND b.is_active AND b.visibility IN ('public','private') AND f.size_bytes>=0
	 AND octet_length(f.name)::bigint+octet_length(f.mime_type)::bigint<=$3`, id, projectID, maxTextBytes).Scan(&out.ID, &out.ProjectID, &out.BucketID, &out.Name, &out.MIMEType, &out.SizeBytes)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
