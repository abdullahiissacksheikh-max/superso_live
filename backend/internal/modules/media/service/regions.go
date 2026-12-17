package service

import (
	"context"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// ListRegions returns all configured regions for a project (F11).
func (s *MediaServices) ListRegions(ctx context.Context, projectID uuid.UUID) ([]*model.MediaRegion, error) {
	return s.store.ListRegions(ctx, projectID)
}

// GetRegion returns a single region by ID, scoped to the project.
func (s *MediaServices) GetRegion(ctx context.Context, projectID, regionID uuid.UUID) (*model.MediaRegion, error) {
	r, err := s.store.GetRegion(ctx, projectID, regionID)
	if err == repository.ErrNotFound {
		return nil, mediaerr.New(mediaerr.CodeNotFound, "region not found")
	}
	return r, err
}

// UpsertRegion creates or updates a region by name within a project.
func (s *MediaServices) UpsertRegion(ctx context.Context, projectID uuid.UUID, name, admissionMode string, relayEnabled bool, maxRelayHops int, displayName *string) (*model.MediaRegion, error) {
	if admissionMode == "" {
		admissionMode = model.RegionAdmissionPreferred
	}
	if maxRelayHops < 1 {
		maxRelayHops = 1
	}
	r := &model.MediaRegion{
		ProjectID:     projectID,
		Name:          name,
		DisplayName:   displayName,
		AdmissionMode: admissionMode,
		RelayEnabled:  relayEnabled,
		MaxRelayHops:  maxRelayHops,
	}
	return s.store.UpsertRegion(ctx, r)
}

// DeleteRegion removes a region by ID, scoped to the project.
func (s *MediaServices) DeleteRegion(ctx context.Context, projectID, regionID uuid.UUID) error {
	err := s.store.DeleteRegion(ctx, projectID, regionID)
	if err == repository.ErrNotFound {
		return mediaerr.New(mediaerr.CodeNotFound, "region not found")
	}
	return err
}

// SelectAdmissionRegion returns the best available region for a new session.
// Returns nil when no regions are configured (single-node embedded mode).
func (s *MediaServices) SelectAdmissionRegion(ctx context.Context, projectID uuid.UUID, preferredName string) (*model.MediaRegion, error) {
	return s.store.SelectAdmissionRegion(ctx, projectID, preferredName)
}
