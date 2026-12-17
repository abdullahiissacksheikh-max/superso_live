package engine

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"testing"
)

func acceptedRequest() BroadcastRequest {
	return BroadcastRequest{ProjectID: uuid.New(), Channel: "updates", Event: "changed", Data: json.RawMessage(`{"value":1}`), ActorType: "server"}
}
func TestTryBroadcastReportsExactQueueAcceptanceAndCopiesBytes(t *testing.T) {
	h := &Hub{broadcast: make(chan BroadcastRequest, 1)}
	r := acceptedRequest()
	raw := r.Data.(json.RawMessage)
	if got := h.TryBroadcast(context.Background(), r); got != BroadcastAccepted {
		t.Fatal(got)
	}
	raw[2] = 'X'
	owned := <-h.broadcast
	if string(owned.Data.(json.RawMessage)) != `{"value":1}` {
		t.Fatal("caller byte alias entered native queue")
	}
	// No subscribers/event loop exists in this fixture: only queue acceptance is
	// asserted, not delivery. A full bounded native queue is a distinct outcome.
	h.broadcast <- owned
	if got := h.TryBroadcast(context.Background(), acceptedRequest()); got != BroadcastFull {
		t.Fatal(got)
	}
	if len(h.broadcast) != 1 {
		t.Fatal("full status changed native queue")
	}
}
func TestTryBroadcastRejectsCanceledUnavailableAndUnboundedAliases(t *testing.T) {
	h := &Hub{broadcast: make(chan BroadcastRequest, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := h.TryBroadcast(ctx, acceptedRequest()); got != BroadcastCanceled || len(h.broadcast) != 0 {
		t.Fatal(got)
	}
	for _, mode := range []string{"nilhub", "nilctx", "nilqueue", "map", "large", "invalid", "doc", "actor", "project"} {
		t.Run(mode, func(t *testing.T) {
			target := h
			ctx := context.Background()
			r := acceptedRequest()
			switch mode {
			case "nilhub":
				target = nil
			case "nilctx":
				ctx = nil
			case "nilqueue":
				target = &Hub{}
			case "map":
				r.Data = map[string]any{"mutable": true}
			case "large":
				r.Data = json.RawMessage(`"` + strings.Repeat("x", maxAcceptedBroadcastBytes) + `"`)
			case "invalid":
				r.Data = json.RawMessage(`NaN`)
			case "doc":
				r.Doc = &DocResource{}
			case "actor":
				r.ActorType = "sdk"
			case "project":
				r.ProjectID = uuid.Nil
			}
			if got := target.TryBroadcast(ctx, r); got != BroadcastUnavailable {
				t.Fatal(got)
			}
			if len(h.broadcast) != 0 {
				t.Fatal("invalid input entered queue")
			}
		})
	}
}
