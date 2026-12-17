package managementcore

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

func coreFixture(t *testing.T) (*database.DB, uuid.UUID, uuid.UUID, uuid.UUID, *service.DatabaseServices, *Adapter) {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit MGMT_CORE_TEST_DSN workspace PostgreSQL required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || u.Host != "" || u.Path != "/prog12_core" || u.Query().Get("user") != "postgres" || !strings.Contains(u.Query().Get("host"), "/superso_live/.run/") {
		t.Fatal("refusing nonfixture Core database")
	}
	master, e := database.Connect(raw)
	if e != nil {
		t.Fatal("local fixture unavailable")
	}
	schema := "core_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = master.Exec("CREATE SCHEMA " + schema); e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close(); master.Exec("DROP SCHEMA " + schema + " CASCADE"); master.Close() })
	if _, e = db.Exec("CREATE TABLE projects(id UUID PRIMARY KEY,developer_id UUID,status TEXT DEFAULT 'active')"); e != nil {
		t.Fatal(e)
	}
	p, o, c := uuid.New(), uuid.New(), uuid.New()
	if _, e = db.Exec("INSERT INTO projects(id,developer_id)VALUES($1,$2)", p, o); e != nil {
		t.Fatal(e)
	}
	for _, m := range dbmigrations.All {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatalf("%s: %v", m.Name, e)
		}
	}
	for _, m := range authz.Migrations {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatal(e)
		}
	}
	for _, m := range management.Migrations {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = db.Exec("INSERT INTO db_collections(id,project_id,path,name)VALUES($1,$2,'notes','notes')", c, p); e != nil {
		t.Fatal(e)
	}
	svcs := service.NewDatabaseServices(db)
	store := authz.NewStore(db)
	rules := svcs.Rules.(service.TransactionalRulesService)
	store.SetPolicyValidator(rules.ValidatePolicyTx)
	adapter, e := New(db, svcs.Rules, store, "http://127.0.0.1:8080/v1")
	if e != nil {
		t.Fatal(e)
	}
	cursor := management.New(db, adapter, nil)
	adapter.Cursor = cursor
	adapter.Collections, e = NewCollectionAdapter(svcs.Collection, repository.NewCollectionRepository(db), cursor)
	if e != nil {
		t.Fatal(e)
	}
	adapter.Indexes, e = NewIndexAdapter(svcs.Index, repository.NewIndexRepository(db), cursor)
	if e != nil {
		t.Fatal(e)
	}
	return db, p, o, c, svcs, adapter
}
func TestPGApprovedCommandsUseCoreRulesAndPoliciesAtomically(t *testing.T) {
	db, p, o, c, svcs, adapter := coreFixture(t)
	ctx := context.Background()
	actor := management.Actor{ProjectID: p, ActorID: o, GrantID: uuid.New(), ExpiresAt: time.Now().Add(15 * time.Minute), Scopes: []string{"configuration.plan", "configuration.read", "configuration.apply", "operations.read", "rules.write", "rules.deploy", "policies.write"}}
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	run := func(command management.Command, base string) *management.Operation {
		t.Helper()
		plan, e := coordinator.Plan(ctx, actor, management.PlanInput{Commands: []management.Command{command}, BaseRevision: base}, "core-test")
		if e != nil {
			t.Fatal(e)
		}
		approval, e := coordinator.ConfirmOwner(ctx, o, p, plan.ID, plan.Digest, base, "core-confirm")
		if e != nil {
			t.Fatal(e)
		}
		op, e := coordinator.Apply(ctx, actor, plan.ID, approval.ID, uuid.New(), base, "core-apply")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = coordinator.RunOnce(ctx); e != nil {
			t.Fatal(e)
		}
		got, e := coordinator.GetOperation(ctx, actor, op.ID)
		if e != nil || got.State != "succeeded" {
			t.Fatalf("operation=%+v error=%v", got, e)
		}
		return got
	}
	raw, _ := json.Marshal(map[string]any{"scope": c.String(), "rules": map[string]any{"read": "owner", "write": "owner"}})
	run(management.Command{Method: "POST", Route: "/database/rules", Spec: raw}, "0")
	allowed, e := svcs.Rules.Allow(ctx, p, "notes", "read", "user-A", &authz.Resource{CreatedBy: "user-A"})
	if e != nil || allowed {
		t.Fatal("candidate draft activated without deployment")
	}
	run(management.Command{Method: "POST", Route: "/database/rules/" + c.String() + "/deploy", ExpectedRevision: "3", Spec: json.RawMessage(`{"draft_revision":"2"}`)}, "1")
	for _, user := range []string{"user-A", "user-B", ""} {
		allowed, e = svcs.Rules.Allow(ctx, p, "notes", "read", user, &authz.Resource{CreatedBy: "user-A"})
		if e != nil || allowed != (user == "user-A") {
			t.Fatalf("Core owner enforcement user=%s allowed=%v error=%v", user, allowed, e)
		}
	}
	run(management.Command{Method: "PUT", Route: "/database/rules/" + c.String() + "/draft", ExpectedRevision: "4", Spec: json.RawMessage(`{"rules":{"read":true,"write":true}}`)}, "2")
	allowed, e = svcs.Rules.Allow(ctx, p, "notes", "read", "user-B", &authz.Resource{CreatedBy: "user-A"})
	if e != nil || allowed {
		t.Fatal("saving new permissive draft disabled/replaced active owner rules")
	}
	run(management.Command{Method: "PUT", Route: "/policies/ai.chat", ExpectedRevision: "0", Spec: json.RawMessage(`{"expression":false}`)}, "3")
	policy, e := adapter.Policies.Policy(ctx, p, authz.PolicyAIChat)
	if e != nil || policy != false {
		t.Fatal("management policy differs from Core policy store")
	}
	_, e = coordinator.Plan(ctx, actor, management.PlanInput{BaseRevision: "4", Commands: []management.Command{{Method: "PUT", Route: "/policies/ai.chat", ExpectedRevision: "1", Spec: json.RawMessage(`{"expression":"owner"}`)}}}, "invalid-policy")
	if e == nil {
		t.Fatal("service policy accepted database-only owner expression")
	}
	policy, e = adapter.Policies.Policy(ctx, p, authz.PolicyAIChat)
	if e != nil || policy != false {
		t.Fatal("invalid plan changed Core state")
	}
}

