package model

import (
	"time"

	"github.com/google/uuid"
)

// ParticipantState is a participant's position on the stage (Permission
// Engine). Distinct from ParticipantStatus, which is session membership.
//
//	viewer ─► requested ─► (approve) ─► publisher ─► presenter
//	viewer ─► invited ─► (accept) ─► publisher
//	publisher ─► (demote / remove) ─► viewer
type ParticipantState string

const (
	ParticipantStateViewer    ParticipantState = "viewer"
	ParticipantStateWaiting   ParticipantState = "waiting"
	ParticipantStateRequested ParticipantState = "requested"
	ParticipantStateInvited   ParticipantState = "invited"
	ParticipantStateAccepted  ParticipantState = "accepted"
	ParticipantStateStage     ParticipantState = "stage"
	ParticipantStatePublisher ParticipantState = "publisher"
	ParticipantStatePresenter ParticipantState = "presenter"
	ParticipantStateMuted     ParticipantState = "muted"
	ParticipantStateRemoved   ParticipantState = "removed"
	ParticipantStateKicked    ParticipantState = "kicked"
)

// RequestType is the resource of a permission request.
type RequestType string

const (
	RequestTypeCamera     RequestType = "camera"
	RequestTypeMicrophone RequestType = "microphone"
	RequestTypeScreen     RequestType = "screen"
	RequestTypeStage      RequestType = "stage"
	RequestTypeSpeaking   RequestType = "speaking"
)

// Valid reports whether t is a known request type.
func (t RequestType) Valid() bool {
	switch t {
	case RequestTypeCamera, RequestTypeMicrophone, RequestTypeScreen, RequestTypeStage, RequestTypeSpeaking:
		return true
	}
	return false
}

// RequestStatus is the lifecycle state of a permission request.
type RequestStatus string

const (
	RequestStatusPending   RequestStatus = "pending"
	RequestStatusApproved  RequestStatus = "approved"
	RequestStatusDenied    RequestStatus = "denied"
	RequestStatusCancelled RequestStatus = "cancelled"
	RequestStatusExpired   RequestStatus = "expired"
)

// ParticipantRole is the role a participant last connected with. A client
// may hold a publisher and a subscriber signaling connection at the same
// time; `is_publisher` reflects whether a publisher connection is live.
type ParticipantRole string

const (
	ParticipantRolePublisher  ParticipantRole = "publisher"
	ParticipantRoleSubscriber ParticipantRole = "subscriber"
	ParticipantRoleModerator  ParticipantRole = "moderator"
)

// VoiceRole is the speaking role within a voice room (voice_room = true).
type VoiceRole string

const (
	VoiceRoleHost      VoiceRole = "host"
	VoiceRoleModerator VoiceRole = "moderator"
	VoiceRoleSpeaker   VoiceRole = "speaker"
	VoiceRoleListener  VoiceRole = "listener"
)

// ParticipantStatus is session membership.
//
//	waiting ─► ready ─► joined ⇄ left
//	   │          └─────► kicked | banned (terminal for this session)
//	   └─► left (rejected)
//
// `ready` = admitted, no live signaling connection; `joined` = at least one
// live signaling connection.
type ParticipantStatus string

const (
	ParticipantStatusWaiting ParticipantStatus = "waiting"
	ParticipantStatusReady   ParticipantStatus = "ready"
	ParticipantStatusJoined  ParticipantStatus = "joined"
	ParticipantStatusLeft    ParticipantStatus = "left"
	ParticipantStatusKicked  ParticipantStatus = "kicked"
	ParticipantStatusBanned  ParticipantStatus = "banned"
)

// IsRemoved reports whether the participant has been removed from the
// session by a moderator (kicked or banned). Removed participants can never
// rejoin the same session and hold no privileges.
func (s ParticipantStatus) IsRemoved() bool {
	return s == ParticipantStatusKicked || s == ParticipantStatusBanned
}

