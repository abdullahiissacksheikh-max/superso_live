package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const nodeCols = `id, project_id, external_id, region, state, capacity, rooms_active, last_seen_at, created_at`
const placementCols = `id, session_id, node_id, epoch, state, lease_expires_at, assigned_at, ended_at`

func scanNode(row scanner, n *model.MediaNode) error {
	return row.Scan(&n.ID, &n.ProjectID, &n.ExternalID, &n.Region, &n.State,
		&n.Capacity, &n.RoomsActive, &n.LastSeenAt, &n.CreatedAt)
}

func scanPlacement(row scanner, p *model.LivePlacement) error {
	return row.Scan(&p.ID, &p.SessionID, &p.NodeID, &p.Epoch, &p.State,
		&p.LeaseExpiresAt, &p.AssignedAt, &p.EndedAt)
}

// GetEmbeddedNode returns the single embedded node (ExternalID = "embedded-0").
func (s *Store) GetEmbeddedNode(ctx context.Context) (*model.MediaNode, error) {
	n := &model.MediaNode{}
	err := scanNode(s.q.QueryRowContext(ctx,
		`SELECT `+nodeCols+` FROM media_nodes WHERE external_id = 'embedded-0' LIMIT 1`), n)
	if err != nil {
		return nil, wrap("get embedded node", notFound(err))
	}
	return n, nil
}

// ListNodes returns all nodes, optionally filtered by state.
func (s *Store) ListNodes(ctx context.Context, state model.NodeState) ([]model.MediaNode, error) {
	q := `SELECT ` + nodeCols + ` FROM media_nodes`
	args := []interface{}{}
	if state != "" {
		q += ` WHERE state = $1`
		args = append(args, string(state))
	}
	q += ` ORDER BY created_at`
	rows, err := s.q.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, wrap("list nodes", err)
	}
	defer rows.Close()
	var out []model.MediaNode
	for rows.Next() {
		var n model.MediaNode
		if err := scanNode(rows, &n); err != nil {
			return nil, wrap("scan node", err)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// UpsertNode inserts or updates a node by external_id (heartbeat path).
func (s *Store) UpsertNode(ctx context.Context, externalID, region string, capacity int) (*model.MediaNode, error) {
	n := &model.MediaNode{}
	err := scanNode(s.q.QueryRowContext(ctx, `
		INSERT INTO media_nodes (external_id, region, state, capacity, last_seen_at)
		VALUES ($1, $2, 'active', $3, NOW())
		ON CONFLICT (external_id) DO UPDATE
			SET region = EXCLUDED.region, capacity = EXCLUDED.capacity,
			    last_seen_at = NOW(), state = 'active'
		RETURNING `+nodeCols, externalID, region, capacity), n)
	if err != nil {
		return nil, wrap("upsert node", err)
	}
	return n, nil
}

// SetNodeState transitions a node to draining or offline.
func (s *Store) SetNodeState(ctx context.Context, nodeID uuid.UUID, state model.NodeState) error {
	_, err := s.q.ExecContext(ctx,
		`UPDATE media_nodes SET state = $2 WHERE id = $1`, nodeID, string(state))
	return wrap("set node state", err)
}

// GetActivePlacement returns the current active placement for a session.
func (s *Store) GetActivePlacement(ctx context.Context, sessionID uuid.UUID) (*model.LivePlacement, error) {
	p := &model.LivePlacement{}
	err := scanPlacement(s.q.QueryRowContext(ctx,
		`SELECT `+placementCols+` FROM live_placements
		 WHERE session_id = $1 AND state = 'active'
		 ORDER BY epoch DESC LIMIT 1`, sessionID), p)
	if err != nil {
		return nil, wrap("get active placement", notFound(err))
	}
	return p, nil
}

// EnsurePlacement returns the active placement for a session, creating one on
// the embedded node if none exists. Returns ErrNoAvailableNode if the only
// available node is draining or offline (AT-17: new rooms avoid draining nodes).
func (s *Store) EnsurePlacement(ctx context.Context, sessionID uuid.UUID) (*model.LivePlacement, error) {
	existing, err := s.GetActivePlacement(ctx, sessionID)
	if err == nil {
		return existing, nil
	}
	if err != ErrNotFound {
		return nil, err
	}
	node, err := s.GetEmbeddedNode(ctx)
	if err != nil {
		return nil, wrap("ensure placement: get embedded node", err)
	}
	// AT-17: refuse to place new sessions on a draining or offline node.
	if node.State != model.NodeStateActive {
		return nil, ErrNoAvailableNode
	}
	p := &model.LivePlacement{}
	err = scanPlacement(s.q.QueryRowContext(ctx, `
		INSERT INTO live_placements (session_id, node_id, epoch, state)
		VALUES ($1, $2, 1, 'active')
		ON CONFLICT (session_id, epoch) DO UPDATE SET state = 'active'
		RETURNING `+placementCols, sessionID, node.ID), p)
	if err != nil {
		return nil, wrap("ensure placement: insert", err)
	}
	return p, nil
}

// EndPlacement marks a placement as ended (session ended or node drained).
func (s *Store) EndPlacement(ctx context.Context, sessionID uuid.UUID) error {
	now := time.Now()
	_, err := s.q.ExecContext(ctx, `
		UPDATE live_placements SET state = 'ended', ended_at = $2
		WHERE session_id = $1 AND state = 'active'`, sessionID, now)
	return wrap("end placement", err)
}
