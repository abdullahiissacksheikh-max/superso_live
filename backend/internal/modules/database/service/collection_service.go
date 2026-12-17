package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

// LegacyCollectionMutationService exposes startup recorder wiring without
// changing application authorization or the public runtime method signatures.
type LegacyCollectionMutationService interface {
	CollectionService
	SetMutationRecorder(repository.CollectionMutationRecorder)
}

func (s *collectionService) SetMutationRecorder(fn repository.CollectionMutationRecorder) {
	if r, ok := s.collRepo.(repository.LegacyCollectionRepository); ok {
		r.SetMutationRecorder(fn)
	}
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
	var c *model.Collection
	var err error
	repo, transactional := s.collRepo.(repository.LegacyCollectionRepository)
	rules, txRules := s.rules.(TransactionalRulesService)
	if transactional && (s.rules == nil || txRules) {
		err = repo.InProjectTx(ctx, projectID, func(tx *sql.Tx) error {
			return repo.RecordMutationTx(ctx, tx, projectID, "collections.upsert", path, func() error {
				var e error
				c, e = repo.UpsertTx(ctx, tx, projectID, path, name, parentPath)
				if e != nil {
					return e
				}
				if s.rules != nil {
					return rules.EnsureDefaultTx(ctx, tx, projectID, path, "system:collection-init")
				}
				return nil
			})
		})
	} else {
		c, err = s.collRepo.Upsert(ctx, projectID, path, name, parentPath)
		if err == nil && s.rules != nil {
			err = s.rules.EnsureDefault(ctx, projectID, path, "system:collection-init")
		}
	}
	if err != nil {
		return nil, err
	}
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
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
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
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

// ManagedCollectionService is the control-plane adapter boundary. Caller holds
// one transaction for resource state, deny-live rule heads and durable audit.
// Runtime Guard is mandatory even for trusted keys and cached realtime access.
type ManagedCollectionService interface {
	CollectionService
	Guard(context.Context, uuid.UUID, string) error
	ProvisionTx(context.Context, *sql.Tx, uuid.UUID, string, string, *string, *int64, string) (*model.Collection, error)
	SoftDeleteTx(context.Context, *sql.Tx, uuid.UUID, string, int64, string, string) (*model.Collection, error)
	RestoreTx(context.Context, *sql.Tx, uuid.UUID, string, int64, string) (*model.Collection, error)
}

func (s *collectionService) Guard(ctx context.Context, p uuid.UUID, path string) error {
	return guardCollection(ctx, s.collRepo, p, path)
}
func guardCollection(ctx context.Context, repo repository.CollectionRepository, p uuid.UUID, path string) error {
	if guard, ok := repo.(interface {
		Guard(context.Context, uuid.UUID, string) error
	}); ok {
		return guard.Guard(ctx, p, path)
	}
	// Existing synthetic repositories have no persisted managed collection state.
	return nil
}
func (s *collectionService) managedRepositories() (repository.ManagedCollectionRepository, TransactionalRulesService, error) {
	c, ok := s.collRepo.(repository.ManagedCollectionRepository)
	if !ok {
		return nil, nil, errors.New("managed collection repository unavailable")
	}
	r, ok := s.rules.(TransactionalRulesService)
	if !ok {
		return nil, nil, errors.New("transactional rules service unavailable")
	}
	return c, r, nil
}
func (s *collectionService) ProvisionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path, name string, parent *string, expected *int64, actor string) (*model.Collection, error) {
	if err := validator.ValidateCollectionPath(path); err != nil {
		return nil, err
	}
	parts := strings.Split(path, "/")
	if name == "" {
		name = parts[len(parts)-1]
	}
	var derived *string
	if len(parts) > 1 {
		v := strings.Join(parts[:len(parts)-1], "/")
		derived = &v
	}
	if parent != nil && (derived == nil || *parent != *derived) {
		return nil, model.ErrCollectionDependency
	}
	parent = derived
	repo, rules, err := s.managedRepositories()
	if err != nil {
		return nil, err
	}
	out, created, err := repo.ProvisionTx(ctx, tx, p, path, name, parent, expected)
	if err != nil {
		return nil, err
	}
	if !created {
		return out, nil
	}
	// expected zero refuses a hidden pre-existing rule scope rather than silently
	// replacing a developer's rule when metadata has not yet been created.
	zero := int64(0)
	draft, err := rules.SaveDraftTx(ctx, tx, p, &path, model.DefaultRuleSet, &zero, actor)
	if err != nil {
		return nil, err
	}
	if err = rules.DeployRevisionTx(ctx, tx, p, &path, &draft.HeadRevision, draft.Version, actor); err != nil {
		return nil, err
	}
	if err = collectionControlAudit(ctx, tx, p, path, "create", "provision", actor); err != nil {
		return nil, err
	}
	return out, nil
}
func (s *collectionService) SoftDeleteTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, expected int64, confirmation, actor string) (*model.Collection, error) {
	if err := validator.ValidateCollectionPath(path); err != nil {
		return nil, err
	}
	repo, rules, err := s.managedRepositories()
	if err != nil {
		return nil, err
	}
	if err = repository.LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	sources, err := rules.RoleSourcesTx(ctx, tx, p)
	if err != nil {
		return nil, err
	}
	for _, source := range sources {
		if source == path || strings.HasPrefix(source, path+"/") {
			return nil, model.ErrCollectionDependency
		}
	}
	if err = repository.PauseCollectionTTLTx(ctx, tx, p, path); err != nil {
		return nil, err
	}
	out, err := repo.MarkTombstoneTx(ctx, tx, p, path, expected, confirmation)
	if err != nil {
		return nil, err
	}
	if err = collectionControlAudit(ctx, tx, p, path, "delete", "soft_delete", actor); err != nil {
		return nil, err
	}
	return out, nil
}
func (s *collectionService) RestoreTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, expected int64, actor string) (*model.Collection, error) {
	if err := validator.ValidateCollectionPath(path); err != nil {
		return nil, err
	}
	repo, rules, err := s.managedRepositories()
	if err != nil {
		return nil, err
	}
	restored, err := repo.RestoreManagedTx(ctx, tx, p, path, expected)
	if err != nil {
		return nil, err
	}
	for _, collection := range restored {
		c := collection.Path
		draft, err := rules.SaveDraftTx(ctx, tx, p, &c, model.DefaultRuleSet, nil, actor)
		if err != nil {
			return nil, err
		}
		if err = rules.DeployRevisionTx(ctx, tx, p, &c, &draft.HeadRevision, draft.Version, actor); err != nil {
			return nil, err
		}
	}
	if err = collectionControlAudit(ctx, tx, p, path, "update", "restore_deny", actor); err != nil {
		return nil, err
	}
	return repo.GetManagedTx(ctx, tx, p, path)
}
func collectionControlAudit(ctx context.Context, tx *sql.Tx, p uuid.UUID, path, operation, action, actor string) error {
	metadata, err := json.Marshal(map[string]interface{}{"managed": true, "action": action})
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO db_audit_logs(project_id,collection,operation,actor_id,actor_type,result,metadata) VALUES($1,$2,$3,$4,'system','success',$5)`, p, path, operation, actor, metadata)
	return err
}
