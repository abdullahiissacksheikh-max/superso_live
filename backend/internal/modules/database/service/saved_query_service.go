package service

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// SavedQueryService manages developer-saved, reusable query definitions for
// the dashboard's Query Engine screen. Admin-dashboard-only — see
// model.SavedQuery's doc comment for why this has no SDK/external-app
// surface.
type SavedQueryService interface {
	Create(ctx context.Context, projectID uuid.UUID, req *dto.CreateSavedQueryRequest, createdBy string) (*model.SavedQuery, error)
	Get(ctx context.Context, projectID, id uuid.UUID) (*model.SavedQuery, error)
	List(ctx context.Context, projectID uuid.UUID) ([]*model.SavedQuery, error)
	Rename(ctx context.Context, projectID, id uuid.UUID, name string) (*model.SavedQuery, error)
	SetFavorite(ctx context.Context, projectID, id uuid.UUID, favorite bool) (*model.SavedQuery, error)
	// Duplicate clones an existing saved query's collection/where/order_by/...
	// under a new name — a convenience for "save as", not a rename.
	Duplicate(ctx context.Context, projectID, id uuid.UUID, newName, createdBy string) (*model.SavedQuery, error)
	Delete(ctx context.Context, projectID, id uuid.UUID) error
}

type savedQueryService struct {
	repo repository.SavedQueryRepository
}

func NewSavedQueryService(repo repository.SavedQueryRepository) SavedQueryService {
	return &savedQueryService{repo: repo}
}

func (s *savedQueryService) Create(ctx context.Context, projectID uuid.UUID, req *dto.CreateSavedQueryRequest, createdBy string) (*model.SavedQuery, error) {
	if err := validator.ValidateSavedQueryName(req.Name); err != nil {
		return nil, err
	}
	if err := validator.ValidateCollectionPath(req.Collection); err != nil {
		return nil, err
	}
	// Reuses query_service.go's convertFilters/limit validation so a saved
	// query is validated by the exact same rules a live query is — no
	// separate, potentially-drifting validation path.
	filters, err := convertFilters(req.Where)
	if err != nil {
		return nil, err
	}
	limit, err := validator.ValidateQueryLimit(req.Limit)
	if err != nil {
		return nil, err
	}
	orderBy := make([]model.QueryOrderBy, 0, len(req.OrderBy))
	for _, o := range req.OrderBy {
		orderBy = append(orderBy, model.QueryOrderBy{Field: o.Field, Direction: o.Direction})
	}

	sq := &model.SavedQuery{
		ProjectID:  projectID,
		Name:       req.Name,
		Collection: req.Collection,
		Body: model.SavedQueryBody{
			Where:    filters,
			OrderBy:  orderBy,
			Limit:    limit,
			Select:   req.Select,
			Distinct: req.Distinct,
		},
	}
	if createdBy != "" {
		sq.CreatedBy = &createdBy
	}
	return s.repo.Create(ctx, sq)
}

func (s *savedQueryService) Get(ctx context.Context, projectID, id uuid.UUID) (*model.SavedQuery, error) {
	return s.repo.Get(ctx, projectID, id)
}

func (s *savedQueryService) List(ctx context.Context, projectID uuid.UUID) ([]*model.SavedQuery, error) {
	return s.repo.List(ctx, projectID)
}

func (s *savedQueryService) Rename(ctx context.Context, projectID, id uuid.UUID, name string) (*model.SavedQuery, error) {
	if err := validator.ValidateSavedQueryName(name); err != nil {
		return nil, err
	}
	return s.repo.Rename(ctx, projectID, id, name)
}

func (s *savedQueryService) SetFavorite(ctx context.Context, projectID, id uuid.UUID, favorite bool) (*model.SavedQuery, error) {
	return s.repo.SetFavorite(ctx, projectID, id, favorite)
}

func (s *savedQueryService) Duplicate(ctx context.Context, projectID, id uuid.UUID, newName, createdBy string) (*model.SavedQuery, error) {
	if err := validator.ValidateSavedQueryName(newName); err != nil {
		return nil, err
	}
	original, err := s.repo.Get(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	clone := &model.SavedQuery{
		ProjectID:  projectID,
		Name:       newName,
		Collection: original.Collection,
		Body:       original.Body,
	}
	if createdBy != "" {
		clone.CreatedBy = &createdBy
	}
	return s.repo.Create(ctx, clone)
}

func (s *savedQueryService) Delete(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.Delete(ctx, projectID, id)
}
