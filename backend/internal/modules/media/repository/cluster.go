package repository

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// Cluster nodes are distinct process incarnations. A restarted process cannot
// renew its predecessor's leases just by reusing a hostname.
func (s *Store) RegisterInstance(ctx context.Context, name, region string, capacity int) (*model.MediaNode, error) {
	node := new(model.MediaNode)
	err := scanNode(s.q.QueryRowContext(ctx, `INSERT INTO media_nodes(external_id,region,state,capacity)
 VALUES($1,$2,'active',$3) RETURNING `+nodeCols, "sfu:"+name+":"+uuid.NewString(), region, capacity), node)
	return node, err
}

// Serialize assignment with renewal. Capacity uses active, unexpired leases
// rather than trusting counters reported by an individual instance.
func (s *Store) clusterTx(ctx context.Context, fn func(*Store) error) error {
	return s.Tx(ctx, func(tx *Store) error {
		if _, err := tx.q.ExecContext(ctx, "SELECT pg_advisory_xact_lock(1835361385, 1)"); err != nil {
			return err
		}
		if _, err := tx.q.ExecContext(ctx, `UPDATE live_placements p SET state='ended',ended_at=clock_timestamp()
 WHERE p.state='active' AND lease_expires_at IS NOT NULL AND
 lease_expires_at<=clock_timestamp()`); err != nil {
			return err
		}
		if err := fn(tx); err != nil {
			return err
		}
		_, err := tx.q.ExecContext(ctx, `UPDATE media_nodes n SET rooms_active=(SELECT count(*) FROM live_placements WHERE node_id=n.id AND state='active') WHERE external_id LIKE 'sfu:%'`)
		return err
	})
}

func (s *Store) AssignRegion(ctx context.Context, sid uuid.UUID) (placement *model.LivePlacement, node *model.MediaNode, err error) {
	err = s.clusterTx(ctx, func(tx *Store) error {
		sess, e := tx.LockSession(ctx, sid)
		if e != nil {
			return e
		}
		if sess.Status.IsTerminal() {
			return ErrNoAvailableNode
		}
		region := ""
		if sess.PreferredRegion != nil {
			region = *sess.PreferredRegion
		}
		node = new(model.MediaNode)
		existing, e := tx.GetActivePlacement(ctx, sid)
		if e == nil {
			if existing.LeaseExpiresAt == nil {
				return ErrNoAvailableNode
			}
			placement = existing
			return scanNode(tx.q.QueryRowContext(ctx, `SELECT `+nodeCols+` FROM media_nodes WHERE id=$1 AND state IN ('active','draining') AND (project_id IS NULL OR project_id=$2) AND ($3='' OR region=$3)`, existing.NodeID, sess.ProjectID, region), node)
		}
		if !errors.Is(e, ErrNotFound) {
			return e
		}
		e = scanNode(tx.q.QueryRowContext(ctx, `SELECT `+nodeCols+` FROM media_nodes n
 WHERE n.external_id LIKE 'sfu:%' AND n.state='active' AND n.last_seen_at>clock_timestamp()-interval '8 seconds'
 AND (n.project_id IS NULL OR n.project_id=$1) AND ($2='' OR n.region=$2)
 AND n.capacity>(SELECT count(*) FROM live_placements WHERE node_id=n.id AND state='active')
 ORDER BY rooms_active::float / greatest(capacity,1),created_at,id LIMIT 1 FOR UPDATE`, sess.ProjectID, region), node)
		if e != nil {
			if errors.Is(notFound(e), ErrNotFound) {
				return ErrNoAvailableNode
			}
			return e
		}
		var successor bool
		if err := tx.q.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM live_placements WHERE session_id=$1)", sid).Scan(&successor); err != nil {
			return err
		}
		if successor {
			if err := tx.ReconcileConnectors(ctx, sid); err != nil {
				return err
			}
			if _, err := tx.closeStaleStays(ctx, sid); err != nil {
				return err
			}
			if _, err := tx.q.ExecContext(ctx, `UPDATE live_tracks SET ended_at=now(),enabled=false,duration_sec=greatest(0,extract(epoch from(now()-started_at))::int) WHERE ended_at IS NULL AND session_id=$1`, sid); err != nil {
				return err
			}
		}
		placement = new(model.LivePlacement)
		return scanPlacement(tx.q.QueryRowContext(ctx, `INSERT INTO live_placements(session_id,node_id,epoch,state,lease_expires_at)
 VALUES($1,$2,(SELECT coalesce(max(epoch),0)+1 FROM live_placements WHERE session_id=$1),'active',clock_timestamp()+interval '15 seconds')
 RETURNING `+placementCols, sid, node.ID), placement)
	})
	return
}

