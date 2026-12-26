// Package workerengine implements private durable worker orchestration. Peer
// identities come only from a verified mTLS registry, never request JSON.
package workerengine

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	"time"
)

var ErrDenied = errors.New("functions worker denied")
var ErrInvalid = errors.New("invalid functions worker request")
var ErrStale = errors.New("functions worker lease stale")
var ErrConflict = errors.New("functions worker request conflict")
var ErrUnavailable = errors.New("qualified functions worker capability unavailable")
var ErrQuota = errors.New("functions worker capacity unavailable")

type Peer struct {
	ID                           uuid.UUID
	Pool, CertificateFingerprint string
}
type ClaimRequest struct {
	Pool           string    `json:"pool"`
	ClaimRequestID uuid.UUID `json:"claim_request_id"`
	RuntimeIDs     []string  `json:"runtime_ids"`
}
type Proof struct {
	LeaseToken string    `json:"lease_token"`
	Generation int64     `json:"generation"`
	LeaseID    uuid.UUID `json:"lease_id"`
}

func (p Proof) String() string {
	return fmt.Sprintf("lease-proof(%s,generation=%d,token=REDACTED)", p.LeaseID, p.Generation)
}

type HeartbeatRequest struct {
	Proof
	Phase               string  `json:"phase"`
	ObservedMemoryBytes *uint64 `json:"observed_memory_bytes,omitempty"`
}
type Lease struct {
	JobID              uuid.UUID  `json:"job_id"`
	LeaseID            uuid.UUID  `json:"lease_id"`
	Kind               string     `json:"kind"`
	ProjectID          uuid.UUID  `json:"project_id"`
	Environment        string     `json:"environment"`
	FunctionID         uuid.UUID  `json:"function_id"`
	ResourceID         uuid.UUID  `json:"resource_id"`
	Generation         int64      `json:"generation"`
	LeaseToken         string     `json:"lease_token"`
	ExpiresAt          time.Time  `json:"expires_at"`
	DeadlineAt         time.Time  `json:"deadline_at"`
	ArtifactID         *uuid.UUID `json:"artifact_id,omitempty"`
	SourceID           *uuid.UUID `json:"source_id,omitempty"`
	ExecutionAttemptID *uuid.UUID `json:"execution_attempt_id"`
}

func (l Lease) String() string {
	return fmt.Sprintf("lease(%s,%s,generation=%d,token=REDACTED)", l.JobID, l.LeaseID, l.Generation)
}

type AssignmentContext struct {
	ExecutionID        *uuid.UUID `json:"execution_id,omitempty"`
	FunctionID         uuid.UUID  `json:"function_id"`
	DeploymentID       *uuid.UUID `json:"deployment_id,omitempty"`
	ProjectID          uuid.UUID  `json:"project_id"`
	Environment        string     `json:"environment"`
	SubjectID          *string    `json:"subject_id,omitempty"`
	ExecutionAttemptID *uuid.UUID `json:"execution_attempt_id,omitempty"`
}

// Runtime is the exact private Assignment runtime wire projection, kept free of
// control/HTTP imports so the separate worker binary cannot acquire route cycles.
type Runtime struct {
	ID               string          `json:"id"`
	Language         string          `json:"language"`
	ToolchainVersion string          `json:"toolchain_version"`
	ImageDigest      string          `json:"image_digest"`
	AdapterDigest    string          `json:"adapter_digest"`
	OS               string          `json:"os"`
	Arch             string          `json:"arch"`
	Protocol         string          `json:"protocol"`
	Status           string          `json:"status"`
	Capabilities     json.RawMessage `json:"capabilities"`
	Family           string          `json:"family"`
}
type Assignment struct {
	// Private Go-only derived allocation; canonical wire limits remain Configuration.Limits.
	PhysicalResources *deployments.Resources    `json:"-"`
	JobID             uuid.UUID                 `json:"job_id"`
	Kind              string                    `json:"kind"`
	Runtime           Runtime                   `json:"runtime"`
	Configuration     *management.Configuration `json:"configuration,omitempty"`
	Input             json.RawMessage           `json:"input,omitempty"`
	Context           AssignmentContext         `json:"context"`
	ManifestSHA256    string                    `json:"manifest_sha256"`
}
type Finish struct {
	Proof
	Kind            string          `json:"kind"`
	DurationMS      int64           `json:"duration_ms"`
	CPUMS           int64           `json:"cpu_ms"`
	PeakMemoryBytes int64           `json:"peak_memory_bytes"`
	ColdStartMS     int64           `json:"cold_start_ms"`
	LogsIncomplete  bool            `json:"logs_incomplete"`
	Outcome         string          `json:"outcome"`
	ArtifactID      *uuid.UUID      `json:"artifact_id,omitempty"`
	Output          json.RawMessage `json:"output,omitempty"`
	ProtocolValid   *bool           `json:"protocol_valid,omitempty"`
	ErrorCode       string          `json:"error_code,omitempty"`
}
type Ack struct {
	Accepted bool `json:"accepted"`
}

// Service is the stable core interface for the separate private mTLS listener.
// A nil successful Claim means204; all missing qualifications return an error.
type Service interface {
	Claim(context.Context, Peer, ClaimRequest) (*Lease, error)
	Heartbeat(context.Context, Peer, uuid.UUID, HeartbeatRequest) (orchestration.LeaseStatus, error)
	Assignment(context.Context, Peer, uuid.UUID, Proof) (Assignment, error)
	Complete(context.Context, Peer, uuid.UUID, Finish) (Ack, error)
}

type ClaimBinding struct{ WorkerID, ClaimRequestID, LeaseID uuid.UUID }

