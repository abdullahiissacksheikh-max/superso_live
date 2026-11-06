package model

import (
	"time"

	"github.com/google/uuid"
)

// IntegrationType categorizes integrations by service class.
type IntegrationType string

const (
	IntegrationTypeEmail IntegrationType = "email"
	IntegrationTypeSMS   IntegrationType = "sms"
	IntegrationTypeOAuth IntegrationType = "oauth"
)

// IntegrationProvider identifies the specific third-party service.
type IntegrationProvider string

const (
	// Email providers
	IntegrationProviderResend IntegrationProvider = "resend"

	// SMS providers
	IntegrationProviderAfricasTalking IntegrationProvider = "africastalking"
	IntegrationProviderHormuud        IntegrationProvider = "hormuud"

	// OAuth providers
	IntegrationProviderGoogle   IntegrationProvider = "google"
	IntegrationProviderFacebook IntegrationProvider = "facebook"
)

// HormuudAuthType specifies how the Hormuud gateway authenticates requests.
type HormuudAuthType string

const (
	HormuudAuthBearer HormuudAuthType = "bearer_token"
	HormuudAuthBasic  HormuudAuthType = "basic_auth"
)

// IntegrationStatus reflects the operational health of a configured integration.
type IntegrationStatus string

const (
	IntegrationStatusActive   IntegrationStatus = "active"
	IntegrationStatusInactive IntegrationStatus = "inactive"
	IntegrationStatusError    IntegrationStatus = "error"
)

// AuthIntegration stores third-party service credentials for a project.
// All sensitive credential values are AES-256-GCM encrypted before storage.
// Credentials are NEVER returned in API responses.
type AuthIntegration struct {
	ID          uuid.UUID              `json:"id"`
	ProjectID   uuid.UUID              `json:"project_id"`
	Type        IntegrationType        `json:"type"`
	Provider    IntegrationProvider    `json:"provider"`
	Credentials IntegrationCredentials `json:"-"` // NEVER serialized
	Enabled     bool                   `json:"enabled"`
	Status      IntegrationStatus      `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// IntegrationCredentials is a typed alias for the encrypted credentials JSONB map.
// Keys follow the _enc suffix convention for encrypted values.
type IntegrationCredentials map[string]interface{}

// IntegrationTypeForProvider returns the integration type for a given provider.
func IntegrationTypeForProvider(p IntegrationProvider) IntegrationType {
	switch p {
	case IntegrationProviderResend:
		return IntegrationTypeEmail
	case IntegrationProviderAfricasTalking, IntegrationProviderHormuud:
		return IntegrationTypeSMS
	case IntegrationProviderGoogle, IntegrationProviderFacebook:
		return IntegrationTypeOAuth
	default:
		return IntegrationTypeEmail
	}
}

// AllIntegrationProviders returns the display-ordered list of supported integrations.
func AllIntegrationProviders() []IntegrationProvider {
	return []IntegrationProvider{
		IntegrationProviderResend,
		IntegrationProviderAfricasTalking,
		IntegrationProviderHormuud,
		IntegrationProviderGoogle,
		IntegrationProviderFacebook,
	}
}

// SMSProviders returns all configured SMS integration providers.
func SMSProviders() []IntegrationProvider {
	return []IntegrationProvider{
		IntegrationProviderAfricasTalking,
		IntegrationProviderHormuud,
	}
}

// EmailProviders returns all configured email integration providers.
func EmailProviders() []IntegrationProvider {
	return []IntegrationProvider{
		IntegrationProviderResend,
	}
}
