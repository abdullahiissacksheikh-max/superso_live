package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// ── F06 calling lifecycle ─────────────────────────────────────────────────────

// CreateCallInvite inserts a new call invitation.
func (s *Store) CreateCallInvite(ctx context.Context, inv *model.LiveCallInvite) (*model.LiveCallInvite, error) {
	var out model.LiveCallInvite
	err := s.q.QueryRowContext(ctx, `
		INSERT INTO live_call_invites
		  (session_id, project_id, invitee_id, status, ring_deadline, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at`,
		inv.SessionID, inv.ProjectID, inv.InviteeID, inv.Status, inv.RingDeadline,
	).Scan(&out.ID, &out.SessionID, &out.ProjectID, &out.InviteeID, &out.Status, &out.RingDeadline, &out.DecidedAt, &out.CreatedAt)
	return &out, wrap("create call invite", err)
}

// GetCallInvite retrieves a single invite by its own id, constrained by session.
func (s *Store) GetCallInvite(ctx context.Context, sessionID, inviteID uuid.UUID) (*model.LiveCallInvite, error) {
	var out model.LiveCallInvite
	err := s.q.QueryRowContext(ctx, `
		SELECT id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at
		FROM live_call_invites WHERE id = $1 AND session_id = $2`, inviteID, sessionID,
	).Scan(&out.ID, &out.SessionID, &out.ProjectID, &out.InviteeID, &out.Status, &out.RingDeadline, &out.DecidedAt, &out.CreatedAt)
	if err != nil {
		return nil, wrap("get call invite", notFound(err))
	}
	return &out, nil
}

// ListCallInvites returns all invites for a session.
func (s *Store) ListCallInvites(ctx context.Context, sessionID uuid.UUID) ([]model.LiveCallInvite, error) {
	rows, err := s.q.QueryContext(ctx, `
		SELECT id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at
		FROM live_call_invites WHERE session_id = $1 ORDER BY created_at`, sessionID)
	if err != nil {
		return nil, wrap("list call invites", err)
	}
	defer rows.Close()
	var out []model.LiveCallInvite
	for rows.Next() {
		var inv model.LiveCallInvite
		if err := rows.Scan(&inv.ID, &inv.SessionID, &inv.ProjectID, &inv.InviteeID, &inv.Status, &inv.RingDeadline, &inv.DecidedAt, &inv.CreatedAt); err != nil {
			return nil, wrap("scan call invite", err)
		}
		out = append(out, inv)
	}
	return out, wrap("list call invites rows", rows.Err())
}

// FindPendingInviteForUser returns the pending/ringing invite for a given
// (session, invitee) pair, or ErrNotFound.
func (s *Store) FindPendingInviteForUser(ctx context.Context, sessionID uuid.UUID, inviteeID string) (*model.LiveCallInvite, error) {
	var out model.LiveCallInvite
	err := s.q.QueryRowContext(ctx, `
		SELECT id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at
		FROM live_call_invites
		WHERE session_id = $1 AND invitee_id = $2 AND status IN ('pending','ringing')
		ORDER BY created_at DESC LIMIT 1`, sessionID, inviteeID,
	).Scan(&out.ID, &out.SessionID, &out.ProjectID, &out.InviteeID, &out.Status, &out.RingDeadline, &out.DecidedAt, &out.CreatedAt)
	if err != nil {
		return nil, wrap("find pending invite", notFound(err))
	}
	return &out, nil
}

// TransitionCallInvite moves a single invite to a new status and sets decided_at
// when moving to a terminal state. Returns ErrNotFound if already in a terminal state.
func (s *Store) TransitionCallInvite(ctx context.Context, inviteID uuid.UUID, newStatus model.InviteStatus) (*model.LiveCallInvite, error) {
	now := time.Now()
	var decidedAt *time.Time
	if newStatus.IsTerminal() {
		decidedAt = &now
	}
	var out model.LiveCallInvite
	err := s.q.QueryRowContext(ctx, `
		UPDATE live_call_invites
		SET status = $2, decided_at = COALESCE($3, decided_at)
		WHERE id = $1 AND ring_deadline > clock_timestamp() AND status NOT IN ('accepted','declined','missed','cancelled','busy')
		RETURNING id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at`,
		inviteID, newStatus, decidedAt,
	).Scan(&out.ID, &out.SessionID, &out.ProjectID, &out.InviteeID, &out.Status, &out.RingDeadline, &out.DecidedAt, &out.CreatedAt)
	if err != nil {
		return nil, wrap("transition call invite", notFound(err))
	}
	return &out, nil
}

// CancelSessionInvites marks all pending/ringing invites for a session as cancelled.
func (s *Store) CancelSessionInvites(ctx context.Context, id uuid.UUID) ([]model.LiveCallInvite, error) {
	rows, err := s.q.QueryContext(ctx, `UPDATE live_call_invites SET status='cancelled',decided_at=NOW()
 WHERE session_id=$1 AND status IN ('pending','ringing')
 RETURNING id,session_id,project_id,invitee_id,status,ring_deadline,decided_at,created_at`, id)
	if err != nil {
		return nil, wrap("cancel session invites", err)
	}
	defer rows.Close()
	var out []model.LiveCallInvite
	for rows.Next() {
		var inv model.LiveCallInvite
		if err := rows.Scan(&inv.ID, &inv.SessionID, &inv.ProjectID, &inv.InviteeID, &inv.Status, &inv.RingDeadline, &inv.DecidedAt, &inv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

// ExpireCallInvites marks all past-deadline pending/ringing invites as missed.
// Returns the list of expired invites for event emission.
func (s *Store) ExpireCallInvites(ctx context.Context, now time.Time) ([]model.LiveCallInvite, error) {
	rows, err := s.q.QueryContext(ctx, `
		UPDATE live_call_invites
		SET status = 'missed', decided_at = $1
		WHERE ring_deadline <= $1 AND status IN ('pending','ringing')
		RETURNING id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at`,
		now)
	if err != nil {
		return nil, wrap("expire call invites", err)
	}
	defer rows.Close()
	var out []model.LiveCallInvite
	for rows.Next() {
		var inv model.LiveCallInvite
		if err := rows.Scan(&inv.ID, &inv.SessionID, &inv.ProjectID, &inv.InviteeID, &inv.Status, &inv.RingDeadline, &inv.DecidedAt, &inv.CreatedAt); err != nil {
			return nil, wrap("scan expired invite", err)
		}
		out = append(out, inv)
	}
	return out, wrap("expire call invites rows", rows.Err())
}
