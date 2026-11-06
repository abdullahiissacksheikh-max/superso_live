package model

import (
	"time"

	"github.com/google/uuid"
)

// IndexType classifies database indexes by their structural purpose.
type IndexType string

const (
	IndexTypeSingleField IndexType = "single_field"
	IndexTypeComposite   IndexType = "composite"
	IndexTypeUnique      IndexType = "unique"
	IndexTypeText        IndexType = "text"
	IndexTypeTTL         IndexType = "ttl"
)

// IndexStatus reflects the lifecycle state of an index.
type IndexStatus string

const (
	IndexStatusBuilding  IndexStatus = "building"
	IndexStatusReady     IndexStatus = "ready"
	IndexStatusDisabled  IndexStatus = "disabled"
	IndexStatusError     IndexStatus = "error"
)

// IndexField defines a single field in an index definition.
type IndexField struct {
	Field string `json:"field"`           // dot-notation field path, e.g. "address.city"
	Order string `json:"order"`           // "asc" | "desc"
	Type  string `json:"type,omitempty"`  // "string" | "number" | "boolean" | "timestamp"
}

// Index represents a developer-managed database index on a collection.
type Index struct {
	ID           uuid.UUID    `json:"id"`
	ProjectID    uuid.UUID    `json:"project_id"`
	Collection   string       `json:"collection"`
	Name         string       `json:"name"`
	IndexType    IndexType    `json:"index_type"`
	Fields       []IndexField `json:"fields"`
	Status       IndexStatus  `json:"status"`
	PgIndexName  *string      `json:"pg_index_name,omitempty"`
	QueryCount   int64        `json:"query_count"`
	LastUsedAt   *time.Time   `json:"last_used_at,omitempty"`
	ErrorMessage *string      `json:"error_message,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}
