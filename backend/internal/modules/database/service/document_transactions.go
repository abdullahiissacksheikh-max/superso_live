package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// TransactionalDocumentService supplies the native TTL callback and postcommit
// outbox bridge; no privileged method is added to the distributed runtime SDK.
type TransactionalDocumentService interface {
	DocumentService
	SetCollectionInitializer(CollectionInitializer)
	DeleteExpiredTx(context.Context, *sql.Tx, uuid.UUID, string, string, int64, time.Time, uuid.UUID, int64, int) error
	DrainRealtimeOutbox(context.Context, int, repository.DocumentRealtimePublisher) (int, error)
}

func (s *documentService) DeleteExpiredTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, col, doc string, expectedDoc int64, expectedExpiry time.Time, indexID uuid.UUID, indexRevision int64, generation int) error {
	if err := validator.ValidateCollectionPath(col); err != nil {
		return err
	}
	if err := validator.ValidateDocID(doc); err != nil {
		return err
	}
	// The worker and callback share a graph/row transaction. The callback is also
	// safe to invoke directly: it takes the same shared graph+collection fence.
	if err := repository.GuardCollectionTx(ctx, tx, p, col); err != nil {
		return err
	}
	idx, err := repository.ReadManagedIndexTx(ctx, tx, p, indexID)
	if err != nil {
		return err
	}
	if idx.IndexType != model.IndexTypeTTL || idx.Collection != col || idx.Revision != indexRevision || idx.Generation != generation || idx.State != "ready" || !idx.PhysicalVerified || idx.TTL == nil || idx.TTL.State != "active" {
		return model.ErrIndexVersionConflict
	}
	var active bool
	if err = tx.QueryRowContext(ctx, `SELECT status='active' FROM projects WHERE id=$1 FOR SHARE`, p).Scan(&active); err != nil {
		return err
	}
	if !active {
		return model.ErrIndexUnauthorized
	}
	repo, ok := s.docRepo.(repository.TransactionalDocumentRepository)
	if !ok {
		return errors.New("transactional document repository unavailable")
	}
	before, err := repo.GetTx(ctx, tx, p, col+"/"+doc)
	if err != nil {
		return err
	}
	if before.Version != expectedDoc {
		return model.ErrIndexVersionConflict
	}
	expiry, eligible, err := repository.ComputeTTLExpiryTx(ctx, tx, p, col, doc, idx)
	if err != nil {
		return err
	}
	if !eligible || !expiry.Equal(expectedExpiry) {
		return model.ErrIndexVersionConflict
	}
	actor := "system:ttl:" + idx.ID.String()
	after, err := repo.SoftDeleteTx(ctx, tx, p, before.Path, &actor, before.Version)
	if err != nil {
		return err
	}
	var historyEnabled bool
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT history_enabled FROM db_settings WHERE project_id=$1),TRUE)`, p).Scan(&historyEnabled); err != nil {
		return err
	}
	if historyEnabled {
		if err = repo.AddHistoryTx(ctx, tx, &model.DocumentHistory{ProjectID: p, DocumentID: before.ID, DocumentPath: before.Path, Version: before.Version, Operation: model.HistoryDelete, Data: before.Data, ChangedBy: &actor, ChangedByType: model.ActorSystem}); err != nil {
			return err
		}
	}
	if err = repository.LogTTLDeleteTx(ctx, tx, before, idx, actor); err != nil {
		return err
	}
	return repo.EnqueueRealtimeTx(ctx, tx, &repository.DocumentRealtimeEvent{ID: uuid.New(), ProjectID: p, Collection: col, DocID: doc, EventType: eventDocumentDeleted, Document: after})
}
func (s *documentService) DrainRealtimeOutbox(ctx context.Context, limit int, publish repository.DocumentRealtimePublisher) (int, error) {
	repo, ok := s.docRepo.(repository.TransactionalDocumentRepository)
	if !ok {
		return 0, errors.New("transactional document repository unavailable")
	}
	return repo.DrainRealtimeOutbox(ctx, limit, publish)
}