func TestPGDeclarativePullPlanConvergesAndRejectsDrift(t *testing.T) {
	db, p, o, c, _, adapter := coreFixture(t)
	ctx := context.Background()
	actor := management.Actor{ProjectID: p, ActorID: o, GrantID: uuid.New(), ExpiresAt: time.Now().Add(15 * time.Minute), Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "rules.write", "rules.deploy", "policies.write"}}
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	initial, e := coordinator.Discover(ctx, actor)
	if e != nil {
		t.Fatal(e)
	}
	var config configuration
	if e = json.Unmarshal(initial.Configuration, &config); e != nil {
		t.Fatal(e)
	}
	config.Rules = []ruleDeclaration{{Scope: c.String(), Rules: model.RuleSet{Read: "owner", Write: "owner"}, Deploy: true}}
	raw, _ := json.Marshal(config)
	plan, e := coordinator.Plan(ctx, actor, management.PlanInput{Configuration: raw, BaseRevision: "0"}, "declarative-plan")
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Commands) != 2 {
		t.Fatalf("expected save and explicit deploy, got%d", len(plan.Commands))
	}
	approval, e := coordinator.ConfirmOwner(ctx, o, p, plan.ID, plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	op, e := coordinator.Apply(ctx, actor, plan.ID, approval.ID, uuid.New(), "0", "")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = coordinator.RunOnce(ctx); e != nil {
		t.Fatal(e)
	}
	result, e := coordinator.GetOperation(ctx, actor, op.ID)
	if e != nil || result.State != "succeeded" {
		t.Fatalf("declarative result=%+v %v", result, e)
	}
	current, e := coordinator.Discover(ctx, actor)
	if e != nil {
		t.Fatal(e)
	}
	noOp, e := coordinator.Plan(ctx, actor, management.PlanInput{Configuration: current.Configuration, BaseRevision: "1"}, "no-op")
	if e != nil || len(noOp.Commands) != 0 {
		t.Fatalf("idempotent plan differs: %+v %v", noOp, e)
	}
	approval, e = coordinator.ConfirmOwner(ctx, o, p, noOp.ID, noOp.Digest, "1", "")
	if e != nil {
		t.Fatal(e)
	}
	op, e = coordinator.Apply(ctx, actor, noOp.ID, approval.ID, uuid.New(), "1", "")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = coordinator.RunOnce(ctx); e != nil {
		t.Fatal(e)
	}
	result, e = coordinator.GetOperation(ctx, actor, op.ID)
	if e != nil || result.ProjectRevision != "1" {
		t.Fatal("no-op invalidated unchanged configuration revision")
	}
	var pulled map[string]any
	if e = json.Unmarshal(current.Configuration, &pulled); e != nil {
		t.Fatal(e)
	}
	pulled["baseline"] = map[string]any{"project_revision": "1", "digest": current.Digest}
	raw, _ = json.Marshal(pulled)
	// Simulate a legacy/unhooked dashboard write: unchanged project head must not
	// allow silently overwriting the newly observed rule head.
	if _, e = db.Exec("UPDATE db_rules SET head_revision=head_revision+1 WHERE project_id=$1", p); e != nil {
		t.Fatal(e)
	}
	if _, e = coordinator.Plan(ctx, actor, management.PlanInput{Configuration: raw, BaseRevision: "1"}, "drift"); e == nil {
		t.Fatal("stale pulled digest silently overwrote dashboard change")
	}
}

