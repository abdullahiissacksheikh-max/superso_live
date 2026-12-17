package model

import (
	"time"

	"github.com/google/uuid"
)

// MediaRegion is a named geographic or logical grouping of media nodes.
// Regional admission selects the closest available node for a session (F11).
type MediaRegion struct {
	ID            uuid.UUID  `db:"id" json:"id"`
	ProjectID     uuid.UUID  `db:"project_id" json:"project_id"`
	Name          string     `db:"name" json:"name"`
	DisplayName   *string    `db:"display_name" json:"display_name,omitempty"`
	AdmissionMode string     `db:"admission_mode" json:"admission_mode"`
	RelayEnabled  bool       `db:"relay_enabled" json:"relay_enabled"`
	MaxRelayHops  int        `db:"max_relay_hops" json:"max_relay_hops"`
	Metadata      []byte     `db:"metadata" json:"metadata,omitempty"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
}

// AdmissionMode constants.
const (
	RegionAdmissionPreferred = "preferred" // try this region; fall back to others
	RegionAdmissionRequired  = "required"  // reject session if region unavailable
	RegionAdmissionDisabled  = "disabled"  // region temporarily excluded from admission
)
