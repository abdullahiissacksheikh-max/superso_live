package model

import (
	"time"

	"github.com/google/uuid"
)

// UserSecurityOverride stores per-user security policy overrides for a project.
// NULL fields mean "inherit from project SecurityPolicy".
// When ExpiresAt is set the override automatically stops being applied after that time.
type UserSecurityOverride struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	ProjectID uuid.UUID `json:"project_id"`

	// Session overrides (nil = inherit)
	SessionMode        *string `json:"session_mode"`
	SessionMaxDevices  *int    `json:"session_max_devices"`

	// Trusted device overrides (nil = inherit)
	TrustedDevicesEnabled *bool `json:"trusted_devices_enabled"`
	TrustedDevicesMax     *int  `json:"trusted_devices_max"`

	// Token lifetime overrides (nil = inherit)
	AccessTokenMinutes    *int `json:"access_token_minutes"`
	RefreshTokenDays      *int `json:"refresh_token_days"`
	SessionTimeoutMinutes *int `json:"session_timeout_minutes"`

	// Behaviour flags
	AllowBypassOTP        bool `json:"allow_bypass_otp"`
	AllowMultipleSessions bool `json:"allow_multiple_sessions"`

	// Temporary expiration — nil means the override is permanent until explicitly deleted
	ExpiresAt *time.Time `json:"expires_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsExpired returns true if the override has passed its expiry time.
func (o *UserSecurityOverride) IsExpired() bool {
	return o.ExpiresAt != nil && time.Now().UTC().After(*o.ExpiresAt)
}
