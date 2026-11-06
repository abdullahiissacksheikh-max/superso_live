package model

import (
	"time"

	"github.com/google/uuid"
)

// PermissionRequest tracks a single resource-access request from a participant.
// One row exists per request lifecycle. Participants may have at most one
// PENDING request per (session, request_type) at a time — enforced by the
// unique partial index in migration 008.
//
// Applies uniformly to video sessions, voice rooms, and screen share flows.
type PermissionRequest struct {
	ID            uuid.UUID `db:"id"             json:"id"`
	SessionID     uuid.UUID `db:"session_id"     json:"session_id"`
	ParticipantID uuid.UUID `db:"participant_id" json:"participant_id"`
	ProjectID     uuid.UUID `db:"project_id"     json:"project_id"`

	// RequestType is what the participant is requesting access to.
	RequestType RequestType `db:"request_type" json:"request_type"`
	// Status is the current lifecycle state of this request.
	Status RequestStatus `db:"status"       json:"status"`

	// Reason is an optional free-text explanation from the participant.
	Reason *string `db:"reason" json:"reason,omitempty"`

	// ReviewedBy is the participant ID of the moderator who acted on this request.
	// NULL when not yet reviewed or when cancelled by the participant themselves.
	ReviewedBy *uuid.UUID `db:"reviewed_by" json:"reviewed_by,omitempty"`
	// ReviewedAt is when the moderator acted.
	ReviewedAt *time.Time `db:"reviewed_at" json:"reviewed_at,omitempty"`
	// ExpiresAt is an optional expiry; the engine marks the request expired if unreviewed.
	ExpiresAt *time.Time `db:"expires_at"  json:"expires_at,omitempty"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
