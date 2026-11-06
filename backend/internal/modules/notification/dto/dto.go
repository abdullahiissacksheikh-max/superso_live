// Package notificationdto defines all request/response data-transfer objects
// for the Notification Engine's admin and SDK APIs.
package notificationdto

import (
	"time"

	"github.com/google/uuid"
	notificationmodel "superso.io/core/internal/modules/notification/model"
)

// ── Send ──────────────────────────────────────────────────────────────────────

// SendNotificationRequest is the main payload for sending a notification.
type SendNotificationRequest struct {
	Channel      string            `json:"channel"`        // inapp|push|email|sms
	TemplateID   *uuid.UUID        `json:"template_id,omitempty"`
	RecipientID  string            `json:"recipient_id"`   // end-user ID
	RecipientRef string            `json:"recipient_ref"`  // email / phone / device token (override)
	Subject      string            `json:"subject,omitempty"`
	Body         string            `json:"body,omitempty"`
	Variables    map[string]string `json:"variables,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	// InApp extras
	ActionURL string `json:"action_url,omitempty"`
	ImageURL  string `json:"image_url,omitempty"`
	Icon      string `json:"icon,omitempty"`
	Category  string `json:"category,omitempty"`
	// Scheduling
	ScheduledFor *time.Time `json:"scheduled_for,omitempty"`
	// Source attribution — identifies what triggered this notification.
	// Defaults to "api" when empty. Internal callers (events, schedules,
	// broadcasts) always set this explicitly.
	Source      string     `json:"source,omitempty"`
	// Event linkage (set by TriggerEvent pipeline)
	EventID     *uuid.UUID `json:"event_id,omitempty"`
	EventKey    string     `json:"event_key,omitempty"`
	// Schedule linkage (set by ExecuteSchedule pipeline)
	ScheduleID  *uuid.UUID `json:"schedule_id,omitempty"`
	// Broadcast linkage (set by Broadcast pipeline)
	BroadcastID *uuid.UUID `json:"broadcast_id,omitempty"`
	// Pipeline extras (optional — leave blank to skip the step)
	Collection      string `json:"collection,omitempty"`       // store notification payload in this DB collection
	RealtimeChannel string `json:"realtime_channel,omitempty"` // publish notification event to this realtime channel
}

// QueueFilter holds all filter, sort, and pagination options for ListQueueItems.
type QueueFilter struct {
	Status     string
	Channel    string
	Source     string
	Provider   string
	TemplateID string
	Search     string
	DateFrom   *time.Time
	DateTo     *time.Time
	SortBy     string
	SortDir    string
	Limit      int
	Offset     int
}

// SendNotificationResponse is returned after enqueue / send.
// All fields are populated on success; subset of fields returned on failure
// (failure is surfaced as DeliveryError, not through this struct).
type SendNotificationResponse struct {
	LogID   uuid.UUID  `json:"log_id"`
	QueueID *uuid.UUID `json:"queue_id,omitempty"`
	Status  string     `json:"status"`
	Message string     `json:"message"`
	// Multi-device push delivery summary (omitted for non-push channels)
	NotificationsSent int      `json:"notifications_sent,omitempty"`
	SuccessfulDevices []string `json:"successful_devices,omitempty"`
	FailedDevices     []string `json:"failed_devices,omitempty"`
	// Delivery diagnostics — included in every successful send
	DatabaseSaved    bool   `json:"database_saved,omitempty"`
	RealtimePublished bool  `json:"realtime_published,omitempty"`
	Provider         string `json:"provider,omitempty"`
	ProviderResponse string `json:"provider_response,omitempty"` // provider message ID
	ExecutionTimeMs  int64  `json:"execution_time_ms,omitempty"`
}

// BroadcastRequest sends a notification to a group of recipients.
//
// TargetMode controls how the recipient list is built:
//
//	"device_users"   — resolve from notification_devices (default, backward-compat)
//	"auth_users"     — resolve from auth_users (all active, non-disabled accounts)
//	"selected_users" — use the supplied RecipientIDs slice directly
//
// If TargetMode is empty, "device_users" is assumed so that existing callers
// that omit the field continue to work exactly as before.
type BroadcastRequest struct {
	TargetMode   string            `json:"target_mode,omitempty"`   // device_users | auth_users | selected_users
	Channel      string            `json:"channel"`
	TemplateID   *uuid.UUID        `json:"template_id,omitempty"`
	Subject      string            `json:"subject,omitempty"`
	Body         string            `json:"body,omitempty"`
	Variables    map[string]string `json:"variables,omitempty"`
	RecipientIDs []string          `json:"recipient_ids,omitempty"` // used by selected_users mode
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// ── Templates ─────────────────────────────────────────────────────────────────

type CreateTemplateRequest struct {
	Name      string        `json:"name"`
	Slug      string        `json:"slug"`
	Channel   string        `json:"channel"`
	Subject   string        `json:"subject,omitempty"`
	Body      string        `json:"body"`
	Variables []interface{} `json:"variables,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	IsActive  bool          `json:"is_active"`
}

