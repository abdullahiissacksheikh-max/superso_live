package managementcore

import (
	"context"
	"testing"

	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

func TestPGLiveRuleChangesAdvanceGenerationButDraftDoesNot(t *testing.T) {
	db, p, owner, _, svcs, _ := coreFixture(t)
	read := func() int64 {
		var generation int64
		if err := db.QueryRow(`SELECT version FROM db_collection_project_fences WHERE project_id=$1`, p).Scan(&generation); err != nil {
			t.Fatal(err)
		}
		return generation
	}
	ctx := context.Background()
	rules := svcs.Rules.(service.TransactionalRulesService)
	path := "notes"
	initial := read()
	if _, err := rules.SaveDraft(ctx, p, &path, model.AuthRuleSet, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if read() != initial {
		t.Fatal("draft invalidated live rule generation")
	}
	if err := rules.DeployRevision(ctx, p, &path, nil, 0, owner.String()); err != nil {
		t.Fatal(err)
	}
	if read() != initial+1 {
		t.Fatal("live deployment did not invalidate cached generation")
	}
	if _, err := rules.SaveDraft(ctx, p, &path, model.DefaultRuleSet, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if read() != initial+1 {
		t.Fatal("new draft changed active generation")
	}
	if err := rules.DeleteRevision(ctx, p, path, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if read() != initial+2 {
		t.Fatal("live override deletion did not invalidate inherited generation")
	}
}
