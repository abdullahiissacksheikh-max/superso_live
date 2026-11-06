package service

import (
	"context"

	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	projectRepo "superso.io/core/internal/modules/project/repository"
)

// projectOwnershipChecker is a thin interface wrapping projectRepository so
// that auth services can validate project ownership without importing the full
// project service. All auth services share the same concrete instance.
type projectOwnershipChecker struct {
	repo projectRepo.ProjectRepository
}

// newProjectOwnershipChecker wraps a ProjectRepository.
func newProjectOwnershipChecker(repo projectRepo.ProjectRepository) projectOwnershipChecker {
	return projectOwnershipChecker{repo: repo}
}

// assertOwnership returns nil if the project belongs to developerID.
// Returns ErrProjectNotFound or ErrNotProjectOwner on failure.
func (c *projectOwnershipChecker) assertOwnership(ctx context.Context, projectID, developerID uuid.UUID) error {
	proj, err := c.repo.FindByID(ctx, projectID, developerID)
	if err != nil {
		return authErrors.ErrProjectNotFound
	}
	if proj.DeveloperID != developerID {
		return authErrors.ErrNotProjectOwner
	}
	return nil
}
