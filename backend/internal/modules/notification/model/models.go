// Package notificationmodel defines all domain models for the Notification Engine.
package notificationmodel

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ── Channel / provider constants ──────────────────────────────────────────────

const (
	ChannelInApp = "inapp"
	ChannelPush  = "push"
	ChannelEmail = "email"
	ChannelSMS   = "sms"
)

const (
	ProviderResend         = "resend"
	ProviderAfricasTalking = "africastalking"
	ProviderHormuud        = "hormuud"
	ProviderFCM            = "fcm"
	ProviderAPNs           = "apns"
	ProviderInApp          = "inapp"
)

// ── NotificationSettings ──────────────────────────────────────────────────────

type NotificationSettings struct {
	ID               uuid.UUID `json:"id"`
	ProjectID        uuid.UUID `json:"project_id"`
	InAppEnabled     bool      `json:"inapp_enabled"`
	PushEnabled      bool      `json:"push_enabled"`
	EmailEnabled     bool      `json:"email_enabled"`
	SMSEnabled       bool      `json:"sms_enabled"`
	EmailProvider    string    `json:"email_provider"`
	SMSProvider      string    `json:"sms_provider"`
	PushProvider     string    `json:"push_provider"`
	DefaultFromName  string    `json:"from_name"`
	DefaultFromEmail string    `json:"from_email"`
	DefaultFromPhone string    `json:"from_phone"`
	// Email delivery settings — configure the sender address and presentation
	ReplyTo       string `json:"reply_to"`        // optional reply-to email address
	SubjectPrefix string `json:"subject_prefix"`  // optional prefix prepended to all email subjects
	RateLimitPerMin  int       `json:"rate_limit_per_min"`
	RateLimitPerHour int       `json:"max_notifications_per_hour"`
	RateLimitPerDay  int       `json:"max_notifications_per_day"`
	QueueEnabled     bool      `json:"queue_enabled"`
	MaxRetries       int       `json:"max_retries"`
	RetryDelaySecs   int       `json:"retry_delay_seconds"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ── NotificationTemplate ──────────────────────────────────────────────────────

type NotificationTemplate struct {
	ID        uuid.UUID   `json:"id"`
	ProjectID uuid.UUID   `json:"project_id"`
	Name      string      `json:"name"`
	Slug      string      `json:"slug"`
	Channel   string      `json:"channel"`
	Subject   string      `json:"subject"`
	Body      string      `json:"body"`
	Variables interface{} `json:"variables"` // []TemplateVariable
	Metadata  interface{} `json:"metadata"`
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type TemplateVariable struct {
	Name     string `json:"key"`      // DB stores field as "key", not "name"
	Required bool   `json:"required"`
	Default  string `json:"default"`
}

// ── NotificationLog ───────────────────────────────────────────────────────────

const (
	LogStatusQueued       = "queued"
	LogStatusSending      = "sending"
	LogStatusSent         = "sent"
	LogStatusDelivered    = "delivered"
	LogStatusFailed       = "failed"
	LogStatusSkipped      = "skipped"   // blocked by user preference gate before delivery
	LogStatusBounced      = "bounced"
	LogStatusUnsubscribed = "unsubscribed"
)

type NotificationLog struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	TemplateID   *uuid.UUID `json:"template_id,omitempty"`
	BatchID      *uuid.UUID `json:"batch_id,omitempty"`
	Channel      string     `json:"channel"`
	Provider     string     `json:"provider"`
	RecipientID  string     `json:"recipient_id"`
	RecipientRef string     `json:"recipient_ref"`
	Subject      string     `json:"subject"`
	Body         string     `json:"body"`
	Status       string     `json:"status"`
	ErrorMessage string     `json:"error_message,omitempty"`
	ProviderID   string     `json:"provider_id,omitempty"`
	Metadata     interface{} `json:"metadata"`
	SentAt       *time.Time  `json:"sent_at,omitempty"`
	DeliveredAt  *time.Time  `json:"delivered_at,omitempty"`
	FailedAt     *time.Time  `json:"failed_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
}

// ── NotificationQueue ─────────────────────────────────────────────────────────

const (
	QueueStatusPending    = "pending"
	QueueStatusProcessing = "processing"
	QueueStatusCompleted  = "completed"
	QueueStatusFailed     = "failed"
	QueueStatusCancelled  = "cancelled"
)

