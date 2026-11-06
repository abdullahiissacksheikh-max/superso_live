package model

import (
	"time"

	"github.com/google/uuid"
)

// AuthWebhook is a registered endpoint that receives auth events.
type AuthWebhook struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	URL         string    `json:"url"`
	Secret      string    `json:"-"`          // AES-encrypted at rest; never returned to client
	Events      []string  `json:"events"`     // e.g. ["user.login", "user.new_device"]
	Enabled     bool      `json:"enabled"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WebhookDeliveryStatus tracks the outcome of a delivery attempt.
type WebhookDeliveryStatus string

const (
	WebhookDeliveryPending   WebhookDeliveryStatus = "pending"
	WebhookDeliveryDelivered WebhookDeliveryStatus = "delivered"
	WebhookDeliveryFailed    WebhookDeliveryStatus = "failed"
)

// WebhookDelivery is a log entry for one delivery attempt of one event.
type WebhookDelivery struct {
	ID             uuid.UUID             `json:"id"`
	WebhookID      uuid.UUID             `json:"webhook_id"`
	EventType      string                `json:"event_type"`
	Payload        map[string]interface{} `json:"payload"`
	Status         WebhookDeliveryStatus `json:"status"`
	ResponseStatus *int                  `json:"response_status,omitempty"`
	ResponseBody   *string               `json:"response_body,omitempty"`
	AttemptCount   int                   `json:"attempt_count"`
	DeliveredAt    *time.Time            `json:"delivered_at,omitempty"`
	CreatedAt      time.Time             `json:"created_at"`
}

// WebhookEvent is the envelope sent to registered endpoints.
// All SDKs and integrations receive identical payloads.
type WebhookEvent struct {
	ID        string                 `json:"id"`         // delivery UUID
	Event     string                 `json:"event"`      // e.g. "user.login"
	ProjectID string                 `json:"project_id"`
	CreatedAt string                 `json:"created_at"` // ISO 8601
	Data      map[string]interface{} `json:"data"`       // event-specific payload
}
