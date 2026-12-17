package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type InputAdmission struct {
	FunctionID, IdempotencyKey uuid.UUID
	Mode                       string
	Input                      json.RawMessage
}
type InputScope struct {
	Principal  Principal
	FunctionID uuid.UUID
}
type InputFingerprint struct {
	KeyID, MAC     string
	PlaintextBytes int
}
type InputPlan struct {
	ObjectID uuid.UUID
	NewBytes int64
}

// AuthorizedInput contains detached immutable current Core authority. It grants
// only this bounded publication; it is not a reusable guest/broker capability.
type AuthorizedInput struct {
	Scope                                   InputScope
	ObjectID, DeploymentID, ConfigurationID uuid.UUID
	PolicyEpoch                             int64
	IdempotencyKey                          uuid.UUID
	Fingerprint                             InputFingerprint
	InputSHA256                             string
	PlaintextBytes                          int
	NewBytes                                int64
	DeadlineAt                              time.Time
}
type PublishedInput struct{ ObjectID uuid.UUID }

// Native implementations must use THIS tx (never Commit/Rollback/new DB locks),
// validate actual encrypted receipt/current key and use the native ledger to
// publish+charge exactly once. Plan/Fingerprint NEVER publish. Historical MAC
// keys remain available for every referencing cache/object lifetime. No default,
// credentials, engineering keys, permissive adapter or physical fallback exists.
type TransactionalInputPublisher interface {
	Database() *sql.DB
	Fingerprint(context.Context, *sql.Tx, InputScope, string, json.RawMessage) (InputFingerprint, error)
	Plan(context.Context, *sql.Tx, InputScope, string, int64) (InputPlan, error)
	Publish(context.Context, *sql.Tx, AuthorizedInput, json.RawMessage) (PublishedInput, error)
	VerifyInputAtKey(context.Context, *sql.Tx, InputScope, uuid.UUID, string) (VerifiedInput, error)
}