// QueueSource constants identify what triggered the queue item.
const (
	QueueSourceManual    = "manual"
	QueueSourceBroadcast = "broadcast"
	QueueSourceEvent     = "event"
	QueueSourceSchedule  = "schedule"
	QueueSourceSDK       = "sdk"
	QueueSourceAPI       = "api"
	QueueSourceSystem    = "system"
)

type NotificationQueue struct {
	ID               uuid.UUID   `json:"id"`
	ProjectID        uuid.UUID   `json:"project_id"`
	LogID            *uuid.UUID  `json:"log_id,omitempty"`
	Channel          string      `json:"channel"`
	Provider         string      `json:"provider"`
	RecipientRef     string      `json:"recipient_ref"`
	RecipientID      string      `json:"recipient_id,omitempty"`
	TemplateID       *uuid.UUID  `json:"template_id,omitempty"`
	TemplateName     string      `json:"template_name,omitempty"`
	TemplateSlug     string      `json:"template_slug,omitempty"`
	EventID          *uuid.UUID  `json:"event_id,omitempty"`
	EventKey         string      `json:"event_key,omitempty"`
	ScheduleID       *uuid.UUID  `json:"schedule_id,omitempty"`
	BroadcastID      *uuid.UUID  `json:"broadcast_id,omitempty"`
	Source           string      `json:"source"`
	Subject          string      `json:"subject"`
	Body             string      `json:"body"`
	Payload          interface{} `json:"payload"`
	Metadata         interface{} `json:"metadata"`
	Status           string      `json:"status"`
	Attempts         int         `json:"attempts"`
	MaxAttempts      int         `json:"max_attempts"`
	NextAttemptAt    time.Time   `json:"next_attempt_at"`
	LastError        string      `json:"last_error,omitempty"`
	ScheduledFor     *time.Time  `json:"scheduled_for,omitempty"`
	StartedAt        *time.Time  `json:"started_at,omitempty"`
	CompletedAt      *time.Time  `json:"completed_at,omitempty"`
	WorkerID         string      `json:"worker_id,omitempty"`
	ExecutionTimeMs  *int64      `json:"execution_time_ms,omitempty"`
	ProviderResponse string      `json:"provider_response,omitempty"`
	RetryDelaySecs   int         `json:"retry_delay_secs"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

// QueueUpdateFields is passed to UpdateQueueStatus to atomically update
// mutable queue state. Zero-value fields are omitted from the SQL SET clause
// except Status and Attempts which are always written.
type QueueUpdateFields struct {
	Status           string
	LastError        string
	Attempts         int
	NextAttemptAt    *time.Time
	CompletedAt      *time.Time
	ExecutionTimeMs  *int64
	ProviderResponse string
	Provider         string // resolved provider name written on delivery
	WorkerID         string
	StartedAt        *time.Time
}

// QueueWorkerStatus is the live status snapshot of the background queue worker.
type QueueWorkerStatus struct {
	Running             bool       `json:"running"`
	WorkerID            string     `json:"worker_id"`
	StartedAt           *time.Time `json:"started_at,omitempty"`
	LastHeartbeat       *time.Time `json:"last_heartbeat,omitempty"`
	ProcessedTotal      int64      `json:"processed_total"`
	ProcessedSinceStart int64      `json:"processed_since_start"`
	CurrentlyProcessing int        `json:"currently_processing"`
}

// QueueStatistics aggregates queue item counts across statuses, channels,
// sources, and providers for a single project.
type QueueStatistics struct {
	Pending    int64            `json:"pending"`
	Processing int64            `json:"processing"`
	Completed  int64            `json:"completed"`
	Failed     int64            `json:"failed"`
	Cancelled  int64            `json:"cancelled"`
	Total      int64            `json:"total"`
	ByChannel  map[string]int64 `json:"by_channel"`
	BySource   map[string]int64 `json:"by_source"`
	ByProvider map[string]int64 `json:"by_provider"`
}

// ── NotificationAnalytics ─────────────────────────────────────────────────────

type NotificationAnalytics struct {
	ID             uuid.UUID `json:"id"`
	ProjectID      uuid.UUID `json:"project_id"`
	Date           time.Time `json:"date"`
	Channel        string    `json:"channel"`
	SentCount      int64     `json:"sent_count"`
	DeliveredCount int64     `json:"delivered_count"`
	FailedCount    int64     `json:"failed_count"`
	OpenedCount    int64     `json:"opened_count"`
	ClickedCount   int64     `json:"clicked_count"`
	BouncedCount   int64     `json:"bounced_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ── NotificationPreferences ───────────────────────────────────────────────────

// Delivery frequency constants
const (
	FrequencyImmediately  = "immediately"
	FrequencyHourlyDigest = "hourly_digest"
	FrequencyDailyDigest  = "daily_digest"
	FrequencyWeeklyDigest = "weekly_digest"
)

// Preferred language constants (ISO 639-1)
const (
	LangEnglish = "en"
	LangSomali  = "so"
	LangArabic  = "ar"
	LangSwahili = "sw"
	LangFrench  = "fr"
)

// Sound settings constants
const (
	SoundDefault = "default"
	SoundSilent  = "silent"
	SoundCustom  = "custom"
)

// DefaultCategories lists system-defined notification categories.
// Users enable/disable these; they never create new ones.
// Admins reference these keys when sending categorised notifications.
var DefaultCategories = []string{
	"transactional",
	"marketing",
	"security",
	"account",
	"reminders",
	"system",
}

// NotificationPreferences stores per-user enterprise delivery preferences.
// The Notification Engine evaluates this record BEFORE resolving devices
// or providers — any blocking preference short-circuits delivery early.
type NotificationPreferences struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`
	UserID    string    `json:"user_id"`

	// ── Global switch ─────────────────────────────────────────────────────────
	// If false, the engine skips all delivery for this user.
	ReceiveNotifications bool `json:"receive_notifications"`

	// ── Channel toggles ───────────────────────────────────────────────────────
	InAppEnabled bool `json:"inapp_enabled"`
	PushEnabled  bool `json:"push_enabled"`
	EmailEnabled bool `json:"email_enabled"`
	SMSEnabled   bool `json:"sms_enabled"`

	// ── Category preferences ──────────────────────────────────────────────────
	// map[category_key → enabled], e.g. {"marketing": false, "security": true}
	Categories interface{} `json:"categories"`

	// ── Quiet hours ───────────────────────────────────────────────────────────
	QuietHoursEnabled bool   `json:"quiet_hours_enabled"`
	QuietHoursStart   string `json:"quiet_hours_start"` // "HH:MM" 24h
	QuietHoursEnd     string `json:"quiet_hours_end"`   // "HH:MM" 24h

	// ── Timezone ──────────────────────────────────────────────────────────────
	// IANA timezone name, e.g. "Africa/Nairobi". Used for quiet hours.
	Timezone string `json:"timezone"`

	// ── Delivery preferences ──────────────────────────────────────────────────
	DeliveryFrequency string `json:"delivery_frequency"` // immediately|hourly_digest|daily_digest|weekly_digest
	PreferredLanguage string `json:"preferred_language"` // en|so|ar|sw|fr

	// ── Sub-channel preferences ───────────────────────────────────────────────
	// Per-type toggles within each channel.
	EmailPreferences map[string]bool `json:"email_preferences"` // marketing,security,invoices,receipts,otp,newsletter
	SMSPreferences   map[string]bool `json:"sms_preferences"`   // otp,security,transactions,marketing
	PushPreferences  map[string]bool `json:"push_preferences"`  // critical_alerts,normal_notifications,promotions,reminders

	// ── Device / UI settings ──────────────────────────────────────────────────
	SoundSettings   string          `json:"sound_settings"`   // default|silent|custom
	BadgeEnabled    bool            `json:"badge_enabled"`
	DeviceOverrides map[string]bool `json:"device_overrides"` // map[device_token → enabled]

	// ── Audit ─────────────────────────────────────────────────────────────────
	UpdatedBy string    `json:"updated_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ── NotificationDevice ────────────────────────────────────────────────────────

type NotificationDevice struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	UserID      string     `json:"user_id"`
	DeviceToken string     `json:"device_token"`
	Platform    string     `json:"platform"`
	Provider    string     `json:"provider"`
	AppVersion  string     `json:"app_version,omitempty"`
	DeviceModel string     `json:"device_model,omitempty"`
	IsActive    bool       `json:"is_active"`
	LastSeenAt  *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ── NotificationSchedule ──────────────────────────────────────────────────────

const (
	ScheduleTypeOnce      = "once"
	ScheduleTypeRecurring = "recurring"

	ScheduleStatusActive    = "active"
	ScheduleStatusPaused    = "paused"
	ScheduleStatusCompleted = "completed"
	ScheduleStatusCancelled = "cancelled"

	RecipientTypeUser      = "user"
	RecipientTypeSegment   = "segment"
	RecipientTypeBroadcast = "broadcast"
)

type NotificationSchedule struct {
	ID             uuid.UUID   `json:"id"`
	ProjectID      uuid.UUID   `json:"project_id"`
	TemplateID     *uuid.UUID  `json:"template_id,omitempty"`
	Name           string      `json:"name"`
	Channel        string      `json:"channel"`
	RecipientType  string      `json:"recipient_type"`
	RecipientRef   string      `json:"recipient_ref,omitempty"`
	Variables      interface{} `json:"variables"`
	ScheduleType   string      `json:"schedule_type"`
	CronExpression string      `json:"cron_expression,omitempty"`
	// Timezone is the IANA timezone used when computing the next cron tick.
	// Stored in the database; defaults to "UTC".
	Timezone       string      `json:"timezone,omitempty"`
	NextRunAt      *time.Time  `json:"next_run_at,omitempty"`
	// RunAt mirrors NextRunAt in JSON responses so that clients that send
	// "run_at" in the request body receive the same field name back.
	RunAt          *time.Time  `json:"run_at,omitempty"`
	LastRunAt      *time.Time  `json:"last_run_at,omitempty"`
	RunCount       int         `json:"run_count"`
	MaxRuns        *int        `json:"max_runs,omitempty"`
	Status         string      `json:"status"`
	Metadata       interface{} `json:"metadata"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

// ── NotificationBatch ─────────────────────────────────────────────────────────

const (
	BatchStatusDraft      = "draft"
	BatchStatusQueued     = "queued"
	BatchStatusProcessing = "processing"
	BatchStatusCompleted  = "completed"
	BatchStatusFailed     = "failed"
	BatchStatusCancelled  = "cancelled"
)

type NotificationBatch struct {
	ID          uuid.UUID   `json:"id"`
	ProjectID   uuid.UUID   `json:"project_id"`
	TemplateID  *uuid.UUID  `json:"template_id,omitempty"`
	Name        string      `json:"name"`
	Channel     string      `json:"channel"`
	Status      string      `json:"status"`
	TotalCount  int         `json:"total_count"`
	SentCount   int         `json:"sent_count"`
	FailedCount int         `json:"failed_count"`
	Metadata    interface{} `json:"metadata"`
	StartedAt   *time.Time  `json:"started_at,omitempty"`
	CompletedAt *time.Time  `json:"completed_at,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// ── NotificationInApp ─────────────────────────────────────────────────────────

type NotificationInApp struct {
	ID         uuid.UUID   `json:"id"`
	ProjectID  uuid.UUID   `json:"project_id"`
	UserID     string      `json:"user_id"`
	LogID      *uuid.UUID  `json:"log_id,omitempty"`
	BatchID    *uuid.UUID  `json:"batch_id,omitempty"`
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
	DeletedAt  *time.Time  `json:"deleted_at,omitempty"`
	Metadata   interface{} `json:"metadata"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// ── EventTemplateMapping ──────────────────────────────────────────────────────

// EventTemplateMapping is a single channel→template assignment for an event.
// SDK consumers always identify templates by template_slug (human-readable, stable).
// template_id is resolved internally at write time and returned in responses for
// engine efficiency; it is never required from external SDK consumers.
type EventTemplateMapping struct {
	ID               uuid.UUID  `json:"-"`               // internal primary key
	EventID          uuid.UUID  `json:"-"`               // internal foreign key
	Channel          string     `json:"channel"`
	TemplateSlug     string     `json:"template_slug"`
	TemplateID       *uuid.UUID `json:"template_id,omitempty"` // internal; resolved at write time
	TemplateName     string     `json:"template_name,omitempty"`
	IsTemplateActive bool       `json:"is_template_active"`
	CreatedAt        time.Time  `json:"-"`
}

// ── NotificationEvent ─────────────────────────────────────────────────────────

// NotificationEvent is an event that triggers multi-channel notifications.
// Each event can deliver to multiple channels simultaneously via its Templates slice.
// SDK consumers use event_key to trigger events and template_slug to assign templates.
type NotificationEvent struct {
	ID          uuid.UUID              `json:"id"`
	ProjectID   uuid.UUID              `json:"project_id"`
	Name        string                 `json:"name"`
	EventKey    string                 `json:"event_key"`
	Description string                 `json:"description,omitempty"`
	Category    string                 `json:"category,omitempty"`
	IsActive    bool                   `json:"is_active"`
	Templates   []EventTemplateMapping `json:"templates"`
	Metadata    interface{}            `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`

	// Legacy single-channel fields — retained for DB backward compatibility.
	// Populated when reading pre-v2 rows; not included in JSON responses.
	TemplateID   *uuid.UUID  `json:"-"`
	Channel      string      `json:"-"`
	VariablesMap interface{} `json:"-"`
}

// notificationEventJSON is the wire shape of NotificationEvent. `mapped_channels`
// and `active` are derived from Templates/IsActive rather than stored — computing
// them once here (via MarshalJSON below) guarantees every response — list, get,
// create, update — is consistent without duplicating derivation logic at each of
// those call sites. `is_active` is kept alongside the new `active` alias so
// existing SDK/dashboard consumers reading `is_active` are unaffected.
type notificationEventJSON struct {
	ID             uuid.UUID              `json:"id"`
	ProjectID      uuid.UUID              `json:"project_id"`
	Name           string                 `json:"name"`
	EventKey       string                 `json:"event_key"`
	Description    string                 `json:"description,omitempty"`
	Category       string                 `json:"category,omitempty"`
	IsActive       bool                   `json:"is_active"`
	Active         bool                   `json:"active"`
	MappedChannels []string               `json:"mapped_channels"`
	Templates      []EventTemplateMapping `json:"templates"`
	Metadata       interface{}            `json:"metadata,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// MarshalJSON implements json.Marshaler so every API response carrying a
// NotificationEvent (directly, in a slice, or nested) automatically includes
// the derived `active` and `mapped_channels` fields — see notificationEventJSON.
func (e NotificationEvent) MarshalJSON() ([]byte, error) {
	channels := make([]string, 0, len(e.Templates))
	for _, t := range e.Templates {
		channels = append(channels, t.Channel)
	}
	templates := e.Templates
	if templates == nil {
		templates = []EventTemplateMapping{}
	}
	return json.Marshal(notificationEventJSON{
		ID:             e.ID,
		ProjectID:      e.ProjectID,
		Name:           e.Name,
		EventKey:       e.EventKey,
		Description:    e.Description,
		Category:       e.Category,
		IsActive:       e.IsActive,
		Active:         e.IsActive,
		MappedChannels: channels,
		Templates:      templates,
		Metadata:       e.Metadata,
		CreatedAt:      e.CreatedAt,
		UpdatedAt:      e.UpdatedAt,
	})
}

// ── NotificationPushProvider ──────────────────────────────────────────────────
// Stores encrypted FCM (or future push provider) service account credentials
// per project. This belongs exclusively to the Notification Engine.
// private_key is stored encrypted and NEVER returned to clients.

type NotificationPushProvider struct {
	ID               uuid.UUID  `json:"-"` // internal only
	ProjectID        uuid.UUID  `json:"-"`
	Provider         string     `json:"-"`
	// Encrypted at rest — service only reads/writes these
	FCMProjectIDEnc  string     `json:"-"`
	ClientEmailEnc   string     `json:"-"`
	PrivateKeyEnc    string     `json:"-"` // NEVER exposed
	TokenURIEnc      string     `json:"-"`
	IsActive         bool       `json:"-"`
	LastValidatedAt  *time.Time `json:"-"`
	CreatedAt        time.Time  `json:"-"`
	UpdatedAt        time.Time  `json:"-"`
}

// ── Overview aggregate ────────────────────────────────────────────────────────

type NotificationOverview struct {
	ProjectID          uuid.UUID                      `json:"project_id"`
	Settings           *NotificationSettings          `json:"settings"`
	TotalSent          int64                          `json:"total_sent"`
	TotalDelivered     int64                          `json:"total_delivered"`
	TotalFailed        int64                          `json:"total_failed"`
	TotalQueued        int64                          `json:"total_queued"`
	TemplateCount      int                            `json:"template_count"`
	DeviceCount        int                            `json:"device_count"`
	ScheduleCount      int                            `json:"schedule_count"`
	ChannelBreakdown   map[string]ChannelStats        `json:"channel_breakdown"`
	RecentLogs         []NotificationLog              `json:"recent_logs"`
}

type ChannelStats struct {
	Sent      int64 `json:"sent"`
	Delivered int64 `json:"delivered"`
	Failed    int64 `json:"failed"`
	Enabled   bool  `json:"enabled"`
}
