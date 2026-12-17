package model

import (
	"time"

	"github.com/google/uuid"
)

// NodeState is the lifecycle state of a media SFU node.
type NodeState string

const (
	NodeStateActive   NodeState = "active"
	NodeStateDraining NodeState = "draining"
	NodeStateOffline  NodeState = "offline"
)

// MediaNode is an SFU process or pod in the placement inventory.
// In embedded (single-node) mode there is always exactly one node with
// ExternalID = "embedded-0".
type MediaNode struct {
	ID          uuid.UUID  `db:"id"          json:"id"`
	ProjectID   *uuid.UUID `db:"project_id"  json:"project_id,omitempty"`
	ExternalID  string     `db:"external_id" json:"external_id"`
	Region      string     `db:"region"      json:"region"`
	State       NodeState  `db:"state"       json:"state"`
	Capacity    int        `db:"capacity"    json:"capacity"`
	RoomsActive int        `db:"rooms_active" json:"rooms_active"`
	LastSeenAt  time.Time  `db:"last_seen_at" json:"last_seen_at"`
	CreatedAt   time.Time  `db:"created_at"  json:"created_at"`
}

// PlacementState is the lifecycle of a room-to-node assignment.
type PlacementState string

const (
	PlacementStateActive   PlacementState = "active"
	PlacementStateDraining PlacementState = "draining"
	PlacementStateEnded    PlacementState = "ended"
)

// LivePlacement records which node owns a session and the current epoch.
// The epoch is included in every signaling ticket; a stale epoch is rejected
// by the node so clients from an old assignment cannot connect to a new one.
type LivePlacement struct {
	ID             uuid.UUID      `db:"id"              json:"id"`
	SessionID      uuid.UUID      `db:"session_id"      json:"session_id"`
	NodeID         uuid.UUID      `db:"node_id"         json:"node_id"`
	Epoch          int64          `db:"epoch"           json:"epoch"`
	State          PlacementState `db:"state"           json:"state"`
	LeaseExpiresAt *time.Time     `db:"lease_expires_at" json:"lease_expires_at,omitempty"`
	AssignedAt     time.Time      `db:"assigned_at"     json:"assigned_at"`
	EndedAt        *time.Time     `db:"ended_at"        json:"ended_at,omitempty"`
}
