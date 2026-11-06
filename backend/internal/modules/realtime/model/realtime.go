// Package model defines all persistent and in-memory data types for the
// Superso Realtime module.
package model

import (
	"time"

	"github.com/google/uuid"
)

// ── Persistent models ─────────────────────────────────────────────────────────

// RealtimeSettings holds per-project realtime configuration.
// Dashboard changes take effect immediately — no redeployment required.
type RealtimeSettings struct {
	ID                       uuid.UUID `json:"id"`
	ProjectID                uuid.UUID `json:"project_id"`
	Enabled                  bool      `json:"enabled"`
	MaxConnections           int       `json:"max_connections"`           // 0 = unlimited
	MaxChannels              int       `json:"max_channels"`              // 0 = unlimited
	MaxSubscribersPerChannel int       `json:"max_subscribers_per_channel"` // 0 = unlimited
	HeartbeatIntervalSec     int       `json:"heartbeat_interval_sec"`
	ConnectionTimeoutSec     int       `json:"connection_timeout_sec"`
	PresenceEnabled          bool      `json:"presence_enabled"`
	BroadcastEnabled         bool      `json:"broadcast_enabled"`
	OfflineQueueEnabled      bool      `json:"offline_queue_enabled"`
	OfflineQueueTTLSec       int       `json:"offline_queue_ttl_sec"`
	MaxMessageSizeKB         int       `json:"max_message_size_kb"`
	RateLimitPerSec          int       `json:"rate_limit_per_sec"` // 0 = unlimited
	ReconnectEnabled         bool      `json:"reconnect_enabled"`
	ReconnectMaxAttempts     int       `json:"reconnect_max_attempts"`
	ReconnectIntervalSec     int       `json:"reconnect_interval_sec"`
	AuditEnabled             bool      `json:"audit_enabled"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// RealtimeChannel is a dashboard-created channel stored in the database.
// SDK/WebSocket clients continue creating channels automatically in-memory via the Hub.
// Both sources are merged in the ListChannels API response.
type RealtimeChannel struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Visibility  string    `json:"visibility"`  // public|private
	Persistence string    `json:"persistence"` // temporary|persistent
	CreatedAt   time.Time `json:"created_at"`
}

// RealtimeUsageDaily stores aggregated daily usage metrics per project.
type RealtimeUsageDaily struct {
	ID                  uuid.UUID `json:"id"`
	ProjectID           uuid.UUID `json:"project_id"`
	Date                time.Time `json:"date"`
	TotalConnections    int64     `json:"total_connections"`
	PeakConnections     int       `json:"peak_connections"`
	TotalMessages       int64     `json:"total_messages"`
	TotalBroadcasts     int64     `json:"total_broadcasts"`
	TotalSubscriptions  int64     `json:"total_subscriptions"`
	TotalBandwidthBytes int64     `json:"total_bandwidth_bytes"`
	TotalReconnects     int64     `json:"total_reconnects"`
	TotalErrors         int64     `json:"total_errors"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// RealtimeAudit is an immutable log entry for a realtime lifecycle event.
type RealtimeAudit struct {
	ID        uuid.UUID              `json:"id"`
	ProjectID uuid.UUID              `json:"project_id"`
	EventType string                 `json:"event_type"`
	ActorID   *string                `json:"actor_id,omitempty"`
	ActorType string                 `json:"actor_type"`
	Channel   *string                `json:"channel,omitempty"`
	IPAddress *string                `json:"ip_address,omitempty"`
	UserAgent *string                `json:"user_agent,omitempty"`
	Result    string                 `json:"result"`
	Message   *string                `json:"message,omitempty"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
}

// ── Event type constants ──────────────────────────────────────────────────────

const (
	// Database-change events — published by the document service after each
	// successful write. Clients subscribed to "database:{collection}" or
	// "database:{collection}/{docId}" will receive these.
	EventDocumentCreated  = "document.created"
	EventDocumentUpdated  = "document.updated"
	EventDocumentPatched  = "document.patched"
	EventDocumentDeleted  = "document.deleted"
	EventDocumentRestored = "document.restored"

	// Collection lifecycle events
	EventCollectionCreated = "collection.created"
	EventCollectionDeleted = "collection.deleted"

	// Presence events — sent to subscribers of "presence/*" channels
	EventPresenceChanged = "presence.changed"

	// Broadcast events — sent by SDK clients or server-side REST
	EventBroadcast = "broadcast"

	// Custom application events — client-defined
	EventCustom = "custom"
)

// ── Audit event type constants ────────────────────────────────────────────────

const (
	AuditEventConnect      = "connect"
	AuditEventDisconnect   = "disconnect"
	AuditEventSubscribe    = "subscribe"
	AuditEventUnsubscribe  = "unsubscribe"
	AuditEventBroadcast    = "broadcast"
	AuditEventPublish      = "publish"
	AuditEventAuthFailed   = "auth_failed"
	AuditEventRateLimited  = "rate_limited"
)

// ── Actor type constants ──────────────────────────────────────────────────────

const (
	ActorSDK       = "sdk"
	ActorSystem    = "system"
	ActorDashboard = "dashboard"
)

// ── Result constants ──────────────────────────────────────────────────────────

const (
	ResultSuccess = "success"
	ResultFailure = "failure"
	ResultDenied  = "denied"
)