type UpdateTemplateRequest struct {
	Name      *string       `json:"name,omitempty"`
	Subject   *string       `json:"subject,omitempty"`
	Body      *string       `json:"body,omitempty"`
	Variables []interface{} `json:"variables,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	IsActive  *bool         `json:"is_active,omitempty"`
}

type TemplateResponse struct {
	ID        uuid.UUID   `json:"id"`
	ProjectID uuid.UUID   `json:"project_id"`
	Name      string      `json:"name"`
	Slug      string      `json:"slug"`
	Channel   string      `json:"channel"`
	Subject   string      `json:"subject"`
	Body      string      `json:"body"`
	Variables interface{} `json:"variables"`
	Metadata  interface{} `json:"metadata"`
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// ── Settings ──────────────────────────────────────────────────────────────────

type UpdateSettingsRequest struct {
	InAppEnabled     *bool   `json:"inapp_enabled,omitempty"`
	PushEnabled      *bool   `json:"push_enabled,omitempty"`
	EmailEnabled     *bool   `json:"email_enabled,omitempty"`
	SMSEnabled       *bool   `json:"sms_enabled,omitempty"`
	EmailProvider    *string `json:"email_provider,omitempty"`
	SMSProvider      *string `json:"sms_provider,omitempty"`
	PushProvider     *string `json:"push_provider,omitempty"`
	DefaultFromName  *string `json:"from_name,omitempty"`
	DefaultFromEmail *string `json:"from_email,omitempty"`
	DefaultFromPhone *string `json:"from_phone,omitempty"`
	// Email delivery settings
	ReplyTo       *string `json:"reply_to,omitempty"`       // optional reply-to email address
	SubjectPrefix *string `json:"subject_prefix,omitempty"` // optional prefix prepended to all email subjects
	RateLimitPerMin  *int    `json:"rate_limit_per_min,omitempty"`
	RateLimitPerHour *int    `json:"max_notifications_per_hour,omitempty"`
	RateLimitPerDay  *int    `json:"max_notifications_per_day,omitempty"`
	QueueEnabled     *bool   `json:"queue_enabled,omitempty"`
	MaxRetries       *int    `json:"max_retries,omitempty"`
	RetryDelaySecs   *int    `json:"retry_delay_seconds,omitempty"`
}

// ── Devices ───────────────────────────────────────────────────────────────────

type RegisterDeviceRequest struct {
	UserID      string `json:"user_id"`
	DeviceToken string `json:"device_token"`
	Platform    string `json:"platform"` // android|ios|web
	Provider    string `json:"provider,omitempty"` // fcm|apns
	AppVersion  string `json:"app_version,omitempty"`
	DeviceModel string `json:"device_model,omitempty"`
}

type DeviceResponse struct {
	ID          uuid.UUID  `json:"id"`
	UserID      string     `json:"user_id"`
	DeviceToken string     `json:"device_token"`
	Platform    string     `json:"platform"`
	Provider    string     `json:"provider"`
	AppVersion  string     `json:"app_version,omitempty"`
	DeviceModel string     `json:"device_model,omitempty"`
	IsActive    bool       `json:"is_active"`
	LastSeenAt  *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ── Schedules ─────────────────────────────────────────────────────────────────

type CreateScheduleRequest struct {
	TemplateID     *uuid.UUID             `json:"template_id,omitempty"`
	Name           string                 `json:"name"`
	Channel        string                 `json:"channel"`
	RecipientType  string                 `json:"recipient_type"`
	RecipientRef   string                 `json:"recipient_ref,omitempty"`
	// Variables is the runtime context supplied to the template renderer.
	// Accepts nested objects (enterprise format) or flat dot-notation maps.
	// Engine-owned namespaces (schedule.*, time.*, meta.*, trigger.*, system.*)
	// are generated automatically and always overwrite any values sent here.
	Variables      map[string]interface{} `json:"variables,omitempty"`
	// Context is an alias for Variables accepted from enterprise clients.
	// Both fields are merged at the service layer; Context takes precedence
	// over Variables when the same key appears in both.
	// Accepts any namespace: urls.*, user.*, app.*, invoice.*, order.*, etc.
	Context        map[string]interface{} `json:"context,omitempty"`
	ScheduleType   string                 `json:"schedule_type"` // once|recurring
	CronExpression string                 `json:"cron_expression,omitempty"`
	// RunAt accepts RFC3339, RFC3339Nano, "2006-01-02T15:04", "2006-01-02T15:04:05",
	// and "2006-01-02 15:04:05". Parsed and normalized to UTC in the service.
	RunAt          *string                `json:"run_at,omitempty"`
	// Timezone is an IANA timezone name (e.g. "Africa/Nairobi", "America/New_York").
	// Used when computing the next cron tick for recurring schedules.
	// Defaults to UTC when absent or invalid.
	Timezone       string                 `json:"timezone,omitempty"`
	MaxRuns        *int                   `json:"max_runs,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

type UpdateScheduleRequest struct {
	Name           *string                `json:"name,omitempty"`
	CronExpression *string                `json:"cron_expression,omitempty"`
	// RunAt replaces the scheduled execution time for once-type schedules.
	// Accepts the same flexible formats as CreateScheduleRequest.RunAt.
	RunAt          *string                `json:"run_at,omitempty"`
	// Timezone is the IANA timezone name (e.g. "Africa/Nairobi").
	// Updates the timezone stored for this schedule.
	Timezone       *string                `json:"timezone,omitempty"`
	Status         *string                `json:"status,omitempty"`
	MaxRuns        *int                   `json:"max_runs,omitempty"`
	// Variables replaces the runtime context stored for this schedule.
	// Same nested/flat format as CreateScheduleRequest.Variables.
	Variables      map[string]interface{} `json:"variables,omitempty"`
	// Context is accepted as an alias for Variables on update requests.
	Context        map[string]interface{} `json:"context,omitempty"`
}


// ── Preferences ───────────────────────────────────────────────────────────────

// UpdatePreferencesRequest supports partial updates — all fields are optional.
// Only fields present in the request body are applied; the rest retain their
// current values (PATCH semantics).
type UpdatePreferencesRequest struct {
	// Global switch
	ReceiveNotifications *bool `json:"receive_notifications,omitempty"`
	// Channel toggles
	InAppEnabled *bool `json:"inapp_enabled,omitempty"`
	PushEnabled  *bool `json:"push_enabled,omitempty"`
	EmailEnabled *bool `json:"email_enabled,omitempty"`
	SMSEnabled   *bool `json:"sms_enabled,omitempty"`
	// Category preferences
	Categories map[string]bool `json:"categories,omitempty"`
	// Quiet hours
	QuietHoursEnabled *bool   `json:"quiet_hours_enabled,omitempty"`
	QuietHoursStart   *string `json:"quiet_hours_start,omitempty"` // "HH:MM"
	QuietHoursEnd     *string `json:"quiet_hours_end,omitempty"`   // "HH:MM"
	// Timezone
	Timezone *string `json:"timezone,omitempty"` // IANA, e.g. "Africa/Nairobi"
	// Delivery preferences
	DeliveryFrequency *string `json:"delivery_frequency,omitempty"`
	PreferredLanguage *string `json:"preferred_language,omitempty"`
	// Sub-channel preferences
	EmailPreferences map[string]bool `json:"email_preferences,omitempty"`
	SMSPreferences   map[string]bool `json:"sms_preferences,omitempty"`
	PushPreferences  map[string]bool `json:"push_preferences,omitempty"`
	// Device settings
	SoundSettings   *string         `json:"sound_settings,omitempty"`
	BadgeEnabled    *bool           `json:"badge_enabled,omitempty"`
	DeviceOverrides map[string]bool `json:"device_overrides,omitempty"`
	// Audit
	UpdatedBy *string `json:"updated_by,omitempty"`
}

// PreviewPreferencesRequest describes which notification to simulate.
type PreviewPreferencesRequest struct {
	UserID   string `json:"user_id"`
	Channel  string `json:"channel,omitempty"`  // inapp|push|email|sms
	Category string `json:"category,omitempty"` // e.g. "marketing"
}

// PreviewPreferencesResponse shows what the engine would do for this user.
type PreviewPreferencesResponse struct {
	WillReceive bool            `json:"will_receive"`
	BlockedBy   string          `json:"blocked_by,omitempty"` // skip reason if blocked
	Channels    map[string]bool `json:"channels"`             // per-channel enabled state
	Notes       []string        `json:"notes"`                // human-readable explanations
}

// CategoryItem represents one admin-defined notification category.
type CategoryItem struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"` // current state for this user
}

