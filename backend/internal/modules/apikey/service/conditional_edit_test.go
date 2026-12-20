package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/apikey/dto"
	keyErrors "superso.io/core/internal/modules/apikey/errors"
	"superso.io/core/internal/modules/apikey/model"
	keys "superso.io/core/internal/modules/apikey/repository"
	projects "superso.io/core/internal/modules/project/model"
	projectRepo "superso.io/core/internal/modules/project/repository"
)

type editOwner struct{ projectRepo.ProjectRepository }

func (editOwner) FindByID(_ context.Context, id, developerID uuid.UUID) (*projects.Project, error) {
	return &projects.Project{ID: id, DeveloperID: developerID}, nil
}

type editStore struct {
	keys.APIKeyRepository
	observed model.APIKey
	calls    int
}

func (s *editStore) FindByID(_ context.Context, id, pid uuid.UUID) (*model.APIKey, error) {
	item := s.observed
	return &item, nil
}
func (s *editStore) CompareAndUpdate(_ context.Context, old, next model.APIKey) (*model.APIKey, error) {
	s.calls++
	if old.ID != s.observed.ID || old.ProjectID != s.observed.ProjectID || old.TrustedServer || !old.UpdatedAt.Equal(s.observed.UpdatedAt) || next.TrustedServer || len(next.AllowedIPs) != 0 {
		return nil, errors.New("unexpected comparison or edit")
	}
	// Simulate the row changing between the service read and its update.
	return nil, keyErrors.ErrKeyEditConflict
}
func TestMetadataEditRequiresObservedTrustEvenWhenOmitted(t *testing.T) {
	s := &editStore{observed: model.APIKey{ID: uuid.New(), ProjectID: uuid.New(), UpdatedAt: time.Now().UTC()}}
	svc := NewAPIKeyService(s, editOwner{})
	off := false
	for _, value := range []*bool{nil, &off} {
		_, err := svc.Update(context.Background(), s.observed.ID, s.observed.ProjectID, uuid.New(), &dto.UpdateAPIKeyRequest{Name: "Metadata", TrustedServer: value})
		if !errors.Is(err, keyErrors.ErrKeyEditConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
	}
	if s.calls != 2 {
		t.Fatalf("guarded updates %d", s.calls)
	}
}
