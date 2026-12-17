package model

import (
	"time"

	"github.com/google/uuid"
)

// E2EEKey is a participant's announced public key for E2EE key agreement.
// The server is a zero-knowledge relay: it stores public keys only.
type E2EEKey struct {
	ID            uuid.UUID
	SessionID     uuid.UUID
	ParticipantID uuid.UUID
	Epoch         int
	PublicKey     string
	Algorithm     string
	CreatedAt     time.Time
}
