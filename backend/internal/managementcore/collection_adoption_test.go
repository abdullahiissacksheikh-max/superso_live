package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

func TestPGApprovedLegacyCollectionAdoptionPreservesRules(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	path := "legacy_orphan"
	rules := svcs.Rules.(service.TransactionalRulesService)
	var revision int64
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		zero := int64(0)
		draft, e := rules.SaveDraftTx(context.Background(), tx, p, &path, model.AuthRuleSet, &zero, owner.String())
		if e != nil {
			return e
		}
		if e = rules.DeployRevisionTx(context.Background(), tx, p, &path, &draft.HeadRevision, draft.Version, owner.String()); e != nil {
			return e
		}
		return tx.QueryRow(`SELECT head_revision FROM db_rules WHERE project_id=$1 AND scope_key=$2`, p, path).Scan(&revision)
	}); e != nil {
		t.Fatal(e)
	}
	graph := func() string {
		var out string
		e := db.QueryRow(`SELECT jsonb_build_object('head',(SELECT to_jsonb(r) FROM db_rules r WHERE project_id=$1 AND scope_key=$2),'history',(SELECT jsonb_agg(to_jsonb(r) ORDER BY revision) FROM db_rule_revisions r WHERE project_id=$1 AND scope_key=$2),'events',(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM db_rule_events r WHERE project_id=$1 AND scope_key=$2))::text`, p, path).Scan(&out)
		if e != nil {
			t.Fatal(e)
		}
		return out
	}
	before := graph()
	scopes := []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "collections.write", "rules.write", "rules.deploy"}
	ctx := indexActorContext(t, db, a, p, owner, scopes)
	raw := json.RawMessage(fmt.Sprintf(`{"path":%q,"adopt_rule_head_revision":%q}`, path, fmt.Sprint(revision)))
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		validation, e := a.validateCollection(ctx, tx, p, raw)
		if e != nil || !validation.Valid {
			t.Fatalf("validation %+v %v", validation, e)
		}
		var count int
		if e = tx.QueryRow(`SELECT count(*) FROM db_collections WHERE project_id=$1 AND path=$2`, p, path).Scan(&count); e != nil {
			return e
		}
		if count != 0 {
			t.Fatal("validation persisted adoption")
		}
		impact, e := a.collectionImpact(ctx, tx, p, management.Command{Method: "POST", Route: "/database/collections", Spec: raw})
		if e != nil {
			return e
		}
		if impact["existing_rules_preserved"] != true || impact["deny_live_initialization"] != false {
			t.Fatalf("misleading impact %+v", impact)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if graph() != before {
		t.Fatal("validation changed rules")
	}
	s := management.New(db, a, func(context.Context, management.Actor) error { return nil })
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: scopes}
	planFor := func(spec json.RawMessage) (*management.Plan, error) {
		return s.Plan(context.Background(), actor, management.PlanInput{BaseRevision: "0", Commands: []management.Command{{Method: "POST", Route: "/database/collections", ExpectedRevision: "0", Spec: spec}}}, "adopt")
	}
	if _, e := planFor(json.RawMessage(`{"path":"legacy_orphan"}`)); e == nil {
		t.Fatal("implicit adoption accepted")
	}
	stale := json.RawMessage(fmt.Sprintf(`{"path":%q,"adopt_rule_head_revision":%q}`, path, fmt.Sprint(revision+1)))
	if _, e := planFor(stale); e == nil {
		t.Fatal("stale head accepted")
	}
	plan, e := planFor(raw)
	if e != nil {
		t.Fatal(e)
	}
	approval, e := s.ConfirmOwner(context.Background(), owner, p, plan.ID, plan.Digest, "0", "owner-adopt")
	if e != nil {
		t.Fatal(e)
	}
	op, e := s.Apply(context.Background(), actor, plan.ID, approval.ID, uuid.New(), "0", "adopt")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.RunOnce(context.Background()); e != nil {
		t.Fatal(e)
	}
	op, e = s.GetOperation(context.Background(), actor, op.ID)
	if e != nil || op.State != "succeeded" {
		t.Fatalf("operation %+v %v", op, e)
	}
	if graph() != before {
		t.Fatal("adoption changed rules")
	}
	var managed bool
	var rev int64
	if e = db.QueryRow(`SELECT is_managed,managed_revision FROM db_collections WHERE project_id=$1 AND path=$2`, p, path).Scan(&managed, &rev); e != nil || !managed || rev != 1 {
		t.Fatalf("metadata %v %d %v", managed, rev, e)
	}
}
func TestPGCollectionAdoptionRejectsMalformedRevision(t *testing.T) {
	db, p, _, _, _, a := coreFixture(t)
	for _, value := range []string{"0", "-1", "", "+1", "01", "1.1", "9223372036854775808"} {
		t.Run(value, func(t *testing.T) {
			if e := idxTx(t, db, func(tx *sql.Tx) error {
				_, _, e := a.normalizeCollection(context.Background(), tx, p, json.RawMessage(fmt.Sprintf(`{"path":"orphan","adopt_rule_head_revision":%q}`, value)))
				if e == nil {
					t.Fatal("invalid revision accepted")
				}
				return nil
			}); e != nil {
				t.Fatal(e)
			}
		})
	}
}
