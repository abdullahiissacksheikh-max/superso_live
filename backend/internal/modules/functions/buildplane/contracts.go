// Package buildplane owns source/build mutations. It never extracts archives,
// executes source, invokes dependency tools or manufactures successful versions.
package buildplane

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

var ErrInvalid = errors.New("invalid functions build-plane request")
var ErrNotFound = errors.New("functions build-plane resource not found")
var ErrConflict = errors.New("functions build-plane state conflict")
var ErrUnavailable = errors.New("qualified private build capability unavailable")
var ErrRuntimeUnsupported = errors.New("runtime build policy is not qualified")
var ErrQuota = errors.New("functions build/storage quota exceeded")
var ErrIntegrity = errors.New("private source integrity verification failed")

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Source struct {
	ID          uuid.UUID                `json:"id"`
	ProjectID   uuid.UUID                `json:"project_id"`
	Environment string                   `json:"environment"`
	CreatedAt   time.Time                `json:"created_at"`
	FunctionID  uuid.UUID                `json:"function_id"`
	SHA256      string                   `json:"sha256"`
	Manifest    fnruntime.SourceManifest `json:"manifest"`
	SizeBytes   int64                    `json:"size_bytes"`
	State       string                   `json:"state"`
}
type Diagnostic struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}
type Validation struct {
	Valid       bool         `json:"valid"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}
type Build struct {
	ID              uuid.UUID  `json:"id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	Environment     string     `json:"environment"`
	CreatedAt       time.Time  `json:"created_at"`
	FunctionID      uuid.UUID  `json:"function_id"`
	SourceID        uuid.UUID  `json:"source_id"`
	State           string     `json:"state"`
	VersionID       *uuid.UUID `json:"version_id,omitempty"`
	ErrorCode       *string    `json:"error_code,omitempty"`
	LogsIncomplete  bool       `json:"logs_incomplete"`
	CancelRequested bool       `json:"cancel_requested"`
}
type Runtime struct {
	ID                                                          uuid.UUID
	Key, Language, Family, ImageDigest, AdapterDigest, OS, Arch string
}
type Signed struct {
	KeyID     string
	Payload   json.RawMessage
	Signature []byte
}
type ObjectSpec struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	Kind        string    `json:"kind"`
	SHA256      string    `json:"sha256"`
	SizeBytes   int64     `json:"size_bytes"`
	StorageKey  string    `json:"storage_key"`
}
type ObjectReceipt struct {
	Object             ObjectSpec `json:"object"`
	EncryptionProtocol string     `json:"encryption_protocol"`
	EvidenceSHA256     string     `json:"evidence_sha256"`
	IssuedAt           time.Time  `json:"issued_at"`
	ExpiresAt          time.Time  `json:"expires_at"`
}

// Gateway is an independently qualified encrypted private object service. Put
// acknowledges immutable durable encrypted custody, not a temporary host file.
// It must honor context deadlines and retain orphan uploads for bounded recovery;
// a separate reconciler proves erasure after a metadata transaction rolls back.
type Gateway interface {
	Put(context.Context, ObjectSpec, io.Reader) (Signed, error)
	Stat(context.Context, ObjectSpec) (Signed, error)
	Open(context.Context, ObjectSpec) (io.ReadCloser, Signed, error)
}
type RuntimePolicy struct {
	offline                 *RecordedBuildProfile `json:"-"`
	RuntimeID               uuid.UUID             `json:"runtime_registry_id"`
	RuntimeKey              string                `json:"runtime_id"`
	ImageDigest             string                `json:"image_digest"`
	AdapterDigest           string                `json:"adapter_digest"`
	Language                string                `json:"language"`
	Family                  string                `json:"family"`
	OS                      string                `json:"os"`
	Arch                    string                `json:"arch"`
	ProfileSHA256           string                `json:"profile_sha256"`
	EvidenceSHA256          string                `json:"evidence_sha256"`
	AdmissionPolicySHA256   string                `json:"admission_policy_sha256"`
	IssuedAt                time.Time             `json:"issued_at"`
	ExpiresAt               time.Time             `json:"expires_at"`
	MaxProjectPendingBuilds int                   `json:"max_project_pending_builds"`
	MaxGlobalPendingBuilds  int                   `json:"max_global_pending_builds"`
}
type PolicyAttestor interface {
	Attest(context.Context, Runtime) (Signed, error)
}

// BuildCompletion is assembled only by the authenticated, already-fenced private
// worker engine. It is not accepted as an owner/application request body.
type BuildCompletion struct {
	ProjectID, FunctionID, BuildID, JobID, LeaseID, WorkerID uuid.UUID
	Environment                                              string
	Generation, PolicyEpoch                                  int64
}
type ArtifactCandidate struct {
	ObjectReceipt     Signed
	Verification      Signed
	Manifest          []byte
	ManifestKeyID     string
	ManifestSignature []byte
}
type ArtifactVerification struct {
	BuildID, SourceID, FunctionID, ProjectID, JobID, LeaseID, WorkerID                                                          uuid.UUID
	Environment                                                                                                                 string
	Generation, PolicyEpoch                                                                                                     int64
	ArtifactID                                                                                                                  uuid.UUID
	ArtifactSHA256, ManifestSHA256, SourceSHA256, SourceManifestSHA256, BuildProfileSHA256, VerifiedFilesSHA256, EvidenceSHA256 string
	IssuedAt, ExpiresAt                                                                                                         time.Time
}

// ArtifactVerifier must independently verify quarantined artifact bytes/files,
// provenance/dependency inventory and encrypted private durability. Its signed
// receipts are issued by trusted gateways, never the untrusted builder/guest.
type ArtifactVerifier interface {
	Verify(context.Context, BuildCompletion, uuid.UUID) (ArtifactCandidate, error)
}
type CommittedVersion struct {
	VersionID, ObjectID uuid.UUID
	Number              int64
	StorageObjectIDs    []uuid.UUID
	// Advisory only. The worker must charge exact IDs through the ledger.
	UnchargedStorageBytes int64
}

// Missing dependencies fail closed for new source/build work. CancelBuild does
// not need storage/key custody, so emergency cancellation remains available.
// Keys and the admission-policy digest come from trusted operator configuration,
// never owner JSON, dashboard JWTs or engineering credential discovery.
type Store struct {
	DB                    *sql.DB
	Gateway               Gateway
	GatewayKeys           map[string]ed25519.PublicKey // private object receipts only
	VerifierKeys          map[string]ed25519.PublicKey // independently verified build artifacts only
	Policies              PolicyAttestor
	PolicyKeys            map[string]ed25519.PublicKey
	AdmissionPolicySHA256 string
	ArtifactVerifier      ArtifactVerifier
	ArtifactKeys          map[string]ed25519.PublicKey
}
