package repository

import (
	"context"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// Reserve the signed Call-ID before any guest admission. Replays remain
// rejected across restarts. Serialize concurrent arrivals on the session.
func (s *Store) ReserveInbound(ctx context.Context, project, session uuid.UUID, number, ref string) (*model.LiveSipLeg, error) {
	var out *model.LiveSipLeg
	err := s.Tx(ctx, func(tx *Store) error {
		var one int
		if err := tx.q.QueryRowContext(ctx, `SELECT 1 FROM live_sessions WHERE project_id=$1 AND id=$2 AND status='live' AND guest_allowed AND NOT waiting_room AND NOT room_locked AND archived_at IS NULL AND password_hash IS NULL AND current_setting('transaction_isolation')='read committed' FOR UPDATE`, project, session).Scan(&one); err != nil {
			return err
		}
		var allowed bool
		if err := tx.q.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE carrier_ref=$2)=0 AND count(*) FILTER(WHERE created_at>=clock_timestamp()-interval '1 hour')<5 FROM live_sip_legs WHERE session_id=$1 AND direction='inbound' AND carrier_provider='local-sip'`, session, ref).Scan(&allowed); err != nil {
			return err
		}
		if !allowed {
			return ErrCarrierBudget
		}
		var err error
		out, err = tx.insertSipLeg(ctx, model.LiveSipLeg{SessionID: session, ProjectID: project, Direction: model.SipDirectionInbound, PhoneNumber: number, State: model.SipLegStateRinging, CarrierProvider: "local-sip", CarrierRef: &ref})
		return err
	})
	return out, err
}
