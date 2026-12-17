package managementcore

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

func TestPGDashboardRulesAndPolicyUseSharedHistory(t *testing.T) {
	db, project, owner, _, svcs, adapter := coreFixture(t)
	ctx := context.Background()
	coordinator := management.New(db, adapter, nil)
	record := func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		details, ok := authz.MutationDetails(ctx)
		if !ok {
			t.Fatal("module dropped mutation attribution")
		}
		return coordinator.RecordExternalMutationTx(ctx, tx, p, details.Actor, "dashboard."+details.Action, apply)
	}
	rules := svcs.Rules.(service.TransactionalRulesService)
	rules.SetMutationRecorder(record)
	adapter.Policies.SetMutationRecorder(record)
	path := "notes"
	if _, err := rules.SaveDraft(ctx, project, &path, model.RuleSet{Read: "auth", Write: false}, nil, owner.String()); err != nil {
		t.Fatal(err)
	}
	if err := rules.DeployRevision(ctx, project, &path, nil, 0, owner.String()); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Policies.SetPolicy(ctx, project, authz.PolicyUsersRead, false, owner.String()); err != nil {
		t.Fatal(err)
	}
	var revision, count int
	if err := db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, project).Scan(&revision); err != nil || revision != 3 {
		t.Fatalf("head %d: %v", revision, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM management_snapshots WHERE project_id=$1`, project).Scan(&count); err != nil || count != 4 {
		t.Fatalf("snapshots %d: %v", count, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM management_audit WHERE project_id=$1 AND actor_id=$2 AND grant_id IS NULL AND event IN ('dashboard.rules.draft','dashboard.rules.deploy','dashboard.policy.update')`, project, owner).Scan(&count); err != nil || count != 3 {
		t.Fatalf("attribution %d: %v", count, err)
	}
	// A managed active operation fences every legacy wrapper before its write.
	if _, err := db.Exec(`UPDATE management_project_heads SET active_operation=$1 WHERE project_id=$2`, uuid.New(), project); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Policies.SetPolicy(ctx, project, authz.PolicyUsersRead, true, owner.String()); err == nil {
		t.Fatal("dashboard bypassed active operation")
	}
	if _, err := rules.SaveDraft(ctx, project, &path, model.RuleSet{Read: true, Write: true}, nil, owner.String()); err == nil {
		t.Fatal("rule dashboard bypassed active operation")
	}
	if err := db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, project).Scan(&revision); err != nil || revision != 3 {
		t.Fatalf("failed change advanced head %d: %v", revision, err)
	}
}
