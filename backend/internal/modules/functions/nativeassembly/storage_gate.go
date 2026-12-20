package nativeassembly

import (
	"context"
	"database/sql"
	"os"

	"github.com/google/uuid"
	"superso.io/core/internal/config"
	"superso.io/core/internal/modules/functions/workerengine"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

// Refuse metadata callbacks without disabling unrelated broker capabilities.
type unavailableStorage struct{ db *sql.DB }

func (d unavailableStorage) MetadataDatabase() *sql.DB { return d.db }
func (unavailableStorage) GetFileMetadata(context.Context, uuid.UUID, uuid.UUID, int) (*storagemodel.FileMetadata, error) {
	return nil, workerengine.ErrUnavailable
}
func (unavailableStorage) CheckFileMetadataAccess(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int) error {
	return workerengine.ErrUnavailable
}
func applyStorageGate(c *Config) error {
	enabled, err := config.StorageEnabled(os.Getenv("APP_ENV"))
	if err != nil {
		return err
	}
	if !enabled {
		c.Storage = unavailableStorage{c.DB}
	}
	return nil
}
