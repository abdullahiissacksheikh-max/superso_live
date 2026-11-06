// Package notificationerrors defines all sentinel errors for the Notification Engine.
package notificationerrors

import "errors"

var (
	// Template errors
	ErrTemplateNotFound   = errors.New("notification template not found")
	ErrTemplateDuplicate  = errors.New("notification template slug already exists for this channel")
	ErrTemplateInactive   = errors.New("notification template is inactive")
	ErrTemplateRender     = errors.New("failed to render notification template")

	// Channel / provider errors
	ErrChannelNotEnabled       = errors.New("notification channel is not enabled for this project")
	ErrProviderNotConfigured   = errors.New("notification provider is not configured — set up the integration in Authentication settings")
	ErrInvalidChannel          = errors.New("invalid notification channel: must be inapp, push, email, or sms")
	ErrInvalidRecipient        = errors.New("recipient_id or recipient_ref is required")

	// Settings
	ErrSettingsNotFound = errors.New("notification settings not found")

	// Queue
	ErrQueueFull     = errors.New("notification queue is full")
	ErrItemNotFound  = errors.New("notification queue item not found")

	// Device
	ErrDeviceNotFound   = errors.New("notification device not found")
	ErrDeviceDuplicate  = errors.New("device token is already registered")

	// Schedule
	ErrScheduleNotFound   = errors.New("notification schedule not found")
	ErrInvalidCron        = errors.New("invalid cron expression")
	ErrScheduleCompleted  = errors.New("notification schedule has already completed")

	// Preferences
	ErrPreferencesNotFound = errors.New("notification preferences not found")

	// Log
	ErrLogNotFound = errors.New("notification log not found")

	// Event
	ErrEventNotFound   = errors.New("notification event trigger not found")
	ErrEventDuplicate  = errors.New("event key already registered for this channel")
	// ErrEventNoTemplates is returned when an event has zero active channel→template
	// mappings — either at creation/update time (server-side mirror of the dashboard's
	// client-side "map at least one channel template" rule, so a template-less event
	// can never be created via a direct API call either), or at trigger time for an
	// event that somehow still has none. Trigger() must never silently "succeed" with
	// zero deliveries when this is the reason nothing was sent.
	ErrEventNoTemplates = errors.New("event has no channel template mappings configured — map at least one channel before triggering")

	// Batch
	ErrBatchNotFound = errors.New("notification batch not found")
	ErrBatchStarted  = errors.New("batch has already started and cannot be modified")

	// In-App
	ErrInAppNotFound  = errors.New("in-app notification not found")
	ErrInAppForbidden = errors.New("notification does not belong to this user")

	// Push provider config
	ErrPushConfigNotFound = errors.New("push provider not configured — upload a Firebase service account JSON")
	ErrInvalidPushConfig  = errors.New("invalid push configuration: missing required fields (project_id, client_email, private_key, token_uri)")
)

// ── DeliveryError ─────────────────────────────────────────────────────────────

// DeliveryError is the structured error returned by Send() on notification delivery failure.
// It carries enough context for the frontend to show the administrator exactly what failed
// and why — without swallowing raw error strings or returning generic messages.
//
// Stage values:
//   - "validate"  — request failed validation (bad channel, missing recipient, channel disabled)
//   - "database"  — optional DB collection storage failed
//   - "realtime"  — optional realtime channel publish failed (soft, delivery may still succeed)
//   - "provider"  — provider configuration missing or delivery failed
type DeliveryError struct {
	Stage           string // "validate" | "database" | "realtime" | "provider"
	Channel         string // "inapp" | "push" | "email" | "sms"
	ProviderName    string // "fcm" | "resend" | "africastalking" | "hormuud" | "inapp"
	Message         string // human-readable, safe to display to administrator
	Details         string // raw provider response body or internal error detail
	ExecutionTimeMs int64  // elapsed time in milliseconds when the error occurred
}

func (e *DeliveryError) Error() string { return e.Message }

// NewDeliveryError constructs a DeliveryError.
func NewDeliveryError(stage, channel, providerName, message, details string, execMs int64) *DeliveryError {
	return &DeliveryError{
		Stage:           stage,
		Channel:         channel,
		ProviderName:    providerName,
		Message:         message,
		Details:         details,
		ExecutionTimeMs: execMs,
	}
}

// Ensure DeliveryError satisfies the error interface at compile time.
var _ error = (*DeliveryError)(nil)

// AsDeliveryError reports whether err is a *DeliveryError and, if so, sets
// target to its value. This is the idiomatic way for callers to type-assert.
func AsDeliveryError(err error, target **DeliveryError) bool {
	if err == nil {
		return false
	}
	de, ok := err.(*DeliveryError)
	if ok {
		*target = de
	}
	return ok
}