// ChannelDetail describes a single delivery channel.
type ChannelDetail struct {
	Channel     string `json:"channel"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"` // enabled in project settings
}

// ProviderStatusResponse returns configuration status without exposing any credentials.
type ProviderStatusResponse struct {
	Push  ProviderChannelStatus `json:"push"`
	Email ProviderChannelStatus `json:"email"`
	SMS   ProviderChannelStatus `json:"sms"`
	InApp ProviderChannelStatus `json:"inapp"`
}

// ProviderChannelStatus reports whether a channel has a configured provider.
type ProviderChannelStatus struct {
	Configured bool `json:"configured"`
}

// ── Analytics ─────────────────────────────────────────────────────────────────

type AnalyticsSummary struct {
	TotalSent      int64            `json:"total_sent"`
	TotalDelivered int64            `json:"total_delivered"`
	TotalFailed    int64            `json:"total_failed"`
	TotalOpened    int64            `json:"total_opened"`
	TotalClicked   int64            `json:"total_clicked"`
	DeliveryRate   float64          `json:"delivery_rate"`
	OpenRate       float64          `json:"open_rate"`
	ClickRate      float64          `json:"click_rate"`
	ByChannel      map[string]ChannelSummary `json:"by_channel"`
	Daily          []DailyAnalytics `json:"daily"`
}

