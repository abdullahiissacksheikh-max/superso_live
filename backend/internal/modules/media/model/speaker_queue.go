package model

import (
	"time"

	"github.com/google/uuid"
)

// SpeakerQueueStatus is the lifecycle state of a speaker queue entry.
type SpeakerQueueStatus string

const (
	SpeakerQueueStatusWaiting  SpeakerQueueStatus = "waiting"
	SpeakerQueueStatusSpeaking SpeakerQueueStatus = "speaking"
	SpeakerQueueStatusDone     SpeakerQueueStatus = "done"
	SpeakerQueueStatusRemoved  SpeakerQueueStatus = "removed"
)

// SpeakerQueueEntry is one entry in the ordered speaker queue for a session.
type SpeakerQueueEntry struct {
	ID            uuid.UUID          `db:"id"             json:"id"`
	SessionID     uuid.UUID          `db:"session_id"     json:"session_id"`
	ParticipantID uuid.UUID          `db:"participant_id" json:"participant_id"`
	ProjectID     uuid.UUID          `db:"project_id"     json:"project_id"`
	Position      int                `db:"position"       json:"position"`
	Status        SpeakerQueueStatus `db:"status"         json:"status"`
	Reason        *string            `db:"reason"         json:"reason,omitempty"`
	Priority      int                `db:"priority"       json:"priority"`
	StartedAt     *time.Time         `db:"started_at"     json:"started_at,omitempty"`
	EndedAt       *time.Time         `db:"ended_at"       json:"ended_at,omitempty"`
	DurationSec   *int               `db:"duration_sec"   json:"duration_sec,omitempty"`
	CreatedAt     time.Time          `db:"created_at"     json:"created_at"`
	UpdatedAt     time.Time          `db:"updated_at"     json:"updated_at"`
}
