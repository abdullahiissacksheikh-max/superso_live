package storageservice

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

type metadataReader interface {
	MetadataDatabase() *sql.DB
	ReadFileMetadata(context.Context, uuid.UUID, uuid.UUID, int) (*storagemodel.FileMetadata, error)
	ReadFileMetadataInTransaction(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int) (*storagemodel.FileMetadata, error)
}

// MetadataDatabase permits the native broker to require the same stage database.
func (s *StorageServices) MetadataDatabase() *sql.DB {
	if s == nil {
		return nil
	}
	reader, ok := s.repo.(metadataReader)
	if !ok {
		return nil
	}
	return reader.MetadataDatabase()
}

// CheckFileMetadataAccess rechecks current native authorization in the caller's
// same-database transaction. No provider IO or nested pool connection occurs.
func (s *StorageServices) CheckFileMetadataAccess(ctx context.Context, tx *sql.Tx, id, projectID uuid.UUID, maxTextBytes int) error {
	if s == nil || tx == nil || s.MetadataDatabase() == nil {
		return storageerrors.ErrFileNotFound
	}
	reader, ok := s.repo.(metadataReader)
	if !ok {
		return storageerrors.ErrFileNotFound
	}
	row, err := reader.ReadFileMetadataInTransaction(ctx, tx, id, projectID, maxTextBytes)
	if err != nil || row == nil || row.ID != id || row.ProjectID != projectID || row.BucketID == uuid.Nil || row.SizeBytes < 0 || len(row.Name)+len(row.MIMEType) > maxTextBytes {
		return storageerrors.ErrFileNotFound
	}
	return nil
}

// GetFileMetadata is the native bounded, same-project active-bucket metadata
// read. It never loads a provider or arbitrary user metadata, signs URLs, or
// downloads bytes. Existing full DTO reads and repository interfaces are stable.
func (s *StorageServices) GetFileMetadata(ctx context.Context, id, projectID uuid.UUID, maxTextBytes int) (*storagemodel.FileMetadata, error) {
	if s == nil || s.repo == nil || id == uuid.Nil || projectID == uuid.Nil || maxTextBytes < 1 || maxTextBytes > 256<<10 {
		return nil, storageerrors.ErrFileNotFound
	}
	reader, ok := s.repo.(metadataReader)
	if !ok {
		return nil, storageerrors.ErrFileNotFound
	}
	row, err := reader.ReadFileMetadata(ctx, id, projectID, maxTextBytes)
	if err != nil || row == nil || row.ID != id || row.ProjectID != projectID || row.BucketID == uuid.Nil || row.SizeBytes < 0 || len(row.Name)+len(row.MIMEType) > maxTextBytes {
		return nil, storageerrors.ErrFileNotFound
	}
	return row, nil
}
