package model

import (
	"time"

	"github.com/google/uuid"
)

// DeliveryType is the passive stream format.
type DeliveryType string

const (
	DeliveryHLS         DeliveryType = "hls"
	DeliveryDASH        DeliveryType = "dash"
	DeliveryLowLatencyHLS DeliveryType = "low_latency_hls"
)

// ViewerLeaseState is the lifecycle of a viewer lease.
type ViewerLeaseState string

const (
	ViewerLeaseActive  ViewerLeaseState = "active"
	ViewerLeaseExpired ViewerLeaseState = "expired"
	ViewerLeaseRevoked ViewerLeaseState = "revoked"
)

// LiveViewerLease authorizes a viewer's access to a packaged stream.
// The lease token is embedded in the CDN manifest URL and must be renewed
// before expiry. On revocation the token is invalidated immediately.
type LiveViewerLease struct {
	ID            uuid.UUID        `db:"id"             json:"id"`
	SessionID     uuid.UUID        `db:"session_id"     json:"session_id"`
	ProjectID     uuid.UUID        `db:"project_id"     json:"project_id"`
	ParticipantID *uuid.UUID       `db:"participant_id" json:"participant_id,omitempty"`
	DeliveryType  DeliveryType     `db:"delivery_type"  json:"delivery_type"`
	State         ViewerLeaseState `db:"state"          json:"state"`
	LeaseToken    string           `db:"lease_token"    json:"lease_token"`
	ExpiresAt     time.Time        `db:"expires_at"     json:"expires_at"`
	JobID         *uuid.UUID       `db:"job_id"         json:"job_id,omitempty"`
	CreatedAt     time.Time        `db:"created_at"     json:"created_at"`
	RevokedAt     *time.Time       `db:"revoked_at"     json:"revoked_at,omitempty"`
}
