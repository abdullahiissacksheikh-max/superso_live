package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const sipLegCols = `id, session_id, project_id, direction, phone_number, display_name, state, carrier_ref, carrier_provider, metadata, created_at, updated_at`

func scanSipLeg(row scanner, leg *model.LiveSipLeg) error {
	var metadata []byte
	err := row.Scan(
		&leg.ID, &leg.SessionID, &leg.ProjectID,
		&leg.Direction, &leg.PhoneNumber, &leg.DisplayName,
		&leg.State, &leg.CarrierRef, &leg.CarrierProvider,
		&metadata, &leg.CreatedAt, &leg.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if metadata != nil {
		leg.Metadata = json.RawMessage(metadata)
	} else {
		leg.Metadata = json.RawMessage("{}")
	}
	return nil
}

var ErrCarrierBudget = errors.New("carrier hourly call limit reached")

// Count all attempts, including terminal legs, across all API instances.
// The project row serializes carrier writers. Read the rolling window in a
// separate statement after locking so a waiter sees the previous commit.
const maxCarrierLegsPerSession = 5
const maxCarrierLegsPerProject = 30

// CreateSipLeg inserts a new SIP call leg.
func (s *Store) CreateSipLeg(ctx context.Context, leg *model.LiveSipLeg) (*model.LiveSipLeg, error) {
	if leg.CarrierProvider != "africastalking" {
		return s.insertSipLeg(ctx, *leg)
	}
	var out *model.LiveSipLeg
	err := s.Tx(ctx, func(tx *Store) error {
		var one int
		if e := tx.q.QueryRowContext(ctx, `SELECT 1 FROM projects p JOIN live_sessions l ON l.project_id=p.id
 WHERE p.id=$1 AND l.id=$2 AND p.status='active' AND NOT p.is_archived AND l.status='live'
 AND current_setting('transaction_isolation')='read committed' FOR UPDATE OF p FOR SHARE OF l`, leg.ProjectID, leg.SessionID).Scan(&one); e != nil {
			return wrap("lock carrier project", notFound(e))
		}
		var since time.Time
		if e := tx.q.QueryRowContext(ctx, "SELECT clock_timestamp()-interval '1 hour'").Scan(&since); e != nil {
			return e
		}
		inSession, inProject, e := tx.CountCarrierLegs(ctx, leg.ProjectID, leg.SessionID, since)
		if e != nil {
			return e
		}
		if inSession >= maxCarrierLegsPerSession || inProject >= maxCarrierLegsPerProject {
			return ErrCarrierBudget
		}
		out, e = tx.insertSipLeg(ctx, *leg)
		return e
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (s *Store) insertSipLeg(ctx context.Context, leg model.LiveSipLeg) (*model.LiveSipLeg, error) {
	if leg.Metadata == nil {
		leg.Metadata = json.RawMessage("{}")
	}
	if leg.CarrierProvider == "" {
		leg.CarrierProvider = "internal"
	}
	out := &model.LiveSipLeg{}
	err := scanSipLeg(s.q.QueryRowContext(ctx, `
		INSERT INTO live_sip_legs
		    (session_id, project_id, direction, phone_number, display_name, state, carrier_ref, carrier_provider, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9,statement_timestamp(),statement_timestamp())
		RETURNING `+sipLegCols,
		leg.SessionID, leg.ProjectID, string(leg.Direction),
		leg.PhoneNumber, leg.DisplayName, string(leg.State),
		leg.CarrierRef, leg.CarrierProvider, leg.Metadata), out)
	if err != nil {
		return nil, wrap("create sip leg", err)
	}
	return out, nil
}

// GetSipLeg returns a single SIP leg by ID.
func (s *Store) GetSipLeg(ctx context.Context, id uuid.UUID) (*model.LiveSipLeg, error) {
	out := &model.LiveSipLeg{}
	err := scanSipLeg(s.q.QueryRowContext(ctx,
		`SELECT `+sipLegCols+` FROM live_sip_legs WHERE id = $1`, id), out)
	if err != nil {
		return nil, wrap("get sip leg", notFound(err))
	}
	return out, nil
}

// ListSipLegs returns all SIP legs for a session.
func (s *Store) ListSipLegs(ctx context.Context, sessionID uuid.UUID) ([]*model.LiveSipLeg, error) {
	rows, err := s.q.QueryContext(ctx,
		`SELECT `+sipLegCols+` FROM live_sip_legs WHERE session_id = $1 ORDER BY created_at`, sessionID)
	if err != nil {
		return nil, wrap("list sip legs", err)
	}
	defer rows.Close()
	var out []*model.LiveSipLeg
	for rows.Next() {
		leg := &model.LiveSipLeg{}
		if err := scanSipLeg(rows, leg); err != nil {
			return nil, wrap("scan sip leg", err)
		}
		out = append(out, leg)
	}
	return out, rows.Err()
}

// UpdateSipLegState transitions a SIP leg to a new state, optionally setting the carrier ref.
func (s *Store) UpdateSipLegState(ctx context.Context, id uuid.UUID, state model.SipLegState, carrierRef *string) (*model.LiveSipLeg, error) {
	now := time.Now()
	var out model.LiveSipLeg
	var err error
	if carrierRef != nil {
		err = scanSipLeg(s.q.QueryRowContext(ctx, `
			UPDATE live_sip_legs SET metadata=metadata || CASE
 WHEN $2='connected' THEN jsonb_build_object('connected_at',clock_timestamp())
 WHEN $2 IN ('ended','failed') THEN jsonb_build_object('terminal_at',clock_timestamp(),
 'connected_ms',CASE WHEN state='connected' THEN greatest(0,(extract(epoch from(clock_timestamp()-
 coalesce((metadata->>'connected_at')::timestamptz,updated_at)))*1000)::bigint) ELSE 0 END)
 ELSE '{}'::jsonb END,state = $2, carrier_ref = $3, updated_at = $4
			WHERE id = $1 AND state NOT IN ('ended','failed')
 AND (carrier_ref IS NULL OR carrier_ref=$3)
 AND state<>$2 AND (state != 'connected' OR $2 NOT IN ('connected','ringing')) RETURNING `+sipLegCols,
			id, string(state), *carrierRef, now), &out)
	} else {
		err = scanSipLeg(s.q.QueryRowContext(ctx, `
			UPDATE live_sip_legs SET metadata=metadata || CASE
 WHEN $2='connected' THEN jsonb_build_object('connected_at',clock_timestamp())
 WHEN $2 IN ('ended','failed') THEN jsonb_build_object('terminal_at',clock_timestamp(),
 'connected_ms',CASE WHEN state='connected' THEN greatest(0,(extract(epoch from(clock_timestamp()-
 coalesce((metadata->>'connected_at')::timestamptz,updated_at)))*1000)::bigint) ELSE 0 END)
 ELSE '{}'::jsonb END,state = $2, updated_at = $3
			WHERE id = $1 AND state NOT IN ('ended','failed')
 AND state<>$2 AND (state != 'connected' OR $2 NOT IN ('connected','ringing')) RETURNING `+sipLegCols,
			id, string(state), now), &out)
	}
	if err != nil {
		return nil, wrap("update sip leg state", notFound(err))
	}
	return &out, nil
}

// GetSipLegByCarrierRef returns the SIP leg whose carrier_ref matches the given value.
// Used by the Africa's Talking webhook to correlate AT sessionId with our internal leg.
func (s *Store) GetSipLegByCarrierRef(ctx context.Context, carrierRef string) (*model.LiveSipLeg, error) {
	out := &model.LiveSipLeg{}
	err := scanSipLeg(s.q.QueryRowContext(ctx,
		`SELECT `+sipLegCols+` FROM live_sip_legs WHERE carrier_ref = $1 AND carrier_provider='africastalking' AND $1<>''
 AND (SELECT count(*) FROM live_sip_legs WHERE carrier_provider='africastalking' AND carrier_ref=$1)=1`,
		carrierRef), out)
	if err != nil {
		return nil, wrap("get sip leg by carrier ref", notFound(err))
	}
	return out, nil
}

// SetSipLegCarrierRef updates the carrier_ref of a SIP leg after the carrier
// assigns a session/call ID asynchronously.
func (s *Store) SetSipLegCarrierRef(ctx context.Context, id uuid.UUID, carrierRef string) error {
	now := time.Now()
	_, err := s.q.ExecContext(ctx, `
		UPDATE live_sip_legs SET carrier_ref = $2, updated_at = $3
 WHERE id = $1 AND carrier_provider='africastalking' AND state NOT IN ('ended','failed') AND carrier_ref IS NULL AND $2<>''`, id, carrierRef, now)
	return wrap("set sip leg carrier ref", err)
}

// HangupSipLeg sets a SIP leg state to ended.
func (s *Store) HangupSipLeg(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	res, err := s.q.ExecContext(ctx, `
		UPDATE live_sip_legs SET state = 'ended', updated_at = $2
		WHERE id = $1 AND state NOT IN ('ended','failed')`,
		id, now)
	if err != nil {
		return wrap("hangup sip leg", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// Either not found or already terminal — check existence
		var dummy sql.NullString
		err2 := s.q.QueryRowContext(ctx, `SELECT id FROM live_sip_legs WHERE id = $1`, id).Scan(&dummy)
		if err2 != nil {
			return ErrNotFound
		}
		return nil // already ended/failed — idempotent
	}
	return nil
}

// CountCarrierLegs counts the billable legs created since a time, in one
// session and in its whole project.
func (s *Store) CountCarrierLegs(ctx context.Context, projectID, sessionID uuid.UUID, since time.Time) (inSession, inProject int, err error) {
	err = s.q.QueryRowContext(ctx, `
		SELECT count(*) FILTER (WHERE session_id = $2), count(*)
		FROM live_sip_legs WHERE project_id = $1 AND carrier_provider = 'africastalking' AND created_at >= $3`,
		projectID, sessionID, since).Scan(&inSession, &inProject)
	return inSession, inProject, wrap("count carrier legs", err)
}
