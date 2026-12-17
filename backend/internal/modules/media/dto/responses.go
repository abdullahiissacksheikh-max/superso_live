package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// SessionResponse is the public representation of a session (voice rooms
// are sessions with voice_room = true and carry the voice fields).
type SessionResponse struct {
	ID                    uuid.UUID               `json:"id"`
	ProjectID             uuid.UUID               `json:"project_id"`
	Title                 string                  `json:"title"`
	Description           *string                 `json:"description,omitempty"`
	Topic                 *string                 `json:"topic,omitempty"`
	Type                  model.SessionType       `json:"type"`
	Status                model.SessionStatus     `json:"status"`
	Visibility            model.SessionVisibility `json:"visibility"`
	SessionMode           model.SessionMode       `json:"session_mode"`
	VoiceRoom             bool                    `json:"voice_room"`
	RoomType              model.VoiceRoomType     `json:"room_type,omitempty"`
	AllowListenersToSpeak bool                    `json:"allow_listeners_to_speak"`
	RequireHandRaise      bool                    `json:"require_hand_raise"`
	HostParticipantID     *uuid.UUID              `json:"host_participant_id,omitempty"`
	MaxPublishers         int                     `json:"max_publishers"`
	MaxParticipants       int                     `json:"max_participants"`
	WaitingRoom           bool                    `json:"waiting_room"`
	RoomLocked            bool                    `json:"room_locked"`
	ScreenShareEnabled    bool                    `json:"screen_share_enabled"`
	GuestAllowed          bool                    `json:"guest_allowed"`
	AttendanceEnabled     bool                    `json:"attendance_enabled"`
	AllowSelfUnmute       bool                    `json:"allow_self_unmute"`
	JoinToken             *string                 `json:"join_token,omitempty"`
	Metadata              json.RawMessage         `json:"metadata,omitempty"`
	PeakPublishers        int                     `json:"peak_publishers"`
	PeakParticipants      int                     `json:"peak_participants"`
	TotalParticipants     int                     `json:"total_participants"`
	DurationSec           int                     `json:"duration_sec"`
	ScheduledAt           *time.Time              `json:"scheduled_at,omitempty"`
	StartedAt             *time.Time              `json:"started_at,omitempty"`
	EndedAt               *time.Time              `json:"ended_at,omitempty"`
	ExpiresAt             *time.Time              `json:"expires_at,omitempty"`
	EndedReason           *model.EndedReason      `json:"ended_reason,omitempty"`
	ArchivedAt            *time.Time              `json:"archived_at,omitempty"`
	HostLeftAt            *time.Time              `json:"host_left_at,omitempty"`
	HostLeaveTimeoutSec   int                     `json:"host_leave_timeout_sec"`
	LastActivityAt        *time.Time              `json:"last_activity_at,omitempty"`
	CapabilitySnapshot    json.RawMessage         `json:"capability_snapshot,omitempty"` // F04: frozen at creation
	PreferredRegion       *string                 `json:"preferred_region,omitempty"`    // F11: region hint at creation
	CreatedBy             *uuid.UUID              `json:"created_by,omitempty"`
	CreatedAt             time.Time               `json:"created_at"`
	UpdatedAt             time.Time               `json:"updated_at"`
}

