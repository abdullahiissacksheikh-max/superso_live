package model

import (
	"time"

	"github.com/google/uuid"
)

// BreakoutRoomStatus represents the lifecycle state of a breakout room.
type BreakoutRoomStatus string

const (
	BreakoutRoomStatusOpen   BreakoutRoomStatus = "open"
	BreakoutRoomStatusClosed BreakoutRoomStatus = "closed"
)

// BreakoutRoom is a child collaboration space inside a live session.
// Participants can be moved between breakout rooms by the host.
// A breakout room is NOT a separate session — it shares the parent session's
// authentication, permissions, and realtime channel.
type BreakoutRoom struct {
	ID               uuid.UUID          `db:"id"                json:"id"`
	SessionID        uuid.UUID          `db:"session_id"        json:"session_id"`
	ProjectID        uuid.UUID          `db:"project_id"        json:"project_id"`
	Title            string             `db:"title"             json:"title"`
	Status           BreakoutRoomStatus `db:"status"            json:"status"`
	CreatedBy        *uuid.UUID         `db:"created_by"        json:"created_by,omitempty"`
	ParticipantCount int                `db:"participant_count" json:"participant_count"`
	CreatedAt        time.Time          `db:"created_at"        json:"created_at"`
	EndedAt          *time.Time         `db:"ended_at"          json:"ended_at,omitempty"`
	UpdatedAt        time.Time          `db:"updated_at"        json:"updated_at"`
}

// BreakoutRoomParticipant tracks which breakout room a participant belongs to.
// left_at NULL means the assignment is currently active.
type BreakoutRoomParticipant struct {
	ID             uuid.UUID  `db:"id"               json:"id"`
	BreakoutRoomID uuid.UUID  `db:"breakout_room_id" json:"breakout_room_id"`
	SessionID      uuid.UUID  `db:"session_id"       json:"session_id"`
	ParticipantID  uuid.UUID  `db:"participant_id"   json:"participant_id"`
	ProjectID      uuid.UUID  `db:"project_id"       json:"project_id"`
	MovedBy        *uuid.UUID `db:"moved_by"         json:"moved_by,omitempty"`
	JoinedAt       time.Time  `db:"joined_at"        json:"joined_at"`
	LeftAt         *time.Time `db:"left_at"          json:"left_at,omitempty"`
}
