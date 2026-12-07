package dto

import (
	"encoding/json"

	"superso.io/core/internal/modules/auth/model"
)

// ── Request DTOs ──────────────────────────────────────────────────────────────

// UpsertEmailProviderRequest configures the Email & Password provider behavior.
// Credentials for email delivery are handled by the integration (e.g. Resend).
type UpsertEmailProviderRequest struct {
	IsEnabled                bool    `json:"is_enabled"`
	RequireEmailVerification bool    `json:"require_email_verification"`
	AllowRegistration        bool    `json:"allow_registration"`
	AllowLogin               bool    `json:"allow_login"`
	MinPasswordLength        int     `json:"min_password_length"`
	PasswordPolicy           string  `json:"password_policy"` // "standard" | "strong"
	AllowPasswordReset       bool    `json:"allow_password_reset"`
	IntegrationID            *string `json:"integration_id"`  // Resend integration ID
	ConfirmLockout           bool    `json:"confirm_lockout"` // owner explicitly accepts disabling the last login method
}

// UpsertGoogleProviderRequest configures Google OAuth behavior.
// Credentials are managed via the Google integration (not stored here).
type UpsertGoogleProviderRequest struct {
	IsEnabled      bool    `json:"is_enabled"`
	IntegrationID  *string `json:"integration_id"` // Google OAuth integration ID
	ConfirmLockout bool    `json:"confirm_lockout"`
	// RedirectURLs is the exact-match allow-list of app return addresses.
	// Omitted (null) keeps the stored list; AllowRegistration likewise.
	RedirectURLs      *[]string `json:"redirect_urls,omitempty"`
	AllowRegistration *bool     `json:"allow_registration,omitempty"`
}

// UpsertFacebookProviderRequest configures Facebook OAuth behavior.
// Credentials are managed via the Facebook integration (not stored here).
type UpsertFacebookProviderRequest struct {
	IsEnabled      bool    `json:"is_enabled"`
	IntegrationID  *string `json:"integration_id"` // Facebook OAuth integration ID
	ConfirmLockout bool    `json:"confirm_lockout"`
	// RedirectURLs is the exact-match allow-list of app return addresses.
	// Omitted (null) keeps the stored list; AllowRegistration likewise.
	RedirectURLs      *[]string `json:"redirect_urls,omitempty"`
	AllowRegistration *bool     `json:"allow_registration,omitempty"`
}

// UpsertPhoneProviderRequest configures Phone (OTP) provider behavior.
// Credentials are managed via the Africa's Talking integration (not stored here).
type UpsertPhoneProviderRequest struct {
	IsEnabled         bool    `json:"is_enabled"`
	OTPLength         int     `json:"otp_length"`                   // 4–8
	OTPExpiry         int     `json:"otp_expiry"`                   // seconds
	AllowRegistration *bool   `json:"allow_registration,omitempty"` // nil preserves legacy auto-registration
	IntegrationID     *string `json:"integration_id"`               // Africa's Talking integration ID
	ConfirmLockout    bool    `json:"confirm_lockout"`
}

// ── Response DTO ──────────────────────────────────────────────────────────────

// ProviderResponse is the safe public representation of a provider config.
type ProviderResponse struct {
	ID            string                 `json:"id"`
	ProjectID     string                 `json:"project_id"`
	Provider      model.ProviderType     `json:"provider"`
	IsEnabled     bool                   `json:"is_enabled"`
	Config        map[string]interface{} `json:"config"`
	IntegrationID *string                `json:"integration_id"`
	State         model.ProviderState    `json:"state"`
	// CallbackURL is the read-only redirect URI to register with Google or
	// Facebook, computed from the server's OAUTH_CALLBACK_BASE_URL. Null when
	// OAuth is not configured on the server; omitted for non-OAuth providers.
	CallbackURL *OptionalString `json:"callback_url,omitempty"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

// ToProviderResponse converts a domain model to the safe response DTO.
func ToProviderResponse(p *model.AuthProviderConfig) ProviderResponse {
	r := ProviderResponse{
		ID:        p.ID.String(),
		ProjectID: p.ProjectID.String(),
		Provider:  p.Provider,
		IsEnabled: p.IsEnabled,
		Config:    p.Config,
		State:     p.State,
		CreatedAt: p.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt: p.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if p.IntegrationID != nil {
		s := p.IntegrationID.String()
		r.IntegrationID = &s
	}
	return r
}

// OptionalString marshals as a JSON string or null. A nil *OptionalString
// omits the field; a non-nil one with Set=false writes null.
type OptionalString struct {
	Value string
	Set   bool
}

func (o OptionalString) MarshalJSON() ([]byte, error) {
	if !o.Set {
		return []byte("null"), nil
	}
	return json.Marshal(o.Value)
}

// ProviderListResponse wraps all provider responses for a project.
type ProviderListResponse struct {
	Providers []ProviderResponse `json:"providers"`
}
