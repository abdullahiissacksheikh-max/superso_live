package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// Event type strings for collection lifecycle changes, published to
// realtime subscribers of `database:<collection>` (the same channel a
// client watching that collection's documents is already on — see
// publishDatabaseEvent below). Documented in docs/realtime.md §11
// ("Database Event Types") but, before this, never actually published by
// anything: CollectionService.Create/Delete never called into realtime at
// all, unlike document events which were wired up earlier. Any client
// subscribed to a `database:*` channel waiting for these would have waited
// forever.
const (
	eventCollectionCreated = "database.collection.created"
	eventCollectionDeleted = "database.collection.deleted"
)

// CollectionService manages collection lifecycle operations.
type CollectionService interface {
	Create(ctx context.Context, projectID uuid.UUID, path, name string, parentPath *string) (*model.Collection, error)
	Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Collection, error)
	List(ctx context.Context, projectID uuid.UUID, parentPath *string) ([]*model.Collection, error)
	Delete(ctx context.Context, projectID uuid.UUID, path string) error
	PurgeOwned(ctx context.Context, projectID, developerID uuid.UUID, path, confirmationName string) error
	RefreshCounts(ctx context.Context, projectID uuid.UUID, path string) error
	// SetRealtimeNotifier wires the realtime database-event bridge. Safe to
	// leave unset (nil) — publish calls are skipped when no notifier is
	// configured. Mirrors DocumentService.SetRealtimeNotifier.
	SetRealtimeNotifier(n RealtimeNotifier)
}

type collectionService struct {
	collRepo repository.CollectionRepository
	rules    RulesService
	audit    AuditService
	usage    UsageService
	realtime RealtimeNotifier
}

func NewCollectionService(collRepo repository.CollectionRepository, rules RulesService, audit AuditService, usage UsageService) CollectionService {
	return &collectionService{collRepo: collRepo, rules: rules, audit: audit, usage: usage}
}

func (s *collectionService) SetRealtimeNotifier(n RealtimeNotifier) {
	s.realtime = n
}

// publishCollectionEvent broadcasts a collection lifecycle event, if a
// realtime notifier has been wired in. Passes an empty docID — there is no
// document to scope to — so only the collection-level channel
// (`database:<path>`) receives it; see the docID-empty guard in
// RealtimeServices.PublishDatabaseEvent. `data` is deliberately a plain map
// rather than requiring a full `*model.Collection`, since Delete has no
// collection object left to describe once the row is gone.
func (s *collectionService) publishCollectionEvent(projectID uuid.UUID, eventType, path string, data map[string]interface{}) {
	if s.realtime == nil {
		return
	}
	s.realtime.PublishDatabaseEvent(projectID, eventType, path, "", data)
}

func (s *collectionService) Create(ctx context.Context, projectID uuid.UUID, path, name string, parentPath *string) (*model.Collection, error) {
	if err := validator.ValidateCollectionPath(path); err != nil {
		return nil, err
	}
	if name == "" {
		// Derive name from last path segment.
		parts := strings.Split(path, "/")
		name = parts[len(parts)-1]
	}
	c, err := s.collRepo.Upsert(ctx, projectID, path, name, parentPath)
	if err != nil {
		return nil, err
	}
	// Collection-initialization lifecycle: a newly created (or renamed —
	// Create is also called by UpdateCollection/UpsertRules callers as an
	// upsert) collection must never be silently deny-all until someone
	// remembers to open the Rules page. EnsureDefault is a no-op for any
	// collection that already has its own rule row, so this never disturbs
	// an admin's existing configuration; it only fills the gap for
	// collections that have never been configured at all. Synchronous (not
	// fire-and-forget like the audit/realtime side effects below) because,
	// unlike those, this is load-bearing: the whole point is that the
	// collection is immediately writable, so a silent failure here would
	// silently defeat that guarantee.
	if s.rules != nil {
		if err := s.rules.EnsureDefault(ctx, projectID, path, "system:collection-init"); err != nil {
			return nil, err
		}
	}
	go func() {
		s.audit.LogCollection(context.Background(), projectID, path, model.AuditCreate)
		s.publishCollectionEvent(projectID, eventCollectionCreated, path, map[string]interface{}{
			"path":           c.Path,
			"name":           c.Name,
			"parent_path":    c.ParentPath,
			"document_count": c.DocumentCount,
		})
	}()
	return c, nil
}

func (s *collectionService) Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Collection, error) {
	return s.collRepo.Get(ctx, projectID, path)
}

func (s *collectionService) List(ctx context.Context, projectID uuid.UUID, parentPath *string) ([]*model.Collection, error) {
	return s.collRepo.List(ctx, projectID, parentPath)
}

func (s *collectionService) Delete(ctx context.Context, projectID uuid.UUID, path string) error {
	if err := validator.ValidateCollectionPath(path); err != nil {
		return err
	}
	if err := s.collRepo.Delete(ctx, projectID, path); err != nil {
		return err
	}
	go func() {
		s.audit.LogCollection(context.Background(), projectID, path, model.AuditDelete)
		s.publishCollectionEvent(projectID, eventCollectionDeleted, path, map[string]interface{}{
			"path": path,
		})
	}()
	return nil
}

func (s *collectionService) RefreshCounts(ctx context.Context, projectID uuid.UUID, path string) error {
	return s.collRepo.UpdateCounts(ctx, projectID, path)
}

func (s *collectionService) PurgeOwned(ctx context.Context, projectID, developerID uuid.UUID, path, confirmationName string) error {
	if err := validator.ValidateCollectionPath(path); err != nil {
		return err
	}
	if err := s.collRepo.PurgeOwned(ctx, projectID, developerID, path, confirmationName); err != nil {
		return err
	}
	s.publishCollectionEvent(projectID, eventCollectionDeleted, path, map[string]interface{}{"path": path})
	return nil
}
