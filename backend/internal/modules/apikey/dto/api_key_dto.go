package dto

import (
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/apikey/model"
)

// ── Request DTOs ──────────────────────────────────────────────────────────────

// CreateAPIKeyRequest is the payload for POST /api/v1/projects/:projectId/api-keys.
type CreateAPIKeyRequest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Permissions    []string `json:"permissions"`
	AllowedDomains []string `json:"allowed_domains"`
	AllowedIPs     []string `json:"allowed_ips"`
	// ExpiresIn: "never" | "30d" | "90d" | "custom"
	ExpiresIn string `json:"expires_in"`
	// ExpiresAt is the ISO 8601 timestamp used when ExpiresIn == "custom".
	ExpiresAt *string `json:"expires_at"`
	// TrustedServer (ARCH-08) opts the key in as a trusted server key:
	// requires public Allowed IPs, no Allowed Domains and TRUSTED_PROXIES.
	TrustedServer bool `json:"trusted_server"`
}

// UpdateAPIKeyRequest is the payload for PUT /api/v1/projects/:projectId/api-keys/:id.
type UpdateAPIKeyRequest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Permissions    []string `json:"permissions"`
	AllowedDomains []string `json:"allowed_domains"`
	AllowedIPs     []string `json:"allowed_ips"`
	ExpiresIn      string   `json:"expires_in"`
	ExpiresAt      *string  `json:"expires_at"`
	// TrustedServer: nil (omitted) keeps the current value. Legacy
	// users:admin keys are never converted automatically.
	TrustedServer *bool `json:"trusted_server"`
}

// UpdateAPIKeyStatusRequest is the payload for PUT .../status.
type UpdateAPIKeyStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// ── Response DTOs ─────────────────────────────────────────────────────────────

// APIKeyResponse is the public representation of an API key.
// Hash, ciphertext and plaintext are never included. Secret responses are
// separate and limited to explicit create, rotate and copy operations.
type APIKeyResponse struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	Name           string     `json:"name"`
	Description    string     `json:"description"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatedByName  string     `json:"created_by_name"`
	KeyPrefix      string     `json:"key_prefix"`
	Permissions    []string   `json:"permissions"`
	AllowedDomains []string   `json:"allowed_domains"`
	AllowedIPs     []string   `json:"allowed_ips"`
	LastUsedAt     *time.Time `json:"last_used_at"`
	ExpiresAt      *time.Time `json:"expires_at"`
	IsActive       bool       `json:"is_active"`
	IsExpired      bool       `json:"is_expired"`
	Status         string     `json:"status"` // "active" | "disabled" | "expired"
	TrustedServer  bool       `json:"trusted_server"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// CreateAPIKeyResponse wraps an APIKeyResponse with the newly issued plaintext key.
type CreateAPIKeyResponse struct {
	APIKey   APIKeyResponse `json:"api_key"`
	PlainKey string         `json:"plain_key"`
}

// RotateAPIKeyResponse wraps the updated APIKeyResponse with the newly issued key.
type RotateAPIKeyResponse struct {
	APIKey   APIKeyResponse `json:"api_key"`
	PlainKey string         `json:"plain_key"`
}

// ── Converter ─────────────────────────────────────────────────────────────────

// computeStatus derives the display status for a key.
func computeStatus(key *model.APIKey) (status string, isExpired bool) {
	if key.ExpiresAt != nil && time.Now().UTC().After(*key.ExpiresAt) {
		return "expired", true
	}
	if !key.IsActive {
		return "disabled", false
	}
	return "active", false
}

// ToAPIKeyResponse maps the domain model to the public DTO.
// The KeyHash field is intentionally omitted.
func ToAPIKeyResponse(key *model.APIKey) APIKeyResponse {
	perms := key.Permissions
	if perms == nil {
		perms = []string{}
	}
	domains := key.AllowedDomains
	if domains == nil {
		domains = []string{}
	}
	ips := key.AllowedIPs
	if ips == nil {
		ips = []string{}
	}

	status, isExpired := computeStatus(key)

	return APIKeyResponse{
		ID:             key.ID,
		ProjectID:      key.ProjectID,
		Name:           key.Name,
		Description:    key.Description,
		CreatedBy:      key.CreatedBy,
		CreatedByName:  key.CreatedByName,
		KeyPrefix:      key.KeyPrefix,
		Permissions:    perms,
		AllowedDomains: domains,
		AllowedIPs:     ips,
		LastUsedAt:     key.LastUsedAt,
		ExpiresAt:      key.ExpiresAt,
		IsActive:       key.IsActive,
		IsExpired:      isExpired,
		Status:         status,
		TrustedServer:  key.TrustedServer,
		CreatedAt:      key.CreatedAt,
		UpdatedAt:      key.UpdatedAt,
	}
}
