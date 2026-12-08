package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	stderrors "errors"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// RealtimeNotifier is the narrow interface the database module depends on
// to publish document change events to realtime subscribers. It is
// implemented by `realtime/service.RealtimeServices.PublishDatabaseEvent` —
// the database module never imports the realtime package directly, so
// there is no module dependency cycle. It is wired in via
// `SetRealtimeNotifier` (see database_service.go) after both modules are
// constructed in backend/cmd/api/main.go.
//
// Before this was wired up, `docs/realtime.md` §8/§14 documented
// `database:<collection>` events (`database.document.created` etc.) that
// were never actually published anywhere — every subscription to a
// `database:*` channel would wait forever for an event that never arrived,
// which is the root cause of reported "Realtime timeout" symptoms.
//
// Note: publishing here is NOT gated by the project's `realtime_enabled`
// database setting (docs/database.md §13). That flag is currently inert
// everywhere in this codebase — stored and returned by the settings API,
// but never read by any consumer — so gating on it here would silently
// make this fix a no-op for every existing project (the column defaults
// to `false`). If per-project opt-in/opt-out enforcement is wanted, that
// is a natural follow-up once the Realtime module itself is audited.
type RealtimeNotifier interface {
	PublishDatabaseEvent(projectID uuid.UUID, eventType, collection, docID string, data interface{})
}

// Event type strings published to realtime subscribers — must match
// docs/realtime.md §8/§14 exactly, since SDK clients switch/listen on
// these literal strings.
const (
	eventDocumentCreated  = "database.document.created"
	eventDocumentUpdated  = "database.document.updated"
	eventDocumentPatched  = "database.document.patched"
	eventDocumentDeleted  = "database.document.deleted"
	eventDocumentRestored = "database.document.restored"
)

// DocumentService manages document CRUD, versioning, and history.
type DocumentService interface {
	Create(ctx context.Context, projectID uuid.UUID, collection, docID string, data map[string]interface{}, createdBy *string) (*model.Document, error)
	Get(ctx context.Context, projectID uuid.UUID, collection, docID string) (*model.Document, error)
	Update(ctx context.Context, projectID uuid.UUID, collection, docID string, data map[string]interface{}, updatedBy *string) (*model.Document, error)
	Patch(ctx context.Context, projectID uuid.UUID, collection, docID string, patch map[string]interface{}, updatedBy *string) (*model.Document, error)
	Delete(ctx context.Context, projectID uuid.UUID, collection, docID string, deletedBy *string) error
	Restore(ctx context.Context, projectID uuid.UUID, collection, docID string) (*model.Document, error)
	// GetAny returns a document including a soft-deleted one (ARCH-08).
	GetAny(ctx context.Context, projectID uuid.UUID, collection, docID string) (*model.Document, error)
	HardDelete(ctx context.Context, projectID uuid.UUID, collection, docID string) error
	List(ctx context.Context, projectID uuid.UUID, collection string, limit, offset int) ([]*model.Document, int64, error)
	History(ctx context.Context, projectID uuid.UUID, collection, docID string, limit int) ([]*model.DocumentHistory, error)
	RestoreVersion(ctx context.Context, projectID uuid.UUID, collection, docID string, version int64, restoredBy *string) (*model.Document, error)
	// SetRealtimeNotifier wires the realtime database-event bridge. Safe to
	// leave unset (nil) — publish calls are skipped when no notifier is
	// configured, e.g. in tests that construct DocumentService directly.
	SetRealtimeNotifier(n RealtimeNotifier)
}

type documentService struct {
	docRepo      repository.DocumentRepository
	collRepo     repository.CollectionRepository
	settingsRepo repository.SettingsRepository
	audit        AuditService
	usage        UsageService
	realtime     RealtimeNotifier
}

func NewDocumentService(
	docRepo repository.DocumentRepository,
	collRepo repository.CollectionRepository,
	settingsRepo repository.SettingsRepository,
	audit AuditService,
	usage UsageService,
) DocumentService {
	return &documentService{
		docRepo:      docRepo,
		collRepo:     collRepo,
		settingsRepo: settingsRepo,
		audit:        audit,
		usage:        usage,
	}
}

