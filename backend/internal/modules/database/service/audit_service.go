package service

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

// AuditService writes audit log entries. All methods are fire-and-forget.
type AuditService interface {
	LogDocument(ctx context.Context, projectID uuid.UUID, collection, docID string, op model.AuditOperation, actorID *string, actorType model.ActorType, bytesWritten, bytesRead int)
	LogCollection(ctx context.Context, projectID uuid.UUID, collection string, op model.AuditOperation)
	LogQuery(ctx context.Context, projectID uuid.UUID, collection string, docsReturned, bytesRead int, execMs int64)
	List(ctx context.Context, projectID uuid.UUID, filter model.AuditLogFilter, limit, offset int) ([]*model.AuditLog, int64, error)
}

type auditService struct {
	repo repository.AuditRepository
}

func NewAuditService(repo repository.AuditRepository) AuditService {
	return &auditService{repo: repo}
}

func (s *auditService) LogDocument(ctx context.Context, projectID uuid.UUID, collection, docID string, op model.AuditOperation, actorID *string, actorType model.ActorType, bytesWritten, bytesRead int) {
	entry := &model.AuditLog{
		ProjectID:    projectID,
		Collection:   collection,
		DocumentID:   &docID,
		Operation:    op,
		ActorID:      actorID,
		ActorType:    actorType,
		DocsAffected: 1,
		BytesRead:    bytesRead,
		WriteBytes:   bytesWritten,
		Result:       model.AuditSuccess,
		Metadata:     map[string]interface{}{},
	}
	if err := s.repo.Log(ctx, entry); err != nil {
		slog.Warn("audit log failed", "error", err)
	}
}

func (s *auditService) LogCollection(ctx context.Context, projectID uuid.UUID, collection string, op model.AuditOperation) {
	entry := &model.AuditLog{
		ProjectID:  projectID,
		Collection: collection,
		Operation:  op,
		ActorType:  model.ActorDashboard,
		Result:     model.AuditSuccess,
		Metadata:   map[string]interface{}{},
	}
	if err := s.repo.Log(ctx, entry); err != nil {
		slog.Warn("audit log failed", "error", err)
	}
}

func (s *auditService) LogQuery(ctx context.Context, projectID uuid.UUID, collection string, docsReturned, bytesRead int, execMs int64) {
	entry := &model.AuditLog{
		ProjectID:    projectID,
		Collection:   collection,
		Operation:    model.AuditQuery,
		ActorType:    model.ActorSDK,
		ExecutionMs:  int(execMs),
		DocsAffected: docsReturned,
		BytesRead:    bytesRead,
		Result:       model.AuditSuccess,
		Metadata:     map[string]interface{}{},
	}
	if err := s.repo.Log(ctx, entry); err != nil {
		slog.Warn("audit log failed", "error", err)
	}
}

func (s *auditService) List(ctx context.Context, projectID uuid.UUID, filter model.AuditLogFilter, limit, offset int) ([]*model.AuditLog, int64, error) {
	return s.repo.List(ctx, projectID, filter, limit, offset)
}
