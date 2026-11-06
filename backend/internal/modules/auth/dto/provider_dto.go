package dto

import (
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
	IntegrationID            *string `json:"integration_id"` // Resend integration ID
}

// UpsertGoogleProviderRequest configures Google OAuth behavior.
// Credentials are managed via the Google integration (not stored here).
type UpsertGoogleProviderRequest struct {
	IsEnabled     bool    `json:"is_enabled"`
	IntegrationID *string `json:"integration_id"` // Google OAuth integration ID
}

// UpsertFacebookProviderRequest configures Facebook OAuth behavior.
// Credentials are managed via the Facebook integration (not stored here).
type UpsertFacebookProviderRequest struct {
	IsEnabled     bool    `json:"is_enabled"`
	IntegrationID *string `json:"integration_id"` // Facebook OAuth integration ID
}

// UpsertPhoneProviderRequest configures Phone (OTP) provider behavior.
// Credentials are managed via the Africa's Talking integration (not stored here).
type UpsertPhoneProviderRequest struct {
	IsEnabled     bool    `json:"is_enabled"`
	OTPLength     int     `json:"otp_length"` // 4–8
	OTPExpiry     int     `json:"otp_expiry"` // seconds
	IntegrationID *string `json:"integration_id"` // Africa's Talking integration ID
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
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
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

// ProviderListResponse wraps all provider responses for a project.
type ProviderListResponse struct {
	Providers []ProviderResponse `json:"providers"`
}
