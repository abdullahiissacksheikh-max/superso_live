package model

import (
	"time"

	"github.com/google/uuid"
)

// MessageType indicates whether a log entry is for an email or SMS.
type MessageType string

const (
	MessageTypeSMS   MessageType = "sms"
	MessageTypeEmail MessageType = "email"
)

// MessageStatus tracks the delivery state of an outgoing message.
type MessageStatus string

const (
	MessageStatusPending   MessageStatus = "pending"
	MessageStatusSent      MessageStatus = "sent"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusFailed    MessageStatus = "failed"
)

// MessageLog records a single outgoing message and its delivery state.
// Every email and SMS sent through the platform creates a log entry.
type MessageLog struct {
	ID                uuid.UUID     `json:"id"`
	ProjectID         uuid.UUID     `json:"project_id"`
	IntegrationID     *uuid.UUID    `json:"integration_id"`
	Provider          string        `json:"provider"`
	MessageType       MessageType   `json:"message_type"`
	TemplateType      *string       `json:"template_type"`
	UserID            *uuid.UUID    `json:"user_id"`
	Recipient         string        `json:"recipient"`
	Message           string        `json:"message"`
	Status            MessageStatus `json:"status"`
	ProviderMessageID *string       `json:"provider_message_id"`
	Error             *string       `json:"error,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	DeliveredAt       *time.Time    `json:"delivered_at"`
}