type ChannelSummary struct {
	Sent      int64   `json:"sent"`
	Delivered int64   `json:"delivered"`
	Failed    int64   `json:"failed"`
	Opened    int64   `json:"opened"`
	Rate      float64 `json:"rate"`
}

type DailyAnalytics struct {
	Date    string `json:"date"`
	Channel string `json:"channel"`
	Sent    int64  `json:"sent"`
	Delivered int64 `json:"delivered"`
	Failed  int64  `json:"failed"`
	Opened  int64  `json:"opened"`
}

// ── In-App inbox ──────────────────────────────────────────────────────────────

// InboxFilter holds query parameters for listing inbox items.
// UserID is optional — when empty the query is project-wide (all users).
type InboxFilter struct {
	UserID       string     `json:"user_id"`        // empty = all users (project-wide)
	UnreadOnly   bool       `json:"unread_only"`
	Archived     bool       `json:"archived"`
	Starred      bool       `json:"starred"`
	Category     string     `json:"category"`
	Search       string     `json:"search"`
	Sort         string     `json:"sort"`           // created_at_desc (default) | created_at_asc | priority_desc | priority_asc
	CreatedAfter  *time.Time `json:"created_after,omitempty"`
	CreatedBefore *time.Time `json:"created_before,omitempty"`
	Limit        int        `json:"limit"`
	Offset       int        `json:"offset"`
}

