package service

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
)

// DocumentCreatedRecorder is installed once during startup. Preparation runs
// before collection locks. The returned append operation is bound to the same
// transaction and receives only the inserted internal document UUID.
type DocumentCreatedRecorder interface {
	Validate() error
	PrepareDocumentCreated(context.Context, *sql.Tx, uuid.UUID) (func(uuid.UUID) error, error)
}

var errDocumentEvents = errors.New("document event recording unavailable")

func (s *DatabaseServices) EnableDocumentCreatedEvents(r DocumentCreatedRecorder) error {
	if s == nil || r == nil || r.Validate() != nil {
		return errDocumentEvents
	}
	d, ok := s.Document.(*documentService)
	if !ok || d == nil || d.documentEvents != nil {
		return errDocumentEvents
	}
	d.documentEvents = r
	return nil
}

type externalDocumentOrigin struct{}

// CreateExternalDocument is for the authorized dashboard and SDK handlers
// only. The marker exists just for this call. Background and broker callers
// must never infer an external origin from absent ancestry or a client field.
func CreateExternalDocument(ctx context.Context, service DocumentService, project uuid.UUID, collection, id string, data map[string]interface{}, actor *string) (*model.Document, error) {
	return service.Create(context.WithValue(ctx, externalDocumentOrigin{}, project), project, collection, id, data, actor)
}
