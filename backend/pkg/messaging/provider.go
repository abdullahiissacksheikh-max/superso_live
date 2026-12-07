// Package messaging provides a provider-agnostic interface for sending SMS and email.
// Adding a new provider requires only: (1) creating a new adapter file, (2) registering it in factory.go.
// No other files need to change.
package messaging

import "context"

// SMSMessage is the input for any SMS send operation.
type SMSMessage struct {
	To      string            // recipient phone number (E.164 preferred)
	Body    string            // message content
	From    string            // sender ID or phone (may be ignored by some gateways)
	UserID  string            // optional: platform user ID for logging
	LogMeta map[string]string // optional: extra key/value metadata for message_logs
}

// SMSSendResult holds the outcome of a single SMS dispatch.
type SMSSendResult struct {
	MessageID string // gateway-assigned message ID (empty on failure)
	Status    string // "sent" | "failed"
	Error     string // non-empty on failure
	// Parts is the number of billable SMS parts the gateway reports (0 if unknown).
	Parts int
}

// SMSProvider is the interface every SMS gateway adapter must satisfy.
type SMSProvider interface {
	// Send dispatches a single SMS and returns a result.
	Send(ctx context.Context, msg SMSMessage) (SMSSendResult, error)
	// Name returns the canonical provider identifier (e.g. "africastalking", "hormuud").
	Name() string
}

// EmailMessage is the input for any email send operation.
type EmailMessage struct {
	To      string
	From    string
	ReplyTo string
	Subject string
	HTML    string // HTML body
	Text    string // plain-text fallback (optional)
	UserID  string // optional: platform user ID for logging
	LogMeta map[string]string
}

// EmailSendResult holds the outcome of a single email dispatch.
type EmailSendResult struct {
	MessageID string
	Status    string // "sent" | "failed"
	Error     string
}

// EmailProvider is the interface every email gateway adapter must satisfy.
type EmailProvider interface {
	Send(ctx context.Context, msg EmailMessage) (EmailSendResult, error)
	Name() string
}
