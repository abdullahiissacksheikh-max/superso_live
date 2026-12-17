package model

import (
	"time"

	"github.com/google/uuid"
)

// MediaSettings holds the per-project media engine configuration.
// One row per project; created with defaults on first access.
type MediaSettings struct {
	ID        uuid.UUID `db:"id"         json:"id"`
	ProjectID uuid.UUID `db:"project_id" json:"project_id"`

	// General
	Enabled bool `db:"enabled" json:"enabled"`

	// Session limits
	MaxSessions               int   `db:"max_sessions"               json:"max_sessions"`
	MaxPublishersPerSession   int   `db:"max_publishers_per_session"  json:"max_publishers_per_session"`
	MaxParticipantsPerSession int   `db:"max_participants_per_session" json:"max_participants_per_session"`
	MaxSessionDurationSec     int   `db:"max_session_duration_sec"    json:"max_session_duration_sec"`
	ConnectionTimeoutSec      int   `db:"connection_timeout_sec"     json:"connection_timeout_sec"`
	MaxMinutesPerMonth        int64 `db:"max_minutes_per_month"      json:"max_minutes_per_month"`

	// Session kinds
	VoiceRoomsEnabled bool `db:"voice_rooms_enabled" json:"voice_rooms_enabled"`

	// Transport — WebRTC is the only supported transport
	WebRTCEnabled bool `db:"webrtc_enabled" json:"webrtc_enabled"`

	// WebRTC / ICE — STUNURLs stored as JSONB, marshaled to/from []string
	STUNURLs       []string `db:"stun_urls"       json:"stun_urls"`
	TURNEnabled    bool     `db:"turn_enabled"    json:"turn_enabled"`
	TURNUrl        *string  `db:"turn_url"        json:"turn_url,omitempty"`
	TURNUsername   *string  `db:"turn_username"   json:"turn_username,omitempty"`
	TURNCredential *string  `db:"turn_credential" json:"turn_credential,omitempty"`
	// TURNSecret enables HMAC-SHA1 expiring credentials (draft-uberti-rtcweb-turn-rest).
	// When set, TURNUsername and TURNCredential are ignored; each join generates
	// short-lived credentials. Never returned to clients.
	TURNSecret     *string  `db:"turn_secret"     json:"-"`

	// Media quality — client capture/encoding hints delivered in the signaling
	// `ready` frame (media_constraints). The SFU forwards a single layer and does
	// not transcode; simulcast is not supported.
	MaxVideoBitrateKbps int    `db:"max_video_bitrate_kbps"   json:"max_video_bitrate_kbps"`
	MaxAudioBitrateKbps int    `db:"max_audio_bitrate_kbps"   json:"max_audio_bitrate_kbps"`
	DefaultResolution   string `db:"default_resolution"       json:"default_resolution"`
	DefaultFPS          int    `db:"default_fps"              json:"default_fps"`
	NoiseSuppression    bool   `db:"noise_suppression"        json:"noise_suppression"`
	EchoCancellation    bool   `db:"echo_cancellation"        json:"echo_cancellation"`

	// Session defaults
	WaitingRoomDefault bool `db:"waiting_room_default"  json:"waiting_room_default"`
	ScreenShareDefault bool `db:"screen_share_default"  json:"screen_share_default"`

	// Governance
	ModerationEnabled bool `db:"moderation_enabled" json:"moderation_enabled"`
	AnalyticsEnabled  bool `db:"analytics_enabled"  json:"analytics_enabled"`
	AuditEnabled      bool `db:"audit_enabled"      json:"audit_enabled"`

	// F12 — E2EE key announcement (server is zero-knowledge relay for public keys)
	E2EEEnabled bool `db:"e2ee_enabled" json:"e2ee_enabled"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
