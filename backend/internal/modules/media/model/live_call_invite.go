package model

import (
	"time"

	"github.com/google/uuid"
)

// InviteStatus is the lifecycle state of a call invitation.
type InviteStatus string

const (
	InviteStatusPending   InviteStatus = "pending"
	InviteStatusRinging   InviteStatus = "ringing"
	InviteStatusAccepted  InviteStatus = "accepted"
	InviteStatusDeclined  InviteStatus = "declined"
	InviteStatusMissed    InviteStatus = "missed"
	InviteStatusCancelled InviteStatus = "cancelled"
	InviteStatusBusy      InviteStatus = "busy"
)

// IsTerminal returns true when no further state transition is possible.
func (s InviteStatus) IsTerminal() bool {
	switch s {
	case InviteStatusAccepted, InviteStatusDeclined,
		InviteStatusMissed, InviteStatusCancelled, InviteStatusBusy:
		return true
	}
	return false
}

// LiveCallInvite records one recipient's invitation to a call session.
type LiveCallInvite struct {
	ID           uuid.UUID    `db:"id"            json:"id"`
	SessionID    uuid.UUID    `db:"session_id"    json:"session_id"`
	ProjectID    uuid.UUID    `db:"project_id"    json:"project_id"`
	InviteeID    string       `db:"invitee_id"    json:"invitee_id"`
	Status       InviteStatus `db:"status"        json:"status"`
	RingDeadline time.Time    `db:"ring_deadline" json:"ring_deadline"`
	DecidedAt    *time.Time   `db:"decided_at"    json:"decided_at,omitempty"`
	CreatedAt    time.Time    `db:"created_at"    json:"created_at"`
}
