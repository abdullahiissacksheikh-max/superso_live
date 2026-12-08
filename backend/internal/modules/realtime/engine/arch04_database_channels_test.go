package engine

// ARCH-04 (A0b): database:* subscriptions and deliveries follow the
// collection's read rules (authorizer injected in cmd/api/main.go).

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeRules struct {
	mu    sync.Mutex
	allow map[string]bool // "<collection>|<op>|<user or anon>"
	calls int
}

func (f *fakeRules) set(key string, v bool) { f.mu.Lock(); f.allow[key] = v; f.mu.Unlock() }
func (f *fakeRules) fn(_ context.Context, _ uuid.UUID, collection, op string, uid *string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	who := "anon"
	if uid != nil {
		who = *uid
	}
	return f.allow[collection+"|"+op+"|"+who]
}

func arch04Client(pid uuid.UUID, uid *string) *Client {
	return &Client{ID: uuid.NewString(), ProjectID: pid, UserID: uid, send: make(chan []byte, 32), channels: map[string]struct{}{}}
}

func next(t *testing.T, c *Client) (OutboundMessage, bool) {
	t.Helper()
	select {
	case raw := <-c.send:
		var m OutboundMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		return m, true
	case <-time.After(300 * time.Millisecond):
		return OutboundMessage{}, false
	}
}

func TestARCH04SubscribeFollowsReadRules(t *testing.T) {
	pid := uuid.New()
	alice := "alice"
	rules := &fakeRules{allow: map[string]bool{"notes|list|alice": true, "notes|read|alice": true}}
	hub := NewHub(nil)
	hub.SetDatabaseReadAuthorizer(rules.fn)
	d := NewDispatcher(hub)
	for _, tc := range []struct {
		name    string
		uid     *string
		channel string
		want    string
	}{
		{"anonymous collection", nil, "database:notes", "ACCESS_DENIED"},
		{"anonymous document", nil, "database:notes/d1", "ACCESS_DENIED"},
		{"signed-in collection", &alice, "database:notes", "subscribed"},
		{"signed-in document", &alice, "database:notes/d1", "subscribed"},
		{"other collection", &alice, "database:secrets", "ACCESS_DENIED"},
		{"malformed (empty collection)", &alice, "database:", "ACCESS_DENIED"},
		{"malformed (empty doc id)", &alice, "database:notes/", "ACCESS_DENIED"},
	} {
		c := arch04Client(pid, tc.uid)
		hub.databaseReadAllowed(c, tc.channel) // what the background goroutine does on a cache miss
		d.Handle(c, InboundMessage{Type: "subscribe", Channel: tc.channel, ID: "s"})
		m, ok := next(t, c)
		got := m.Type
		if m.Type == "error" {
			got = m.Code
		}
		if !ok || got != tc.want {
			t.Errorf("%s: want %s, got %+v", tc.name, tc.want, m)
		}
	}
}

func TestARCH04NoAuthorizerFailsClosed(t *testing.T) {
	hub := NewHub(nil)
	d := NewDispatcher(hub)
	u := "u"
	c := arch04Client(uuid.New(), &u)
	hub.databaseReadAllowed(c, "database:notes")
	d.Handle(c, InboundMessage{Type: "subscribe", Channel: "database:notes", ID: "s"})
	if m, _ := next(t, c); m.Code != "ACCESS_DENIED" {
		t.Fatalf("no authorizer: %+v", m)
	}
}

// Deliveries re-check the rule per subscriber: a later deny (rule change or
// role revocation) and an expired access token stop further events.
func TestARCH04DeliveryRechecksRules(t *testing.T) {
	pid := uuid.New()
	alice, bob := "alice", "bob"
	rules := &fakeRules{allow: map[string]bool{"notes|list|alice": true, "notes|list|bob": true}}
	hub := NewHub(nil)
	hub.SetDatabaseReadAuthorizer(rules.fn)
	a, b := arch04Client(pid, &alice), arch04Client(pid, &bob)
	hub.SubscribeClient(a, "database:notes")
	hub.SubscribeClient(b, "database:notes")
	ev := BroadcastRequest{ProjectID: pid, Channel: "database:notes", Event: "database.document.created", Data: map[string]string{"v": "1"}}

	hub.deliver(ev)
	if _, ok := next(t, a); !ok {
		t.Fatal("alice should receive while allowed")
	}
	if _, ok := next(t, b); !ok {
		t.Fatal("bob should receive while allowed")
	}

	rules.set("notes|list|bob", false) // revoked
	hub.dbAuthCacheMu.Lock()
	hub.dbAuthCache = map[string]databaseAuthEntry{} // revocation applies once the 2 s decision cache expires
	hub.dbAuthCacheMu.Unlock()
	hub.deliver(ev)
	if _, ok := next(t, a); !ok {
		t.Fatal("alice should still receive")
	}
	if m, ok := next(t, b); ok {
		t.Fatalf("bob received after revocation: %+v", m)
	}

	past := time.Now().Add(-time.Minute)
	a.TokenExpiresAt = &past // alice's token expired; anonymous is not allowed
	hub.deliver(ev)
	if m, ok := next(t, a); ok {
		t.Fatalf("alice received after token expiry: %+v", m)
	}
}