// DocRealtimeNotifier is a RealtimeNotifier that also accepts the changed
// document's owner and data for per-document filtering (F7).
type DocRealtimeNotifier interface {
	PublishDatabaseDocEvent(projectID uuid.UUID, eventType, collection, docID string, data interface{}, createdBy string, docData map[string]interface{})
}

func (s *documentService) SetRealtimeNotifier(n RealtimeNotifier) {
	s.realtime = n
}

// publishDatabaseEvent broadcasts a document change event, if a realtime
// notifier has been wired in. Always non-blocking — callers invoke this
// from inside their own `go func() { ... }()` audit/usage goroutine, or
// (for Restore, which has none) it spawns its own.
func (s *documentService) publishDatabaseEvent(projectID uuid.UUID, eventType, collection, docID string, doc *model.Document) {
	if s.realtime == nil || doc == nil {
		return
	}
	payload := map[string]interface{}{
		"id":         doc.ID.String(),
		"doc_id":     doc.DocID,
		"collection": doc.Collection,
		"path":       doc.Path,
		"data":       doc.Data,
		"version":    doc.Version,
		"updated_at": doc.UpdatedAt,
	}
	// Ownership-ruled subscribers are filtered per document (F7).
	if dn, ok := s.realtime.(DocRealtimeNotifier); ok {
		owner := ""
		if doc.CreatedBy != nil {
			owner = *doc.CreatedBy
		}
		dn.PublishDatabaseDocEvent(projectID, eventType, collection, docID, payload, owner, doc.Data)
		return
	}
	s.realtime.PublishDatabaseEvent(projectID, eventType, collection, docID, payload)
}

func (s *documentService) Create(ctx context.Context, projectID uuid.UUID, collection, docID string, data map[string]interface{}, createdBy *string) (*model.Document, error) {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return nil, err
	}
	if docID != "" {
		if err := validator.ValidateDocID(docID); err != nil {
			return nil, err
		}
	}

	if err := validator.ValidateNoReservedFields(data); err != nil {
		return nil, err
	}

	settings, _ := s.settingsRepo.Get(ctx, projectID)
	if err := validator.ValidateDocumentSize(data, maxDocSizeKB(settings)); err != nil {
		return nil, err
	}

	// max_collection_size (docs/database.md §13): evaluated on every create.
	// Uses db_collections.document_count, the same asynchronously-maintained
	// counter the Overview page and collection stats already read (updated
	// by collRepo.UpdateCounts after each write) — not a live COUNT(*),
	// consistent with this codebase's existing "eventually consistent
	// counters, no extra query on the hot create path" posture. A brief
	// overshoot is possible under a concurrent creation burst.
	if limit := maxCollectionSize(settings); limit > 0 {
		coll, err := s.collRepo.Get(ctx, projectID, collection)
		if err != nil && !stderrors.Is(err, dbErrors.ErrCollectionNotFound) {
			return nil, err
		}
		if coll != nil && coll.DocumentCount >= int64(limit) {
			return nil, dbErrors.ErrCollectionLimitReached
		}
	}

	// Resolve document ID
	if docID == "" {
		docID = s.generateID(settings)
	}

	// Resolve __server_timestamp__/__increment__ sentinels (docs/database.md
	// §8) before persisting — previously these were stored as their literal
	// sentinel string/object, never replaced with a real value. No existing
	// document on Create, so an __increment__ sentinel resolves against 0.
	data = model.ResolveSentinels(data, nil, time.Now())

	doc := &model.Document{
		ProjectID:  projectID,
		Collection: collection,
		DocID:      docID,
		Path:       collection + "/" + docID,
		Data:       data,
		CreatedBy:  createdBy,
		UpdatedBy:  createdBy,
	}

	created, err := s.docRepo.Create(ctx, doc)
	if err != nil {
		return nil, err
	}

	// Ensure collection metadata exists
	collName := lastSegment(collection)
	_, _ = s.collRepo.Upsert(ctx, projectID, collection, collName, nil)
	go s.collRepo.UpdateCounts(context.Background(), projectID, collection)

	// Audit + usage + realtime (non-blocking)
	go func() {
		bgCtx := context.Background()
		s.audit.LogDocument(bgCtx, projectID, collection, docID, model.AuditCreate, createdBy, model.ActorSDK, created.SizeBytes, 0)
		_ = s.usage.Track(bgCtx, projectID, 0, 1, 0, 0, int64(created.SizeBytes), 0, 0, model.ActorSDK)
		s.publishDatabaseEvent(projectID, eventDocumentCreated, collection, docID, created)
	}()

	// History
	if sh, _ := s.settingsRepo.Get(ctx, projectID); sh.HistoryEnabled {
		go func() {
			h := &model.DocumentHistory{
				ProjectID:     projectID,
				DocumentID:    created.ID,
				DocumentPath:  created.Path,
				Version:       1,
				Operation:     model.HistoryCreate,
				Data:          map[string]interface{}{},
				ChangedBy:     createdBy,
				ChangedByType: model.ActorSDK,
			}
			_ = s.docRepo.AddHistory(context.Background(), h)
		}()
	}

	return created, nil
}

