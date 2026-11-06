package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SessionEventType classifies a session lifecycle event.
type SessionEventType string

const (
	// Session lifecycle
	SessionEventCreated SessionEventType = "session.created"
	SessionEventStarted SessionEventType = "session.started"
	SessionEventEnded   SessionEventType = "session.ended"
	// SessionEventCancelled — session deleted via DELETE /sessions/:id before
	// it ever went live (docs/media.md §11 "Session Status Values": `cancelled`
	// = "deleted before starting", a distinct terminal state from `ended`).
	SessionEventCancelled SessionEventType = "session.cancelled"

	// Participant lifecycle
	SessionEventParticipantJoined SessionEventType = "participant.joined"
	SessionEventParticipantLeft   SessionEventType = "participant.left"
	SessionEventParticipantKicked SessionEventType = "participant.kicked"

	// Publisher lifecycle
	SessionEventPublisherJoined SessionEventType = "publisher.joined"
	SessionEventPublisherLeft   SessionEventType = "publisher.left"

	// Subscriber lifecycle
	SessionEventSubscriberJoined SessionEventType = "subscriber.joined"
	SessionEventSubscriberLeft   SessionEventType = "subscriber.left"

	// Track lifecycle
	SessionEventTrackStarted  SessionEventType = "track.started"
	SessionEventTrackEnded    SessionEventType = "track.ended"
	SessionEventScreenStarted SessionEventType = "screen.started"
	SessionEventScreenStopped SessionEventType = "screen.stopped"

	// Connection
	//
	// There is no SessionEventICERestart here (and never a real "ice.restart"
	// timeline event) — reconnects are a cold restart (a brand-new
	// PeerConnection/ICE/DTLS handshake), never a Pion RestartICE() call;
	// see MEDIA_ENGINE_AGENT_RECONCILIATION_AUDIT.md §6/§19. A matching
	// value was previously declared here but never emitted by any service
	// code; it has been removed rather than wired up to fake behavior.
	SessionEventConnectionLost      SessionEventType = "connection.lost"
	SessionEventConnectionRecovered SessionEventType = "connection.recovered"

	// Voice room moderation
	SessionEventVoiceHandRaised       SessionEventType = "voice.hand_raised"
	SessionEventVoiceHandLowered      SessionEventType = "voice.hand_lowered"
	SessionEventVoiceSpeakerPromoted  SessionEventType = "voice.speaker_promoted"
	SessionEventVoiceSpeakerRemoved   SessionEventType = "voice.speaker_removed"
	SessionEventVoiceMuted            SessionEventType = "voice.muted"
	SessionEventVoiceUnmuted          SessionEventType = "voice.unmuted"
	SessionEventVoiceHostChanged      SessionEventType = "voice.host_changed"
	SessionEventVoiceModeratorAdded   SessionEventType = "voice.moderator_added"
	SessionEventVoiceModeratorRemoved SessionEventType = "voice.moderator_removed"
)

// LiveSessionEvent is one entry in a session's chronological timeline.
type LiveSessionEvent struct {
	ID            uuid.UUID        `db:"id"             json:"id"`
	SessionID     uuid.UUID        `db:"session_id"     json:"session_id"`
	ProjectID     uuid.UUID        `db:"project_id"     json:"project_id"`
	ParticipantID *uuid.UUID       `db:"participant_id" json:"participant_id,omitempty"`
	EventType     SessionEventType `db:"event_type"     json:"event_type"`
	Data          json.RawMessage  `db:"data"           json:"data,omitempty"`
	CreatedAt     time.Time        `db:"created_at"     json:"created_at"`
}