func TestARCH04OtherChannelsUnaffected(t *testing.T) {
	pid := uuid.New()
	hub := NewHub(nil) // no authorizer installed
	c := arch04Client(pid, nil)
	hub.SubscribeClient(c, "chat-room")
	hub.deliver(BroadcastRequest{ProjectID: pid, Channel: "chat-room", Event: "message", Data: map[string]string{"t": "hi"}})
	if _, ok := next(t, c); !ok {
		t.Fatal("custom channel delivery must not depend on database rules")
	}
}

// End-to-end through the event loop: a cache miss is decided in the
// background and the subscribe completes without blocking the loop.
func TestARCH04SubscribeAsyncPath(t *testing.T) {
	pid := uuid.New()
	alice := "alice"
	rules := &fakeRules{allow: map[string]bool{"notes|list|alice": true}}
	hub := NewHub(nil)
	hub.SetDatabaseReadAuthorizer(rules.fn)
	c := arch04Client(pid, &alice)
	c.ctx, c.cancel = context.WithCancel(context.Background())
	hub.register <- c
	if m, ok := next(t, c); !ok || m.Type != "connected" {
		t.Fatalf("connected frame: %+v", m)
	}
	hub.inbound <- clientMsg{client: c, msg: InboundMessage{Type: "subscribe", Channel: "database:notes", ID: "s"}}
	if m, ok := next(t, c); !ok || m.Type != "subscribed" {
		t.Fatalf("async subscribe: %+v", m)
	}
	// A slow authorizer must not delay unrelated traffic on the loop.
	slow := func(context.Context, uuid.UUID, string, string, *string) bool {
		time.Sleep(800 * time.Millisecond)
		return true
	}
	hub.SetDatabaseReadAuthorizer(slow)
	hub.inbound <- clientMsg{client: c, msg: InboundMessage{Type: "subscribe", Channel: "database:other", ID: "s2"}}
	start := time.Now()
	hub.inbound <- clientMsg{client: c, msg: InboundMessage{Type: "ping", ID: "p"}}
	m, ok := next(t, c)
	if !ok || m.Type != "pong" || time.Since(start) > 300*time.Millisecond {
		t.Fatalf("loop blocked by rule evaluation: %+v after %v", m, time.Since(start))
	}
}

func TestARCH04SubcollectionChannels(t *testing.T) {
	for ch, want := range map[string][2]string{
		"database:notes":             {"notes", "list"},
		"database:notes/d1":          {"notes", "read"},
		"database:users/u1/posts":    {"users/u1/posts", "list"},
		"database:users/u1/posts/p1": {"users/u1/posts", "read"},
	} {
		col, op, isDB, ok := databaseChannelTarget(ch)
		if !isDB || !ok || col != want[0] || op != want[1] {
			t.Errorf("%s: got %s %s %v %v", ch, col, op, isDB, ok)
		}
	}
	for _, bad := range []string{"database:", "database:notes/", "database:a//b", "database:/x"} {
		if _, _, isDB, ok := databaseChannelTarget(bad); !isDB || ok {
			t.Errorf("%s should be a malformed database channel", bad)
		}
	}
}

func TestARCH04PresenceRequiresUnexpiredToken(t *testing.T) {
	hub := NewHub(nil)
	d := NewDispatcher(hub)
	u := "u"
	past := time.Now().Add(-time.Minute)
	c := arch04Client(uuid.New(), &u)
	c.TokenExpiresAt = &past
	d.Handle(c, InboundMessage{Type: "subscribe", Channel: "presence/room", ID: "s"})
	if m, _ := next(t, c); m.Code != "AUTH_REQUIRED" {
		t.Fatalf("expired token joined presence: %+v", m)
	}
}
