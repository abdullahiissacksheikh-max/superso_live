// Package dashboardmanagement holds private owner-intent persistence contracts.
// It does not issue credentials, authorize actors or enable dashboard writes.
package dashboardmanagement

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Kind string

const (
	KindIndexCreate  Kind = "index.create"
	KindIndexRebuild Kind = "index.rebuild"
	KindIndexDelete  Kind = "index.delete"
	KindIndexTTL     Kind = "index.ttl"
	KindIndexRecover Kind = "index.recover"
)

type State string

const (
	StatePlanning State = "planning"
	StatePlanned  State = "planned"
	StateQueued   State = "queued"
	StateFailed   State = "failed"
	StateRevoked  State = "revoked"
)

// Intent is an internal database row, never an HTTP response. All fields are
// excluded from generic JSON encoding; a future BFF must create a safe view.
// Request is server-normalized index metadata, never credentials. RequestDigest
// is shape-constrained only: canonicalization and authority belong to services.
// A grant/intent expiry minimum and current lifecycle locks are not provided by
// this model or the DDL. No token, token hash or credential is stored here.
type Intent struct {
	ID                       uuid.UUID       `json:"-"`
	ProjectID                uuid.UUID       `json:"-"`
	OwnerID                  uuid.UUID       `json:"-"`
	SessionVersion           int64           `json:"-"`
	GrantID                  uuid.UUID       `json:"-"`
	Kind                     Kind            `json:"-"`
	Request                  json.RawMessage `json:"-"`
	RequestDigest            string          `json:"-"`
	BaseRevision             int64           `json:"-"`
	CreateIdempotencyKey     uuid.UUID       `json:"-"`
	ApplyIdempotencyKey      uuid.UUID       `json:"-"`
	State                    State           `json:"-"`
	PlanID                   *uuid.UUID      `json:"-"`
	OperationID              *uuid.UUID      `json:"-"`
	PriorRecoveryOperationID *uuid.UUID      `json:"-"`
	ExpiresAt                time.Time       `json:"-"`
	CreatedAt                time.Time       `json:"-"`
	UpdatedAt                time.Time       `json:"-"`
	RevokedAt                *time.Time      `json:"-"`
}