func (s *documentService) Get(ctx context.Context, projectID uuid.UUID, collection, docID string) (*model.Document, error) {
	doc, err := s.docRepo.Get(ctx, projectID, collection+"/"+docID)
	if err != nil {
		return nil, err
	}
	go func() {
		bgCtx := context.Background()
		s.audit.LogDocument(bgCtx, projectID, collection, docID, model.AuditRead, nil, model.ActorSDK, 0, doc.SizeBytes)
		_ = s.usage.Track(bgCtx, projectID, 1, 0, 0, 0, int64(doc.SizeBytes), 0, 0, model.ActorSDK)
	}()
	return doc, nil
}

func (s *documentService) Update(ctx context.Context, projectID uuid.UUID, collection, docID string, data map[string]interface{}, updatedBy *string) (*model.Document, error) {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return nil, err
	}
	if err := validator.ValidateDocID(docID); err != nil {
		return nil, err
	}
	if err := validator.ValidateNoReservedFields(data); err != nil {
		return nil, err
	}

	settings, _ := s.settingsRepo.Get(ctx, projectID)
	if err := validator.ValidateDocumentSize(data, maxDocSizeKB(settings)); err != nil {
		return nil, err
	}

	// Snapshot for history before updating — also used below as the "current
	// value" __increment__ sentinels resolve against.
	before, err := s.docRepo.Get(ctx, projectID, collection+"/"+docID)
	if err != nil {
		return nil, err
	}

	data = model.ResolveSentinels(data, before.Data, time.Now())

	updated, err := s.docRepo.Update(ctx, projectID, collection+"/"+docID, data, updatedBy)
	if err != nil {
		return nil, err
	}

	go func() {
		bgCtx := context.Background()
		s.audit.LogDocument(bgCtx, projectID, collection, docID, model.AuditUpdate, updatedBy, model.ActorSDK, updated.SizeBytes, 0)
		_ = s.usage.Track(bgCtx, projectID, 0, 1, 0, 0, int64(updated.SizeBytes), 0, 0, model.ActorSDK)
		s.publishDatabaseEvent(projectID, eventDocumentUpdated, collection, docID, updated)
		go s.collRepo.UpdateCounts(bgCtx, projectID, collection)

		if sh, _ := s.settingsRepo.Get(bgCtx, projectID); sh.HistoryEnabled {
			h := &model.DocumentHistory{
				ProjectID:     projectID,
				DocumentID:    before.ID,
				DocumentPath:  before.Path,
				Version:       before.Version,
				Operation:     model.HistoryUpdate,
				Data:          before.Data,
				ChangedBy:     updatedBy,
				ChangedByType: model.ActorSDK,
			}
			_ = s.docRepo.AddHistory(bgCtx, h)
		}
	}()
	return updated, nil
}

