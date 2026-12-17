package deletion

import (
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/cursor"
	"time"
)

var ErrInvalid = errors.New("invalid functions deletion request")
var ErrNotFound = errors.New("functions deletion resource not found")
var ErrConflict = errors.New("functions deletion state conflict")
var ErrUnavailable = errors.New("functions deletion unavailable")
var ErrPending = errors.New("functions physical cleanup remains pending")

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Operation struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	CreatedAt   time.Time `json:"created_at"`
	Kind        string    `json:"kind"`
	ResourceID  uuid.UUID `json:"resource_id"`
	State       string    `json:"state"`
	ErrorCode   *string   `json:"error_code,omitempty"`
}
type Store struct {
	DB                     *sql.DB
	Cursors                *cursor.Signer
	Drainer                ProofProvider
	Eraser                 ProofProvider
	DrainKeys, ErasureKeys map[string]ed25519.PublicKey
	// Optional supplemental guard; never substitutes for the mandatory native ledger.
	SettleStorage StorageSettlement
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
