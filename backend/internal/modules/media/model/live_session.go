package model

import (
	"time"

	"github.com/google/uuid"
)

// SessionStatus represents the lifecycle state of a live session.
type SessionStatus string

const (
	SessionStatusScheduled SessionStatus = "scheduled"
	SessionStatusWaiting   SessionStatus = "waiting"
	SessionStatusLive      SessionStatus = "live"
	SessionStatusEnded     SessionStatus = "ended"
	SessionStatusCancelled SessionStatus = "cancelled"
	// SessionStatusArchived (v0.2.9) is a post-terminal presentation state: the
	// session ran, ended, and has since been archived. The row is retained for
	// reporting but excluded from active listings. Distinct from the
	// destructive purge (hard DELETE) — archiving loses nothing.
	SessionStatusArchived SessionStatus = "archived"
)

// EndedReason records WHY a session reached a terminal state (v0.2.9).
// Nil/empty for a session that is still running.
type EndedReason string

const (
	// EndedReasonHostEnded — a host explicitly ended the session.
	EndedReasonHostEnded EndedReason = "host_ended"
	// EndedReasonRoomEmpty — the last participant left and auto-cleanup ran.
	EndedReasonRoomEmpty EndedReason = "room_empty"
	// EndedReasonHostLeaveTimeout — the host left and did not return before
	// host_leave_timeout_sec elapsed.
	EndedReasonHostLeaveTimeout EndedReason = "host_leave_timeout"
	// EndedReasonAdminForceEnd — ended from the admin dashboard.
	EndedReasonAdminForceEnd EndedReason = "admin_force_end"
	// EndedReasonSystemShutdown — ended by graceful shutdown.
	EndedReasonSystemShutdown EndedReason = "system_shutdown"
	// EndedReasonCancelled — deleted before it ever started (pairs with
	// SessionStatusCancelled).
	EndedReasonCancelled EndedReason = "cancelled"
)

// IsTerminal reports whether no further media activity is possible.
func (s SessionStatus) IsTerminal() bool {
	return s == SessionStatusEnded || s == SessionStatusCancelled || s == SessionStatusArchived
}

// AcceptsConnections reports whether the signaling endpoint may upgrade a
// WebSocket for a session in this state. This is the single definition the
// signaling gate uses — statuses are never compared ad hoc.
func (s SessionStatus) AcceptsConnections() bool {
	return s == SessionStatusLive || s == SessionStatusWaiting
}

// allowedTransitions is the authoritative session state machine (v0.2.9).
//
//	scheduled ──► waiting ──► live ──► ended ──► archived
//	     │            │         │
//	     └────────────┴─────────┴──► cancelled   (before it ran)
//
// Terminal states have no outgoing edges except ended ──► archived. A session
// can never be resurrected: reviving a class means creating a new session,
// which keeps every historical row immutable and auditable.
var allowedTransitions = map[SessionStatus][]SessionStatus{
	SessionStatusScheduled: {SessionStatusWaiting, SessionStatusLive, SessionStatusCancelled},
	SessionStatusWaiting:   {SessionStatusLive, SessionStatusEnded, SessionStatusCancelled},
	SessionStatusLive:      {SessionStatusEnded},
	SessionStatusEnded:     {SessionStatusArchived},
	SessionStatusCancelled: {SessionStatusArchived},
	SessionStatusArchived:  {},
}

// CanTransitionTo reports whether from ──► to is a legal transition.
// A no-op transition (from == to) is always allowed so that repeating an
// operation is idempotent rather than an error — ending an already-ended
// session must not 409 a client that simply retried.
func (s SessionStatus) CanTransitionTo(to SessionStatus) bool {
	if s == to {
		return true
	}
	for _, allowed := range allowedTransitions[s] {
		if allowed == to {
			return true
		}
	}
	return false
}

// SessionType identifies what media the session transports.
type SessionType string

