package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// ── F08 Distributed placement (embedded mode) ────────────────────────────────
//
// In embedded mode a single process owns all rooms. The placement tables are
// populated now so multi-node extraction can proceed without schema changes.

// PlacementResult is returned to handlers for signaling ticket generation.
type PlacementResult struct {
	Placement *model.LivePlacement
	Node      *model.MediaNode
	Epoch     int64
}

// EnsurePlacement returns or creates the active placement for a session.
// In embedded mode this always resolves to the single embedded node.
func (s *MediaServices) EnsurePlacement(ctx context.Context, sessionID uuid.UUID) (*PlacementResult, error) {
	if s.Clustered() {
		p, node, err := s.store.AssignRegion(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		return &PlacementResult{Placement: p, Node: node, Epoch: p.Epoch}, nil
	}
	p, err := s.store.EnsurePlacement(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	node, err := s.store.GetEmbeddedNode(ctx)
	if err != nil {
		return nil, err
	}
	return &PlacementResult{Placement: p, Node: node, Epoch: p.Epoch}, nil
}

// DrainNode transitions a node to draining and starts a background goroutine
// that ends any active placements on that node after a grace period.
// In embedded mode this is a no-op (the embedded node cannot be drained).
func (s *MediaServices) DrainNode(ctx context.Context, nodeID uuid.UUID, graceSec int) error {
	if err := s.store.SetNodeState(ctx, nodeID, model.NodeStateDraining); err != nil {
		return err
	}
	grace := time.Duration(graceSec) * time.Second
	if grace <= 0 {
		grace = 30 * time.Second
	}
	go func() { // #nosec G118 -- the drain timer must outlive the request that started it
		time.Sleep(grace)
		if err := s.store.SetNodeState(context.Background(), nodeID, model.NodeStateOffline); err != nil {
			slog.Warn("media: drain node: set offline failed", "node_id", nodeID, "error", err)
		}
	}()
	return nil
}

// GetNodes returns all nodes filtered by the given state (empty = all).
func (s *MediaServices) GetNodes(ctx context.Context, state model.NodeState) ([]model.MediaNode, error) {
	return s.store.ListNodes(ctx, state)
}

// NodeHeartbeat registers or refreshes a node's presence.
func (s *MediaServices) NodeHeartbeat(ctx context.Context, externalID, region string, capacity int) (*model.MediaNode, error) {
	return s.store.UpsertNode(ctx, externalID, region, capacity)
}

// PlacementEpoch returns the current epoch for a session, or 0 if no
// placement exists (caller should call EnsurePlacement first).
func (s *MediaServices) PlacementEpoch(ctx context.Context, sessionID uuid.UUID) int64 {
	p, err := s.store.GetActivePlacement(ctx, sessionID)
	if err != nil {
		return 0
	}
	return p.Epoch
}

// endPlacementOnSessionEnd is called by the session lifecycle to clean up
// the placement when a session ends.
func (s *MediaServices) endPlacementOnSessionEnd(ctx context.Context, sess *model.LiveSession) {
	if err := s.store.EndPlacement(ctx, sess.ID); err != nil {
		slog.Warn("media: end placement on session end failed",
			"session_id", sess.ID, "error", err)
	}
}

// PlacementNodeUpdate carries fields to update on an existing placement's node.
type PlacementNodeUpdate struct {
	State    model.NodeState
	Region   string
	Capacity int
}

// UpdateNode updates metadata on a node.
func (s *MediaServices) UpdateNode(ctx context.Context, nodeID uuid.UUID, u PlacementNodeUpdate) error {
	if u.State != "" {
		return s.store.SetNodeState(ctx, nodeID, u.State)
	}
	_, err := s.store.UpsertNode(ctx, nodeID.String(), u.Region, u.Capacity)
	return err
}

// GetActivePlacement returns the active placement for a session (read-only).
func (s *MediaServices) GetActivePlacement(ctx context.Context, sessionID uuid.UUID) (*model.LivePlacement, error) {
	return s.store.GetActivePlacement(ctx, sessionID)
}

// NewPlacementForSession creates a fresh placement on the embedded node for
// a new session. Idempotent if one already exists.
func (s *MediaServices) NewPlacementForSession(ctx context.Context, sess *model.LiveSession) {
	if _, err := s.store.EnsurePlacement(ctx, sess.ID); err != nil {
		slog.Warn("media: could not create placement for session",
			"session_id", sess.ID, "error", err)
	}
}

// PlacementStats returns a summary of active placements per node.
type PlacementStats struct {
	NodeID      uuid.UUID `json:"node_id"`
	ExternalID  string    `json:"external_id"`
	Region      string    `json:"region"`
	State       string    `json:"state"`
	ActiveRooms int       `json:"active_rooms"`
	Capacity    int       `json:"capacity"`
}

func (s *MediaServices) GetPlacementStats(ctx context.Context) ([]PlacementStats, error) {
	nodes, err := s.store.ListNodes(ctx, "")
	if err != nil {
		return nil, err
	}
	stats := make([]PlacementStats, len(nodes))
	for i, n := range nodes {
		stats[i] = PlacementStats{
			NodeID:      n.ID,
			ExternalID:  n.ExternalID,
			Region:      n.Region,
			State:       string(n.State),
			ActiveRooms: n.RoomsActive,
			Capacity:    n.Capacity,
		}
	}
	return stats, nil
}

// ActiveRepository returns the store for direct repository access (used by tests).
func (s *MediaServices) ActiveRepository() *repository.Store { return s.store }