func (s *documentService) Patch(ctx context.Context, projectID uuid.UUID, collection, docID string, patch map[string]interface{}, updatedBy *string) (*model.Document, error) {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return nil, err
	}
	if err := validator.ValidateDocID(docID); err != nil {
		return nil, err
	}
	if err := validator.ValidateNoReservedFields(patch); err != nil {
		return nil, err
	}

	settings, _ := s.settingsRepo.Get(ctx, projectID)
	if err := validator.ValidateDocumentSize(patch, maxDocSizeKB(settings)); err != nil {
		return nil, err
	}

	before, err := s.docRepo.Get(ctx, projectID, collection+"/"+docID)
	if err != nil {
		return nil, err
	}

	// __increment__ (documented as a PATCH-specific sentinel — docs/database.md
	// §8) resolves against before.Data, the document's current stored value.
	patch = model.ResolveSentinels(patch, before.Data, time.Now())

	updated, err := s.docRepo.Patch(ctx, projectID, collection+"/"+docID, patch, updatedBy)
	if err != nil {
		return nil, err
	}

	go func() {
		bgCtx := context.Background()
		s.audit.LogDocument(bgCtx, projectID, collection, docID, model.AuditUpdate, updatedBy, model.ActorSDK, updated.SizeBytes, 0)
		_ = s.usage.Track(bgCtx, projectID, 0, 1, 0, 0, int64(updated.SizeBytes), 0, 0, model.ActorSDK)
		s.publishDatabaseEvent(projectID, eventDocumentPatched, collection, docID, updated)

		if sh, _ := s.settingsRepo.Get(bgCtx, projectID); sh.HistoryEnabled {
			h := &model.DocumentHistory{
				ProjectID:     projectID,
				DocumentID:    before.ID,
				DocumentPath:  before.Path,
				Version:       before.Version,
				Operation:     model.HistoryUpdate,
				Data:          before.Data,
				ChangedBy:     updatedBy,
				ChangedByType: model.ActorSDK,
			}
			_ = s.docRepo.AddHistory(bgCtx, h)
		}
	}()
	return updated, nil
}

func (s *documentService) Delete(ctx context.Context, projectID uuid.UUID, collection, docID string, deletedBy *string) error {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return err
	}
	if err := validator.ValidateDocID(docID); err != nil {
		return err
	}

	before, _ := s.docRepo.Get(ctx, projectID, collection+"/"+docID)

	err := s.docRepo.SoftDelete(ctx, projectID, collection+"/"+docID, deletedBy)
	if err != nil {
		return err
	}

	go func() {
		bgCtx := context.Background()
		s.audit.LogDocument(bgCtx, projectID, collection, docID, model.AuditDelete, deletedBy, model.ActorSDK, 0, 0)
		_ = s.usage.Track(bgCtx, projectID, 0, 0, 1, 0, 0, 0, 0, model.ActorSDK)
		s.publishDatabaseEvent(projectID, eventDocumentDeleted, collection, docID, before)
		go s.collRepo.UpdateCounts(bgCtx, projectID, collection)

		if before != nil {
			if sh, _ := s.settingsRepo.Get(bgCtx, projectID); sh.HistoryEnabled {
				h := &model.DocumentHistory{
					ProjectID:     projectID,
					DocumentID:    before.ID,
					DocumentPath:  before.Path,
					Version:       before.Version,
					Operation:     model.HistoryDelete,
					Data:          before.Data,
					ChangedBy:     deletedBy,
					ChangedByType: model.ActorSDK,
				}
				_ = s.docRepo.AddHistory(bgCtx, h)
			}
		}
	}()
	return nil
}

func (s *documentService) GetAny(ctx context.Context, projectID uuid.UUID, collection, docID string) (*model.Document, error) {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return nil, err
	}
	if err := validator.ValidateDocID(docID); err != nil {
		return nil, err
	}
	return s.docRepo.GetAny(ctx, projectID, collection+"/"+docID)
}

func (s *documentService) Restore(ctx context.Context, projectID uuid.UUID, collection, docID string) (*model.Document, error) {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return nil, err
	}
	if err := validator.ValidateDocID(docID); err != nil {
		return nil, err
	}

	doc, err := s.docRepo.Restore(ctx, projectID, collection+"/"+docID)
	if err != nil {
		return nil, err
	}
	go func() {
		bgCtx := context.Background()
		s.collRepo.UpdateCounts(bgCtx, projectID, collection)
		s.publishDatabaseEvent(projectID, eventDocumentRestored, collection, docID, doc)
	}()
	return doc, nil
}

func (s *documentService) HardDelete(ctx context.Context, projectID uuid.UUID, collection, docID string) error {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return err
	}
	if err := validator.ValidateDocID(docID); err != nil {
		return err
	}
	return s.docRepo.HardDelete(ctx, projectID, collection+"/"+docID)
}

func (s *documentService) List(ctx context.Context, projectID uuid.UUID, collection string, limit, offset int) ([]*model.Document, int64, error) {
	if err := validator.ValidateCollectionPath(collection); err != nil {
		return nil, 0, err
	}
	return s.docRepo.List(ctx, projectID, collection, limit, offset)
}

