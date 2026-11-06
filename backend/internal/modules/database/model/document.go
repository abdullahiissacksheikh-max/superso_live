package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Document represents a single document stored as JSONB in PostgreSQL.
// System metadata is stored as columns; all developer-defined fields are in Data.
type Document struct {
	ID          uuid.UUID              `json:"id"`
	ProjectID   uuid.UUID              `json:"project_id"`
	Collection  string                 `json:"collection"`
	DocID       string                 `json:"doc_id"`
	Path        string                 `json:"path"`             // collection + "/" + doc_id
	Data        map[string]interface{} `json:"data"`
	Version     int64                  `json:"version"`
	SizeBytes   int                    `json:"size_bytes"`
	IsDeleted   bool                   `json:"is_deleted"`
	DeletedAt   *time.Time             `json:"deleted_at,omitempty"`
	CreatedBy   *string                `json:"created_by,omitempty"`
	UpdatedBy   *string                `json:"updated_by,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// DocumentHistory records a snapshot of a document at a specific version.
type DocumentHistory struct {
	ID             uuid.UUID              `json:"id"`
	ProjectID      uuid.UUID              `json:"project_id"`
	DocumentID     uuid.UUID              `json:"document_id"`
	DocumentPath   string                 `json:"document_path"`
	Version        int64                  `json:"version"`
	Operation      HistoryOperation       `json:"operation"`
	Data           map[string]interface{} `json:"data"`
	ChangedBy      *string                `json:"changed_by,omitempty"`
	ChangedByType  ActorType              `json:"changed_by_type"`
	CreatedAt      time.Time              `json:"created_at"`
}

// HistoryOperation is the type of change that triggered the history entry.
type HistoryOperation string

const (
	HistoryCreate  HistoryOperation = "create"
	HistoryUpdate  HistoryOperation = "update"
	HistoryDelete  HistoryOperation = "delete"
	HistoryRestore HistoryOperation = "restore"
)

// ActorType identifies who or what performed the operation.
type ActorType string

const (
	ActorSDK       ActorType = "sdk"
	ActorREST      ActorType = "rest"
	ActorDashboard ActorType = "dashboard"
	ActorSystem    ActorType = "system"
)

// MarshalData serializes the document Data map to a JSON byte slice.
func (d *Document) MarshalData() ([]byte, error) {
	return json.Marshal(d.Data)
}

// DataSize returns the approximate byte size of the serialized Data map.
func (d *Document) DataSize() int {
	b, err := json.Marshal(d.Data)
	if err != nil {
		return 0
	}
	return len(b)
}
