package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const viewerLeaseCols = `id, session_id, project_id, participant_id, delivery_type,
	state, lease_token, expires_at, job_id, created_at, revoked_at`

func scanLease(row scanner, l *model.LiveViewerLease) error {
	return row.Scan(
		&l.ID, &l.SessionID, &l.ProjectID, &l.ParticipantID, &l.DeliveryType,
		&l.State, &l.LeaseToken, &l.ExpiresAt, &l.JobID, &l.CreatedAt, &l.RevokedAt,
	)
}

// CreateViewerLease inserts a new active viewer lease.
func (s *Store) CreateViewerLease(ctx context.Context, l *model.LiveViewerLease) (*model.LiveViewerLease, error) {
	out := &model.LiveViewerLease{}
	err := scanLease(s.q.QueryRowContext(ctx, `
		INSERT INTO live_viewer_leases
		    (session_id, project_id, participant_id, delivery_type, job_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+viewerLeaseCols,
		l.SessionID, l.ProjectID, l.ParticipantID, string(l.DeliveryType), l.JobID), out)
	return out, wrap("create viewer lease", err)
}

// GetViewerLeaseByToken returns an active lease by its token.
func (s *Store) GetViewerLeaseByToken(ctx context.Context, token string) (*model.LiveViewerLease, error) {
	out := &model.LiveViewerLease{}
	err := scanLease(s.q.QueryRowContext(ctx,
		`SELECT `+viewerLeaseCols+` FROM live_viewer_leases WHERE lease_token = $1 AND state = 'active'`,
		token), out)
	if err != nil {
		return nil, wrap("get viewer lease", notFound(err))
	}
	return out, nil
}

// RenewViewerLease extends an active lease by 30 seconds.
func (s *Store) RenewViewerLease(ctx context.Context, token string) (*model.LiveViewerLease, error) {
	out := &model.LiveViewerLease{}
	err := scanLease(s.q.QueryRowContext(ctx, `
		UPDATE live_viewer_leases
		SET expires_at = NOW() + INTERVAL '30 seconds'
		WHERE lease_token = $1 AND state = 'active' AND expires_at > NOW()
		RETURNING `+viewerLeaseCols, token), out)
	if err != nil {
		return nil, wrap("renew viewer lease", notFound(err))
	}
	return out, nil
}

// RevokeViewerLease marks a lease as revoked.
func (s *Store) RevokeViewerLease(ctx context.Context, token string) error {
	now := time.Now()
	res, err := s.q.ExecContext(ctx,
		`UPDATE live_viewer_leases SET state = 'revoked', revoked_at = $1
		 WHERE lease_token = $2 AND state = 'active'`, now, token)
	if err != nil {
		return wrap("revoke viewer lease", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ExpireViewerLeases marks all active leases past their expiry as expired.
func (s *Store) ExpireViewerLeases(ctx context.Context) (int64, error) {
	res, err := s.q.ExecContext(ctx,
		`UPDATE live_viewer_leases SET state = 'expired'
		 WHERE state = 'active' AND expires_at < NOW()`)
	if err != nil {
		return 0, wrap("expire viewer leases", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// RevokeSessionLeases revokes all active leases for a session (on session end).
func (s *Store) RevokeSessionLeases(ctx context.Context, sessionID uuid.UUID) error {
	now := time.Now()
	_, err := s.q.ExecContext(ctx,
		`UPDATE live_viewer_leases SET state = 'revoked', revoked_at = $1
		 WHERE session_id = $2 AND state = 'active'`, now, sessionID)
	return wrap("revoke session leases", err)
}
