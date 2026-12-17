package managementcore

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

func TestPGDeclarativeNewCollectionReferencesUseFrozenCorePlan(t *testing.T) {
	db, p, owner, legacy, _, adapter := coreFixture(t)
	ctx := context.Background()
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(15 * time.Minute), Scopes: []string{"configuration.plan", "configuration.read", "configuration.apply", "operations.read", "collections.write", "collections.read", "rules.write", "rules.deploy", "rules.read", "indexes.read", "policies.read", "security.read"}}
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	fixture, err := os.ReadFile("testdata/infrastructure-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]json.RawMessage
	if err = json.Unmarshal(fixture, &document); err != nil {
		t.Fatal(err)
	}
	document["project_id"], _ = json.Marshal(p)
	document["base_url"], _ = json.Marshal(adapter.BaseURL)
	raw, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := coordinator.Plan(ctx, actor, management.PlanInput{Configuration: raw, BaseRevision: "0"}, "collection-config")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Commands) != 3 {
		t.Fatalf("incomplete graph: %+v", plan.Commands)
	}
	stable := repository.ManagedCollectionID(p, "tasks")
	if plan.Commands[1].Route != "/database/rules/"+stable.String()+"/draft" || len(plan.Commands[1].Dependencies) != 1 || plan.Commands[1].Dependencies[0] != plan.Commands[0].ID {
		t.Fatalf("unbound reference: %+v", plan.Commands)
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='tasks'`, p).Scan(&count); err != nil || count != 0 {
		t.Fatalf("preview persisted %d: %v", count, err)
	}
	approval, err := coordinator.ConfirmOwner(ctx, owner, p, plan.ID, plan.Digest, "0", "collection-owner")
	if err != nil {
		t.Fatal(err)
	}
	op, err := coordinator.Apply(ctx, actor, plan.ID, approval.ID, uuid.New(), "0", "collection-apply")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = coordinator.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	result, err := coordinator.GetOperation(ctx, actor, op.ID)
	if err != nil || result.State != "succeeded" {
		t.Fatalf("operation %+v: %v", result, err)
	}
	var id uuid.UUID
	if err = db.QueryRow(`SELECT id FROM db_collections WHERE project_id=$1 AND path='tasks'`, p).Scan(&id); err != nil || id != stable {
		t.Fatalf("plan reference changed %s: %v", id, err)
	}
	if err = db.QueryRow(`SELECT id FROM db_collections WHERE project_id=$1 AND path='notes'`, p).Scan(&id); err != nil || id != legacy {
		t.Fatalf("legacy ID changed %s: %v", id, err)
	}
	if repository.ManagedCollectionID(uuid.New(), "tasks") == stable {
		t.Fatal("cross-project managed ID collision")
	}
	snapshot, err := coordinator.Discover(ctx, actor)
	if err != nil {
		t.Fatal(err)
	}
	converged, err := coordinator.Plan(ctx, actor, management.PlanInput{Configuration: snapshot.Configuration, BaseRevision: "1"}, "collection-roundtrip")
	if err != nil || len(converged.Commands) != 0 {
		t.Fatalf("export failed to converge %+v: %v", converged, err)
	}
	// Public resource adapter dispatch, not a private test dispatcher.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	page, _, err := adapter.Read(ctx, tx, p, "/database/collections", nil)
	if err != nil {
		t.Fatal(err)
	}
	if page.(map[string]any)["next_cursor"] != nil {
		t.Fatal("terminal collection cursor must be null")
	}
	view, _, err := adapter.Read(ctx, tx, p, "/database/collections/"+stable.String(), nil)
	if err != nil || view.(collectionView).ID != stable {
		t.Fatalf("public read %+v: %v", view, err)
	}
}

func TestPGOrphanRuleConflictPreservesLiveAuthorization(t *testing.T) {
	db, p, owner, _, svcs, adapter := coreFixture(t)
	ctx := context.Background()
	path := "legacy_without_metadata"
	rules := svcs.Rules.(service.TransactionalRulesService)
	if _, err := rules.SaveDraft(ctx, p, &path, model.AuthRuleSet, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if err := rules.DeployRevision(ctx, p, &path, nil, 0, owner.String()); err != nil {
		t.Fatal(err)
	}
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(15 * time.Minute), Scopes: []string{"configuration.plan", "configuration.apply", "operations.read", "collections.write", "rules.write", "rules.deploy"}}
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	raw, _ := json.Marshal(map[string]any{"schema": "superso.infrastructure/v1", "project_id": p, "base_url": adapter.BaseURL, "collections": []any{map[string]string{"path": path}}, "rules": []any{map[string]any{"scope": "ref:" + path, "rules": model.AuthRuleSet, "deploy": true}}})
	_, err := coordinator.Plan(ctx, actor, management.PlanInput{Configuration: raw, BaseRevision: "0"}, "explicit-adoption-conflict")
	if err == nil {
		t.Fatal("existing hidden rule scope was silently replaced")
	}
	var conflict *management.Fault
	if !errors.As(err, &conflict) || conflict.Code != "VERSION_CONFLICT" {
		t.Fatalf("unexpected metadata conflict %v", err)
	}
	// Planning must not install metadata or temporarily switch live rules.
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM db_collections WHERE project_id=$1 AND path=$2`, p, path).Scan(&count); err != nil || count != 0 {
		t.Fatalf("adoption preview leaked %d %v", count, err)
	}
	allowed, err := rules.Allow(ctx, p, path, "read", "user-A", &authz.Resource{})
	if err != nil || !allowed {
		t.Fatalf("preview changed existing live rules %v", err)
	}
	for _, user := range []string{"", "user-A"} {
		allowed, err = rules.Allow(ctx, p, path, "read", user, &authz.Resource{})
		if err != nil || allowed != (user != "") {
			t.Fatalf("adoption changed runtime authorization user=%q %v", user, err)
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, _, err = adapter.Read(ctx, tx, p, "/database/rules", nil); err == nil {
		t.Fatal("unresolved scope was silently hidden")
	}
}