// ClassroomRole is the role a participant holds in a session. The privileged
// subset (owner, teacher, co_host, assistant_teacher, moderator) carries
// moderation authority — see service/policy.go for the rank hierarchy.
type ClassroomRole string

const (
	ClassroomRoleViewer           ClassroomRole = "viewer"
	ClassroomRoleAudience         ClassroomRole = "audience"
	ClassroomRoleSpeaker          ClassroomRole = "speaker"
	ClassroomRolePresenter        ClassroomRole = "presenter"
	ClassroomRoleModerator        ClassroomRole = "moderator"
	ClassroomRoleCoHost           ClassroomRole = "co_host"
	ClassroomRoleAssistantTeacher ClassroomRole = "assistant_teacher"
	ClassroomRoleTeacher          ClassroomRole = "teacher"
	ClassroomRoleOwner            ClassroomRole = "owner"
	ClassroomRoleGuest            ClassroomRole = "guest"
	ClassroomRoleExternalGuest    ClassroomRole = "external_guest"
)

// Valid reports whether r is a known role.
func (r ClassroomRole) Valid() bool {
	switch r {
	case ClassroomRoleViewer, ClassroomRoleAudience, ClassroomRoleSpeaker, ClassroomRolePresenter,
		ClassroomRoleModerator, ClassroomRoleCoHost, ClassroomRoleAssistantTeacher, ClassroomRoleTeacher,
		ClassroomRoleOwner, ClassroomRoleGuest, ClassroomRoleExternalGuest:
		return true
	}
	return false
}