// ReplayCipher uses a dedicated injected worker-domain key, never tenant keys,
// JWT signing material or engineering credentials. Unknown keys fail closed.
type ReplayCipher interface {
	Seal(context.Context, ClaimBinding, []byte) (keyID string, sealed []byte, err error)
	Open(context.Context, string, ClaimBinding, []byte) ([]byte, error)
	Fingerprint(context.Context, string, []byte) (string, error)
}
type Job struct {
	BuildProfile                                                              *buildplane.RecordedBuildProfile `json:"build_profile,omitempty"`
	BuildProfileDigest                                                        string                           `json:"build_profile_digest,omitempty"`
	ReadinessProfile                                                          *deployments.Profile             `json:"readiness_profile,omitempty"`
	ReadinessProfileDigest                                                    string                           `json:"readiness_profile_digest,omitempty"`
	Runtime                                                                   Runtime
	ActorType                                                                 string
	ActorKeyID                                                                *uuid.UUID
	SubjectID                                                                 *string
	SourceObjectID, VersionID                                                 *uuid.UUID
	ID, ProjectID, FunctionID, ResourceID, RuntimeID                          uuid.UUID
	Environment, Kind, RuntimeKey                                             string
	PolicyEpoch                                                               int64
	DeadlineAt                                                                time.Time
	ExecutionID, DeploymentID, BuildID, SourceID, ArtifactID, ConfigurationID *uuid.UUID
	WorkerCapabilities                                                        json.RawMessage
}

// Qualifications verifies actual signed host/runtime/worker evidence and pinned
// resources; caller configuration booleans and guest reports are not evidence.
type Qualifications interface {
	Peer(context.Context, *sql.Tx, Peer, []string) error
	Job(context.Context, *sql.Tx, Peer, Job) error
}

// Assignments must resolve assigned finite JSON/configuration through qualified
// private custody. Build/readiness receive no tenant secret or service authority.
type Assignments interface {
	Resolve(context.Context, *sql.Tx, Peer, Job) (Assignment, error)
}

// Successes verifies actual artifact/output/protocol proof and atomically writes
// real immutable version/result state in tx. Nil denies every successful finish.
type SuccessAccounting struct {
	StorageObjectIDs []uuid.UUID // exact verified IDs charged only through native ledger

	VersionID, ResultObjectID *uuid.UUID
	// Deprecated: nonzero is rejected; exact object IDs are the only charge authority.
	NewStorageBytes int64
}
type Successes interface {
	Commit(context.Context, *sql.Tx, Peer, Job, Lease, Finish) (SuccessAccounting, error)
}

// Teardown must prove the exact physical sandbox stopped. A nil hook never frees
// an expired worker's running resource reservation or permits unsafe retries.
type Teardown interface {
	Stop(context.Context, Peer, Job, Lease) error
}

// Allocation is returned only after verification of an immutable signed resource
// profile and trusted supervisor telemetry. Peak usage never defines allocation.
type Allocation struct{ MemoryMiB, CPUMillis, MaxDurationMS int64 }
type Metering interface {
	Verify(context.Context, *sql.Tx, Peer, Job, Lease, Finish) (Allocation, error)
}

// RecoveryAuthority verifies control-plane recovery intent and returns trusted
// physical termination observations. No report means no resource release.
type RecoveryAuthority interface {
	Observe(context.Context, Peer, Job, Lease) (Finish, error)
}

// UnmeteredRecovery is implemented by a RecoveryAuthority that can also prove
// a recovery for which no launcher meter exists: a signed NotStarted stop (no
// guest process was ever created) or an independent recover-unmetered
// approval (no launcher recorded the lease). unmetered=true is returned ONLY
// after such a proof; the engine then settles uncertain/WORKER_LOST with zero
// usage, without Metering.Verify or Teardown.Stop (neither can exist).
type UnmeteredRecovery interface {
	ObserveRecovery(context.Context, Peer, Job, Lease) (f Finish, unmetered bool, err error)
}
type RecoveryResult struct{ Settled, Blocked int }

// LogFinalization must verify actual persisted acknowledgments/sequence/content
// or an independently signed exact physical log-drain receipt. Worker-supplied
// LogsIncomplete=false is NEVER such proof. No native implementation is shipped.
type LogFinalization interface {
	VerifyFlush(context.Context, *sql.Tx, Peer, Job, Lease, Finish) (bool, error)
}

// TriggerVerifier checks immutable native producer authority in the current
// transaction. This never grants access to caller capabilities or secrets.
type TriggerVerifier interface {
	Database() *sql.DB
	AuthorizeJob(context.Context, *sql.Tx, Job) error
}

type Store struct {
	LeaseCursor, PreparationCursor *persistence.SweepCursor
	TriggerVerifier                TriggerVerifier
	BrokerCapabilities             brokercap.Verifier
	BuildPolicyKeys                map[string]ed25519.PublicKey
	BuildAdmissionPolicyHash       string
	LogFinalization                LogFinalization
	ReadinessKeys                  map[string]ed25519.PublicKey
	ReadinessPolicyHash            string
	DB                             *sql.DB
	Cipher                         ReplayCipher
	Qualifications                 Qualifications
	Assignments                    Assignments
	Successes                      Successes
	Teardown                       Teardown
	Metering                       Metering
	PoolSlots                      map[string]int
}
type envelope struct {
	Job             Job       `json:"original_job"`
	Lease           Lease     `json:"wire_lease"`
	PolicyEpoch     int64     `json:"original_policy_epoch"`
	RuntimeKey      string    `json:"runtime_key"`
	RequestHash     string    `json:"claim_request_hash"`
	ControlDeadline time.Time `json:"control_context_deadline"`
}
