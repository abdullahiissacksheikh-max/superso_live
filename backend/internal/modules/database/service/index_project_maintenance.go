package service

import (
	"context"
	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/repository"
)

// ProjectIndexMaintenanceService is an internal project-deletion lifecycle port.
// It is not available to runtime SDK credentials or a new public endpoint.
type ProjectIndexMaintenanceService interface {
	SetProjectMaintenanceAudit(repository.IndexMaintenanceAudit)
	CleanupProjectIndexes(context.Context, uuid.UUID) error
}

func (s *indexService) SetProjectMaintenanceAudit(a repository.IndexMaintenanceAudit) {
	if r, ok := s.repo.(repository.ProjectIndexMaintenanceRepository); ok {
		r.SetProjectMaintenanceAudit(a)
	}
}
func (s *indexService) CleanupProjectIndexes(ctx context.Context, p uuid.UUID) error {
	r, ok := s.repo.(repository.ProjectIndexMaintenanceRepository)
	if !ok {
		return &dbErrors.DatabaseError{Code: "PROJECT_INDEX_MAINTENANCE", Message: "project index maintenance unavailable", StatusCode: 409}
	}
	return r.CleanupProjectIndexes(ctx, p)
}
