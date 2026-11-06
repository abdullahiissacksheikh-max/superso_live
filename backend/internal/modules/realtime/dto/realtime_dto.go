// Package dto defines all request and response types for the Realtime REST API.
package dto

import "time"

// ── Settings ──────────────────────────────────────────────────────────────────

// UpdateSettingsRequest is the body for PUT /settings.
type UpdateSettingsRequest struct {
	Enabled                  *bool `json:"enabled,omitempty"`
	MaxConnections           *int  `json:"max_connections,omitempty"`
	MaxChannels              *int  `json:"max_channels,omitempty"`
	MaxSubscribersPerChannel *int  `json:"max_subscribers_per_channel,omitempty"`
	HeartbeatIntervalSec     *int  `json:"heartbeat_interval_sec,omitempty"`
	ConnectionTimeoutSec     *int  `json:"connection_timeout_sec,omitempty"`
	PresenceEnabled          *bool `json:"presence_enabled,omitempty"`
	BroadcastEnabled         *bool `json:"broadcast_enabled,omitempty"`
	OfflineQueueEnabled      *bool `json:"offline_queue_enabled,omitempty"`
	OfflineQueueTTLSec       *int  `json:"offline_queue_ttl_sec,omitempty"`
	MaxMessageSizeKB         *int  `json:"max_message_size_kb,omitempty"`
	RateLimitPerSec          *int  `json:"rate_limit_per_sec,omitempty"`
	ReconnectEnabled         *bool `json:"reconnect_enabled,omitempty"`
	ReconnectMaxAttempts     *int  `json:"reconnect_max_attempts,omitempty"`
	ReconnectIntervalSec     *int  `json:"reconnect_interval_sec,omitempty"`
	AuditEnabled             *bool `json:"audit_enabled,omitempty"`
}

// ── Overview ──────────────────────────────────────────────────────────────────

// OverviewResponse is returned by GET /realtime/overview.
type OverviewResponse struct {
	ActiveConnections  int       `json:"active_connections"`
	ActiveChannels     int       `json:"active_channels"`
	ActiveSubscribers  int       `json:"active_subscribers"`
	TodayMessages      int64     `json:"today_messages"`
	TodayBroadcasts    int64     `json:"today_broadcasts"`
	TodayConnections   int64     `json:"today_connections"`
	TodayBandwidthBytes int64    `json:"today_bandwidth_bytes"`
	RealtimeEnabled    bool      `json:"realtime_enabled"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ── Connections ───────────────────────────────────────────────────────────────

// ConnectionResponse represents a single active WebSocket connection.
type ConnectionResponse struct {
	ID          string    `json:"id"`
	UserID      *string   `json:"user_id,omitempty"`
	IPAddress   string    `json:"ip_address"`
	UserAgent   string    `json:"user_agent"`
	Channels    []string  `json:"channels"`
	ConnectedAt time.Time `json:"connected_at"`
	DurationSec int64     `json:"duration_sec"`
}

// ── Channels ──────────────────────────────────────────────────────────────────

// CreateChannelRequest is the body for POST /realtime/channels (dashboard convenience).
type CreateChannelRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Visibility  string `json:"visibility"`  // public|private
	Persistence string `json:"persistence"` // temporary|persistent
}

// ChannelResponse represents an active channel in the admin monitor.
type ChannelResponse struct {
	Name         string    `json:"name"`
	Type         string    `json:"type"`         // database|presence|broadcast|custom
	Subscribers  int       `json:"subscribers"`
	Publishers   int       `json:"publishers"`
	MessagesSent int64     `json:"messages_sent"`
	MessagesRecv int64     `json:"messages_received"`
	LastActivity time.Time `json:"last_activity"`
	CreatedAt    time.Time `json:"created_at"`
	Status       string    `json:"status"`       // "active"|"idle"
	ProjectID    string    `json:"project_id"`
}

// ── Presence ──────────────────────────────────────────────────────────────────

// PresenceResponse represents a single user's presence state in a channel.
type PresenceResponse struct {
	Channel   string                 `json:"channel"`
	UserID    string                 `json:"user_id"`
	Status    string                 `json:"status"` // online|away|offline
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// ── Broadcast ─────────────────────────────────────────────────────────────────

// BroadcastRequest is the body for POST /realtime/broadcast (admin) and
// POST /v1/realtime/broadcast (SDK REST).
type BroadcastRequest struct {
	Channel string      `json:"channel"`
	Event   string      `json:"event"`
	Data    interface{} `json:"data,omitempty"`
}

// PublishRequest is the body for POST /v1/realtime/publish (SDK REST).
// Targets a specific channel+event for immediate delivery.
type PublishRequest struct {
	Channel string      `json:"channel"`
	Event   string      `json:"event"`
	Data    interface{} `json:"data,omitempty"`
}

// ── Audit ─────────────────────────────────────────────────────────────────────

// AuditListResponse wraps a page of audit entries.
type AuditListResponse struct {
	Entries []interface{} `json:"entries"`
	Total   int64         `json:"total"`
	HasMore bool          `json:"has_more"`
}
