package engine

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestMediaChannelSubscriptionRequiresAuthorization: when a MediaChannelAuthorizer
// is installed, subscribing to media.<sessionId> is denied for non-participants
// and allowed for admitted ones.
func TestMediaChannelSubscriptionRequiresAuthorization(t *testing.T) {
	hub := NewHub(nil)
	d := NewDispatcher(hub)

	sessionID := uuid.New()
	allowedUser := "user-admitted"
	deniedUser := "user-not-participant"

	hub.SetMediaChannelAuthorizer(func(ctx context.Context, projectID, sid uuid.UUID, userID *string) bool {
		if sid != sessionID {
			return false
		}
		if userID == nil {
			return false
		}
		return *userID == allowedUser
	})

	channel := "media." + sessionID.String()
	projectID := uuid.New()

	// Allowed participant — must receive subscribed.
	admitted := &Client{ID: "admitted", ProjectID: projectID, UserID: &allowedUser, send: make(chan []byte, 8), channels: map[string]struct{}{}}
	d.Handle(admitted, InboundMessage{Type: "subscribe", Channel: channel, ID: "r1"})
	select {
	case raw := <-admitted.send:
		var out OutboundMessage
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		if out.Type != "subscribed" {
			t.Fatalf("admitted user denied: %s", raw)
		}
	case <-time.After(time.Second):
		t.Fatal("no response for admitted user")
	}

	// Non-participant — must receive ACCESS_DENIED.
	denied := &Client{ID: "denied", ProjectID: projectID, UserID: &deniedUser, send: make(chan []byte, 8), channels: map[string]struct{}{}}
	d.Handle(denied, InboundMessage{Type: "subscribe", Channel: channel, ID: "r2"})
	select {
	case raw := <-denied.send:
		var out OutboundMessage
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		if out.Code != "ACCESS_DENIED" {
			t.Fatalf("non-participant got unexpected response: %s", raw)
		}
	case <-time.After(time.Second):
		t.Fatal("no response for denied user")
	}

	// Anonymous client — must receive ACCESS_DENIED.
	anon := &Client{ID: "anon", ProjectID: projectID, UserID: nil, send: make(chan []byte, 8), channels: map[string]struct{}{}}
	d.Handle(anon, InboundMessage{Type: "subscribe", Channel: channel, ID: "r3"})
	select {
	case raw := <-anon.send:
		var out OutboundMessage
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		if out.Code != "ACCESS_DENIED" {
			t.Fatalf("anonymous client got unexpected response: %s", raw)
		}
	case <-time.After(time.Second):
		t.Fatal("no response for anonymous client")
	}
}

// TestMediaChannelMalformedID: subscribing to media.<non-uuid> is rejected.
func TestMediaChannelMalformedID(t *testing.T) {
	hub := NewHub(nil)
	d := NewDispatcher(hub)
	projectID := uuid.New()
	c := &Client{ID: "c1", ProjectID: projectID, send: make(chan []byte, 8), channels: map[string]struct{}{}}
	d.Handle(c, InboundMessage{Type: "subscribe", Channel: "media.not-a-uuid", ID: "r1"})
	select {
	case raw := <-c.send:
		var out OutboundMessage
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		if out.Code != "CHANNEL_INVALID" {
			t.Fatalf("expected CHANNEL_INVALID, got: %s", raw)
		}
	case <-time.After(time.Second):
		t.Fatal("no response")
	}
}

// TestMediaChannelsAreServerOnly: a client cannot publish on media.* (or
// database:*) channels — forged Media events (e.g. participant_kicked) would
// mislead every other participant of the session.
func TestMediaChannelsAreServerOnly(t *testing.T) {
	hub := NewHub(nil)
	d := NewDispatcher(hub)
	c := &Client{ID: "c1", ProjectID: uuid.New(), send: make(chan []byte, 8), channels: map[string]struct{}{}}
	for _, ch := range []string{"media." + uuid.NewString(), "database:posts"} {
		d.Handle(c, InboundMessage{Type: "publish", Channel: ch, Event: "participant_kicked", Data: json.RawMessage(`{}`), ID: "r1"})
		select {
		case raw := <-c.send:
			var out OutboundMessage
			if err := json.Unmarshal(raw, &out); err != nil {
				t.Fatal(err)
			}
			if out.Type != "error" || out.Code != "CHANNEL_READONLY" {
				t.Fatalf("%s: publish accepted: %s", ch, raw)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: no response", ch)
		}
	}
}
