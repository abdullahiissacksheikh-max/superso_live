package service

import (
	"context"
	"github.com/google/uuid"
	"log/slog"
	"time"

	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// ── F06 calling lifecycle ─────────────────────────────────────────────────────

// RingDeadline is the default duration a call invite waits for a decision.
const RingDeadline = 60 * time.Second

// NotificationSender is the minimal interface the calling service needs
// to deliver ring notifications. It is intentionally narrow — the full
// notification module is not imported to avoid circular dependencies.
type NotificationSender interface {
	NotifyCall(context.Context, *model.LiveCallInvite) error
}

// SetNotificationSender wires an optional notification sender (best-effort ring delivery).
func (s *MediaServices) SetNotificationSender(n NotificationSender) {
	s.notif = n
}

// invite key injected into MediaServices — see services.go for field declaration.

// createCallInvites is called at session creation time (mode=call).
// It creates one LiveCallInvite per subject and fires ring notifications.
// Errors are non-fatal for the session creation path.
func (s *MediaServices) createCallInvites(ctx context.Context, sess *model.LiveSession, callerName string, subjects []string, deadline time.Duration) {
	if deadline <= 0 {
		deadline = RingDeadline
	}
	ringAt := s.now().Add(deadline)
	seen := map[string]bool{}
	for _, subjectID := range subjects {
		if id, err := uuid.Parse(subjectID); err == nil {
			subjectID = id.String()
		}
		if seen[subjectID] {
			continue
		}
		seen[subjectID] = true
		if subjectID == "" {
			continue
		}
		inv := &model.LiveCallInvite{
			SessionID:    sess.ID,
			ProjectID:    sess.ProjectID,
			InviteeID:    subjectID,
			Status:       model.InviteStatusPending,
			RingDeadline: ringAt,
		}
		created, err := s.store.CreateCallInvite(ctx, inv)
		if err != nil {
			slog.Warn("media: calling: failed to create invite", "session", sess.ID, "invitee", subjectID, "error", err)
			continue
		}
		s.emit(sess.ProjectID, sess.ID, EvCallInvited, map[string]interface{}{
			"invite_id":  created.ID,
			"invitee_id": subjectID,
			"deadline":   ringAt,
		})
		s.notifyCall(ctx, created)
	}
}

// AcceptCall moves the recipient's pending invite to accepted and returns the
// invite; called from the SelfAcceptCall permission action.
func (s *MediaServices) AcceptCall(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant) error {
	if p.UserID == nil {
		return mediaerr.New(mediaerr.CodeInvalidRequest, "accept-call requires an authenticated participant")
	}
	inv, err := s.store.FindPendingInviteForUser(ctx, sess.ID, (*p.UserID).String())
	if err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeInvalidState, "no pending call invite found for this participant")
		}
		return internal(err, "find call invite")
	}
	updated, err := s.store.TransitionCallInvite(ctx, inv.ID, model.InviteStatusAccepted)
	if err == repository.ErrNotFound {
		return mediaerr.New(mediaerr.CodeInvalidState, "invitation already decided or expired")
	}
	if err != nil {
		return internal(err, "accept call invite")
	}
	s.notifyCall(ctx, updated)
	s.emit(sess.ProjectID, sess.ID, EvCallAccepted, map[string]interface{}{
		"invite_id":      inv.ID,
		"invitee_id":     inv.InviteeID,
		"participant_id": p.ID,
	})
	return nil
}

// DeclineCall moves the recipient's pending invite to declined; called from
// the SelfDeclineCall permission action.
func (s *MediaServices) DeclineCall(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant) error {
	if p.UserID == nil {
		return mediaerr.New(mediaerr.CodeInvalidRequest, "decline-call requires an authenticated participant")
	}
	inv, err := s.store.FindPendingInviteForUser(ctx, sess.ID, (*p.UserID).String())
	if err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeInvalidState, "no pending call invite found for this participant")
		}
		return internal(err, "find call invite")
	}
	updated, err := s.store.TransitionCallInvite(ctx, inv.ID, model.InviteStatusDeclined)
	if err == repository.ErrNotFound {
		return mediaerr.New(mediaerr.CodeInvalidState, "invitation already decided or expired")
	}
	if err != nil {
		return internal(err, "decline call invite")
	}
	s.notifyCall(ctx, updated)
	s.emit(sess.ProjectID, sess.ID, EvCallDeclined, map[string]interface{}{
		"invite_id":      inv.ID,
		"invitee_id":     inv.InviteeID,
		"participant_id": p.ID,
	})
	return nil
}

// cancelCallInvites is called when a call session is ended by the host (cancel).
func (s *MediaServices) cancelCallInvites(ctx context.Context, sess *model.LiveSession) {
	cancelled, err := s.store.CancelSessionInvites(ctx, sess.ID)
	if err != nil {
		slog.Warn("media: calling: failed to cancel invites", "session", sess.ID, "error", err)
		return
	}
	for i := range cancelled {
		s.notifyCall(ctx, &cancelled[i])
	}
	s.emit(sess.ProjectID, sess.ID, EvCallCancelled, nil)
}

// sweepCallInvites expires any past-deadline invites and fires missed events.
// It is safe to call concurrently; each update is atomic at the DB level.
func (s *MediaServices) sweepCallInvites() {
	ctx := bg()
	expired, err := s.store.ExpireCallInvites(ctx, s.now())
	if err != nil {
		slog.Warn("media: calling: invite sweep failed", "error", err)
		return
	}
	for _, inv := range expired {
		s.notifyCall(ctx, &inv)
		s.emit(inv.ProjectID, inv.SessionID, EvCallMissed, map[string]interface{}{
			"invite_id":  inv.ID,
			"invitee_id": inv.InviteeID,
		})
	}
}

// StartCallInviteSweeper runs a background goroutine that expires overdue invites.
func (s *MediaServices) StartCallInviteSweeper() {
	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for range t.C {
			s.sweepCallInvites()
		}
	}()
}