func (s *Store) RenewInstance(ctx context.Context, node uuid.UUID) (map[uuid.UUID]int64, error) {
	owned := map[uuid.UUID]int64{}
	err := s.clusterTx(ctx, func(tx *Store) error {
		result, e := tx.q.ExecContext(ctx, `UPDATE media_nodes SET last_seen_at=clock_timestamp() WHERE id=$1 AND state IN ('active','draining')`, node)
		if e != nil {
			return e
		}
		if n, e := result.RowsAffected(); e != nil || n != 1 {
			return ErrNoAvailableNode
		}
		rows, e := tx.q.QueryContext(ctx, `UPDATE live_placements p SET lease_expires_at=clock_timestamp()+interval '15 seconds'
 WHERE p.node_id=$1 AND state='active' AND lease_expires_at>clock_timestamp()
 RETURNING session_id,epoch`, node)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var epoch int64
			if err := rows.Scan(&id, &epoch); err != nil {
				return err
			}
			owned[id] = epoch
		}
		return rows.Err()
	})
	return owned, err
}

func (s *Store) OwnsPlacement(ctx context.Context, sid, node uuid.UUID, epoch int64) bool {
	var ok bool
	err := s.q.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM live_placements p JOIN media_nodes n ON n.id=p.node_id
 WHERE p.session_id=$1 AND p.node_id=$2 AND p.epoch=$3 AND p.state='active' AND n.state IN ('active','draining')
 AND p.lease_expires_at>clock_timestamp())`, sid, node, epoch).Scan(&ok)
	return err == nil && ok
}

// RemainingLease converts a server-side duration instead of comparing clocks.
func (s *Store) RemainingLease(ctx context.Context, id, node uuid.UUID, epoch int64) (int64, error) {
	var ms int64
	err := s.q.QueryRowContext(ctx, `SELECT floor(extract(epoch FROM lease_expires_at-clock_timestamp())*1000)::bigint
 FROM live_placements WHERE session_id=$1 AND node_id=$2 AND epoch=$3 AND state='active'`, id, node, epoch).Scan(&ms)
	return ms, err
}

// ReconcileConnectors clears process-owned transports before a successor may
// admit a new bridge. Nil session is reserved for single-node startup.
func (s *Store) ReconcileConnectors(ctx context.Context, sid uuid.UUID) error {
	for _, q := range []string{
		`UPDATE live_rtmp_sources SET state='error',metadata=metadata-'attempt',updated_at=now() WHERE state IN ('live','connecting')`,
		`UPDATE live_sip_legs SET state='failed',updated_at=statement_timestamp(),
 metadata=metadata||jsonb_build_object('terminal_at',statement_timestamp(),
 'teardown_unconfirmed',true,'connected_ms',NULL)
 WHERE state NOT IN ('ended','failed') AND carrier_provider='local-sip'`,
	} {
		if _, err := s.q.ExecContext(ctx, q+" AND ($1::uuid='00000000-0000-0000-0000-000000000000' OR session_id=$1)", sid); err != nil {
			return err
		}
	}
	return nil
}

// UpdateConnection holds a shared placement lock through the participant
// update so takeover cannot race a delayed leave from a previous owner.
func (s *Store) UpdateConnection(ctx context.Context, sid, pid, node uuid.UUID, epoch int64, u ParticipantUpdate) (p *model.LiveParticipant, err error) {
	if node == uuid.Nil {
		return s.UpdateParticipant(ctx, sid, pid, u)
	}
	err = s.Tx(ctx, func(tx *Store) error {
		var id uuid.UUID
		if err := tx.q.QueryRowContext(ctx, `SELECT p.id FROM live_placements p JOIN media_nodes n ON n.id=p.node_id
 WHERE p.session_id=$1 AND p.node_id=$2 AND p.epoch=$3 AND p.state='active' AND n.state IN ('active','draining')
 AND p.lease_expires_at>clock_timestamp() FOR SHARE OF p`, sid, node, epoch).Scan(&id); err != nil {
			return notFound(err)
		}
		var e error
		p, e = tx.UpdateParticipant(ctx, sid, pid, u)
		return e
	})
	return
}
