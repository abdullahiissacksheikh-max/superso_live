package httpingress

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// SecretScope is detached native authority metadata, not a key, principal or
// admission capability. The pinned version need not be the secret's active
// version; it must remain explicitly retained, unrevoked and purpose-qualified.
type SecretScope struct {
	ProjectID, FunctionID, TriggerID, SecretID, SecretVersionID uuid.UUID
	Environment, KeyID                                          string
	TriggerRevision, FunctionPolicyEpoch, SecretPolicyEpoch     int64
	SecretVersion                                               int64
}

// Authenticated contains no plaintext, ciphertext, headers or raw body. A caller
// must reauthenticate in its actual admission transaction; this value neither
// admits a delivery nor authorizes a runtime or secret release to a worker.
type Authenticated struct {
	Scope      SecretScope
	EventID    uuid.UUID
	SignedAt   time.Time
	BodySHA256 string
}

// NativeAuthenticator never returns tenant secret material. Implementations
// require an owned same-database transaction binding; a bare caller-supplied Tx
// is not evidence of which database owns it.
type NativeAuthenticator interface {
	Database() *sql.DB
	VerifyHTTP(context.Context, *sql.Tx, uuid.UUID, http.Header, []byte) (Authenticated, error)
}
