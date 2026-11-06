package model

import (
	"time"

	"github.com/google/uuid"
)

// AttendanceEvent classifies a single attendance record.
type AttendanceEvent string

const (
	AttendanceEventJoined   AttendanceEvent = "joined"
	AttendanceEventLeft     AttendanceEvent = "left"
	AttendanceEventRejoined AttendanceEvent = "rejoined"
	AttendanceEventKicked   AttendanceEvent = "kicked"
	AttendanceEventTimeout  AttendanceEvent = "timeout"
)

// AttendanceRecord is an immutable join/leave event for a participant.
type AttendanceRecord struct {
	ID            uuid.UUID       `db:"id"             json:"id"`
	SessionID     uuid.UUID       `db:"session_id"     json:"session_id"`
	ParticipantID uuid.UUID       `db:"participant_id" json:"participant_id"`
	ProjectID     uuid.UUID       `db:"project_id"     json:"project_id"`
	UserID        *string         `db:"user_id"        json:"user_id,omitempty"`
	Event         AttendanceEvent `db:"event"          json:"event"`
	DurationSec   *int            `db:"duration_sec"   json:"duration_sec,omitempty"`
	CreatedAt     time.Time       `db:"created_at"     json:"created_at"`
}

// ParticipantAttendanceSummary aggregates attendance data for one participant.
type ParticipantAttendanceSummary struct {
	ParticipantID    uuid.UUID  `json:"participant_id"`
	UserID           *string    `json:"user_id,omitempty"`
	JoinCount        int        `json:"join_count"`
	TotalDurationSec int        `json:"total_duration_sec"`
	FirstJoinedAt    *time.Time `json:"first_joined_at,omitempty"`
	LastLeftAt       *time.Time `json:"last_left_at,omitempty"`
	Present          bool       `json:"present"` // currently in session
}
