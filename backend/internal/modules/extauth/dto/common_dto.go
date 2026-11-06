// Package dto holds all request/response types for the external authentication API.
// Every response follows the standard envelope:
//
//	{ "success": bool, "message": string, "data": any, "meta": MessageMeta }
//
// The "meta" field reports which notifications were actually dispatched.
package dto

import (
	authModel "superso.io/core/internal/modules/auth/model"
	"superso.io/core/pkg/event"
)

// ── Standard response envelope ────────────────────────────────────────────────

// APIResponse is the standard response envelope for all external auth endpoints.
type APIResponse struct {
	Success    bool           `json:"success"`
	Message    string         `json:"message"`
	Data       interface{}    `json:"data,omitempty"`
	Meta       *event.Result  `json:"meta,omitempty"`
	// Error is a machine-readable error code (e.g. "OTP_COOLDOWN", "DEVICE_LIMIT_REACHED").
	// Only present on error responses from the policy engine.
	Error      string         `json:"error,omitempty"`
	// RetryAfter is the number of seconds to wait before retrying (present on 429 responses).
	RetryAfter int            `json:"retry_after,omitempty"`
}

// ── Auth result ───────────────────────────────────────────────────────────────

// AuthResult is returned after a successful register or login.
type AuthResult struct {
	User         *authModel.AuthUser `json:"user"`
	AccessToken  string              `json:"access_token"`
	RefreshToken string              `json:"refresh_token"`
	TokenType    string              `json:"token_type"`   // always "Bearer"
	ExpiresIn    int                 `json:"expires_in"`   // seconds
}

// ── Refresh token ─────────────────────────────────────────────────────────────

// RefreshRequest carries the refresh token for token rotation.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshResult is returned after a successful token refresh.
type RefreshResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}
