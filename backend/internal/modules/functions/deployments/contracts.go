// Package deployments implements owner-scoped readiness admission, never physical
// readiness or activation. All external authority is mandatory and fail closed.
package deployments

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalid     = errors.New("invalid deployment request")
	ErrNotFound    = errors.New("deployment resource not found")
	ErrConflict    = errors.New("deployment state or idempotency conflict")
	ErrUnavailable = errors.New("qualified deployment capability unavailable")
	ErrQuota       = errors.New("readiness admission capacity exceeded")
)

const ProfilePurpose = "superso.functions.readiness-profile/1"
const TeardownPurpose = "superso.functions.readiness-teardown/1"
const AdmissionLock int64 = 8125873034943996962

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Create struct {
	VersionID       uuid.UUID `json:"version_id"`
	ConfigurationID uuid.UUID `json:"configuration_id"`
}
type Rollback struct {
	TargetDeploymentID uuid.UUID `json:"target_deployment_id"`
	ExpectedGeneration int64     `json:"expected_generation"`
}
type Cancel struct {
	Reason string `json:"reason"`
}
type Deployment struct {
	ID              uuid.UUID `json:"id"`
	ProjectID       uuid.UUID `json:"project_id"`
	Environment     string    `json:"environment"`
	CreatedAt       time.Time `json:"created_at"`
	FunctionID      uuid.UUID `json:"function_id"`
	VersionID       uuid.UUID `json:"version_id"`
	ConfigurationID uuid.UUID `json:"configuration_id"`
	State           string    `json:"state"`
	CancelRequested bool      `json:"cancel_requested"`
	Generation      *int64    `json:"generation,omitempty"`
}
type Resources struct {
	MemoryMiB       int   `json:"memory_mib"`
	CPUMillis       int   `json:"cpu_millis"`
	PIDs            int   `json:"pids"`
	TmpMiB          int   `json:"tmp_mib"`
	DeadlineSeconds int   `json:"deadline_seconds"`
	LogBytes        int64 `json:"log_bytes"`
}

// Candidate is assembled from current locked Core rows. Validator must query
// additional authoritative Core state using this passed transaction only. It
// must independently verify artifact signature/custody and full configuration
// policy/secret usability without disclosing secrets to the readiness guest.
type Candidate struct {
	ProjectID                   uuid.UUID `json:"project_id"`
	Environment                 string    `json:"environment"`
	FunctionID                  uuid.UUID `json:"function_id"`
	DeploymentID                uuid.UUID `json:"deployment_id"`
	JobID                       uuid.UUID `json:"job_id"`
	Generation                  int64     `json:"generation"`
	PolicyEpoch                 int64     `json:"policy_epoch"`
	VersionID                   uuid.UUID `json:"version_id"`
	ConfigurationID             uuid.UUID `json:"configuration_id"`
	ConfigurationHash           string    `json:"configuration_hash"`
	ConfigurationSnapshotSHA256 string    `json:"configuration_snapshot_sha256"`
	ArtifactID                  uuid.UUID `json:"artifact_id"`
	ArtifactSHA256              string    `json:"artifact_sha256"`
	ManifestSHA256              string    `json:"manifest_sha256"`
	RuntimeID                   uuid.UUID `json:"runtime_registry_id"`
	RuntimeKey                  string    `json:"runtime_id"`
	RuntimeImageSHA256          string    `json:"runtime_image_sha256"`
	AdapterSHA256               string    `json:"adapter_sha256"`
	Language                    string    `json:"language"`
	Family                      string    `json:"family"`
	OS                          string    `json:"os"`
	Arch                        string    `json:"arch"`
	Resources                   Resources `json:"resources"`
	DeadlineAt                  time.Time `json:"deadline_at"`
}
type Profile struct {
	Schema                string    `json:"schema"`
	Candidate             Candidate `json:"candidate"`
	AdmissionPolicySHA256 string    `json:"admission_policy_sha256"`
	MaxProjectPending     int       `json:"max_project_pending"`
	MaxGlobalPending      int       `json:"max_global_pending"`
	Protocol              string    `json:"protocol"`
	SyntheticOnly         bool      `json:"synthetic_only"`
	Network               string    `json:"network"`
	SecretsAllowed        bool      `json:"secrets_allowed"`
	GrantsAllowed         bool      `json:"grants_allowed"`
	EvidenceSHA256        string    `json:"evidence_sha256"`
	IssuedAt              time.Time `json:"issued_at"`
	ExpiresAt             time.Time `json:"expires_at"`
}
type Signed struct {
	KeyID     string          `json:"key_id"`
	Payload   json.RawMessage `json:"payload"`
	Signature []byte          `json:"signature"`
}
type Validator interface {
	Validate(context.Context, *sql.Tx, Candidate) (Signed, error)
}
type PhysicalLease struct {
	ID             uuid.UUID `json:"id"`
	WorkerID       uuid.UUID `json:"worker_id"`
	Generation     int64     `json:"generation"`
	State          string    `json:"state"`
	LeaseTokenHash string    `json:"lease_token_hash"`
}
type Cancellation struct {
	ProjectID     uuid.UUID       `json:"project_id"`
	Environment   string          `json:"environment"`
	FunctionID    uuid.UUID       `json:"function_id"`
	DeploymentID  uuid.UUID       `json:"deployment_id"`
	JobID         uuid.UUID       `json:"job_id"`
	JobGeneration int64           `json:"job_generation"`
	Leases        []PhysicalLease `json:"leases"`
}
type Teardown struct {
	Schema         string       `json:"schema"`
	Cancellation   Cancellation `json:"cancellation"`
	EvidenceSHA256 string       `json:"evidence_sha256"`
	IssuedAt       time.Time    `json:"issued_at"`
	ExpiresAt      time.Time    `json:"expires_at"`
}

// Teardowns proves all historical physical incarnations absent. Nil requests
// cancellation only and cannot terminalize a lease or job with physical history.
type Teardowns interface {
	Verify(context.Context, *sql.Tx, Cancellation) (Signed, error)
}

// CancellationSettlement must settle actual physical usage for all original leases
// using the passed transaction. It must not infer zero work from teardown alone.
// Without this independent engine seam, physical cancellation remains pending.
type CancellationSettlement interface {
	SettleCancellation(context.Context, *sql.Tx, Cancellation, Teardown) error
}
type Store struct {
	DB                    *sql.DB
	Validator             Validator
	ProfileKeys           map[string]ed25519.PublicKey
	AdmissionPolicySHA256 string
	Teardowns             Teardowns
	TeardownKeys          map[string]ed25519.PublicKey
	Settlement            CancellationSettlement
}
