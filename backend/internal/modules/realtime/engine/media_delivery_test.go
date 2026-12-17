package engine

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMediaDeliveryRechecksAudienceAndOrder(t *testing.T) {
	hub := NewHub(nil)
	project, sid := uuid.New(), uuid.New()
	channel := "media." + sid.String()
	name := "member"
	active, anonymous, expired := arch04Client(project, &name), arch04Client(project, nil), arch04Client(project, &name)
	past := time.Now().Add(-time.Minute)
	expired.TokenExpiresAt = &past
	clients := []*Client{active, anonymous, expired}
	for _, c := range clients {
		hub.SubscribeClient(c, channel)
	}
	var public, removed atomic.Bool
	hub.SetMediaChannelAuthorizer(func(ctx context.Context, p, s uuid.UUID, id *string) bool {
		return p == project && s == sid && (public.Load() || !removed.Load() && id != nil && *id == name)
	})
	send := func(event string, audience ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := hub.BroadcastMediaAndWait(ctx, BroadcastRequest{ProjectID: project, Channel: channel, Event: event, AudienceUserIDs: audience}); err != nil {
			t.Fatal(err)
		}
	}
	for _, event := range []string{"first", "second"} {
		hub.Broadcast(BroadcastRequest{ProjectID: project, Channel: channel, Event: event})
	}
	send("third")
	for _, event := range []string{"first", "second", "third"} {
		if msg, ok := next(t, active); !ok || msg.Event != event {
			t.Fatal("event order lost", msg.Event)
		}
	}
	removed.Store(true)
	send("revoked")
	for _, c := range clients {
		if len(c.send) != 0 {
			t.Fatal("private event leaked")
		}
	}
	public.Store(true)
	send("public")
	for _, c := range clients {
		if msg, ok := next(t, c); !ok || msg.Event != "public" {
			t.Fatal("public delivery lost", msg.Event)
		}
	}
	send("target", name)
	if msg, ok := next(t, active); !ok || msg.Event != "target" || len(anonymous.send)+len(expired.send) > 0 {
		t.Fatal("audience filter violated")
	}
}

func TestMediaDeliveryCancellationDoesNotBlockHub(t *testing.T) {
	h := NewHub(nil)
	project := uuid.New()
	request := BroadcastRequest{ProjectID: project, Channel: "media." + uuid.NewString(), Event: "cancel"}
	c := arch04Client(project, nil)
	h.SubscribeClient(c, request.Channel)
	h.SubscribeClient(c, "unrelated")
	started, stopped := make(chan struct{}), make(chan struct{})
	h.SetMediaChannelAuthorizer(func(ctx context.Context, _, _ uuid.UUID, _ *string) bool {
		close(started)
		<-ctx.Done()
		close(stopped)
		return true // even a stale positive check must not dispatch
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ack := make(chan error, 1)
	go func() { ack <- h.BroadcastMediaAndWait(ctx, request) }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("authorization did not begin")
	}
	h.Broadcast(BroadcastRequest{ProjectID: project, Channel: "unrelated", Event: "ok"})
	if m, ok := next(t, c); !ok || m.Event != "ok" {
		t.Fatal("media authorization blocked hub")
	}
	cancel()
	select {
	case err := <-ack:
		if !errors.Is(err, context.Canceled) {
			t.Fatal("unexpected acknowledgement", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation not acknowledged")
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("media query still blocked")
	}
	h.SetMediaChannelAuthorizer(func(context.Context, uuid.UUID, uuid.UUID, *string) bool { return true })
	request.Event = "retry"
	retry, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if err := h.BroadcastMediaAndWait(retry, request); err != nil {
		t.Fatal(err)
	}
	if m, ok := next(t, c); !ok || m.Event != "retry" || len(c.send) != 0 {
		t.Fatal("canceled attempt leaked or blocked retry")
	}
}

func TestMediaUnsubscribeDuringAuthorization(t *testing.T) {
	h := NewHub(nil)
	project := uuid.New()
	channel := "media." + uuid.NewString()
	who := "member"
	c := arch04Client(project, &who)
	h.SubscribeClient(c, channel)
	entered, resume := make(chan struct{}), make(chan struct{})
	h.SetMediaChannelAuthorizer(func(ctx context.Context, _, _ uuid.UUID, _ *string) bool {
		close(entered)
		select {
		case <-resume:
			return true
		case <-ctx.Done():
			return false
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ack := make(chan error, 1)
	go func() {
		ack <- h.BroadcastMediaAndWait(ctx, BroadcastRequest{ProjectID: project, Channel: channel, Event: "private", AudienceUserIDs: []string{who}})
	}()
	select {
	case <-ctx.Done():
		t.Fatal("authorization did not start")
	case <-entered:
	}
	h.UnsubscribeClient(c, channel)
	close(resume)
	if err := <-ack; err != nil || len(c.send) != 0 {
		t.Fatal("event passed unsubscribe barrier", err)
	}
}