func TestPGUnreleasedRuleCreateRequiresDeployAndReportsBroadening(t *testing.T) {
	db, p, o, c, _, adapter := coreFixture(t)
	ctx := context.Background()
	actor := management.Actor{ProjectID: p, ActorID: o, GrantID: uuid.New(), ExpiresAt: time.Now().Add(15 * time.Minute), Scopes: []string{"configuration.plan", "rules.write", "rules.deploy", "policies.write", "resources.delete"}}
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	preparer := actor
	preparer.Scopes = []string{"configuration.plan", "rules.write"}
	raw, _ := json.Marshal(map[string]any{"scope": c.String(), "rules": map[string]any{"read": "auth", "write": false}})
	if _, e := coordinator.Plan(ctx, preparer, management.PlanInput{BaseRevision: "0", Commands: []management.Command{{Method: "POST", Route: "/database/rules", Spec: raw}}}, ""); e == nil {
		t.Fatal("draft-only authority changed effective live inheritance through create")
	}
	if _, e := db.Exec(`INSERT INTO db_rules(id,project_id,collection,rules,is_deployed)VALUES($1,$2,NULL,'{"read":true,"write":true}',true),($3,$2,'notes','{"read":false,"write":false}',true)`, uuid.New(), p, uuid.New()); e != nil {
		t.Fatal(e)
	}
	plan, e := coordinator.Plan(ctx, actor, management.PlanInput{BaseRevision: "0", Commands: []management.Command{{Method: "DELETE", Route: "/database/rules/" + c.String(), ExpectedRevision: "1", Spec: json.RawMessage(`{}`)}}}, "")
	if e != nil {
		t.Fatal(e)
	}
	if plan.Impact["weakening"] != true || plan.Impact["access_broadening"] != true {
		t.Fatalf("inherited allow not disclosed: %+v", plan.Impact)
	}
	changes, ok := plan.Impact["effective_changes"].([]any)
	if !ok || len(changes) != 1 {
		t.Fatal("owner lacks effective before/after preview")
	}
	if e = adapter.Policies.SetPolicy(ctx, p, "ai.chat", false, o.String()); e != nil {
		t.Fatal(e)
	}
	plan, e = coordinator.Plan(ctx, actor, management.PlanInput{BaseRevision: "0", Commands: []management.Command{{Method: "DELETE", Route: "/policies/ai.chat", ExpectedRevision: "1", Spec: json.RawMessage(`{}`)}}}, "")
	if e != nil {
		t.Fatal(e)
	}
	if plan.Impact["weakening"] != true {
		t.Fatal("policy reset to auth default not disclosed")
	}
}

func TestPGDeclarativeValidationAndResourceMetadata(t *testing.T) {
	db, p, o, c, _, adapter := coreFixture(t)
	ctx := context.Background()
	actor := management.Actor{ProjectID: p, ActorID: o, GrantID: uuid.New(), ExpiresAt: time.Now().Add(15 * time.Minute), Scopes: []string{"configuration.plan"}}
	coordinator := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	for _, services := range []map[string]string{{}, {"invented": ""}, {"ai": "invalid"}} {
		raw, _ := json.Marshal(configuration{Schema: "superso.infrastructure/v1", ProjectID: p, BaseURL: adapter.BaseURL, Enforcement: &enforcementSpec{Services: services}})
		if _, e := coordinator.Plan(ctx, actor, management.PlanInput{Configuration: raw, BaseRevision: "0"}, ""); e == nil {
			t.Fatalf("invalid enforcement accepted as no-op: %+v", services)
		}
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	data, _, e := adapter.Read(ctx, tx, p, "/database/rules/"+c.String(), url.Values{})
	if e != nil {
		t.Fatal(e)
	}
	if data.(map[string]any)["digest"] == "" {
		t.Fatal("rule digest missing")
	}
	raw, _ := json.Marshal(map[string]any{"scope": c.String(), "rules": map[string]any{"read": "auth", "write": false}})
	result, e := adapter.ValidateResource(ctx, tx, p, "/database/rules/validate", raw)
	if e != nil || !result.Valid || result.Normalized == nil || len(result.Digest) != 64 || result.ProjectRevision != "0" {
		t.Fatalf("validation metadata incomplete: %+v %v", result, e)
	}
	cfg := configuration{Schema: "superso.infrastructure/v1", ProjectID: p, BaseURL: adapter.BaseURL}
	raw, _ = json.Marshal(map[string]any{"name": "ai.chat", "expression": "auth", "configuration": cfg})
	result, e = adapter.ValidateResource(ctx, tx, p, "/policies/validate", raw)
	if e != nil || !result.Valid {
		t.Fatalf("configuration-aware no-op validation rejected: %+v %v", result, e)
	}
}
