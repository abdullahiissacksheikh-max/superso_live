package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const rtmpCols = `id, session_id, project_id, name, stream_key_hash, stream_key_prefix, state, ingest_url, metadata, created_at, updated_at`

func scanRtmp(row scanner, s *model.LiveRtmpSource) error {
	var metadata []byte
	err := row.Scan(
		&s.ID, &s.SessionID, &s.ProjectID, &s.Name,
		&s.StreamKeyHash, &s.StreamKeyPrefix,
		&s.State, &s.IngestURL, &metadata,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if metadata != nil {
		s.Metadata = json.RawMessage(metadata)
	} else {
		s.Metadata = json.RawMessage("{}")
	}
	return nil
}

// CreateRtmpSource inserts a new RTMP source.
func (s *Store) CreateRtmpSource(ctx context.Context, src *model.LiveRtmpSource) (*model.LiveRtmpSource, error) {
	if src.Metadata == nil {
		src.Metadata = json.RawMessage("{}")
	}
	out := &model.LiveRtmpSource{}
	err := scanRtmp(s.q.QueryRowContext(ctx, `
		INSERT INTO live_rtmp_sources
		    (session_id, project_id, name, stream_key_hash, stream_key_prefix, state, ingest_url, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+rtmpCols,
		src.SessionID, src.ProjectID, src.Name,
		src.StreamKeyHash, src.StreamKeyPrefix, string(src.State),
		src.IngestURL, src.Metadata), out)
	if err != nil {
		return nil, wrap("create rtmp source", err)
	}
	return out, nil
}

// GetRtmpSource returns a single RTMP source by ID.
func (s *Store) GetRtmpSource(ctx context.Context, id uuid.UUID) (*model.LiveRtmpSource, error) {
	out := &model.LiveRtmpSource{}
	err := scanRtmp(s.q.QueryRowContext(ctx,
		`SELECT `+rtmpCols+` FROM live_rtmp_sources WHERE id = $1`, id), out)
	if err != nil {
		return nil, wrap("get rtmp source", notFound(err))
	}
	return out, nil
}

// ListRtmpSources returns all RTMP sources for a session.
func (s *Store) ListRtmpSources(ctx context.Context, sessionID uuid.UUID) ([]*model.LiveRtmpSource, error) {
	rows, err := s.q.QueryContext(ctx,
		`SELECT `+rtmpCols+` FROM live_rtmp_sources WHERE session_id = $1 ORDER BY created_at`, sessionID)
	if err != nil {
		return nil, wrap("list rtmp sources", err)
	}
	defer rows.Close()
	var out []*model.LiveRtmpSource
	for rows.Next() {
		src := &model.LiveRtmpSource{}
		if err := scanRtmp(rows, src); err != nil {
			return nil, wrap("scan rtmp source", err)
		}
		out = append(out, src)
	}
	return out, rows.Err()
}

// UpdateRtmpState transitions an RTMP source to a new state.
func (s *Store) UpdateRtmpState(ctx context.Context, id uuid.UUID, state model.RtmpState) (*model.LiveRtmpSource, error) {
	now := time.Now()
	out := &model.LiveRtmpSource{}
	err := scanRtmp(s.q.QueryRowContext(ctx, `
		UPDATE live_rtmp_sources SET state = $2, updated_at = $3
		WHERE id = $1 RETURNING `+rtmpCols,
		id, string(state), now), out)
	if err != nil {
		return nil, wrap("update rtmp state", notFound(err))
	}
	return out, nil
}

// UpdateRtmpKeyHash replaces the stream key hash and prefix.
func (s *Store) UpdateRtmpKeyHash(ctx context.Context, id uuid.UUID, keyHash, keyPrefix string) (*model.LiveRtmpSource, error) {
	now := time.Now()
	out := &model.LiveRtmpSource{}
	err := scanRtmp(s.q.QueryRowContext(ctx, `
		UPDATE live_rtmp_sources SET stream_key_hash = $2, stream_key_prefix = $3, updated_at = $4
		WHERE id = $1 AND state NOT IN ('connecting','live') RETURNING `+rtmpCols,
		id, keyHash, keyPrefix, now), out)
	if err != nil {
		return nil, wrap("update rtmp key hash", notFound(err))
	}
	return out, nil
}

// DeleteRtmpSource removes an RTMP source.
func (s *Store) DeleteRtmpSource(ctx context.Context, id uuid.UUID) error {
	res, err := s.q.ExecContext(ctx, `DELETE FROM live_rtmp_sources WHERE id = $1 AND state NOT IN ('connecting','live')`, id)
	if err != nil {
		return wrap("delete rtmp source", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetRtmpSourceByKeyHash looks up an RTMP source by stream key hash (for webhook auth).
func (s *Store) GetRtmpSourceByKeyHash(ctx context.Context, keyHash string) (*model.LiveRtmpSource, error) {
	out := &model.LiveRtmpSource{}
	err := scanRtmp(s.q.QueryRowContext(ctx,
		`SELECT `+rtmpCols+` FROM live_rtmp_sources WHERE stream_key_hash = $1 LIMIT 1`, keyHash), out)
	if err != nil {
		return nil, wrap("get rtmp source by key hash", notFound(err))
	}
	return out, nil
}

// ClaimRtmpPublisher serializes the offline-to-live handoff with key rotation
// and source deletion. The lookup performed by the webhook may now be stale.
func (s *Store) ClaimRtmpPublisher(ctx context.Context, id, attempt uuid.UUID, hash string) error {
	var claimed uuid.UUID
	err := s.q.QueryRowContext(ctx, `UPDATE live_rtmp_sources SET state='connecting',updated_at=NOW(),metadata=metadata||jsonb_build_object('attempt',$3::text)
 WHERE id=$1 AND stream_key_hash=$2 AND state NOT IN ('connecting','live')
 RETURNING id`, id, hash, attempt.String()).Scan(&claimed)
	return wrap("claim RTMP publisher", notFound(err))
}

// Only the connector that claimed this stream may finalize its state.
func (s *Store) PublisherTransition(ctx context.Context, id, attempt uuid.UUID, state model.RtmpState) error {
	result, err := s.q.ExecContext(ctx, `UPDATE live_rtmp_sources SET state=$3,updated_at=now(),
 metadata=CASE WHEN $3='live' THEN metadata ELSE metadata-'attempt' END
 WHERE id=$1 AND metadata->>'attempt'=$2 AND state IN ('connecting','live')`, id, attempt.String(), state)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return ErrNotFound
	}
	return err
}

// AuthorizeRtmpPath checks current ownership and room eligibility before the
// edge accepts a stream. It never claims a source or changes room membership.
func (s *Store) AuthorizeRtmpPath(ctx context.Context, hash string, read bool) bool {
	var allowed bool
	err := s.q.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT FROM live_rtmp_sources r
 JOIN live_sessions l ON l.id=r.session_id AND l.project_id=r.project_id
 JOIN projects p ON p.id=l.project_id
 WHERE r.stream_key_hash=$1 AND p.status='active' AND NOT p.is_archived
 AND l.status='live' AND l.archived_at IS NULL AND l.guest_allowed
 AND NOT l.waiting_room AND NOT l.room_locked AND l.password_hash IS NULL
 AND (l.expires_at IS NULL OR l.expires_at>clock_timestamp())
 AND NOT EXISTS(SELECT FROM media_e2ee_keys k WHERE k.session_id=l.id)
 AND ((NOT $2 AND r.state NOT IN ('connecting','live')) OR
 ($2 AND r.state IN ('connecting','live') AND r.metadata->>'attempt' IS NOT NULL)))`, hash, read).Scan(&allowed)
	return err == nil && allowed
}

// PushHostAllowed pins egress to one joined, authenticated host. A database
// error, changed ownership, disabled project or encrypted room fails closed.
func (s *Store) PushHostAllowed(ctx context.Context, project, session, participant, user uuid.UUID) bool {
	var allowed bool
	err := s.q.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT FROM live_sessions l
 JOIN projects p ON p.id=l.project_id
 JOIN live_participants h ON h.id=l.host_participant_id AND h.session_id=l.id AND h.project_id=l.project_id
 LEFT JOIN media_settings m ON m.project_id=l.project_id
 WHERE l.project_id=$1 AND l.id=$2 AND h.id=$3 AND h.user_id=$4
 AND h.status='joined' AND h.connection_state='connected'
 AND p.status='active' AND NOT p.is_archived
 AND coalesce(m.enabled,true) AND coalesce(m.webrtc_enabled,true) AND NOT coalesce(m.e2ee_enabled,false)
 AND l.status='live' AND l.archived_at IS NULL
 AND NOT l.waiting_room AND NOT l.room_locked AND l.password_hash IS NULL
 AND (l.expires_at IS NULL OR l.expires_at>clock_timestamp())
 AND NOT EXISTS(SELECT FROM media_e2ee_keys k WHERE k.session_id=l.id))`, project, session, participant, user).Scan(&allowed)
	return err == nil && allowed
}
