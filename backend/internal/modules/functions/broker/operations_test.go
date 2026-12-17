package broker

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/migrations/testutil"
)

type operationPolicyFixture struct{ deny, mutate bool }

func (p *operationPolicyFixture) Allow(_ context.Context, _ *sql.Tx, s Scope, _ string) error {
	if p.mutate && s.Job.ExecutionID != nil {
		*s.Job.ExecutionID = uuid.New()
	}
	if p.deny {
		return ErrUncertain
	}
	return nil
}
func TestOperationFingerprintStableAcrossAttemptAndCapabilityRotation(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	policy := &operationPolicyFixture{}
	keys := map[string][]byte{"v1": bytes.Repeat([]byte{1}, 32), "v2": bytes.Repeat([]byte{2}, 32)}
	first, err := NewOperationMACKeys("v1", keys, policy)
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := NewOperationMACKeys("v2", keys, policy)
	if err != nil {
		t.Fatal(err)
	}
	scope := Scope{Claims: brokercap.Claims{ExecutionID: uuid.New(), ConfigurationID: uuid.New(), ActorType: "application", ActorKeyID: uuid.New(), SubjectID: uuid.NewString(), AttemptID: uuid.New(), Generation: 1, TokenID: uuid.New()}}
	input, _ := canonicalBrokerJSON([]byte(`{"data":{"large":900719925474099312345}}`), 64<<10)
	defer clear(input)
	req := Call{ExecutionID: scope.Claims.ExecutionID, AttemptID: scope.Claims.AttemptID, Generation: 1, OperationID: uuid.New(), Service: "database", Action: "database.document.create", Resource: "database/collections/items/documents/stable", Input: input}
	raw := semanticBrokerRequest(scope, req)
	defer clear(raw)
	_, want, err := first.Fingerprint(ctx, tx, scope, "", raw)
	if err != nil {
		t.Fatal(err)
	}
	scope.Claims.AttemptID = uuid.New()
	scope.Claims.Generation = 2
	scope.Claims.TokenID = uuid.New()
	scope.Claims.LeaseID = uuid.New()
	req.AttemptID = scope.Claims.AttemptID
	req.Generation = 2
	next := semanticBrokerRequest(scope, req)
	defer clear(next)
	_, got, err := rotated.Fingerprint(ctx, tx, scope, "v1", next)
	if err != nil || got != want {
		t.Fatal("automatic attempt/cap/key rotation changed stable operation identity")
	}
	req.Input = json.RawMessage(`{"data":{"large":900719925474099312346}}`)
	changed := semanticBrokerRequest(scope, req)
	defer clear(changed)
	_, other, err := rotated.Fingerprint(ctx, tx, scope, "v1", changed)
	if err != nil || other == want {
		t.Fatal("changed precise input reused fingerprint")
	}
	scope.Claims.SubjectID = uuid.NewString()
	changed = semanticBrokerRequest(scope, req)
	_, actor, err := rotated.Fingerprint(ctx, tx, scope, "v1", changed)
	clear(changed)
	if err != nil || actor == other {
		t.Fatal("changed actor reused fingerprint")
	}
	policy.deny = true
	if _, _, err = rotated.Fingerprint(ctx, tx, scope, "v1", next); err == nil {
		t.Fatal("revoked retained MAC key accepted")
	}
}
