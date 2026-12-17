package managementcore

import (
	"context"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

func TestPGPolicyAndRuleInventoryAndImmutableHistory(t *testing.T) {
	db, p, owner, scope, svcs, adapter := coreFixture(t)
	ctx := context.Background()
	path := "notes"
	rules := svcs.Rules.(service.TransactionalRulesService)
	if _, err := rules.SaveDraft(ctx, p, &path, model.RuleSet{Read: false, Write: false}, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := rules.SaveDraft(ctx, p, &path, model.RuleSet{Read: "auth", Write: false}, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if err := rules.DeployRevision(ctx, p, &path, nil, 0, owner.String()); err != nil {
		t.Fatal(err)
	}
	read := func(route string, q url.Values) (any, string, error) {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		return adapter.Read(ctx, tx, p, route, q)
	}
	seen := map[string]bool{}
	cursor := ""
	for page := 0; page < 20; page++ {
		q := url.Values{"limit": {"2"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		value, _, err := read("/policies", q)
		if err != nil {
			t.Fatal(err)
		}
		result := value.(map[string]any)
		if result["project_revision"] != "0" {
			t.Fatal("page revision must be string")
		}
		for _, item := range result["items"].([]any) {
			name := item.(map[string]any)["name"].(string)
			if seen[name] {
				t.Fatal("duplicate policy")
			}
			seen[name] = true
		}
		if result["next_cursor"] == nil {
			break
		}
		cursor = result["next_cursor"].(string)
	}
	if len(seen) != len(authz.PolicyNames()) {
		t.Fatalf("policy inventory incomplete %d", len(seen))
	}
	value, _, err := read("/database/rules", url.Values{"scope": {scope.String()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(value.(map[string]any)["items"].([]any)) != 1 {
		t.Fatalf("scope filter lost %+v", value)
	}
	first, _, err := read("/database/rules/"+scope.String()+"/history", url.Values{"limit": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	page := first.(map[string]any)
	version := page["items"].([]any)[0].(map[string]any)
	if version["revision"] != "2" || version["event"] != "deploy" {
		t.Fatal("newest history missing")
	}
	second, _, err := read("/database/rules/"+scope.String()+"/history", url.Values{"limit": {"1"}, "cursor": {page["next_cursor"].(string)}})
	if err != nil {
		t.Fatal(err)
	}
	middle := second.(map[string]any)
	if middle["items"].([]any)[0].(map[string]any)["event"] != "save" {
		t.Fatalf("save event missing %+v", middle)
	}
	third, _, err := read("/database/rules/"+scope.String()+"/history", url.Values{"limit": {"1"}, "cursor": {middle["next_cursor"].(string)}})
	if err != nil {
		t.Fatal(err)
	}
	last := third.(map[string]any)
	if last["next_cursor"] != nil || last["items"].([]any)[0].(map[string]any)["revision"] != "1" {
		t.Fatalf("bad terminal history %+v", last)
	}
	historical, _, err := read("/database/rules/"+scope.String(), url.Values{"revision": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	if historical.(map[string]any)["draft_revision"] != "1" || historical.(map[string]any)["live_revision"] != "2" {
		t.Fatalf("historical read changed live state %+v", historical)
	}
	for route, q := range map[string]url.Values{"/database/rules/" + uuid.NewString(): {}, "/policies": {"scope": {"default"}}, "/database/rules/" + scope.String(): {"revision": {"2147483648"}}} {
		if _, _, err = read(route, q); err == nil {
			t.Fatalf("invalid inventory request accepted %s", route)
		}
	}
	// Existing dashboard rules may predate collection metadata. This gap must be
	// visible instead of silently dropping a configured scope from inventory.
	unknown := "legacy_without_metadata"
	if _, err = rules.SaveDraft(ctx, p, &unknown, model.DefaultRuleSet, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if _, _, err = read("/database/rules", nil); err == nil {
		t.Fatal("unresolved legacy scope was silently omitted")
	}
}
