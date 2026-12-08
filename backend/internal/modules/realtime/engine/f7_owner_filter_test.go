package engine

// F7 (closure review 2026-12-08): a signed-in subscriber of a collection
// whose read rule is ownership-based is admitted and receives only events
// for documents the rule allows them; anonymous subscribers stay refused.

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

type ownerFilter struct{}

func (ownerFilter) Filterable(_ context.Context, _ uuid.UUID, collection, _ string) bool {
	return collection == "notes"
}
func (ownerFilter) Doc(_ context.Context, _ uuid.UUID, _ string, uid string, d DocResource) bool {
	return d.CreatedBy == uid
}

func TestF7OwnershipFilteredDelivery(t *testing.T) {
	pid := uuid.New()
	alice, bob := "alice", "bob"
	hub := NewHub(nil)
	hub.SetDatabaseReadAuthorizer((&fakeRules{allow: map[string]bool{}}).fn) // collection read denied for everyone
	hub.SetDatabaseFilterAuthorizer(ownerFilter{})
	d := NewDispatcher(hub)

	a, b, anon := arch04Client(pid, &alice), arch04Client(pid, &bob), arch04Client(pid, nil)
	for _, c := range []*Client{a, b, anon} {
		hub.databaseReadAllowed(c, "database:notes")
		d.Handle(c, InboundMessage{Type: "subscribe", Channel: "database:notes", ID: "s"})
	}
	for _, c := range []*Client{a, b} {
		if m, _ := next(t, c); m.Type != "subscribed" {
			t.Fatalf("signed-in subscriber of an ownership rule: %+v", m)
		}
	}
	if m, _ := next(t, anon); m.Code != "ACCESS_DENIED" {
		t.Fatalf("anonymous subscriber: %+v", m)
	}
	// Other collections stay refused (not filterable).
	hub.databaseReadAllowed(a, "database:secrets")
	d.Handle(a, InboundMessage{Type: "subscribe", Channel: "database:secrets", ID: "s"})
	if m, _ := next(t, a); m.Code != "ACCESS_DENIED" {
		t.Fatalf("non-filterable collection: %+v", m)
	}

	hub.deliver(BroadcastRequest{ProjectID: pid, Channel: "database:notes", Event: "database.document.created",
		Data: map[string]string{"v": "alice's"}, Doc: &DocResource{CreatedBy: alice}})
	if _, ok := next(t, a); !ok {
		t.Fatal("alice should receive her own document's event")
	}
	if m, ok := next(t, b); ok {
		t.Fatalf("bob received alice's document: %+v", m)
	}
	// Collection-lifecycle events (no document) are not delivered filtered.
	hub.deliver(BroadcastRequest{ProjectID: pid, Channel: "database:notes", Event: "database.collection.updated", Data: map[string]string{}})
	if m, ok := next(t, a); ok {
		t.Fatalf("filtered subscriber received a collection event: %+v", m)
	}
}
