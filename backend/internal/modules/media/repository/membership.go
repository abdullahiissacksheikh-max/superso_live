package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// BindMemberKey serializes per-participant rotations and refuses downgrade or
// replacement of a still-valid signed epoch. Repeating the latest key is safe.
func (s *Store) BindMemberKey(ctx context.Context, project uuid.UUID, key *model.E2EEKey) (*model.E2EEKey, error) {
	var saved *model.E2EEKey
	err := s.Tx(ctx, func(tx *Store) error {
		var one int
		err := tx.q.QueryRowContext(ctx, `
   SELECT 1 FROM live_sessions s JOIN live_participants p ON p.session_id=s.id AND p.project_id=s.project_id
   WHERE s.project_id=$1 AND s.id=$2 AND p.id=$3 AND s.status IN ('live','waiting')
   AND p.status IN ('ready','joined') AND p.user_id IS NOT NULL FOR UPDATE OF p`, project, key.SessionID, key.ParticipantID).Scan(&one)
		if err != nil {
			return notFound(err)
		}
		var epoch int
		var publicKey, algorithm string
		err = tx.q.QueryRowContext(ctx, `
   SELECT epoch,public_key,algorithm FROM media_e2ee_keys
   WHERE session_id=$1 AND participant_id=$2 ORDER BY epoch DESC LIMIT 1`, key.SessionID, key.ParticipantID).Scan(&epoch, &publicKey, &algorithm)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && (key.Epoch < epoch || key.Epoch == epoch && (key.PublicKey != publicKey || key.Algorithm != algorithm)) {
			return ErrUniqueViolation
		}
		saved, err = tx.AnnounceE2EEKey(ctx, key)
		return err
	})
	return saved, err
}
