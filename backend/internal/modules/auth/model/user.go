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

// IdentityVerified reports whether the identity the account signs in with is
// verified: the phone for phone accounts, the provider identity for Google and
// Facebook accounts, the email for email/password accounts (which follow the
// email verification policy). Verified holds email verification only,
// so a phone-only account must not be judged by it.
func (u *AuthUser) IdentityVerified() bool {
	switch u.Provider {
	case "phone":
		return u.PhoneVerified
	case "google", "facebook":
		// The account was created by a completed provider sign-in, which
		// authenticates the provider identity even when no verified email was
		// shared (common on Facebook).
		return u.Verified || (u.ProviderUID != nil && *u.ProviderUID != "")
	}
	return u.Verified
}

// AccountStatus is the owner-facing lifecycle status: disabled always wins,
// otherwise active once the sign-in identity is verified.
func (u *AuthUser) AccountStatus() string {
	switch {
	case u.Disabled:
		return "disabled"
	case u.IdentityVerified():
		return "active"
	default:
		return "unverified"
	}
}

// IdentityVerifiedSQL is the SQL form of IdentityVerified for auth_users rows.
const IdentityVerifiedSQL = "(CASE WHEN provider = 'phone' THEN phone_verified WHEN provider IN ('google','facebook') THEN (verified OR COALESCE(provider_uid,'') <> '') ELSE verified END)"

// ProfileEdit is an owner edit of profile fields. A nil field is unchanged;
// an empty string clears an optional field. Identifiers, provider subjects,
// verification flags, security data and timestamps are not editable.
type ProfileEdit struct {
	FullName *string
	Username *string
	Email    *string
	Phone    *string
	Country  *string
	Timezone *string
}
