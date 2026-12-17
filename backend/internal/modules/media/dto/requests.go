// Package dto defines the Media Engine's HTTP request and response shapes.
// Field names are snake_case and identical on the Admin and SDK surfaces.
package dto

import (
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// CreateSessionRequest creates a video/audio session.
// Pointer booleans fall back to project settings / documented defaults.
type CreateSessionRequest struct {
	Title               string                  `json:"title"`
	Description         string                  `json:"description,omitempty"`
	Type                model.SessionType       `json:"type,omitempty"`       // video (default) | audio
	Visibility          model.SessionVisibility `json:"visibility,omitempty"` // public (default) | private | invite_only | password_protected
	Password            string                  `json:"password,omitempty"`   // required for password_protected
	SessionMode         model.SessionMode       `json:"session_mode,omitempty"`
	MaxPublishers       int                     `json:"max_publishers,omitempty"`
	MaxParticipants     int                     `json:"max_participants,omitempty"`
	WaitingRoom         *bool                   `json:"waiting_room,omitempty"`           // default: settings.waiting_room_default
	ScreenShareEnabled  *bool                   `json:"screen_share_enabled,omitempty"`   // default: settings.screen_share_default
	GuestAllowed        *bool                   `json:"guest_allowed,omitempty"`          // default: true
	AttendanceEnabled   *bool                   `json:"attendance_enabled,omitempty"`     // default: true
	AllowSelfUnmute     *bool                   `json:"allow_self_unmute,omitempty"`      // default: true
	HostLeaveTimeoutSec *int                    `json:"host_leave_timeout_sec,omitempty"` // default: 600, 0 disables
	Topic               string                  `json:"topic,omitempty"`
	ScheduledAt         *time.Time              `json:"scheduled_at,omitempty"`
	ExpiresAt           *time.Time              `json:"expires_at,omitempty"`
	Metadata            map[string]interface{}  `json:"metadata,omitempty"`
	// OptInSuccession (F05): when true, the server offers the host role to the
	// next-eligible participant when the host leaves, instead of relying solely
	// on the host-leave timeout to end the session.
	OptInSuccession *bool `json:"opt_in_succession,omitempty"` // default: false
	// HostUserID designates the owning end user when a trusted server creates
	// the session on a user's behalf (no end-user JWT on the request). The
	// user becomes the session host on first join. Ignored when the request
	// carries an end-user JWT (that user is the owner).
	HostUserID *uuid.UUID `json:"host_user_id,omitempty"`
	// F06 calling lifecycle — only effective when session_mode is "call".
	// InviteSubjects is the list of end-user IDs to ring. The session is
	// created immediately; invites are committed and notifications dispatched
	// asynchronously so that the response is not gated on delivery.
	InviteSubjects []string `json:"invite_subjects,omitempty"`
	// CallRingDeadlineSec overrides the default 60-second ring deadline.
	// 0 (or omitted) keeps the default.
	CallRingDeadlineSec int `json:"call_ring_deadline_sec,omitempty"`
	// PreferredRegion is a region name hint for admission routing (F11).
	PreferredRegion string `json:"preferred_region,omitempty"`
}

// UpdateSessionRequest is a partial update of a session's configuration.
type UpdateSessionRequest struct {
	Title               *string `json:"title,omitempty"`
	Description         *string `json:"description,omitempty"`
	Topic               *string `json:"topic,omitempty"`
	RoomLocked          *bool   `json:"room_locked,omitempty"`
	WaitingRoom         *bool   `json:"waiting_room,omitempty"`
	GuestAllowed        *bool   `json:"guest_allowed,omitempty"`
	ScreenShareEnabled  *bool   `json:"screen_share_enabled,omitempty"`
	AllowSelfUnmute     *bool   `json:"allow_self_unmute,omitempty"`
	MaxPublishers       *int    `json:"max_publishers,omitempty"`
	MaxParticipants     *int    `json:"max_participants,omitempty"`
	HostLeaveTimeoutSec *int    `json:"host_leave_timeout_sec,omitempty"`
}

// CreateVoiceRoomRequest creates a voice room (an audio session, voice_room=true).
type CreateVoiceRoomRequest struct {
	Title                 string                  `json:"title"`
	Description           string                  `json:"description,omitempty"`
	Visibility            model.SessionVisibility `json:"visibility,omitempty"`
	Password              string                  `json:"password,omitempty"`
	RoomType              model.VoiceRoomType     `json:"room_type,omitempty"` // open (default) | stage | moderated
	AllowListenersToSpeak bool                    `json:"allow_listeners_to_speak,omitempty"`
	RequireHandRaise      bool                    `json:"require_hand_raise,omitempty"`
	MaxParticipants       int                     `json:"max_participants,omitempty"`
	WaitingRoom           *bool                   `json:"waiting_room,omitempty"`
	GuestAllowed          *bool                   `json:"guest_allowed,omitempty"`
	Topic                 string                  `json:"topic,omitempty"`
	ScheduledAt           *time.Time              `json:"scheduled_at,omitempty"`
	ExpiresAt             *time.Time              `json:"expires_at,omitempty"`
	HostUserID            *uuid.UUID              `json:"host_user_id,omitempty"`
}

// UpdateVoiceRoomRequest is a partial update of a voice room.
type UpdateVoiceRoomRequest struct {
	Title                 *string              `json:"title,omitempty"`
	Description           *string              `json:"description,omitempty"`
	Topic                 *string              `json:"topic,omitempty"`
	RoomType              *model.VoiceRoomType `json:"room_type,omitempty"`
	AllowListenersToSpeak *bool                `json:"allow_listeners_to_speak,omitempty"`
	RequireHandRaise      *bool                `json:"require_hand_raise,omitempty"`
	RoomLocked            *bool                `json:"room_locked,omitempty"`
}

// JoinRequest is the admission request (POST /sessions/:id/join).
type JoinRequest struct {
	DisplayName      string `json:"display_name,omitempty"` // guests only
	Password         string `json:"password,omitempty"`     // password_protected sessions
	JoinToken        string `json:"join_token,omitempty"`   // private / invite_only sessions
	ParticipantToken string `json:"participant_token,omitempty"`
	Platform         string `json:"platform,omitempty"`
	SDKVersion       string `json:"sdk_version,omitempty"`
	AppVersion       string `json:"app_version,omitempty"`
	NetworkType      string `json:"network_type,omitempty"`
}

// ReasonRequest carries an optional free-text reason.
type ReasonRequest struct {
	Reason string `json:"reason,omitempty"`
}

// AssignRoleRequest assigns a classroom role.
type AssignRoleRequest struct {
	Role model.ClassroomRole `json:"role"`
}

// CancelRequestRequest cancels a pending permission request.
type CancelRequestRequest struct {
	RequestType model.RequestType `json:"request_type"`
}

// MediaStateRequest reports the participant's client-side media state.
type MediaStateRequest struct {
	CameraEnabled     *bool `json:"camera_enabled,omitempty"`
	MicrophoneEnabled *bool `json:"microphone_enabled,omitempty"`
	ScreenShareActive *bool `json:"screen_share_active,omitempty"`
}

// TelemetryRequest carries client WebRTC stats (partial updates allowed).
type TelemetryRequest struct {
	BitrateKbps   *int     `json:"bitrate_kbps,omitempty"`
	PacketLossPct *float64 `json:"packet_loss_pct,omitempty"`
	RttMs         *int     `json:"rtt_ms,omitempty"`
	JitterMs      *float64 `json:"jitter_ms,omitempty"`
	NetworkType   *string  `json:"network_type,omitempty"`
	ICEState      *string  `json:"ice_state,omitempty"`
	DTLSState     *string  `json:"dtls_state,omitempty"`
}

// TransferHostRequest transfers voice-room host.
type TransferHostRequest struct {
	ParticipantID uuid.UUID `json:"participant_id"`
}

// BreakoutRoomRequest creates or renames a breakout room.
type BreakoutRoomRequest struct {
	Title string `json:"title"`
}

// JoinSpeakerQueueRequest enqueues a participant as speaker.
type JoinSpeakerQueueRequest struct {
	ParticipantID uuid.UUID `json:"participant_id"`
	Reason        string    `json:"reason,omitempty"`
}

// SpeakerPriorityRequest sets a queue entry's priority.
type SpeakerPriorityRequest struct {
	Priority int `json:"priority"`
}

// PromoteSpeakerRequest optionally names the entry to promote (default: next).
type PromoteSpeakerRequest struct {
	EntryID *uuid.UUID `json:"entry_id,omitempty"`
}

// UpdateSettingsRequest is a partial update of project media settings.
type UpdateSettingsRequest struct {
	Enabled                   *bool     `json:"enabled,omitempty"`
	MaxSessions               *int      `json:"max_sessions,omitempty"`
	MaxPublishersPerSession   *int      `json:"max_publishers_per_session,omitempty"`
	MaxParticipantsPerSession *int      `json:"max_participants_per_session,omitempty"`
	MaxSessionDurationSec     *int      `json:"max_session_duration_sec,omitempty"`
	ConnectionTimeoutSec      *int      `json:"connection_timeout_sec,omitempty"`
	VoiceRoomsEnabled         *bool     `json:"voice_rooms_enabled,omitempty"`
	WebRTCEnabled             *bool     `json:"webrtc_enabled,omitempty"`
	STUNURLs                  *[]string `json:"stun_urls,omitempty"`
	TURNEnabled               *bool     `json:"turn_enabled,omitempty"`
	TURNUrl                   *string   `json:"turn_url,omitempty"`
	TURNUsername              *string   `json:"turn_username,omitempty"`
	TURNCredential            *string   `json:"turn_credential,omitempty"`
	TURNSecret                *string   `json:"turn_secret,omitempty"` // HMAC shared secret for expiring credentials; never echoed back
	MaxVideoBitrateKbps       *int      `json:"max_video_bitrate_kbps,omitempty"`
	MaxAudioBitrateKbps       *int      `json:"max_audio_bitrate_kbps,omitempty"`
	DefaultResolution         *string   `json:"default_resolution,omitempty"`
	DefaultFPS                *int      `json:"default_fps,omitempty"`
	NoiseSuppression          *bool     `json:"noise_suppression,omitempty"`
	EchoCancellation          *bool     `json:"echo_cancellation,omitempty"`
	WaitingRoomDefault        *bool     `json:"waiting_room_default,omitempty"`
	ScreenShareDefault        *bool     `json:"screen_share_default,omitempty"`
	ModerationEnabled         *bool     `json:"moderation_enabled,omitempty"`
	AnalyticsEnabled          *bool     `json:"analytics_enabled,omitempty"`
	AuditEnabled              *bool     `json:"audit_enabled,omitempty"`
	MaxMinutesPerMonth        *int64    `json:"max_minutes_per_month,omitempty"`
	E2EEEnabled               *bool     `json:"e2ee_enabled,omitempty"`
}
