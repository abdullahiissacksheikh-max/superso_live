package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDatabaseDurableBroadcastWaitsForDispatchAndPreservesFiltering(t *testing.T) {
	h := NewHub(nil)
	p := uuid.New()
	user := "owner"
	c := arch04Client(p, &user)
	h.SetDatabaseReadAuthorizer(func(context.Context, uuid.UUID, string, string, *string) bool { return true })
	h.SubscribeClient(c, "database:notes")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := h.BroadcastDatabaseAndWait(ctx, BroadcastRequest{ProjectID: p, Channel: "database:notes", Event: "database.document.deleted", Data: map[string]string{"event_id": "stable"}}); err != nil {
		t.Fatal(err)
	}
	message, ok := next(t, c)
	if !ok || message.Type != "event" {
		t.Fatalf("dispatch not acknowledged: %+v", message)
	}
	if err := h.BroadcastDatabaseAndWait(ctx, BroadcastRequest{ProjectID: p, Channel: "broadcast/test"}); err == nil {
		t.Fatal("accepted non-database request")
	}
}

func TestDatabaseDurableBroadcastBackpressureRemainsRetryable(t *testing.T) {
	// A deliberately stopped synthetic hub never accepts a request. Real hub
	// lifecycle behavior is covered by the normal engine fixture above.
	h := &Hub{broadcast: make(chan BroadcastRequest)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := h.BroadcastDatabaseAndWait(ctx, BroadcastRequest{ProjectID: uuid.New(), Channel: "database:notes"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("lost retryable deadline: %v", err)
	}
}
