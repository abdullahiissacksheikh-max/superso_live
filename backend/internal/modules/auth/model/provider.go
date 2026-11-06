package model

import (
	"time"

	"github.com/google/uuid"
)

// ProviderType enumerates all supported authentication providers.
type ProviderType string

const (
	ProviderEmail    ProviderType = "email"
	ProviderGoogle   ProviderType = "google"
	ProviderFacebook ProviderType = "facebook"
	ProviderPhone    ProviderType = "phone"
)

// ProviderState describes the lifecycle state of a provider.
type ProviderState string

const (
	ProviderStateNotConfigured ProviderState = "not_configured"
	ProviderStateConfigured    ProviderState = "configured"
	ProviderStateActive        ProviderState = "active"
)

// AuthProviderConfig stores authentication behavior settings for a provider.
// Credentials are NOT stored here — they live in AuthIntegration, referenced by IntegrationID.
type AuthProviderConfig struct {
	ID            uuid.UUID    `json:"id"`
	ProjectID     uuid.UUID    `json:"project_id"`
	Provider      ProviderType `json:"provider"`
	IsEnabled     bool         `json:"is_enabled"`
	Config        ProviderConfigMap `json:"config"`
	IntegrationID *uuid.UUID   `json:"integration_id"` // references auth_integrations.id
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`

	// State is computed, not stored in DB.
	State ProviderState `json:"state"`
}

// ProviderConfigMap holds non-sensitive provider behavior configuration.
type ProviderConfigMap map[string]interface{}

// AllProviderTypes returns the ordered list of all supported providers.
func AllProviderTypes() []ProviderType {
	return []ProviderType{
		ProviderEmail,
		ProviderGoogle,
		ProviderFacebook,
		ProviderPhone,
	}
}
