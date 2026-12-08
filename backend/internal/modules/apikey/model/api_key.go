package model

import (
	"time"

	"github.com/google/uuid"
)

// APIKey represents an API key belonging to a project.
// KeyHash is stored using SHA-256; the plaintext is never persisted.
type APIKey struct {
	ID              uuid.UUID  `json:"id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	CreatedBy       uuid.UUID  `json:"created_by"`
	KeyPrefix       string     `json:"key_prefix"`
	EncryptedSecret []byte     `json:"-"` // write-only in ordinary repository operations
	KeyHash         string     `json:"-"` // never expose
	Permissions     []string   `json:"permissions"`
	AllowedDomains  []string   `json:"allowed_domains"`
	AllowedIPs      []string   `json:"allowed_ips"`
	LastUsedAt      *time.Time `json:"last_used_at"`
	ExpiresAt       *time.Time `json:"expires_at"`
	IsActive        bool       `json:"is_active"`
	// TrustedServer (ARCH-08): a machine credential that acts without a user
	// token inside its project (bypasses project policies; still bound by
	// read/write/delete, expiry and allowed IPs). Opt-in, never automatic.
	TrustedServer bool      `json:"trusted_server"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// CreatedByName is populated from a JOIN with the admins table.
	// It is not stored in this table and is never serialised directly.
	CreatedByName string `json:"-"`

	// ProjectActive is true when the owning project is active (status
	// 'active' and not archived). Populated only by FindByKeyHash (request
	// authentication); never serialised.
	ProjectActive bool `json:"-"`
}