// PreferencesFilter holds filter and pagination options for listing all users' preferences.
type PreferencesFilter struct {
	Search  string `json:"search"`          // matches user_id substring
	Channel string `json:"channel"`         // inapp|email|sms|push — filter by channel enabled status
	Enabled *bool  `json:"enabled"`         // true = channel enabled, false = disabled, nil = all
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
}

// InboxCountResponse carries total and unread counts.
type InboxCountResponse struct {
	Total  int `json:"total"`
	Unread int `json:"unread"`
}

type InAppListResponse struct {
	Items       []InAppItem `json:"items"`
	UnreadCount int         `json:"unread_count"`
	TotalCount  int         `json:"total_count"`
}

type InAppItem struct {
	ID         uuid.UUID   `json:"id"`
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	ActionURL  string      `json:"action_url,omitempty"`
	ImageURL   string      `json:"image_url,omitempty"`
	Icon       string      `json:"icon,omitempty"`
	Category   string      `json:"category,omitempty"`
	Priority   string      `json:"priority"`
	IsRead     bool        `json:"is_read"`
	ReadAt     *time.Time  `json:"read_at,omitempty"`
	IsArchived bool        `json:"is_archived"`
	ArchivedAt *time.Time  `json:"archived_at,omitempty"`
	IsStarred  bool        `json:"is_starred"`
	StarredAt  *time.Time  `json:"starred_at,omitempty"`
	Clicked    bool        `json:"clicked"`
	ClickedAt  *time.Time  `json:"clicked_at,omitempty"`
	Metadata   interface{} `json:"metadata"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// ── Event management DTOs ─────────────────────────────────────────────────────

// EventTemplateMappingInput is the SDK-facing input for a channel→template assignment.
// SDK consumers always supply template_slug — never template_id.
type EventTemplateMappingInput struct {
	Channel      string `json:"channel"`       // inapp|push|email|sms
	TemplateSlug string `json:"template_slug"` // stable human-readable slug
}

// EventListFilter holds the optional query-string filters and pagination for
// GET .../events, as documented in docs/notification.md "List Events".
type EventListFilter struct {
	IsActive *bool  // ?is_active=true|false
	Category string // ?category=
	Limit    int    // ?limit= (default 50, max 200)
	Offset   int    // ?offset=
}

// CreateEventRequest creates a new multi-channel notification event.
type CreateEventRequest struct {
	EventKey    string                      `json:"event_key"`            // e.g. "user.registered"
	Name        string                      `json:"name"`                 // e.g. "User Registered"
	Description string                      `json:"description,omitempty"`
	Category    string                      `json:"category,omitempty"`   // e.g. "auth", "payments"
	IsActive    *bool                       `json:"is_active,omitempty"`  // defaults to true
	Templates   []EventTemplateMappingInput `json:"templates,omitempty"`  // channel→slug assignments
}

// UpdateEventRequest partially updates an event.
// Omitted fields are not changed. Templates, if supplied, fully replace existing mappings.
type UpdateEventRequest struct {
	Name        *string                     `json:"name,omitempty"`
	Description *string                     `json:"description,omitempty"`
	Category    *string                     `json:"category,omitempty"`
	IsActive    *bool                       `json:"is_active,omitempty"`
	Templates   []EventTemplateMappingInput `json:"templates,omitempty"` // nil = no change
}

// UpdateEventStatusRequest activates or deactivates an event without touching
// name, key, description, category, or template mappings — the single most
// common admin action (pause/resume delivery) as its own dedicated endpoint
// instead of requiring a full UpdateEventRequest body.
type UpdateEventStatusRequest struct {
	Active bool `json:"active"`
}

// EventHistoryResponse is the `data` payload of GET .../events/:id/history.
// Items are notification_queue rows — one per channel per trigger call — the
// exact same rows Trigger/Send/EnqueueItem write, so history can never show
// something different from what actually happened.
type EventHistoryResponse struct {
	Event  *notificationmodel.NotificationEvent  `json:"event"`
	Items  []*notificationmodel.NotificationQueue `json:"items"`
	Total  int                                    `json:"total"`
	Limit  int                                    `json:"limit"`
	Offset int                                    `json:"offset"`
}

// ── Trigger event ─────────────────────────────────────────────────────────────

// TriggerEventRequest fires a named event for a recipient.
// context supplies template variable data using dot-notation namespaces.
// payload is a deprecated alias for context — both are merged if present.
type TriggerEventRequest struct {
	EventKey     string                 `json:"event_key"`
	RecipientID  string                 `json:"recipient_id"`
	RecipientRef string                 `json:"recipient_ref,omitempty"` // override — email/phone/token
	Context      map[string]interface{} `json:"context,omitempty"`       // preferred
	Payload      map[string]interface{} `json:"payload,omitempty"`       // deprecated alias
	Channels     []string               `json:"channels,omitempty"`      // restrict to specific channels
	DryRun       bool                   `json:"dry_run,omitempty"`       // render but do not deliver
}

// MergedContext returns a single map of context data, merging Payload (deprecated)
// into Context. Context keys take precedence over Payload keys.
func (r *TriggerEventRequest) MergedContext() map[string]interface{} {
	merged := make(map[string]interface{})
	for k, v := range r.Payload {
		merged[k] = v
	}
	for k, v := range r.Context {
		merged[k] = v
	}
	return merged
}

// TriggerEventResponse is returned after a multi-channel event trigger.
type TriggerEventResponse struct {
	EventID           string           `json:"event_id"`
	EventKey          string           `json:"event_key"`
	RecipientID       string           `json:"recipient_id"`
	ChannelsTriggered []string         `json:"channels_triggered"`
	ChannelsSkipped   []SkippedChannel `json:"channels_skipped"`
	Deliveries        []EventDelivery  `json:"deliveries"`
	IsDryRun          bool             `json:"is_dry_run,omitempty"`
	ExecutionTimeMs   int64            `json:"execution_time_ms"`
}

// EventDelivery is the per-channel delivery result within a TriggerEventResponse.
type EventDelivery struct {
	Channel      string `json:"channel"`
	TemplateSlug string `json:"template_slug"`
	LogID        string `json:"log_id,omitempty"`
	Status       string `json:"status"`             // sent|failed|skipped|dry_run
	Provider     string `json:"provider,omitempty"`
	Error        string `json:"error,omitempty"`
}

// SkippedChannel describes why a channel was not delivered.
type SkippedChannel struct {
	Channel string `json:"channel"`
	Reason  string `json:"reason"`
}

// TestEventRequest fires a test trigger for an event.
type TestEventRequest struct {
	RecipientID  string                 `json:"recipient_id"`
	RecipientRef string                 `json:"recipient_ref,omitempty"`
	Context      map[string]interface{} `json:"context,omitempty"`
	Channels     []string               `json:"channels,omitempty"` // restrict to specific channels
	DryRun       bool                   `json:"dry_run,omitempty"`  // defaults to true for safety
}

// ── Push provider config ──────────────────────────────────────────────────────

// ConfigurePushRequest carries a Firebase service account JSON to be stored
// encrypted. private_key inside the JSON is never returned after this call.
type ConfigurePushRequest struct {
	Provider           string `json:"provider"`            // "fcm"
	ServiceAccountJSON string `json:"service_account_json"` // raw JSON string
}

// TestPushRequest is the payload for the direct test-push endpoint.
// It sends immediately to the supplied FCM device_token without using
// templates, queue, or channel-enabled checks.
type TestPushRequest struct {
	DeviceToken string `json:"device_token"` // required — FCM registration token
	Title       string `json:"title,omitempty"`
	Body        string `json:"body,omitempty"`
}

// PushProviderResponse is the safe public representation of a push provider.
// private_key is NEVER included.
type PushProviderResponse struct {
	Provider        string     `json:"provider"`
	FCMProjectID    string     `json:"fcm_project_id"`
	ClientEmail     string     `json:"client_email"`
	TokenURI        string     `json:"token_uri"`
	IsConnected     bool       `json:"is_connected"`
	IsActive        bool       `json:"is_active"`
	LastValidatedAt *time.Time `json:"last_validated_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// ── Pagination ────────────────────────────────────────────────────────────────

type PaginatedLogs struct {
	Items  interface{} `json:"items"`
	Total  int         `json:"total"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
}
