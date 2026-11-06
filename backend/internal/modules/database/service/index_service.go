package service

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
	dbErrors "superso.io/core/internal/modules/database/errors"
)

// IndexService manages index lifecycle.
type IndexService interface {
	Create(ctx context.Context, projectID uuid.UUID, idx *model.Index) (*model.Index, error)
	Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error)
	List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error)
	ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Index, error)
	Enable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
	Disable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
	// Rename updates only an index's name (see IndexRepository.Rename for why
	// fields/index_type/collection aren't changeable through this method).
	Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error)
	Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
}

type indexService struct {
	repo repository.IndexRepository
}

func NewIndexService(repo repository.IndexRepository) IndexService {
	return &indexService{repo: repo}
}

func (s *indexService) Create(ctx context.Context, projectID uuid.UUID, idx *model.Index) (*model.Index, error) {
	if err := validator.ValidateIndexName(idx.Name); err != nil {
		return nil, err
	}
	if err := validator.ValidateCollectionPath(idx.Collection); err != nil {
		return nil, err
	}
	if len(idx.Fields) == 0 {
		return nil, dbErrors.ErrIndexInvalid
	}
	// Validate index type
	switch idx.IndexType {
	case model.IndexTypeSingleField, model.IndexTypeComposite, model.IndexTypeUnique,
		model.IndexTypeText, model.IndexTypeTTL:
		// valid
	default:
		return nil, dbErrors.ErrIndexTypeUnknown
	}

	idx.ProjectID = projectID
	idx.Status = model.IndexStatusReady // simplified: we don't build PG indexes here yet

	return s.repo.Create(ctx, idx)
}

func (s *indexService) Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error) {
	return s.repo.Get(ctx, projectID, id)
}

func (s *indexService) List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error) {
	return s.repo.List(ctx, projectID, collection)
}

func (s *indexService) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Index, error) {
	return s.repo.ListAll(ctx, projectID)
}

func (s *indexService) Enable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	return s.repo.UpdateStatus(ctx, id, model.IndexStatusReady, nil)
}

func (s *indexService) Disable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	return s.repo.UpdateStatus(ctx, id, model.IndexStatusDisabled, nil)
}

func (s *indexService) Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error) {
	if err := validator.ValidateIndexName(name); err != nil {
		return nil, err
	}
	return s.repo.Rename(ctx, projectID, id, name)
}

func (s *indexService) Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	return s.repo.Delete(ctx, projectID, id)
}
