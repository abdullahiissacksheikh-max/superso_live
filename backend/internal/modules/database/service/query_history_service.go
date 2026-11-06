package service

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

// QueryHistoryService records and retrieves queries executed from the admin
// dashboard's Query Engine screen. See model.QueryHistoryEntry's doc comment
// for why this is dashboard-only.
type QueryHistoryService interface {
	Record(ctx context.Context, projectID uuid.UUID, collection string, body model.SavedQueryBody, resultCount int, executionMs int64, executedBy string) error
	List(ctx context.Context, projectID uuid.UUID, limit int) ([]*model.QueryHistoryEntry, error)
	Get(ctx context.Context, projectID, id uuid.UUID) (*model.QueryHistoryEntry, error)
}

type queryHistoryService struct {
	repo repository.QueryHistoryRepository
}

func NewQueryHistoryService(repo repository.QueryHistoryRepository) QueryHistoryService {
	return &queryHistoryService{repo: repo}
}

func (s *queryHistoryService) Record(ctx context.Context, projectID uuid.UUID, collection string, body model.SavedQueryBody, resultCount int, executionMs int64, executedBy string) error {
	entry := &model.QueryHistoryEntry{
		ProjectID:   projectID,
		Collection:  collection,
		Body:        body,
		ResultCount: resultCount,
		ExecutionMs: executionMs,
	}
	if executedBy != "" {
		entry.ExecutedBy = &executedBy
	}
	return s.repo.Record(ctx, entry)
}

func (s *queryHistoryService) List(ctx context.Context, projectID uuid.UUID, limit int) ([]*model.QueryHistoryEntry, error) {
	return s.repo.List(ctx, projectID, limit)
}

func (s *queryHistoryService) Get(ctx context.Context, projectID, id uuid.UUID) (*model.QueryHistoryEntry, error) {
	return s.repo.Get(ctx, projectID, id)
}
