package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// RequestATStop is durable even when a dial response has not arrived yet.
// A pending stop is never equivalent to a carrier termination receipt.
func (s *Store) RequestATStop(ctx context.Context, leg *model.LiveSipLeg) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_sip_legs
 SET metadata=metadata||jsonb_build_object('at_stop_requested_at',clock_timestamp())
 WHERE id=$1 AND project_id=$2 AND session_id=$3 AND carrier_provider='africastalking'
 AND state NOT IN ('ended','failed') AND NOT metadata?'at_stop_requested_at'`, leg.ID, leg.ProjectID, leg.SessionID)
	return wrap("request carrier stop", err)
}

// ClaimATControl leases one action without holding locks over HTTP. Each
// retry receives a new attempt ID but uses the same leg/action idempotency key.
func (s *Store) ClaimATControl(ctx context.Context, project, attempt uuid.UUID) (*model.LiveSipLeg, error) {
	var leg model.LiveSipLeg
	err := scanSipLeg(s.q.QueryRowContext(ctx, `UPDATE live_sip_legs SET
 metadata=metadata||CASE WHEN state NOT IN ('ended','failed') AND NOT metadata?'at_stop_requested_at'
 THEN jsonb_build_object('at_stop_requested_at',clock_timestamp()) ELSE '{}'::jsonb END||jsonb_build_object('at_attempt',$2::uuid,'at_retry_at',clock_timestamp()+interval '15 seconds')
 WHERE id=(SELECT l.id FROM live_sip_legs l JOIN live_sessions r ON r.id=l.session_id AND r.project_id=l.project_id
 JOIN projects p ON p.id=l.project_id
 WHERE l.project_id=$1 AND l.carrier_provider='africastalking' AND l.direction='outbound'
 AND l.metadata->>'at_account'='sandbox' AND l.carrier_ref<>'' AND NOT l.metadata?'at_settlement'
 AND (l.metadata?'at_stop_requested_at' OR l.state IN ('ended','failed') OR r.status<>'live'
 OR p.is_archived OR p.status<>'active' OR l.created_at<=statement_timestamp()-interval '1 hour')
 AND coalesce((l.metadata->>'at_retry_at')::timestamptz,'-infinity')<=statement_timestamp()
 AND NOT EXISTS(SELECT 1 FROM live_sip_legs d WHERE d.carrier_provider='africastalking' AND d.carrier_ref=l.carrier_ref AND d.id<>l.id)
 ORDER BY (l.metadata->>'at_retry_at')::timestamptz NULLS FIRST,l.created_at,l.id LIMIT 1 FOR UPDATE OF l SKIP LOCKED)
 RETURNING `+sipLegCols, project, attempt), &leg)
	if err != nil {
		return nil, wrap("claim carrier control", notFound(err))
	}
	return &leg, nil
}

// SettleAT records a single authenticated final charge. A competing webhook
// can establish the same state, but a contradictory terminal receipt cannot
// change the call outcome. Duration observed locally is independent of billing.
func (s *Store) SettleAT(ctx context.Context, leg *model.LiveSipLeg, attempt uuid.UUID, state model.SipLegState, currency string, micros, seconds int64) (bool, error) {
	if leg.CarrierRef == nil || (state != model.SipLegStateEnded && state != model.SipLegStateFailed) || micros < 0 || seconds < 0 {
		return false, ErrNotFound
	}
	changed := false
	err := s.Tx(ctx, func(tx *Store) error {
		_, e := tx.UpdateSipLegState(ctx, leg.ID, state, leg.CarrierRef)
		if e != nil && !errors.Is(e, ErrNotFound) {
			return e
		}
		changed = e == nil
		res, e := tx.q.ExecContext(ctx, `UPDATE live_sip_legs l SET metadata=(metadata-'at_attempt'-'at_retry_at')||
 jsonb_build_object('at_settlement',jsonb_build_object('currency',$6::text,'amount_micros',$7::bigint,'billed_seconds',$8::bigint,'received_at',clock_timestamp()))
 WHERE id=$1 AND project_id=$2 AND session_id=$3 AND carrier_ref=$4 AND metadata->>'at_attempt'=$5
 AND carrier_provider='africastalking' AND metadata->>'at_account'='sandbox' AND NOT metadata?'at_settlement'
 AND (metadata->>'at_retry_at')::timestamptz>clock_timestamp() AND state=$9 AND NOT EXISTS(SELECT 1 FROM live_sip_legs d WHERE d.carrier_provider='africastalking' AND d.carrier_ref=l.carrier_ref AND d.id<>l.id)`, leg.ID, leg.ProjectID, leg.SessionID, *leg.CarrierRef, attempt.String(), currency, micros, seconds, string(state))
		if e != nil {
			return e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return ErrNotFound
		}
		return nil
	})
	return err == nil && changed, err
}

// DeferATControl records an unconfirmed exchange while retaining the
// retry deadline. A crashed worker instead loses its lease at that deadline.
func (s *Store) DeferATControl(ctx context.Context, id, attempt uuid.UUID) error {
	res, err := s.q.ExecContext(ctx, `UPDATE live_sip_legs SET metadata=(metadata-'at_attempt')||
 jsonb_build_object('at_unconfirmed_at',clock_timestamp())
 WHERE id=$1 AND carrier_provider='africastalking' AND metadata->>'at_attempt'=$2
 AND (metadata->>'at_retry_at')::timestamptz>clock_timestamp() AND NOT metadata?'at_settlement'`, id, attempt.String())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}
