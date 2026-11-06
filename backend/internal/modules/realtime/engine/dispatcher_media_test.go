package engine

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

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
