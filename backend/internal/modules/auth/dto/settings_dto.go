package dto

import (
	"superso.io/core/internal/modules/auth/model"
)

// ── Request DTOs ──────────────────────────────────────────────────────────────

// UpdateSettingsRequest allows updating project-level auth settings.
//
// Every numeric field is a pointer: an omitted field (JSON null or absent)
// keeps the project's persisted value and is never reset to a default. That
// is what frees the value 0 to carry meaning.
//
// For the three DURATION fields — jwt_expiration_minutes, refresh_token_days
// and session_timeout_minutes — 0 means unlimited (no time-based expiry).
// For the count fields (min_password_length, rate_limit_attempts) 0 is not
// meaningful and is rejected; their existing bounds are unchanged.
//
// AccessTokenExpiryMode ("finite" | "unlimited") stays accepted for API
// compatibility: it is equivalent to sending jwt_expiration_minutes 0
// (unlimited) or a positive value (finite). When both are sent, the minutes
// value wins.
type UpdateSettingsRequest struct {
	AccessTokenExpiryMode    string   `json:"access_token_expiry_mode"`
	JWTExpirationMinutes     *int     `json:"jwt_expiration_minutes"`
	RefreshTokenDays         *int     `json:"refresh_token_days"`
	RequireEmailVerification bool     `json:"require_email_verification"`
	RequirePhoneVerification bool     `json:"require_phone_verification"`
	MinPasswordLength        *int     `json:"min_password_length"`
	PasswordPolicy           string   `json:"password_policy"`
	AllowPasswordReset       bool     `json:"allow_password_reset"`
	SessionTimeoutMinutes    *int     `json:"session_timeout_minutes"`
	RateLimitAttempts        *int     `json:"rate_limit_attempts"`
	AllowedOrigins           []string `json:"allowed_origins"`
}

// ── Response DTOs ─────────────────────────────────────────────────────────────

// SettingsResponse is the public representation of auth settings.
type SettingsResponse struct {
	ID                       string   `json:"id"`
	ProjectID                string   `json:"project_id"`
	AccessTokenExpiryMode    string   `json:"access_token_expiry_mode"`
	JWTExpirationMinutes     int      `json:"jwt_expiration_minutes"`
	RefreshTokenDays         int      `json:"refresh_token_days"`
	RequireEmailVerification bool     `json:"require_email_verification"`
	RequirePhoneVerification bool     `json:"require_phone_verification"`
	MinPasswordLength        int      `json:"min_password_length"`
	PasswordPolicy           string   `json:"password_policy"`
	AllowPasswordReset       bool     `json:"allow_password_reset"`
	SessionTimeoutMinutes    int      `json:"session_timeout_minutes"`
	RateLimitAttempts        int      `json:"rate_limit_attempts"`
	AllowedOrigins           []string `json:"allowed_origins"`
	CreatedAt                string   `json:"created_at"`
	UpdatedAt                string   `json:"updated_at"`
}

// ToSettingsResponse converts a domain model to the response DTO.
func ToSettingsResponse(s *model.AuthSettings) SettingsResponse {
	origins := s.AllowedOrigins
	if origins == nil {
		origins = []string{}
	}
	return SettingsResponse{
		ID:                       s.ID.String(),
		ProjectID:                s.ProjectID.String(),
		AccessTokenExpiryMode:    s.AccessTokenExpiryMode,
		// Unlimited is reported as 0 minutes — the same value the API
		// accepts — including for rows written before 0 was the stored
		// form, which kept their last finite value alongside the mode.
		JWTExpirationMinutes:     jwtMinutesFor(s),
		RefreshTokenDays:         s.RefreshTokenDays,
		RequireEmailVerification: s.RequireEmailVerification,
		RequirePhoneVerification: s.RequirePhoneVerification,
		MinPasswordLength:        s.MinPasswordLength,
		PasswordPolicy:           s.PasswordPolicy,
		AllowPasswordReset:       s.AllowPasswordReset,
		SessionTimeoutMinutes:    s.SessionTimeoutMinutes,
		RateLimitAttempts:        s.RateLimitAttempts,
		AllowedOrigins:           origins,
		CreatedAt:                s.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:                s.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// jwtMinutesFor reports the access-token expiry as the API expresses it:
// 0 when the project is unlimited, otherwise the configured minutes.
func jwtMinutesFor(s *model.AuthSettings) int {
	if s.AccessTokenExpiryMode == model.AccessTokenExpiryUnlimited {
		return 0
	}
	return s.JWTExpirationMinutes
}
