// Package notificationprovider defines the provider interface for the Notification Engine.
// Each delivery channel (email, SMS, push, in-app) implements this interface.
// Providers NEVER store credentials — they receive them at send time from the
// Authentication Integration Registry (auth_integrations table).
package notificationprovider

import (
	"context"

	"github.com/google/uuid"
)

// Message is the universal delivery payload passed to any provider.
type Message struct {
	ProjectID    uuid.UUID
	RecipientRef string // email address / phone number / device token / user_id
	Subject      string // push title / email subject
	Body         string // plain text or HTML body
	// Optional extras
	ActionURL string
	ImageURL  string
	Icon      string
	Category  string
	Metadata  map[string]interface{}
}

// Result is returned by every provider after an attempted delivery.
type Result struct {
	ProviderID   string // message ID assigned by the provider
	Status       string // "sent" | "failed"
	ErrorMessage string // human-readable error (set on failure)
	RawResponse  string // raw provider response body (set on failure, for diagnostics)
}

// Provider is implemented by every delivery channel.
// Credentials are passed in at construction time (from auth_integrations),
// so no provider ever stores or exposes secrets.
type Provider interface {
	// Channel returns the canonical channel name: inapp | push | email | sms
	Channel() string
	// ProviderName returns the vendor name: resend | africastalking | hormuud | fcm | inapp
	ProviderName() string
	// Send delivers a single message and returns the provider result.
	Send(ctx context.Context, msg Message) (Result, error)
}