// LiveParticipant is one participant (one person) in one session. A user
// has at most one row per session (unique index, migration 014); guests are
// identified across reconnects by their participant token.
type LiveParticipant struct {
	ID        uuid.UUID         `json:"id"`
	SessionID uuid.UUID         `json:"session_id"`
	ProjectID uuid.UUID         `json:"project_id"`
	UserID    *uuid.UUID        `json:"user_id,omitempty"`
	Role      ParticipantRole   `json:"role"`
	Status    ParticipantStatus `json:"status"`

	IsPublisher     bool   `json:"is_publisher"`
	ConnectionState string `json:"connection_state"`
	NetworkQuality  string `json:"network_quality"`

	// Identity. For an authenticated participant only UserID is persisted;
	// DisplayName/Email/Username/AvatarURL are resolved from Auth at read time
	// (service/identity_repository.go). For guests DisplayName is persisted.
	DisplayName *string `json:"display_name,omitempty"`
	GuestID     *string `json:"guest_id,omitempty"`
	IPAddress   *string `json:"ip_address,omitempty"`
	UserAgent   *string `json:"user_agent,omitempty"`
	Email       *string `json:"email,omitempty"`
	IsGuest     bool    `json:"is_guest"`
	Country     *string `json:"country,omitempty"`
	Username    *string `json:"username,omitempty"`   // transient (Auth)
	AvatarURL   *string `json:"avatar_url,omitempty"` // transient (Auth)

	// Client environment
	Browser        *string `json:"browser,omitempty"`
	BrowserVersion *string `json:"browser_version,omitempty"`
	OS             *string `json:"os,omitempty"`
	DeviceType     *string `json:"device_type,omitempty"`
	Platform       *string `json:"platform,omitempty"`
	NetworkType    *string `json:"network_type,omitempty"`
	SDKVersion     *string `json:"sdk_version,omitempty"`
	AppVersion     *string `json:"app_version,omitempty"`

	// WebRTC state (client-reported telemetry)
	ICEState  *string `json:"ice_state,omitempty"`
	DTLSState *string `json:"dtls_state,omitempty"`

	// Sticky media history (true once the source was ever active)
	HadCamera     bool `json:"had_camera"`
	HadMicrophone bool `json:"had_microphone"`
	HadScreen     bool `json:"had_screen"`
	WasMuted      bool `json:"was_muted"`

	// Telemetry
	BitrateKbps     *int     `json:"bitrate_kbps,omitempty"`
	PacketLossPct   *float64 `json:"packet_loss_pct,omitempty"`
	RttMs           *int     `json:"rtt_ms,omitempty"`
	JitterMs        *float64 `json:"jitter_ms,omitempty"`
	ConnectionScore *int     `json:"connection_score,omitempty"`

	DisconnectReason *string `json:"disconnect_reason,omitempty"`
	ReconnectCount   int     `json:"reconnect_count"`

	// Voice / speaking state. IsSpeaking/AudioLevel/LastSpokeAt/TotalSpokeSec
	// are derived by the SFU from the RFC 6464 audio-level RTP extension.
	VoiceRole     *VoiceRole `json:"voice_role,omitempty"`
	IsMuted       bool       `json:"is_muted"`
	IsSpeaking    bool       `json:"is_speaking"`
	AudioLevel    *float64   `json:"audio_level,omitempty"`
	LastSpokeAt   *time.Time `json:"last_spoke_at,omitempty"`
	HandRaisedAt  *time.Time `json:"hand_raised_at,omitempty"`
	TotalSpokeSec int        `json:"total_spoke_sec"`

	// Client media state (reported by the participant / observed by the SFU)
	CameraEnabled     bool `json:"camera_enabled"`
	MicrophoneEnabled bool `json:"microphone_enabled"`
	ScreenShareActive bool `json:"screen_share_active"`

	// Moderation layout state
	VideoHidden    bool       `json:"video_hidden"`
	IsPinned       bool       `json:"is_pinned"`
	IsSpotlighted  bool       `json:"is_spotlighted"`
	LastActivityAt *time.Time `json:"last_activity_at,omitempty"`

	// Server media policy (Permission Engine)
	ParticipantState     ParticipantState `json:"participant_state"`
	CameraPermission     bool             `json:"camera_permission"`
	MicrophonePermission bool             `json:"microphone_permission"`
	ScreenPermission     bool             `json:"screen_permission"`
	PublishPermission    bool             `json:"publish_permission"`
	CanUnmute            bool             `json:"can_unmute"`
	ForceMuted           bool             `json:"force_muted"`
	ClassroomRole        ClassroomRole    `json:"classroom_role"`

	StageRequestedAt     *time.Time `json:"stage_requested_at,omitempty"`
	StagePromotedAt      *time.Time `json:"stage_promoted_at,omitempty"`
	StageDemotedAt       *time.Time `json:"stage_demoted_at,omitempty"`
	StageExpiresAt       *time.Time `json:"stage_expires_at,omitempty"`
	ScreenRequestedAt    *time.Time `json:"screen_requested_at,omitempty"`
	ScreenStartedAt      *time.Time `json:"screen_started_at,omitempty"`
	ApprovedBy           *uuid.UUID `json:"approved_by,omitempty"`
	LastPermissionChange *time.Time `json:"last_permission_change,omitempty"`
	InvitedAt            *time.Time `json:"invited_at,omitempty"`
	AcceptedAt           *time.Time `json:"accepted_at,omitempty"`
	PermissionUpdatedBy  *uuid.UUID `json:"permission_updated_by,omitempty"`
	RequestReason        *string    `json:"request_reason,omitempty"`
	RequestType          *string    `json:"request_type,omitempty"`
	CameraRequestedAt    *time.Time `json:"camera_requested_at,omitempty"`
	MicRequestedAt       *time.Time `json:"mic_requested_at,omitempty"`

	JoinedAt    time.Time  `json:"joined_at"`
	LeftAt      *time.Time `json:"left_at,omitempty"`
	LastSeenAt  *time.Time `json:"last_seen_at,omitempty"`
	DurationSec int        `json:"duration_sec"`

	// F05 opt-in succession: set while this participant holds an unanswered host offer.
	SuccessionOffered bool `db:"succession_offered" json:"succession_offered,omitempty"`
}
