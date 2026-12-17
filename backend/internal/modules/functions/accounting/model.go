// Package accounting owns atomic per-object storage charges, not custody/auth.
package accounting

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
)

var ErrInvalid = errors.New("invalid functions storage accounting request")
var ErrConflict = errors.New("functions storage accounting conflict")
var ErrUnknown = errors.New("functions object charge requires reconciliation")
var ErrQuota = errors.New("functions object storage quota exhausted")
var ErrUnavailable = errors.New("functions storage accounting unavailable")

type Scope struct {
	ProjectID   uuid.UUID
	Environment string
}
type Object struct {
	ID                              uuid.UUID
	Kind, SHA256, StorageKey, State string
	SizeBytes                       int64
	ManifestSHA256, SigningKeyID    *string
}
type Charge struct {
	Object                Object
	State                 string
	Bytes                 sql.NullInt64
	Origin                sql.NullString
	Reference             uuid.NullUUID
	ChargedAt, ReleasedAt sql.NullTime
	ReleaseEvidence       sql.NullString
}
type Reservation struct {
	ID                   uuid.UUID
	Scope                Scope
	Kind                 string
	ExecutionID, BuildID uuid.NullUUID
	Budget               json.RawMessage
	ChargedBytes         int64
	SettledAt            sql.NullTime
}

// Validator must reuse current immutable native deployment/build policy, not
// trust a recognizable budget tag or caller-supplied integer. No default exists.
type ReservationValidator interface {
	Validate(context.Context, *sql.Tx, Reservation) (int64, error)
}

// ErasureVerifier validates exact private custody receipt(s) and immutable
// object identities before counter release. It returns a canonical evidence
// digest; it must verify actual completed erasure, not merely queued deletion.
// This is an adapter to the actual trusted gateway/deletion proof contract, not
// a new token issuer. No provider implementation or boolean fallback is shipped.
type ErasureVerifier interface {
	Verify(context.Context, *sql.Tx, Scope, []Object, []byte) (string, error)
}
type Ledger struct {
	Reservations       ReservationValidator
	Erasures           ErasureVerifier
	ReconciliationKeys map[string]ed25519.PublicKey
}
type DirectHold struct {
	tx        *sql.Tx
	scope     Scope
	bytes     int64
	reference uuid.UUID
	consumed  bool
}

func validScope(s Scope) bool {
	return s.ProjectID != uuid.Nil && (s.Environment == "development" || s.Environment == "production")
}
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func validObject(o Object) bool {
	return o.ID != uuid.Nil && o.Kind != "" && len(o.Kind) <= 32 && validDigest(o.SHA256) && o.StorageKey != "" && len(o.StorageKey) <= 512 && o.SizeBytes >= 0 && (o.State == "quarantined" || o.State == "verified" || o.State == "rejected" || o.State == "deleting" || o.State == "deleted") && (o.ManifestSHA256 == nil || validDigest(*o.ManifestSHA256))
}
