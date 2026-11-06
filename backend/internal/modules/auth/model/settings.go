package model

import (
	"time"

	"github.com/google/uuid"
)

// Access-token expiry modes (auth_settings.access_token_expiry_mode).
//
//   - AccessTokenExpiryFinite: access tokens carry an `exp` claim of
//     JWTExpirationMinutes after issuance.
//   - AccessTokenExpiryUnlimited: access tokens carry no `exp` claim. They are
//     bound to the refresh-token session that issued them (`sid` claim) and are
//     accepted only while that session exists, is not revoked, has not passed
//     its own expiry, the user is not disabled, and the project is still in
//     unlimited mode. See extauth/service/jwt.go.
//
// Zero JWTExpirationMinutes is unlimited and is stored together with the
// explicit unlimited mode. Older rows with a retained positive value and
// unlimited mode remain readable.
const (
	AccessTokenExpiryFinite    = "finite"
	AccessTokenExpiryUnlimited = "unlimited"
)

// IsValidAccessTokenExpiryMode reports whether mode is a stored mode value.
func IsValidAccessTokenExpiryMode(mode string) bool {
	return mode == AccessTokenExpiryFinite || mode == AccessTokenExpiryUnlimited
}

// AuthSettings stores per-project authentication configuration.
// One row per project (UNIQUE constraint on project_id).
type AuthSettings struct {
	ID                       uuid.UUID `json:"id"`
	ProjectID                uuid.UUID `json:"project_id"`
	AccessTokenExpiryMode    string    `json:"access_token_expiry_mode"` // "finite" | "unlimited"
	JWTExpirationMinutes     int       `json:"jwt_expiration_minutes"`
	RefreshTokenDays         int       `json:"refresh_token_days"`
	RequireEmailVerification bool      `json:"require_email_verification"`
	RequirePhoneVerification bool      `json:"require_phone_verification"`
	MinPasswordLength        int       `json:"min_password_length"`
	PasswordPolicy           string    `json:"password_policy"` // "standard" | "strong"
	AllowPasswordReset       bool      `json:"allow_password_reset"`
	SessionTimeoutMinutes    int       `json:"session_timeout_minutes"`
	RateLimitAttempts        int       `json:"rate_limit_attempts"`
	AllowedOrigins           []string  `json:"allowed_origins"`

	// Deprecated: as of Enterprise v0.3.1, email verification is always
	// OTP-based — see internal/modules/extauth/service/email_service.go. This
	// field is retained only so the auth_settings table (and any older row's
	// stored value) doesn't require a destructive migration; it is no longer
	// read by the verification flow and is not exposed through the settings
	// API (dto.UpdateSettingsRequest / dto.SettingsResponse).
	VerificationMethod string `json:"-"` // was "otp" | "link"

	// Deprecated: see VerificationMethod above. No longer read.
	VerificationCallbackURL string `json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DefaultSettings returns safe defaults for a newly created project.
func DefaultSettings(projectID uuid.UUID) *AuthSettings {
	return &AuthSettings{
		ProjectID:                projectID,
		AccessTokenExpiryMode:    AccessTokenExpiryFinite,
		JWTExpirationMinutes:     60,
		RefreshTokenDays:         30,
		RequireEmailVerification: true,
		RequirePhoneVerification: false,
		MinPasswordLength:        8,
		PasswordPolicy:           "standard",
		AllowPasswordReset:       true,
		SessionTimeoutMinutes:    1440,
		RateLimitAttempts:        5,
		AllowedOrigins:           []string{},
		VerificationMethod:       "otp",
		VerificationCallbackURL:  "",
	}
}
