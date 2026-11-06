package model

import (
	"time"

	"github.com/google/uuid"
)

// WaitingRoomStatus represents a participant's status in the waiting queue.
type WaitingRoomStatus string

const (
	WaitingRoomStatusWaiting  WaitingRoomStatus = "waiting"
	WaitingRoomStatusAdmitted WaitingRoomStatus = "admitted"
	WaitingRoomStatusRejected WaitingRoomStatus = "rejected"
	WaitingRoomStatusExpired  WaitingRoomStatus = "expired"
	WaitingRoomStatusBanned   WaitingRoomStatus = "banned"
)

// WaitingRoomEntry represents a participant waiting for admission to a session.
type WaitingRoomEntry struct {
	ID            uuid.UUID         `db:"id"             json:"id"`
	SessionID     uuid.UUID         `db:"session_id"     json:"session_id"`
	ParticipantID uuid.UUID         `db:"participant_id" json:"participant_id"`
	ProjectID     uuid.UUID         `db:"project_id"     json:"project_id"`
	Status        WaitingRoomStatus `db:"status"         json:"status"`
	Position      int               `db:"position"       json:"position"`
	ReviewedBy    *uuid.UUID        `db:"reviewed_by"    json:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time        `db:"reviewed_at"    json:"reviewed_at,omitempty"`
	BanReason     *string           `db:"ban_reason"     json:"ban_reason,omitempty"`
	BanExpiresAt  *time.Time        `db:"ban_expires_at" json:"ban_expires_at,omitempty"`
	CreatedAt     time.Time         `db:"created_at"     json:"created_at"`
	UpdatedAt     time.Time         `db:"updated_at"     json:"updated_at"`
}
