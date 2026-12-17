package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	dbrepo "superso.io/core/internal/modules/database/repository"
	rtengine "superso.io/core/internal/modules/realtime/engine"
)

type outboxHubProbe struct {
	requests []rtengine.BroadcastRequest
	failAt   int
}

func (h *outboxHubProbe) BroadcastDatabaseAndWait(_ context.Context, r rtengine.BroadcastRequest) error {
	h.requests = append(h.requests, r)
	if len(h.requests) == h.failAt {
		return errors.New("synthetic backpressure")
	}
	return nil
}

func TestOutboxBridgePreservesIdentityOwnershipAndRetry(t *testing.T) {
	p := uuid.New()
	owner := "user-A"
	event := &dbrepo.DocumentRealtimeEvent{ID: uuid.New(), ProjectID: p, Collection: "notes", DocID: "record", EventType: "database.document.deleted", Document: &model.Document{ID: uuid.New(), ProjectID: p, Collection: "notes", DocID: "record", Path: "notes/record", CreatedBy: &owner, Data: map[string]interface{}{"private": "synthetic"}, UpdatedAt: time.Now()}}
	h := &outboxHubProbe{failAt: 2}
	publish := databaseOutboxPublisher(h)
	if err := publish(context.Background(), event); err == nil {
		t.Fatal("partial dispatch was acknowledged")
	}
	h.failAt = 0
	if err := publish(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if len(h.requests) != 4 {
		t.Fatal("both channels were not retried")
	}
	for i, r := range h.requests {
		if r.ProjectID != p || r.Doc == nil || r.Doc.CreatedBy != owner || r.Doc.Data["private"] != "synthetic" {
			t.Fatal("ownership boundary lost")
		}
		payload := r.Data.(map[string]interface{})
		if payload["event_id"] != event.ID.String() {
			t.Fatal("retry event identity changed")
		}
		expected := "database:notes"
		if i%2 == 1 {
			expected += "/record"
		}
		if r.Channel != expected {
			t.Fatalf("wrong channel: %s", r.Channel)
		}
	}
	bad := *event
	bad.ProjectID = uuid.New()
	if err := publish(context.Background(), &bad); err == nil {
		t.Fatal("foreign document accepted")
	}
	if len(h.requests) != 4 {
		t.Fatal("invalid event reached hub")
	}
}
