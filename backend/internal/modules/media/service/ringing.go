package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	notificationdto "superso.io/core/internal/modules/notification/dto"
)

// The Notification Engine owns queueing and device/provider credentials.
// In-app works without a provider. External wakeups require operator opt-in.
type NotificationQueue interface {
	Send(context.Context, uuid.UUID, notificationdto.SendNotificationRequest) (*notificationdto.SendNotificationResponse, error)
}

type callQueue struct {
	queue NotificationQueue
	push  bool
}

func (s *MediaServices) SetCallQueue(q NotificationQueue, push bool) {
	s.notif = &callQueue{q, push}
}

func (s *MediaServices) notifyCall(ctx context.Context, inv *model.LiveCallInvite) {
	if s.notif == nil || s.users == nil {
		return
	}
	uid, err := uuid.Parse(inv.InviteeID)
	if err != nil {
		return
	}
	user, err := s.users.LookupUser(ctx, uid, inv.ProjectID)
	if err != nil || user == nil {
		return
	}
	deadline, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := s.notif.NotifyCall(deadline, inv); err != nil {
		slog.Error("call notification not queued", "invite_id", inv.ID, "state", inv.Status, "error", err)
	}
}

func (q *callQueue) NotifyCall(ctx context.Context, inv *model.LiveCallInvite) error {
	action := "dismiss"
	title := "Call " + string(inv.Status)
	if !inv.Status.IsTerminal() {
		action = "ring"
		title = "Incoming call"
	}
	channels := []string{"inapp"}
	if q.push {
		channels = append(channels, "push")
	}
	var failures []error
	for _, channel := range channels {
		_, err := q.queue.Send(ctx, inv.ProjectID, notificationdto.SendNotificationRequest{
			Channel: channel, Source: "system", RecipientID: inv.InviteeID, Subject: title, Body: title, Category: "media.call",
			EventKey: "media.call." + action,
			Metadata: map[string]any{"session_id": inv.SessionID, "invite_id": inv.ID, "state": inv.Status, "action": action, "deadline": inv.RingDeadline, "collapse_key": inv.ID.String()},
		})
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