func (s *documentService) History(ctx context.Context, projectID uuid.UUID, collection, docID string, limit int) ([]*model.DocumentHistory, error) {
	doc, err := s.docRepo.Get(ctx, projectID, collection+"/"+docID)
	if err != nil {
		return nil, err
	}
	return s.docRepo.ListHistory(ctx, projectID, doc.ID, limit)
}

// RestoreVersion reverts a document's data to a prior historical version.
//
// Previously this called s.docRepo.Update() directly, bypassing every
// side effect the normal Update() path gets: no audit log entry, no usage
// tracking, no realtime `database.document.updated` event, and — the
// subtlest part — no NEW history entry recording that the restore itself
// happened. A dashboard's version-history timeline would silently miss the
// restore action, and any realtime subscriber watching the document would
// never learn its data had changed. Now instrumented the same way Update()
// is, tagged as a restore (not a plain update) in the audit log and history
// so the timeline accurately shows what happened.
func (s *documentService) RestoreVersion(ctx context.Context, projectID uuid.UUID, collection, docID string, version int64, restoredBy *string) (*model.Document, error) {
	before, err := s.docRepo.Get(ctx, projectID, collection+"/"+docID)
	if err != nil {
		return nil, err
	}
	h, err := s.docRepo.GetHistoryVersion(ctx, projectID, before.ID, version)
	if err != nil {
		return nil, err
	}

	updated, err := s.docRepo.Update(ctx, projectID, collection+"/"+docID, h.Data, restoredBy)
	if err != nil {
		return nil, err
	}

	go func() {
		bgCtx := context.Background()
		s.audit.LogDocument(bgCtx, projectID, collection, docID, model.AuditRestore, restoredBy, model.ActorDashboard, updated.SizeBytes, 0)
		_ = s.usage.Track(bgCtx, projectID, 0, 1, 0, 0, int64(updated.SizeBytes), 0, 0, model.ActorDashboard)
		s.publishDatabaseEvent(projectID, eventDocumentUpdated, collection, docID, updated)

		if sh, _ := s.settingsRepo.Get(bgCtx, projectID); sh.HistoryEnabled {
			hist := &model.DocumentHistory{
				ProjectID:     projectID,
				DocumentID:    before.ID,
				DocumentPath:  before.Path,
				Version:       before.Version,
				Operation:     model.HistoryRestore,
				Data:          before.Data,
				ChangedBy:     restoredBy,
				ChangedByType: model.ActorDashboard,
			}
			_ = s.docRepo.AddHistory(bgCtx, hist)
		}
	}()

	return updated, nil
}

// maxDocSizeKB extracts the effective max-document-size limit from a
// settings row, treating a nil row (settings lookup failed) the same as the
// existing handler-level check always did: fail open (unlimited) rather
// than blocking writes because of an unrelated settings-read error.
func maxDocSizeKB(settings *model.Settings) int {
	if settings == nil {
		return 0
	}
	return settings.MaxDocumentSizeKB
}

// maxCollectionSize returns the configured document-count cap, or 0
// (unlimited) if settings couldn't be loaded — the same fail-open posture
// maxDocSizeKB already uses for infra failures.
func maxCollectionSize(settings *model.Settings) int {
	if settings == nil {
		return 0
	}
	return settings.MaxCollectionSize
}

// ── ID generation ─────────────────────────────────────────────────────────────

func (s *documentService) generateID(settings *model.Settings) string {
	if settings == nil {
		return uuid.New().String()
	}
	switch settings.DefaultIDType {
	case model.IDTypeNanoID:
		return nanoID(20)
	case model.IDTypeUUID:
		return uuid.New().String()
	default:
		return uuid.New().String()
	}
}

// nanoID generates a URL-safe random string of length n using base62 charset.
func nanoID(n int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	max := big.NewInt(int64(len(charset)))
	var sb strings.Builder
	sb.Grow(n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			// fallback: use base64 random bytes
			b := make([]byte, n)
			_, _ = rand.Read(b)
			return base64.RawURLEncoding.EncodeToString(b)[:n]
		}
		sb.WriteByte(charset[idx.Int64()])
	}
	return sb.String()
}

// lastSegment returns the last slash-separated segment of a path.
func lastSegment(path string) string {
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}

