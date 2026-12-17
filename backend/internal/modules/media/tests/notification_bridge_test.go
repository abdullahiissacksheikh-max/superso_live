package tests

import (
	"context"
	"github.com/google/uuid"
	authrepo "superso.io/core/internal/modules/auth/repository"
	dto "superso.io/core/internal/modules/notification/dto"
	notifications "superso.io/core/internal/modules/notification/service"
	"testing"
	"time"
)

func TestMediaCallQueue(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	caller, callee := newUser(t, e, a, "caller"), newUser(t, e, a, "callee")
	q := notifications.NewNotificationServices(e.db, authrepo.NewIntegrationRepository(e.db), testJWTSecret)
	e.svcs.SetCallQueue(q, false)
	defer e.svcs.SetNotificationSender(nil)
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Bearer: caller.Token, Body: map[string]any{"title": "ring demo", "session_mode": "call", "invite_subjects": []string{callee.ID.String(), callee.ID.String(), uuid.NewString()}}})
	expect(t, r, 201, "")
	var sess sessionDTO
	r.into(t, &sess)
	expect(t, do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", sess.ID), APIKey: a.WriteKey, Bearer: caller.Token}), 200, "")
	join := mustJoin(t, e, a, sess.ID, callee, nil)
	expect(t, do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/accept-call", sess.ID, join.Participant.ID), APIKey: a.WriteKey, PToken: join.Token}), 200, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	queued, n, err := q.ListQueue(ctx, a.ProjectID, dto.QueueFilter{Limit: 10})
	if err != nil || n != 2 {
		t.Fatalf("queued %d: %v", n, err)
	}
	actions := map[string]bool{}
	for _, row := range queued {
		if row.RecipientID != callee.ID.String() || row.Channel != "inapp" {
			t.Fatal("wrong recipient or channel")
		}
		actions[row.EventKey] = true
	}
	if !actions["media.call.ring"] || !actions["media.call.dismiss"] {
		t.Fatalf("actions: %v", actions)
	}
	q.StartQueueWorker(ctx)
	waitFor(t, 18*time.Second, "ring and dismissal in recipient inbox", func() bool {
		items, _, _, err := q.ListInApp(ctx, a.ProjectID, dto.InboxFilter{UserID: callee.ID.String(), Limit: 10})
		return err == nil && len(items) == 2
	})
}
