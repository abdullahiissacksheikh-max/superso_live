package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestActorContextCopiesInsertionAndRetrievalReferences(t *testing.T) {
	principal, intent := uuid.New(), uuid.New()
	actor := Actor{GrantID: uuid.New(), ProjectID: uuid.New(), ActorID: uuid.New(), PrincipalID: &principal, DashboardIntentID: &intent, Scopes: []string{"configuration.read", "operations.read"}, ExpiresAt: time.Now().Add(time.Hour)}
	expectedPrincipal, expectedIntent := principal, intent
	expected := Actor{GrantID: actor.GrantID, ProjectID: actor.ProjectID, ActorID: actor.ActorID, PrincipalID: &expectedPrincipal, DashboardIntentID: &expectedIntent, Scopes: []string{"configuration.read", "operations.read"}, ExpiresAt: actor.ExpiresAt}
	ctx := withActor(context.Background(), actor)
	actor.Scopes[0] = "mutated input scope"
	*actor.PrincipalID = uuid.New()
	*actor.DashboardIntentID = uuid.New()
	first, ok := ActorFromContext(ctx)
	if !ok || !reflect.DeepEqual(first, expected) {
		t.Fatal("input mutation changed stored context actor")
	}
	first.Scopes[0] = "mutated retrieved scope"
	*first.PrincipalID = uuid.New()
	*first.DashboardIntentID = uuid.New()
	second, ok := ActorFromContext(ctx)
	if !ok || !reflect.DeepEqual(second, expected) {
		t.Fatal("retrieval mutation changed stored context actor")
	}
}
func TestActorContextPreservesNilEmptyAndOptionalValueSemantics(t *testing.T) {
	for _, scopes := range [][]string{nil, {}, {"configuration.read"}} {
		zeroPrincipal, zeroIntent := uuid.Nil, uuid.Nil
		actor := Actor{GrantID: uuid.New(), ProjectID: uuid.New(), ActorID: uuid.New(), PrincipalID: &zeroPrincipal, DashboardIntentID: &zeroIntent, Scopes: scopes, ExpiresAt: time.Now().UTC()}
		got, ok := ActorFromContext(withActor(context.Background(), actor))
		if !ok || !reflect.DeepEqual(got, actor) || (got.Scopes == nil) != (scopes == nil) || got.PrincipalID == actor.PrincipalID || got.DashboardIntentID == actor.DashboardIntentID {
			t.Fatal("actor value/nil semantics changed")
		}
	}
	got, ok := ActorFromContext(context.Background())
	if ok || !reflect.DeepEqual(got, Actor{}) {
		t.Fatal("absent actor context changed")
	}
}

type contextMutationIntentBindings struct {
	*probeIntentBindings
	marker bool
}

func (b *contextMutationIntentBindings) BindPlanTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan) error {
	contextActor, ok := ActorFromContext(ctx)
	if !ok {
		return intentDenied()
	}
	if b.marker {
		*contextActor.DashboardIntentID = uuid.New()
	} else {
		contextActor.Scopes[0] = "context mutation fixture"
	}
	return b.probeIntentBindings.BindPlanTx(ctx, tx, a, p)
}

// Exact ordinary hook-integrity regression from the independent review. This
// changes only a defensive context copy, no account/session/policy/runtime rule.
func TestDashboardIntentContextHookMutationCannotCommitActorDivergence(t *testing.T) {
	for _, marker := range []bool{false, true} {
		t.Run(map[bool]string{false: "scopes", true: "intent_marker"}[marker], func(t *testing.T) {
			s, b, a, db := intentFixture(t)
			originalScope, originalIntent := a.Scopes[0], *a.DashboardIntentID
			if e := s.SetDashboardIntentBindings(&contextMutationIntentBindings{b, marker}); e != nil {
				t.Fatal(e)
			}
			plan, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, "context-copy-fixture")
			if e != nil {
				t.Fatal(e)
			}
			var raw []byte
			if e = db.QueryRow(`SELECT actor FROM management_plans WHERE id=$1`, plan.ID).Scan(&raw); e != nil {
				t.Fatal(e)
			}
			var stored Actor
			if e = json.Unmarshal(raw, &stored); e != nil {
				t.Fatal(e)
			}
			if a.Scopes[0] != originalScope || *a.DashboardIntentID != originalIntent || stored.Scopes[0] != originalScope || stored.DashboardIntentID == nil || *stored.DashboardIntentID != originalIntent || plan.DashboardIntentID == nil || *plan.DashboardIntentID != originalIntent {
				t.Fatal("context hook mutated original actor or committed marker divergence")
			}
		})
	}
}
