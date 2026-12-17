package managementcore

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

// Real coordinator + Core services + PostgreSQL DDL. Delegation here is a
// synthetic callback; this is not a real account/grant/HTTP or stage journey.
func TestPGPreparedCoordinatorCreatesAndRetiresPhysicalResources(t *testing.T) {
	db, p, owner, _, svcs, core := coreFixture(t)
	prepared, e := NewPreparedAdapter(core)
	if e != nil {
		t.Fatal(e)
	}
	coordinator := management.New(db, prepared, func(context.Context, management.Actor) error { return nil })
	core.Indexes.Service.SetPreparationAuthorizer(coordinator.AuthorizePreparation)
	core.Indexes.Service.SetTTLDeleter(svcs.Document.(service.TransactionalDocumentService).DeleteExpiredTx)
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "collections.write", "rules.write", "rules.deploy", "indexes.write", "resources.delete"}}
	base := "0"
	run := func(commands []management.Command) *management.Operation {
		t.Helper()
		plan, e := coordinator.Plan(context.Background(), actor, management.PlanInput{Commands: commands, BaseRevision: base}, "physical-core")
		if e != nil {
			t.Fatal(e)
		}
		approval, e := coordinator.ConfirmOwner(context.Background(), owner, p, plan.ID, plan.Digest, base, "physical-core")
		if e != nil {
			t.Fatal(e)
		}
		op, e := coordinator.Apply(context.Background(), actor, plan.ID, approval.ID, uuid.New(), base, "physical-core")
		if e != nil {
			t.Fatal(e)
		}
		if done, e := coordinator.RunOnce(context.Background()); e != nil || !done {
			t.Fatalf("worker %v %v", done, e)
		}
		got, e := coordinator.GetOperation(context.Background(), actor, op.ID)
		if e != nil {
			t.Fatal(e)
		}
		if got.State != "succeeded" || got.Phase != "retired" || len(got.ResidualResources) != 0 {
			t.Fatalf("not completed %+v", got)
		}
		base = got.ProjectRevision
		return got
	}
	created := run(newPreparedCommands(p, "coordinated_notes"))
	if len(created.Steps) != 2 || created.Steps[0].ID != "collection" || created.Steps[1].ID != "index" {
		t.Fatalf("wrong steps %+v", created)
	}
	id := uuid.MustParse(created.Steps[1].ResourceID)
	physical, e := core.Indexes.Service.Status(context.Background(), p, id)
	if e != nil || !physical.PhysicalVerified || physical.State != "ready" || physical.Generation != 1 {
		t.Fatalf("physical readiness %+v %v", physical, e)
	}
	var physicalCount int
	if e = db.QueryRow(`SELECT count(*) FROM pg_index pi JOIN pg_class pc ON pc.oid=pi.indexrelid JOIN pg_namespace ns ON ns.oid=pc.relnamespace WHERE ns.nspname=current_schema() AND pc.relname LIKE $1 AND pi.indisvalid AND pi.indisready`, "sxi_"+fmt.Sprintf("%x", id[:])+"_g%").Scan(&physicalCount); e != nil || physicalCount == 0 {
		t.Fatalf("no verified physical artifact %d %v", physicalCount, e)
	}
	// Rebuild changes generation and verifies old generation retirement before a
	// terminal operation. A separate deletion refreshes the final resource CAS.
	rebuilt := run([]management.Command{{ID: "rebuild", Method: "POST", Route: "/database/indexes/" + id.String() + "/rebuild", ExpectedRevision: created.Steps[1].Revision, Spec: json.RawMessage(`{"expected_generation":"1"}`)}})
	physical, e = core.Indexes.Service.Status(context.Background(), p, id)
	if e != nil || physical.Generation != 2 || !physical.PhysicalVerified {
		t.Fatalf("bad rebuilt state %+v %v", physical, e)
	}
	if e = db.QueryRow(`SELECT count(*) FROM pg_class pc JOIN pg_namespace ns ON ns.oid=pc.relnamespace WHERE ns.nspname=current_schema() AND pc.relname LIKE $1`, "sxi_"+fmt.Sprintf("%x", id[:])+"_g1_%").Scan(&physicalCount); e != nil || physicalCount != 0 {
		t.Fatalf("old generation retained %d %v", physicalCount, e)
	}
	deleted := run([]management.Command{{ID: "delete", Method: "DELETE", Route: "/database/indexes/" + id.String(), ExpectedRevision: rebuilt.Steps[0].Revision, Spec: json.RawMessage(`{}`)}})
	idx, e := repository.NewIndexRepository(db).Get(context.Background(), p, id)
	if e != nil || idx.State != "deleted" || deleted.Steps[0].Revision != fmt.Sprint(idx.Revision) {
		t.Fatalf("wrong final delete revision %+v %+v %v", deleted, idx, e)
	}
	if e = db.QueryRow(`SELECT count(*) FROM pg_class pc JOIN pg_namespace ns ON ns.oid=pc.relnamespace WHERE ns.nspname=current_schema() AND pc.relname LIKE $1`, "sxi_"+fmt.Sprintf("%x", id[:])+"_g%").Scan(&physicalCount); e != nil || physicalCount != 0 {
		t.Fatalf("physical delete incomplete %d %v", physicalCount, e)
	}
	var incomplete int
	if e = db.QueryRow("SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND state<>'completed'", p).Scan(&incomplete); e != nil || incomplete != 0 {
		t.Fatalf("success with incomplete jobs %d %v", incomplete, e)
	}
	live, e := core.RulesRepo.GetLive(context.Background(), p, func() *string { s := "coordinated_notes"; return &s }())
	if e != nil || live.Rules.Read != false {
		t.Fatalf("collection initialization changed %+v %v", live, e)
	}
}
