// Package execution implements durable Functions invocation admission and
// cancellation. No HTTP listener or untrusted code execution is provided here.
package execution

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/persistence"
	"time"
)

var ErrNotFound = errors.New("functions execution not found")
var ErrDenied = errors.New("functions execution denied")
var ErrInvalid = errors.New("invalid functions execution request")
var ErrUnavailable = errors.New("functions execution qualification unavailable")
var ErrConflict = errors.New("functions execution idempotency conflict")
var ErrQuota = errors.New("functions execution quota exhausted")
var ErrRate = errors.New("functions execution rate exhausted")

// Principal is supplied by a verified native JWT/API-key boundary. Empty subject
// is allowed only for explicitly allowlisted trusted-server or owner invocation.
type Principal struct {
	ProjectID, KeyID, OwnerID uuid.UUID
	Environment, SubjectID    string
}
type Execution struct {
	ID              uuid.UUID `json:"id"`
	ProjectID       uuid.UUID `json:"project_id"`
	Environment     string    `json:"environment"`
	CreatedAt       time.Time `json:"created_at"`
	FunctionID      uuid.UUID `json:"function_id"`
	DeploymentID    uuid.UUID `json:"deployment_id"`
	State           string    `json:"state"`
	AttemptCount    int       `json:"attempt_count"`
	DeadlineAt      time.Time `json:"deadline_at"`
	CancelRequested bool      `json:"cancel_requested"`
	ErrorCode       *string   `json:"error_code,omitempty"`
	LogsIncomplete  bool      `json:"logs_incomplete"`
}
type Accepted struct {
	Kind      string    `json:"kind"`
	Execution Execution `json:"execution"`
}
type Admission struct {
	FunctionID, InputObjectID, IdempotencyKey uuid.UUID
	Mode                                      string
}

// DeploymentAuthority is immutable pinned metadata, never guest-supplied proof.
type DeploymentAuthority struct {
	DeadlineAt                                                                  time.Time // qualification must remain valid through this absolute deadline
	FunctionID, DeploymentID, VersionID, ConfigurationID, RuntimeID, ArtifactID uuid.UUID
	RuntimeKey, ImageDigest, AdapterDigest, ArtifactDigest                      string
	PolicyEpoch                                                                 int64
	Configuration                                                               management.ConfigurationCreate
	Manifest                                                                    []byte
}

// Authority must verify current native subject/session, project policies and
// operation authority. Qualify must attest signed immutable artifact/readiness,
// runtime+worker infrastructure availability, current ceilings and secret/grant
// usability. No receipt or permissive implementation is installed by default.
type Authority interface {
	Authorize(context.Context, *sql.Tx, Principal, string) error
	Qualify(context.Context, *sql.Tx, Principal, DeploymentAuthority) error
}

// InputVerifier proves an encrypted private input's tenant binding, finite JSON,
// keyed canonical request fingerprint and <=256KiB value size. Store never reads bytes.
type InputVerifier interface {
	VerifyInput(context.Context, *sql.Tx, Principal, uuid.UUID) (VerifiedInput, error)
}
type VerifiedInput struct {
	RequestFingerprint string
	PlaintextBytes     int
}
type Store struct {
	RecoveryCursor *persistence.SweepCursor
	InputPublisher TransactionalInputPublisher
	DB             *sql.DB
	Authority      Authority
	Inputs         InputVerifier
}
type reservation struct {
	Schema          string `json:"schema"`
	StorageBytes    int64  `json:"storage_bytes"`
	CPUMillis       int64  `json:"cpu_ms"`
	MemoryMiBMillis int64  `json:"memory_mib_ms"`
	MaxAttempts     int    `json:"max_attempts"`
}
