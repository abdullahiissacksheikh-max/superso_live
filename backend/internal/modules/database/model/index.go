package model

import (
	"encoding/json"
	"errors"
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
	IndexStatusBuilding IndexStatus = "building"
	IndexStatusReady    IndexStatus = "ready"
	IndexStatusDisabled IndexStatus = "disabled"
	IndexStatusError    IndexStatus = "error"
)

// IndexField defines a single field in an index definition.
type IndexField struct {
	Field string `json:"field"`          // dot-notation field path, e.g. "address.city"
	Order string `json:"order"`          // "asc" | "desc"
	Type  string `json:"type,omitempty"` // "string" | "number" | "boolean" | "timestamp"
}

// Index represents a developer-managed database index on a collection.
var (
	ErrIndexLeaseLost           = errors.New("INDEX_BUILD_LEASE_LOST")
	ErrIndexVersionConflict     = errors.New("VERSION_CONFLICT")
	ErrIndexQuota               = errors.New("QUOTA_EXCEEDED")
	ErrIndexUnauthorized        = errors.New("INDEX_PREPARATION_UNAUTHORIZED")
	ErrIndexRecoveryRequired    = errors.New("INDEX_RECOVERY_REQUIRED")
	ErrIndexPreparationRequired = errors.New("INDEX_PREPARATION_REQUIRED")
	ErrTTLDeleterUnavailable    = errors.New("TTL_DELETER_UNAVAILABLE")
)

type IndexTTL struct {
	State            string     `json:"state"`
	GraceSeconds     int64      `json:"grace_seconds"`
	CatchUpThrough   *time.Time `json:"catch_up_through,omitempty"`
	ActivationCutoff *time.Time `json:"activation_cutoff,omitempty"`
}
type IndexJob struct {
	ID             uuid.UUID       `json:"id"`
	ProjectID      uuid.UUID       `json:"project_id"`
	OperationID    uuid.UUID       `json:"operation_id"`
	IndexID        uuid.UUID       `json:"index_id"`
	Action         string          `json:"action"`
	State          string          `json:"state"`
	SourceRevision int64           `json:"source_revision,string"`
	Generation     int             `json:"generation"`
	Definition     json.RawMessage `json:"-"`
	PhysicalNames  []string        `json:"-"`
	PreviousNames  []string        `json:"-"`
	LeaseID        *uuid.UUID      `json:"-"`
	LeaseUntil     *time.Time      `json:"lease_until,omitempty"`
	FailureCode    *string         `json:"failure_code,omitempty"`
	LastHeartbeat  *time.Time      `json:"last_heartbeat,omitempty"`
}

type Index struct {
	Revision                 int64        `json:"revision,string"`
	State                    string       `json:"state"`
	ImplementationState      string       `json:"implementation_state"`
	Fingerprint              string       `json:"definition_fingerprint"`
	Generation               int          `json:"generation"`
	PhysicalVerified         bool         `json:"physical_verified"`
	ConstraintEnforced       bool         `json:"constraint_enforced"`
	PhysicalNames            []string     `json:"-"`
	SupportedQuerySignatures []string     `json:"supported_query_signatures"`
	ExpireAfterSeconds       *int64       `json:"expire_after_seconds,omitempty"`
	TTL                      *IndexTTL    `json:"ttl,omitempty"`
	ID                       uuid.UUID    `json:"id"`
	ProjectID                uuid.UUID    `json:"project_id"`
	Collection               string       `json:"collection"`
	Name                     string       `json:"name"`
	IndexType                IndexType    `json:"index_type"`
	Fields                   []IndexField `json:"fields"`
	Status                   IndexStatus  `json:"status"`
	PgIndexName              *string      `json:"pg_index_name,omitempty"`
	QueryCount               int64        `json:"query_count"`
	LastUsedAt               *time.Time   `json:"last_used_at,omitempty"`
	ErrorMessage             *string      `json:"error_message,omitempty"`
	CreatedAt                time.Time    `json:"created_at"`
	UpdatedAt                time.Time    `json:"updated_at"`
}
