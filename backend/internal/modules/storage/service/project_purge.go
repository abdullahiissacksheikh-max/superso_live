package storageservice

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	storageprovider "superso.io/core/internal/modules/storage/provider"

	storagerepository "superso.io/core/internal/modules/storage/repository"
)

// projectPurger is implemented by the PostgreSQL storage repository
// (repository/project_purge.go). It is asserted rather than added to the
// StorageRepository interface so the storage module's public contract does
// not change.
type projectPurger interface {
	ListFilesForPurge(ctx context.Context, projectID, afterID uuid.UUID, limit int) ([]storagerepository.PurgeFile, error)
	HardDeleteFileRow(ctx context.Context, id, projectID uuid.UUID) error
}

// PurgeResult reports a project's object purge.
type PurgeResult struct {
	Deleted int
	Failed  int
	// FirstError is a safe summary of the first provider failure (no
	// credentials or object contents).
	FirstError string
}

const purgeBatch = 200

// PurgeProjectObjects removes every stored object of a project from its
// storage provider (e.g. Cloudinary) while the project's provider
// credentials still exist — they are removed with the project row. Each
// object's row is deleted only after its provider object was removed, so the
// operation is resumable and idempotent: a retry handles only what is left.
// Objects whose provider cannot delete them are counted in Failed and kept.
// Used only by project deletion.
func (s *StorageServices) PurgeProjectObjects(ctx context.Context, projectID uuid.UUID) (PurgeResult, error) {
	var res PurgeResult
	pr, ok := s.repo.(projectPurger)
	if !ok {
		return res, fmt.Errorf("storage: repository does not support project purge")
	}
	if s.MetadataDatabase() != nil {
		if err := s.drainUploads(ctx, projectID); err != nil {
			return res, err
		}
	}
	providers := map[string]storageprovider.Provider{}
	providerErr := map[string]error{}
	after := uuid.Nil
	for {
		files, err := pr.ListFilesForPurge(ctx, projectID, after, purgeBatch)
		if err != nil {
			return res, err
		}
		if len(files) == 0 {
			return res, nil
		}
		for _, f := range files {
			after = f.ID
			if f.ProviderID != "" {
				provider, ok := providers[f.Provider]
				err := providerErr[f.Provider]
				if !ok && err == nil {
					provider, err = s.exactProvider(ctx, projectID, f.Provider)
					providers[f.Provider], providerErr[f.Provider] = provider, err
				}
				if err == nil {
					err = deleteVerified(ctx, provider, f)
				}
				if err != nil {
					res.Failed++
					if res.FirstError == "" {
						res.FirstError = err.Error()
					}
					slog.Warn("storage: project purge could not delete object",
						"project_id", projectID, "file_id", f.ID, "provider", f.Provider, "error", err)
					continue
				}
			}
			if err := pr.HardDeleteFileRow(ctx, f.ID, projectID); err != nil {
				return res, err
			}
			res.Deleted++
		}
	}
}

// verifiedDestroyer is implemented by providers that can confirm an object
// is gone (Cloudinary: DestroyVerified).
type verifiedDestroyer interface {
	DestroyVerified(ctx context.Context, providerID, mimeType string) error
}

// deleteVerified removes one object, requiring confirmation from the
// provider. Other providers use their idempotent Delete contract.
func deleteVerified(ctx context.Context, p storageprovider.Provider, f storagerepository.PurgeFile) error {
	if v, ok := p.(verifiedDestroyer); ok {
		return v.DestroyVerified(ctx, f.ProviderID, f.MimeType)
	}
	return p.Delete(ctx, f.ProviderID)
}

// exactProvider builds the provider an object was stored with, from that
// provider's saved configuration even if it is currently disabled. Unlike
// loadProvider there is no fallback to the project default: deleting through
// a different provider could not remove the object.
func (s *StorageServices) exactProvider(ctx context.Context, projectID uuid.UUID, name string) (storageprovider.Provider, error) {
	pc, err := s.repo.GetProviderConfig(ctx, projectID, name)
	if err != nil {
		return nil, fmt.Errorf("storage: no saved %s configuration for this project", name)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(pc.Config, &raw); err != nil {
		return nil, fmt.Errorf("storage: corrupt %s configuration", name)
	}
	return buildProvider(name, raw)
}
