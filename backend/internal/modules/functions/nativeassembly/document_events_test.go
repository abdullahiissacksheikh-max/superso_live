package nativeassembly

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

func TestDocumentEventsGuardBrokerBeforeOperation(t *testing.T) {
	db, _ := testutil.New(t)
	c := factoryConfig(t, db.DB)
	off, err := New(c)
	if err != nil || off.Broker.ExternalDocumentEvents {
		t.Fatal("default profile changed")
	}
	c.documentEvents = true
	on, err := New(c)
	if err != nil || !on.Broker.ExternalDocumentEvents {
		t.Fatal("missing broker guard")
	}
	req := broker.Call{ExecutionID: uuid.New(), AttemptID: uuid.New(), Generation: 1, OperationID: uuid.New(), Service: "database", Action: "database.document.create", Resource: "database/collections/orders/documents/id", Input: []byte(`{"data":{"depth":0}}`)}
	if !broker.ValidWireCall(req) {
		t.Fatal("invalid test request")
	}
	peer := workerengine.Peer{Pool: "execution"}
	// A canceled context distinguishes entry into the normal SQL authority
	// path from a role denial before any transaction, reservation or rules.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := off.Broker.Call(ctx, peer, "fixture", req); !errors.Is(e, context.Canceled) {
		t.Fatalf("disabled profile bypassed authority: %v", e)
	}
	if _, e := on.Broker.Call(ctx, peer, "fixture", req); !errors.Is(e, security.ErrDenied) {
		t.Fatalf("create role guard: %v", e)
	}
	req.Action = "database.document.update"
	if _, e := on.Broker.Call(ctx, peer, "fixture", req); !errors.Is(e, context.Canceled) {
		t.Fatalf("unrelated action changed: %v", e)
	}
}
