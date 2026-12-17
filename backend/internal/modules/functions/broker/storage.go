package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

type FileMetadataService interface {
	MetadataDatabase() *sql.DB
	GetFileMetadata(context.Context, uuid.UUID, uuid.UUID, int) (*storagemodel.FileMetadata, error)
	CheckFileMetadataAccess(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int) error
}

// Storage exposes only the approved metadata projection, through native guarded
// Storage reads and the existing durable operation ledger. MaxBytes is the
// trusted effective intersection, never a guest request or legacy unlimited cap.
type Storage struct {
	Files    FileMetadataService
	Guard    OperationGuard
	MaxBytes int
}

func (s Storage) validate(a Authority, r Request) (uuid.UUID, error) {
	if missingBrokerProvider(s.Files) || s.MaxBytes < 1 || s.MaxBytes > 256<<10 {
		return uuid.Nil, security.ErrUnavailable
	}
	if a.ProjectID == uuid.Nil || r.OperationID == uuid.Nil || r.Action != "storage.file.metadata" || a.Mode != "service" {
		return uuid.Nil, security.ErrDenied
	}
	action, err := security.ParseAction(r.Action, r.Resource)
	if err != nil || action.Resource != r.Resource || action.Service != "storage" {
		return uuid.Nil, security.ErrDenied
	}
	if err = security.Authorize(r.Action, r.Resource, a.SubjectID, a.Mode, a.PriorCalls, a.Layers...); err != nil {
		return uuid.Nil, err
	}
	if len(r.Input) > s.MaxBytes || fnruntime.ValidateJSON(r.Input, 64<<10) != nil {
		return uuid.Nil, security.ErrDenied
	}
	var input map[string]json.RawMessage
	if json.Unmarshal(r.Input, &input) != nil || input == nil || len(input) != 0 {
		return uuid.Nil, security.ErrDenied
	}
	id, err := uuid.Parse(strings.Split(action.Resource, "/")[2])
	if err != nil || id == uuid.Nil {
		return uuid.Nil, security.ErrDenied
	}
	return id, nil
}

func (s Storage) current(ctx context.Context, a Authority, r Request) (*storagemodel.FileMetadata, error) {
	id, err := s.validate(a, r)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, security.ErrUnavailable
	}
	row, err := s.Files.GetFileMetadata(ctx, id, a.ProjectID, s.MaxBytes)
	if err != nil || row == nil || row.ID != id || row.ProjectID != a.ProjectID || row.BucketID == uuid.Nil || row.SizeBytes < 0 || !utf8.ValidString(row.Name) || !utf8.ValidString(row.MIMEType) || len(row.Name)+len(row.MIMEType) > s.MaxBytes || ctx.Err() != nil {
		return nil, security.ErrDenied
	}
	return row, nil
}

func (s Storage) Call(ctx context.Context, a Authority, r Request) (json.RawMessage, error) {
	if missingBrokerProvider(s.Guard) {
		return nil, security.ErrUnavailable
	}
	if _, err := s.validate(a, r); err != nil {
		return nil, err
	}
	return s.Guard.Execute(ctx, a, r, func() (json.RawMessage, error) {
		row, err := s.current(ctx, a, r)
		if err != nil {
			return nil, err
		}
		result, err := json.Marshal(struct {
			ID        uuid.UUID `json:"id"`
			Name      string    `json:"name"`
			SizeBytes int64     `json:"size_bytes"`
			MIMEType  string    `json:"mime_type"`
		}{row.ID, row.Name, row.SizeBytes, row.MIMEType})
		if err != nil || len(result) > s.MaxBytes || fnruntime.ValidateJSON(result, s.MaxBytes) != nil {
			return nil, security.ErrDenied
		}
		return result, nil
	})
}