const (
	SessionTypeVideo  SessionType = "video"
	SessionTypeAudio  SessionType = "audio"
	SessionTypeScreen SessionType = "screen"
)

// SessionVisibility controls who can join.
type SessionVisibility string

const (
	SessionVisibilityPublic            SessionVisibility = "public"
	SessionVisibilityPrivate           SessionVisibility = "private"
	SessionVisibilityPasswordProtected SessionVisibility = "password_protected"
	SessionVisibilityInviteOnly        SessionVisibility = "invite_only"
)

// Valid reports whether v is a known visibility.
func (v SessionVisibility) Valid() bool {
	switch v {
	case SessionVisibilityPublic, SessionVisibilityPrivate, SessionVisibilityPasswordProtected, SessionVisibilityInviteOnly:
		return true
	}
	return false
}

// VoiceRoomType controls the default speaking permissions for a voice room.
type VoiceRoomType string

const (
	// VoiceRoomTypeOpen — all participants can speak freely (default).
	VoiceRoomTypeOpen VoiceRoomType = "open"
	// VoiceRoomTypeStage — only promoted speakers and host can speak.
	VoiceRoomTypeStage VoiceRoomType = "stage"
	// VoiceRoomTypeModerated — participants must raise their hand; moderator approves.
	VoiceRoomTypeModerated VoiceRoomType = "moderated"
)

// Valid reports whether t is a known voice room type.
func (t VoiceRoomType) Valid() bool {
	return t == VoiceRoomTypeOpen || t == VoiceRoomTypeStage || t == VoiceRoomTypeModerated
}

// SessionMode is the interaction model of a session.
type SessionMode string

const (
	SessionModeConference SessionMode = "conference"
	SessionModeClassroom  SessionMode = "classroom"
	SessionModeWebinar    SessionMode = "webinar"
	SessionModeVoice      SessionMode = "voice"
	SessionModeCall       SessionMode = "call"
)

// Valid reports whether m is a known mode.
func (m SessionMode) Valid() bool {
	switch m {
	case SessionModeConference, SessionModeClassroom, SessionModeWebinar, SessionModeVoice, SessionModeCall:
		return true
	}
	return false
}

// EndedReasonMaxDuration — the project's max_session_duration_sec elapsed.
const EndedReasonMaxDuration EndedReason = "max_duration"

// EndedReasonExpired — the session's expires_at passed.
const EndedReasonExpired EndedReason = "expired"

