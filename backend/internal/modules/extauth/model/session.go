package model

import (
	"time"

	"github.com/google/uuid"
)

// AuthSession is a refresh-token record for an end user.
// Only the SHA-256 hash of the plaintext token is stored.
// The plaintext is returned once at creation and never persisted.
type AuthSession struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	ProjectID        uuid.UUID `json:"project_id"`
	RefreshTokenHash string    `json:"-"` // never exposed
	IPAddress        *string   `json:"ip_address"`
	UserAgent        *string   `json:"user_agent"`
	// Rich tracking fields (populated at session creation)
	DeviceName *string    `json:"device_name"`
	Browser    *string    `json:"browser"`
	OS         *string    `json:"os"`
	Country    *string    `json:"country"`
	LastSeenAt time.Time  `json:"last_seen_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	// ExpiresAt is nil when the project's refresh-token lifetime is
	// unlimited (auth_settings.refresh_token_days = 0): the session has no
	// absolute lifetime expiry. A positive idle timeout can still expire it,
	// and logout, revocation, account disable or refresh rotation still end it.
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// IsExpired reports whether the session has passed its expiry time.
// A session with no expiry (unlimited lifetime) is never expired.
func (s *AuthSession) IsExpired() bool {
	return s.ExpiresAt != nil && time.Now().UTC().After(*s.ExpiresAt)
}

// IsRevoked reports whether the session has been explicitly revoked.
func (s *AuthSession) IsRevoked() bool { return s.RevokedAt != nil }

// UnlimitedAccessState is the live state checked for every session-bound access
// token (see extauth/service/jwt.go).
type UnlimitedAccessState struct {
	Found             bool   // a session with this id exists for the user in the project
	Revoked           bool   // revoked_at is set
	Expired           bool   // expires_at has passed
	UserDisabled      bool   // the user account is disabled
	ProjectExpiryMode string // auth_settings.access_token_expiry_mode ("finite" when no row)
}
