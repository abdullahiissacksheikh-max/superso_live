package model

import (
	"time"

	"github.com/google/uuid"
)

// AuditOperation classifies the type of database operation recorded.
type AuditOperation string

const (
	AuditCreate  AuditOperation = "create"
	AuditRead    AuditOperation = "read"
	AuditUpdate  AuditOperation = "update"
	AuditDelete  AuditOperation = "delete"
	AuditList    AuditOperation = "list"
	AuditQuery   AuditOperation = "query"
	AuditBatch   AuditOperation = "batch"
	AuditRestore AuditOperation = "restore"
)

// AuditResult records whether the operation succeeded or was rejected.
type AuditResult string

const (
	AuditSuccess  AuditResult = "success"
	AuditDenied   AuditResult = "denied"
	AuditError    AuditResult = "error"
	AuditNotFound AuditResult = "not_found"
)

// AuditLogFilter narrows an AuditRepository/AuditService List query.
// Every field is optional — its zero value (empty string / nil pointer)
// means "no filter on this dimension". From/To bound CreatedAt and are
// inclusive on both ends.
type AuditLogFilter struct {
	Collection string
	Operation  string
	DocumentID string
	ActorID    string
	From       *time.Time
	To         *time.Time
}

// AuditLog is an immutable record of a single database operation.
//
// JSON tags match docs/database.md §16 Audit Logs exactly (ip_address,
// duration_ms, read_bytes, write_bytes) — Go field names are left as-is
// (IP/ExecutionMs/BytesRead) since they're only ever referenced from Go,
// not serialized directly; only the wire format needed to change.
type AuditLog struct {
	ID           uuid.UUID              `json:"id"`
	ProjectID    uuid.UUID              `json:"project_id"`
	Collection   string                 `json:"collection"`
	DocumentID   *string                `json:"document_id,omitempty"`
	Operation    AuditOperation         `json:"operation"`
	ActorID      *string                `json:"actor_id,omitempty"`
	ActorType    ActorType              `json:"actor_type"`
	SDKName      *string                `json:"sdk_name,omitempty"`
	IP           *string                `json:"ip_address,omitempty"`
	ExecutionMs  int                    `json:"duration_ms"`
	DocsAffected int                    `json:"docs_affected"`
	BytesRead    int                    `json:"read_bytes"`
	WriteBytes   int                    `json:"write_bytes"`
	Result       AuditResult            `json:"result"`
	ErrorCode    *string                `json:"error_code,omitempty"`
	ErrorMessage *string                `json:"error_message,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
}