// LiveSession is a single SDK-first live media session.
// Publishers push tracks; Subscribers consume tracks.
// Voice rooms are audio-only sessions (VoiceRoom = true).
type LiveSession struct {
	ID           uuid.UUID         `db:"id"           json:"id"`
	ProjectID    uuid.UUID         `db:"project_id"   json:"project_id"`
	Title        string            `db:"title"        json:"title"`
	Description  *string           `db:"description"  json:"description,omitempty"`
	Type         SessionType       `db:"type"         json:"type"`
	Status       SessionStatus     `db:"status"       json:"status"`
	Visibility   SessionVisibility `db:"visibility"   json:"visibility"`
	PasswordHash *string           `db:"password_hash" json:"-"` // never serialised

	// Session kind
	VoiceRoom bool `db:"voice_room" json:"voice_room"`

	// Voice room configuration — only meaningful when VoiceRoom = true
	RoomType              VoiceRoomType `db:"room_type"                json:"room_type"`
	AllowListenersToSpeak bool          `db:"allow_listeners_to_speak" json:"allow_listeners_to_speak"`
	RequireHandRaise      bool          `db:"require_hand_raise"       json:"require_hand_raise"`
	HostParticipantID     *uuid.UUID    `db:"host_participant_id"      json:"host_participant_id,omitempty"`

	// Publisher / Participant capacity
	MaxPublishers   int `db:"max_publishers"   json:"max_publishers"`
	MaxParticipants int `db:"max_participants" json:"max_participants"`

	// Access control
	WaitingRoom        bool `db:"waiting_room"         json:"waiting_room"`
	RoomLocked         bool `db:"room_locked"          json:"room_locked"`
	ScreenShareEnabled bool `db:"screen_share_enabled" json:"screen_share_enabled"`

	// Enterprise collaboration
	JoinToken    *string `db:"join_token"    json:"join_token,omitempty"` // public join URL token
	GuestAllowed bool    `db:"guest_allowed" json:"guest_allowed"`        // false = auth required

	// Metadata
	Metadata []byte `db:"metadata" json:"metadata"`

	// Scheduling
	ScheduledAt *time.Time `db:"scheduled_at" json:"scheduled_at,omitempty"`
	StartedAt   *time.Time `db:"started_at"   json:"started_at,omitempty"`
	EndedAt     *time.Time `db:"ended_at"     json:"ended_at,omitempty"`
	ExpiresAt   *time.Time `db:"expires_at"   json:"expires_at,omitempty"`

	// ── Lifecycle (v0.2.9, migration 011) ────────────────────────────────────
	// EndedReason records why the session reached a terminal state. Nil while
	// running; set exactly once on transition to ended/cancelled.
	EndedReason *EndedReason `db:"ended_reason" json:"ended_reason,omitempty"`
	// ArchivedAt is set when an ended session is archived.
	ArchivedAt *time.Time `db:"archived_at" json:"archived_at,omitempty"`
	// HostLeftAt is set when the last host disconnects from a live session and
	// cleared the moment a host returns. Persisted (not an in-memory timer) so
	// the deadline survives a backend restart.
	HostLeftAt *time.Time `db:"host_left_at" json:"host_left_at,omitempty"`
	// HostLeaveTimeoutSec is the grace period before a hostless live session is
	// ended automatically. 0 disables the timeout for this session.
	HostLeaveTimeoutSec int `db:"host_leave_timeout_sec" json:"host_leave_timeout_sec"`
	// LastActivityAt is refreshed on start/join/leave.
	LastActivityAt *time.Time `db:"last_activity_at" json:"last_activity_at,omitempty"`

	// Aggregate counters (maintained by the service layer)
	PeakPublishers    int `db:"peak_publishers"    json:"peak_publishers"`
	PeakParticipants  int `db:"peak_participants"  json:"peak_participants"`
	TotalParticipants int `db:"total_participants" json:"total_participants"`
	DurationSec       int `db:"duration_sec"       json:"duration_sec"`

	// SessionMode is the interaction model — conference | classroom | webinar
	// | voice. It drives the publish policy (see service/policy.go).
	SessionMode SessionMode `db:"session_mode" json:"session_mode"`
	// AttendanceEnabled controls whether join/leave attendance is recorded.
	AttendanceEnabled bool `db:"attendance_enabled" json:"attendance_enabled"`
	// AllowSelfUnmute: when false a participant muted by a host cannot
	// unmute themselves (only a host can).
	AllowSelfUnmute bool `db:"allow_self_unmute" json:"allow_self_unmute"`
	// Topic: optional session topic / agenda.
	Topic *string `db:"topic" json:"topic,omitempty"`

	// CapabilitySnapshot is an immutable JSON snapshot of the project's
	// capability profile recorded at session-creation time (F04). Once set
	// it is never updated — the session's codec, limit and feature set is
	// fixed to what was in effect when the session was created.
	CapabilitySnapshot []byte `db:"capability_snapshot" json:"capability_snapshot,omitempty"`

	// OptInSuccession (F05): when true, a succession offer is sent to the
	// most eligible active participant when the host leaves, rather than
	// ending the session on the host-leave timeout.
	OptInSuccession bool `db:"opt_in_succession" json:"opt_in_succession"`

	// F11 — region hint set at creation for admission routing.
	PreferredRegion *string `db:"preferred_region" json:"preferred_region,omitempty"`

	// Ownership
	CreatedBy uuid.UUID `db:"created_by" json:"created_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
