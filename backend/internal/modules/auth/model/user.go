package model

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

// AuthUser represents an end user registered through the authentication system.
// PasswordHash and VerificationToken are excluded from JSON serialization.
type AuthUser struct {
	ID                  uuid.UUID  `json:"id"`
	PublicID            string     `json:"public_id"`   // e.g. "usr_8dfh83h8f4a2b9c1"
	ProjectID           uuid.UUID  `json:"project_id"`
	Email               *string    `json:"email"`
	Phone               *string    `json:"phone"`
	PasswordHash        string     `json:"-"`
	Provider            string     `json:"provider"`
	ProviderUID         *string    `json:"provider_uid"`
	FullName            string     `json:"full_name"`
	Role                string     `json:"role"` // owner-managed label; does not grant API permissions
	Metadata            map[string]interface{} `json:"-"` // full internal values; may include owner-only fields
	PublicMetadata      map[string]interface{} `json:"metadata,omitempty"`
	Username            *string    `json:"username"`
	AvatarURL           *string    `json:"avatar_url"`
	Country             *string    `json:"country"`
	Timezone            *string    `json:"timezone"`
	Verified            bool       `json:"verified"`
	VerificationToken   *string    `json:"-"`
	VerificationSentAt  *time.Time `json:"verification_sent_at"`
	PhoneVerified       bool       `json:"phone_verified"`
	Disabled            bool       `json:"disabled"`
	LastLoginAt         *time.Time `json:"last_login_at"`
	LastIP              *string    `json:"last_ip"`
	DeletedAt           *time.Time `json:"deleted_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// GeneratePublicID generates a cryptographically random public user identifier.
// Format: usr_ + 16 random hex characters = "usr_xxxxxxxxxxxxxxxx"
func GeneratePublicID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// Fallback to UUID-based ID if crypto/rand fails (should never happen).
		return "usr_" + uuid.New().String()[:16]
	}
	return "usr_" + hex.EncodeToString(b)
}
