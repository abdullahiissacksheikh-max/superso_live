package dto

import (
	"superso.io/core/internal/modules/auth/model"
)

// ── Resend ────────────────────────────────────────────────────────────────────

// UpsertResendRequest configures the Resend email integration.
type UpsertResendRequest struct {
	APIKey    string `json:"api_key"`   // encrypted before storage; never returned
	FromEmail string `json:"from_email"`
	ReplyTo   string `json:"reply_to"`  // optional
	Enabled   bool   `json:"enabled"`
}

// ── Africa's Talking ──────────────────────────────────────────────────────────

// UpsertAfricasTalkingRequest configures the Africa's Talking SMS integration.
type UpsertAfricasTalkingRequest struct {
	APIKey   string `json:"api_key"`   // encrypted before storage; never returned
	Username string `json:"username"`
	SenderID string `json:"sender_id"` // optional
	Enabled  bool   `json:"enabled"`
}

// ── Hormuud SMS ───────────────────────────────────────────────────────────────

// UpsertHormuudRequest configures the Hormuud SMS gateway integration.
// Hormuud is a Somali telecom provider that supports transactional SMS for OTP,
// notifications, payment alerts, security alerts, and general messaging.
type UpsertHormuudRequest struct {
	Username        string `json:"username"`          // gateway username
	Password        string `json:"password"`          // encrypted before storage; never returned
	SenderID        string `json:"sender_id"`         // optional alphanumeric sender ID
	DefaultValidity int    `json:"default_validity"`  // message TTL in seconds (default 3600)
	AuthType        string `json:"auth_type"`         // "bearer_token" | "basic_auth"
	Enabled         bool   `json:"enabled"`
}

// ── Google OAuth ──────────────────────────────────────────────────────────────

// UpsertGoogleIntegrationRequest configures Google OAuth credentials.
type UpsertGoogleIntegrationRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"` // encrypted before storage; never returned
	Enabled      bool   `json:"enabled"`
}

// ── Facebook OAuth ────────────────────────────────────────────────────────────

// UpsertFacebookIntegrationRequest configures Facebook OAuth credentials.
type UpsertFacebookIntegrationRequest struct {
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"` // encrypted before storage; never returned
	Enabled   bool   `json:"enabled"`
}

// ── Response ──────────────────────────────────────────────────────────────────

// IntegrationResponse is the safe public view of an integration.
// Credentials are NEVER included. Only non-secret config values are exposed.
type IntegrationResponse struct {
	ID        string                    `json:"id"`
	ProjectID string                    `json:"project_id"`
	Type      model.IntegrationType     `json:"type"`
	Provider  model.IntegrationProvider `json:"provider"`
	Config    map[string]interface{}    `json:"config"` // non-secret fields only
	Enabled   bool                      `json:"enabled"`
	Status    string                    `json:"status"`
	CreatedAt string                    `json:"created_at"`
	UpdatedAt string                    `json:"updated_at"`
}

// ToIntegrationResponse converts a domain model to the safe response DTO.
// The config map is expected to have already been sanitized by the service layer.
func ToIntegrationResponse(i *model.AuthIntegration, safeConfig map[string]interface{}) IntegrationResponse {
	if safeConfig == nil {
		safeConfig = map[string]interface{}{}
	}
	status := string(i.Status)
	if status == "" {
		status = string(model.IntegrationStatusActive)
	}
	return IntegrationResponse{
		ID:        i.ID.String(),
		ProjectID: i.ProjectID.String(),
		Type:      i.Type,
		Provider:  i.Provider,
		Config:    safeConfig,
		Enabled:   i.Enabled,
		Status:    status,
		CreatedAt: i.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt: i.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// IntegrationListResponse wraps all integrations for a project.
type IntegrationListResponse struct {
	Integrations []IntegrationResponse `json:"integrations"`
}
