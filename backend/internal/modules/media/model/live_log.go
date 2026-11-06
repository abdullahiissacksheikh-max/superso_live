package model

import (
	"time"

	"github.com/google/uuid"
)

// LiveLog is an immutable audit trail entry for the media engine.
type LiveLog struct {
	ID            uuid.UUID  `db:"id"             json:"id"`
	ProjectID     uuid.UUID  `db:"project_id"     json:"project_id"`
	SessionID     *uuid.UUID `db:"session_id"     json:"session_id,omitempty"`
	EventType     string     `db:"event_type"     json:"event_type"`
	ActorID       *uuid.UUID `db:"actor_id"       json:"actor_id,omitempty"`
	ActorType     string     `db:"actor_type"     json:"actor_type"`
	ParticipantID *uuid.UUID `db:"participant_id" json:"participant_id,omitempty"`
	IPAddress     *string    `db:"ip_address"     json:"ip_address,omitempty"`
	Result        string     `db:"result"         json:"result"`
	Message       *string    `db:"message"        json:"message,omitempty"`
	Metadata      []byte     `db:"metadata"       json:"metadata"`
	CreatedAt     time.Time  `db:"created_at"     json:"created_at"`
}
