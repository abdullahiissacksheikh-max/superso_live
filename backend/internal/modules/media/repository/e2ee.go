package repository

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// AnnounceE2EEKey upserts a participant's public key for the given epoch.
func (s *Store) AnnounceE2EEKey(ctx context.Context, key *model.E2EEKey) (*model.E2EEKey, error) {
	out := &model.E2EEKey{}
	err := s.q.QueryRowContext(ctx, `
		INSERT INTO media_e2ee_keys (session_id, participant_id, epoch, public_key, algorithm)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (participant_id, epoch) DO UPDATE SET
			public_key = EXCLUDED.public_key,
			algorithm  = EXCLUDED.algorithm
		RETURNING id, session_id, participant_id, epoch, public_key, algorithm, created_at`,
		key.SessionID, key.ParticipantID, key.Epoch, key.PublicKey, key.Algorithm,
	).Scan(&out.ID, &out.SessionID, &out.ParticipantID, &out.Epoch, &out.PublicKey, &out.Algorithm, &out.CreatedAt)
	return out, wrap("announce e2ee key", err)
}

// ListE2EEKeys returns all public keys announced for a session, oldest first.
func (s *Store) ListE2EEKeys(ctx context.Context, sessionID uuid.UUID) ([]*model.E2EEKey, error) {
	rows, err := s.q.QueryContext(ctx, `
		SELECT id, session_id, participant_id, epoch, public_key, algorithm, created_at
		FROM media_e2ee_keys WHERE session_id = $1 ORDER BY created_at, id`, sessionID)
	if err != nil {
		return nil, wrap("list e2ee keys", err)
	}
	defer rows.Close()
	var out []*model.E2EEKey
	for rows.Next() {
		k := &model.E2EEKey{}
		if err := rows.Scan(&k.ID, &k.SessionID, &k.ParticipantID, &k.Epoch, &k.PublicKey, &k.Algorithm, &k.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// DeleteE2EEKeys purges all public keys for a session (called on session end).
func (s *Store) DeleteE2EEKeys(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `DELETE FROM media_e2ee_keys WHERE session_id = $1`, sessionID)
	return wrap("delete e2ee keys", err)
}

// ActiveAnnouncements returns a single snapshot of latest epoch values. A
// participant leaving, being removed or switching sessions cannot renew a proof.
func (s *Store) ActiveAnnouncements(ctx context.Context, project, session uuid.UUID) (map[uuid.UUID]model.E2EEKey, error) {
	rows, err := s.q.QueryContext(ctx, `
 SELECT DISTINCT ON(k.participant_id) k.id,k.participant_id,k.epoch,k.algorithm,k.public_key
 FROM media_e2ee_keys k
 JOIN live_sessions s ON s.id=k.session_id
 JOIN live_participants p ON p.id=k.participant_id AND p.session_id=s.id AND p.project_id=s.project_id
 WHERE s.project_id=$1 AND s.id=$2 AND s.status IN ('live','waiting')
 AND p.status IN ('ready','joined') AND p.user_id IS NOT NULL
 ORDER BY k.participant_id,k.epoch DESC`, project, session)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	current := map[uuid.UUID]model.E2EEKey{}
	for rows.Next() {
		var k model.E2EEKey
		if err := rows.Scan(&k.ID, &k.ParticipantID, &k.Epoch, &k.Algorithm, &k.PublicKey); err != nil {
			return nil, err
		}
		current[k.ID] = k
	}
	return current, rows.Err()
}