// ToSession maps a session. showJoinToken controls whether the join token (an
// invite secret) is included.
func ToSession(s *model.LiveSession, showJoinToken bool) SessionResponse {
	out := SessionResponse{
		ID: s.ID, ProjectID: s.ProjectID, Title: s.Title, Description: s.Description, Topic: s.Topic,
		Type: s.Type, Status: s.Status, Visibility: s.Visibility, SessionMode: s.SessionMode,
		VoiceRoom: s.VoiceRoom, AllowListenersToSpeak: s.AllowListenersToSpeak, RequireHandRaise: s.RequireHandRaise,
		HostParticipantID: s.HostParticipantID, MaxPublishers: s.MaxPublishers, MaxParticipants: s.MaxParticipants,
		WaitingRoom: s.WaitingRoom, RoomLocked: s.RoomLocked, ScreenShareEnabled: s.ScreenShareEnabled,
		GuestAllowed: s.GuestAllowed, AttendanceEnabled: s.AttendanceEnabled, AllowSelfUnmute: s.AllowSelfUnmute,
		PeakPublishers: s.PeakPublishers, PeakParticipants: s.PeakParticipants, TotalParticipants: s.TotalParticipants,
		DurationSec: s.DurationSec, ScheduledAt: s.ScheduledAt, StartedAt: s.StartedAt, EndedAt: s.EndedAt,
		ExpiresAt: s.ExpiresAt, EndedReason: s.EndedReason, ArchivedAt: s.ArchivedAt, HostLeftAt: s.HostLeftAt,
		HostLeaveTimeoutSec: s.HostLeaveTimeoutSec, LastActivityAt: s.LastActivityAt,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
	if s.VoiceRoom {
		out.RoomType = s.RoomType
	}
	if s.CreatedBy != uuid.Nil {
		cb := s.CreatedBy
		out.CreatedBy = &cb
	}
	if len(s.Metadata) > 0 && string(s.Metadata) != "{}" {
		out.Metadata = json.RawMessage(s.Metadata)
	}
	if showJoinToken {
		out.JoinToken = s.JoinToken
	}
	if len(s.CapabilitySnapshot) > 0 {
		out.CapabilitySnapshot = json.RawMessage(s.CapabilitySnapshot)
	}
	if s.PreferredRegion != nil {
		out.PreferredRegion = s.PreferredRegion
	}
	return out
}

// ParticipantResponse is a participant. The private fields (ip_address,
// user_agent, email) are only populated on the Admin API.
type ParticipantResponse struct {
	ID              uuid.UUID               `json:"id"`
	SessionID       uuid.UUID               `json:"session_id"`
	UserID          *uuid.UUID              `json:"user_id,omitempty"`
	Status          model.ParticipantStatus `json:"status"`
	Role            model.ParticipantRole   `json:"role"`
	IsPublisher     bool                    `json:"is_publisher"`
	ConnectionState string                  `json:"connection_state"`
	NetworkQuality  string                  `json:"network_quality"`

	DisplayName *string `json:"display_name,omitempty"`
	Username    *string `json:"username,omitempty"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
	GuestID     *string `json:"guest_id,omitempty"`
	IsGuest     bool    `json:"is_guest"`
	Email       *string `json:"email,omitempty"`
	IPAddress   *string `json:"ip_address,omitempty"`
	UserAgent   *string `json:"user_agent,omitempty"`
	Country     *string `json:"country,omitempty"`

	Browser        *string `json:"browser,omitempty"`
	BrowserVersion *string `json:"browser_version,omitempty"`
	OS             *string `json:"os,omitempty"`
	DeviceType     *string `json:"device_type,omitempty"`
	Platform       *string `json:"platform,omitempty"`
	NetworkType    *string `json:"network_type,omitempty"`
	SDKVersion     *string `json:"sdk_version,omitempty"`
	AppVersion     *string `json:"app_version,omitempty"`

	// Client media state
	CameraEnabled     bool `json:"camera_enabled"`
	MicrophoneEnabled bool `json:"microphone_enabled"`
	ScreenShareActive bool `json:"screen_share_active"`
	HadCamera         bool `json:"had_camera"`
	HadMicrophone     bool `json:"had_microphone"`
	HadScreen         bool `json:"had_screen"`

	// Speaking
	IsSpeaking    bool       `json:"is_speaking"`
	AudioLevel    *float64   `json:"audio_level,omitempty"`
	LastSpokeAt   *time.Time `json:"last_spoke_at,omitempty"`
	TotalSpokeSec int        `json:"total_spoke_sec"`

	// Server policy
	ParticipantState     model.ParticipantState `json:"participant_state"`
	ClassroomRole        model.ClassroomRole    `json:"classroom_role"`
	VoiceRole            *model.VoiceRole       `json:"voice_role,omitempty"`
	IsHost               bool                   `json:"is_host"`
	CameraPermission     bool                   `json:"camera_permission"`
	MicrophonePermission bool                   `json:"microphone_permission"`
	ScreenPermission     bool                   `json:"screen_permission"`
	PublishPermission    bool                   `json:"publish_permission"`
	CanUnmute            bool                   `json:"can_unmute"`
	IsMuted              bool                   `json:"is_muted"`
	ForceMuted           bool                   `json:"force_muted"`
	VideoHidden          bool                   `json:"video_hidden"`
	IsPinned             bool                   `json:"is_pinned"`
	IsSpotlighted        bool                   `json:"is_spotlighted"`
	HandRaisedAt         *time.Time             `json:"hand_raised_at,omitempty"`
	RequestType          *string                `json:"request_type,omitempty"`
	RequestReason        *string                `json:"request_reason,omitempty"`
	StageRequestedAt     *time.Time             `json:"stage_requested_at,omitempty"`
	InvitedAt            *time.Time             `json:"invited_at,omitempty"`
	StageExpiresAt       *time.Time             `json:"stage_expires_at,omitempty"`

	// Telemetry
	BitrateKbps     *int     `json:"bitrate_kbps,omitempty"`
	PacketLossPct   *float64 `json:"packet_loss_pct,omitempty"`
	RttMs           *int     `json:"rtt_ms,omitempty"`
	JitterMs        *float64 `json:"jitter_ms,omitempty"`
	ConnectionScore *int     `json:"connection_score,omitempty"`
	ICEState        *string  `json:"ice_state,omitempty"`
	DTLSState       *string  `json:"dtls_state,omitempty"`

	DisconnectReason *string    `json:"disconnect_reason,omitempty"`
	ReconnectCount   int        `json:"reconnect_count"`
	JoinedAt         time.Time  `json:"joined_at"`
	LeftAt           *time.Time `json:"left_at,omitempty"`
	LastSeenAt       *time.Time `json:"last_seen_at,omitempty"`
	DurationSec      int        `json:"duration_sec"`
}

// ToParticipant maps a participant. hostID is the session's host participant
// (to fill is_host); private includes ip/user-agent/email (Admin only).
func ToParticipant(p *model.LiveParticipant, hostID *uuid.UUID, private bool) ParticipantResponse {
	out := ParticipantResponse{
		ID: p.ID, SessionID: p.SessionID, UserID: p.UserID, Status: p.Status, Role: p.Role,
		IsPublisher: p.IsPublisher, ConnectionState: p.ConnectionState, NetworkQuality: p.NetworkQuality,
		DisplayName: p.DisplayName, Username: p.Username, AvatarURL: p.AvatarURL, GuestID: p.GuestID,
		IsGuest: p.IsGuest, Country: p.Country,
		Browser: p.Browser, BrowserVersion: p.BrowserVersion, OS: p.OS, DeviceType: p.DeviceType,
		Platform: p.Platform, NetworkType: p.NetworkType, SDKVersion: p.SDKVersion, AppVersion: p.AppVersion,
		CameraEnabled: p.CameraEnabled, MicrophoneEnabled: p.MicrophoneEnabled, ScreenShareActive: p.ScreenShareActive,
		HadCamera: p.HadCamera, HadMicrophone: p.HadMicrophone, HadScreen: p.HadScreen,
		IsSpeaking: p.IsSpeaking, AudioLevel: p.AudioLevel, LastSpokeAt: p.LastSpokeAt, TotalSpokeSec: p.TotalSpokeSec,
		ParticipantState: p.ParticipantState, ClassroomRole: p.ClassroomRole, VoiceRole: p.VoiceRole,
		IsHost:           hostID != nil && *hostID == p.ID,
		CameraPermission: p.CameraPermission, MicrophonePermission: p.MicrophonePermission,
		ScreenPermission: p.ScreenPermission, PublishPermission: p.PublishPermission,
		CanUnmute: p.CanUnmute, IsMuted: p.IsMuted, ForceMuted: p.ForceMuted, VideoHidden: p.VideoHidden,
		IsPinned: p.IsPinned, IsSpotlighted: p.IsSpotlighted, HandRaisedAt: p.HandRaisedAt,
		RequestType: p.RequestType, RequestReason: p.RequestReason, StageRequestedAt: p.StageRequestedAt,
		InvitedAt: p.InvitedAt, StageExpiresAt: p.StageExpiresAt,
		BitrateKbps: p.BitrateKbps, PacketLossPct: p.PacketLossPct, RttMs: p.RttMs, JitterMs: p.JitterMs,
		ConnectionScore: p.ConnectionScore, ICEState: p.ICEState, DTLSState: p.DTLSState,
		DisconnectReason: p.DisconnectReason, ReconnectCount: p.ReconnectCount,
		JoinedAt: p.JoinedAt, LeftAt: p.LeftAt, LastSeenAt: p.LastSeenAt, DurationSec: p.DurationSec,
	}
	if private {
		out.Email, out.IPAddress, out.UserAgent = p.Email, p.IPAddress, p.UserAgent
	}
	return out
}

// ListResponse is the paginated list envelope used by every list endpoint.
type ListResponse struct {
	Items   interface{} `json:"items"`
	Total   int64       `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
	HasMore bool        `json:"has_more"`
}

// JoinResponse is returned by POST /sessions/:id/join.
type JoinResponse struct {
	Participant      ParticipantResponse `json:"participant"`
	ParticipantToken string              `json:"participant_token"`
	ExpiresAt        time.Time           `json:"participant_token_expires_at"`
	Admission        string              `json:"admission"` // admitted | waiting
	WaitingEntry     *WaitingEntry       `json:"waiting_entry,omitempty"`
	BreakoutRoomID   *uuid.UUID          `json:"breakout_room_id,omitempty"`
	ICEServers       interface{}         `json:"ice_servers"`
	MediaConstraints interface{}         `json:"media_constraints"`
	SignalURL        string              `json:"signal_path"`
}

// Track is a persisted media track.
type Track struct {
	model.LiveTrack
}

// WaitingEntry is a waiting-room entry.
type WaitingEntry struct {
	ID            uuid.UUID               `json:"id"`
	SessionID     uuid.UUID               `json:"session_id"`
	ParticipantID uuid.UUID               `json:"participant_id"`
	Status        model.WaitingRoomStatus `json:"status"`
	Position      int                     `json:"position"`
	ReviewedAt    *time.Time              `json:"reviewed_at,omitempty"`
	BanReason     *string                 `json:"ban_reason,omitempty"`
	BanExpiresAt  *time.Time              `json:"ban_expires_at,omitempty"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
	Participant   *ParticipantResponse    `json:"participant,omitempty"`
}

// ToWaitingEntry maps a waiting entry.
func ToWaitingEntry(e *model.WaitingRoomEntry) WaitingEntry {
	return WaitingEntry{ID: e.ID, SessionID: e.SessionID, ParticipantID: e.ParticipantID, Status: e.Status,
		Position: e.Position, ReviewedAt: e.ReviewedAt, BanReason: e.BanReason, BanExpiresAt: e.BanExpiresAt,
		CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt}
}

// BreakoutRoom is a breakout room with its current members.
type BreakoutRoom struct {
	model.BreakoutRoom
	ParticipantIDs []uuid.UUID `json:"participant_ids"`
}

// SpeakerQueue is the ordered active speaker queue.
type SpeakerQueue struct {
	SessionID uuid.UUID                 `json:"session_id"`
	Entries   []model.SpeakerQueueEntry `json:"entries"`
	Total     int                       `json:"total"`
}

// CapabilitiesResponse describes what this SFU instance supports.
// Clients use this to decide what features they can enable and which codecs
// to prioritize in SDP offers.
// Returned by GET /v1/media/capabilities (F04).
type CapabilitiesResponse struct {
	// SFUMode is always "forwarding" (no transcoding in this release).
	SFUMode string `json:"sfu_mode"`

	// AudioCodecs lists the MIME types the SFU will accept for audio (from
	// Pion's default codec set).
	AudioCodecs []string `json:"audio_codecs"`

	// VideoCodecs lists the MIME types the SFU will accept for video.
	VideoCodecs []string `json:"video_codecs"`

	// Extensions are negotiated RTP header extension URIs.
	Extensions []string `json:"extensions"`

	// Features enumerates the optional capabilities this deployment has enabled.
	Features CapabilityFeatures `json:"features"`

	// Limits are the project-scoped maximums in effect.
	Limits CapabilityLimits `json:"limits"`
}

// CapabilityFeatures lists binary feature flags.
type CapabilityFeatures struct {
	// TURN is true when the project has a TURN server configured (static or expiring).
	TURN bool `json:"turn"`
	// ExpiringTURNCredentials is true when HMAC-SHA1 short-lived credentials are in use.
	ExpiringTURNCredentials bool `json:"expiring_turn_credentials"`
	// WaitingRoom is true when the project allows waiting-room admission.
	WaitingRoom bool `json:"waiting_room"`
	// BreakoutRooms is true when breakout room moves are supported.
	BreakoutRooms bool `json:"breakout_rooms"`
	// SpeakerQueue is true when the speaker queue is enabled.
	SpeakerQueue bool `json:"speaker_queue"`
	// E2EE is false in all current deployments (DTLS-SRTP terminates at SFU).
	E2EE bool `json:"e2ee"`
	// ReceiverStats is true when per-subscriber forwarding counters are available.
	ReceiverStats bool `json:"receiver_stats"`
}

// CapabilityLimits describes project-scoped resource ceilings in effect.
type CapabilityLimits struct {
	MaxSessions               int `json:"max_sessions"`
	MaxPublishersPerSession   int `json:"max_publishers_per_session"`
	MaxParticipantsPerSession int `json:"max_participants_per_session"`
	MaxSessionDurationSec     int `json:"max_session_duration_sec"`
}

// SettingsResponse is the public read projection of MediaSettings.
// TURN credentials (TURNUsername, TURNCredential) are intentionally excluded;
// they are server-side relay secrets and must never appear in read responses.
// turn_configured signals whether TURN is enabled with credentials on file.
type SettingsResponse struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`

	Enabled bool `json:"enabled"`

	MaxSessions               int `json:"max_sessions"`
	MaxPublishersPerSession   int `json:"max_publishers_per_session"`
	MaxParticipantsPerSession int `json:"max_participants_per_session"`
	MaxSessionDurationSec     int `json:"max_session_duration_sec"`
	ConnectionTimeoutSec      int `json:"connection_timeout_sec"`

	VoiceRoomsEnabled bool `json:"voice_rooms_enabled"`
	WebRTCEnabled     bool `json:"webrtc_enabled"`

	STUNURLs             []string `json:"stun_urls"`
	TURNEnabled          bool     `json:"turn_enabled"`
	TURNUrl              *string  `json:"turn_url,omitempty"`
	TURNConfigured       bool     `json:"turn_configured"`        // true when static credentials are on file
	TURNSecretConfigured bool     `json:"turn_secret_configured"` // true when HMAC expiring-credential secret is on file

	MaxVideoBitrateKbps int    `json:"max_video_bitrate_kbps"`
	MaxAudioBitrateKbps int    `json:"max_audio_bitrate_kbps"`
	DefaultResolution   string `json:"default_resolution"`
	DefaultFPS          int    `json:"default_fps"`
	NoiseSuppression    bool   `json:"noise_suppression"`
	EchoCancellation    bool   `json:"echo_cancellation"`

	WaitingRoomDefault bool `json:"waiting_room_default"`
	ScreenShareDefault bool `json:"screen_share_default"`

	ModerationEnabled bool `json:"moderation_enabled"`
	AnalyticsEnabled  bool `json:"analytics_enabled"`
	AuditEnabled      bool `json:"audit_enabled"`
	E2EEEnabled       bool `json:"e2ee_enabled"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToSettingsResponse builds the safe public projection. It never includes
// TURNUsername or TURNCredential.
func ToSettingsResponse(st *model.MediaSettings) SettingsResponse {
	r := SettingsResponse{
		ID: st.ID, ProjectID: st.ProjectID, Enabled: st.Enabled,
		MaxSessions: st.MaxSessions, MaxPublishersPerSession: st.MaxPublishersPerSession,
		MaxParticipantsPerSession: st.MaxParticipantsPerSession,
		MaxSessionDurationSec:     st.MaxSessionDurationSec, ConnectionTimeoutSec: st.ConnectionTimeoutSec,
		VoiceRoomsEnabled: st.VoiceRoomsEnabled, WebRTCEnabled: st.WebRTCEnabled,
		STUNURLs: st.STUNURLs, TURNEnabled: st.TURNEnabled, TURNUrl: st.TURNUrl,
		TURNConfigured:       st.TURNEnabled && st.TURNUrl != nil && st.TURNUsername != nil && st.TURNCredential != nil,
		TURNSecretConfigured: st.TURNEnabled && st.TURNUrl != nil && st.TURNSecret != nil && *st.TURNSecret != "",
		MaxVideoBitrateKbps:  st.MaxVideoBitrateKbps, MaxAudioBitrateKbps: st.MaxAudioBitrateKbps,
		DefaultResolution: st.DefaultResolution, DefaultFPS: st.DefaultFPS,
		NoiseSuppression: st.NoiseSuppression, EchoCancellation: st.EchoCancellation,
		WaitingRoomDefault: st.WaitingRoomDefault, ScreenShareDefault: st.ScreenShareDefault,
		ModerationEnabled: st.ModerationEnabled, AnalyticsEnabled: st.AnalyticsEnabled,
		AuditEnabled: st.AuditEnabled, E2EEEnabled: st.E2EEEnabled,
		CreatedAt: st.CreatedAt, UpdatedAt: st.UpdatedAt,
	}
	return r
}

// E2EEKeyResponse is the public projection of an E2EE key announcement.
type E2EEKeyResponse struct {
	Membership    string `json:"membership,omitempty"`
	ID            string `json:"id"`
	SessionID     string `json:"session_id"`
	ParticipantID string `json:"participant_id"`
	Epoch         int    `json:"epoch"`
	PublicKey     string `json:"public_key"`
	Algorithm     string `json:"algorithm"`
	CreatedAt     string `json:"created_at"`
}

// ToE2EEKeyResponse maps a model.E2EEKey to the wire shape.
func ToE2EEKeyResponse(k *model.E2EEKey) E2EEKeyResponse {
	return E2EEKeyResponse{
		ID:            k.ID.String(),
		SessionID:     k.SessionID.String(),
		ParticipantID: k.ParticipantID.String(),
		Epoch:         k.Epoch,
		PublicKey:     k.PublicKey,
		Algorithm:     k.Algorithm,
		CreatedAt:     k.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// Overview is the live dashboard summary.
type Overview struct {
	ActiveSessions             int                    `json:"active_sessions"`
	ActivePublishers           int                    `json:"active_publishers"`
	ActiveSubscribers          int                    `json:"active_subscribers"`
	LiveSessions               int                    `json:"live_sessions"`
	TodaySessions              int64                  `json:"today_sessions"`
	TodayPublishers            int64                  `json:"today_publishers"`
	TodayParticipants          int64                  `json:"today_participants"`
	TodayDurationSec           int64                  `json:"today_duration_sec"`
	TodayBandwidthBytes        int64                  `json:"today_bandwidth_bytes"`
	TodayDroppedPackets        int64                  `json:"today_dropped_packets"`
	PeakConcurrentParticipants int                    `json:"peak_concurrent_participants"`
	PeakConcurrentPublishers   int                    `json:"peak_concurrent_publishers"`
	MediaEnabled               bool                   `json:"media_enabled"`
	MinutesUsedThisMonth       int64                  `json:"minutes_used_this_month"`
	MaxMinutesPerMonth         int64                  `json:"max_minutes_per_month"`
	BudgetExhausted            bool                   `json:"budget_exhausted"`
	PermissionStats            *model.PermissionStats `json:"permission_stats,omitempty"`
	UpdatedAt                  time.Time              `json:"updated_at"`
}
