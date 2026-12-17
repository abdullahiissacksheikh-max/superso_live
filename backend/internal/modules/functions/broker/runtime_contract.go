package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/workerengine"
)

var ErrPending = errors.New("broker operation already initiated")
var ErrUncertain = errors.New("broker operation effects uncertain")
var ErrConflict = errors.New("broker operation identity conflict")

type Call struct {
	ExecutionID uuid.UUID       `json:"execution_id"`
	AttemptID   uuid.UUID       `json:"execution_attempt_id"`
	Generation  int64           `json:"lease_generation"`
	OperationID uuid.UUID       `json:"operation_id"`
	Service     string          `json:"service"`
	Action      string          `json:"action"`
	Resource    string          `json:"resource"`
	Input       json.RawMessage `json:"input"`
}
type Result struct {
	OperationID uuid.UUID       `json:"operation_id"`
	Output      json.RawMessage `json:"output"`
}
type Capability struct {
	Token       string    `json:"token"`
	ExpiresAt   time.Time `json:"expires_at"`
	PolicyEpoch int64     `json:"policy_epoch"`
}

// Scope is native metadata only, never a guest-supplied identity. Operation keeps
// original initiation audit while Job/Lease/Claims describe the CURRENT attempt.
type Scope struct {
	Peer             workerengine.Peer
	Job              workerengine.Job
	Lease            workerengine.Lease
	Claims           brokercap.Claims
	Operation        accounting.BrokerOperation
	MaxResponseBytes int64
	// Current native service policy is compared around callback boundaries. It
	// is not part of the stable semantic operation identity or public wire.
	NativePolicySHA256 string
}
type PolicySnapshot struct {
	EvidenceSHA256   string             `json:"evidence_sha256"`
	Project          []management.Grant `json:"project"`
	Environment      []management.Grant `json:"environment"`
	Admitted         []management.Grant `json:"admitted"`
	Current          []management.Grant `json:"current"`
	MaxCalls         int                `json:"max_calls"`
	MaxOutstanding   int                `json:"max_outstanding"`
	MaxRequestBytes  int                `json:"max_request_bytes"`
	MaxResponseBytes int                `json:"max_response_bytes"`
}

// BrokerPolicy must verify actual original host/runtime/pool/capability issuance
// and CURRENT project/environment/admitted/current ceilings. It uses this TX,
// respects context and must not mutate inputs, native SQL or open another Core
// connection behind the caller's locks. Missing evidence or a layer denies.
type BrokerPolicy interface {
	Snapshot(context.Context, *sql.Tx, Scope, management.ConfigurationCreate) (PolicySnapshot, error)
}
type OperationFingerprints interface {
	Fingerprint(context.Context, *sql.Tx, Scope, string, []byte) (string, string, error)
}

// ResponseCustody supplies actual encrypted bytes/receipts in THIS ordered TX.
// Publish stages verified bytes and calls native broker direct-hold settlement;
// Read reauthenticates known charged ciphertext. No plaintext SQL cache qualifies.
type ResponseCustody interface {
	Database() *sql.DB
	PublishBrokerResult(context.Context, *sql.Tx, Scope, json.RawMessage) (uuid.UUID, error)
	ReadBrokerResult(context.Context, *sql.Tx, Scope) (json.RawMessage, error)
}
type Service interface {
	Issue(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof) (Capability, error)
	Call(context.Context, workerengine.Peer, string, Call) (Result, error)
}
