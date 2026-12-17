package managementcore

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

const nativeProcessFixture = "SUPERSO_NATIVE_PREPARED_FIXTURE"

type nativeExitAfterPrepare struct {
	*PreparedCoreAdapter
	project, operation uuid.UUID
}

func (a *nativeExitAfterPrepare) Prepare(ctx context.Context, project, operation uuid.UUID) error {
	if project != a.project || operation != a.operation {
		return errors.New("native process fixture operation mismatch")
	}
	if e := a.PreparedCoreAdapter.Prepare(ctx, project, operation); e != nil {
		return e
	}
	// Native Prepare has returned successfully and its job is durable. No DDL
	// is interrupted; this owned child exits before coordinator activation.
	os.Exit(86)
	return nil
}

// Reconstruct existing constructors only. The synthetic identity callback is
// exact to this fixture's actor tuple; real account/grant/HTTP authority is not
// qualified. Native preparation still uses the canonical stored-plan/op fence.
func nativeProcessCoordinator(t *testing.T, db *database.DB, expected management.Actor, target *uuid.UUID) (*management.Service, *Adapter) {
	t.Helper()
	svcs := service.NewDatabaseServices(db)
	policies := authz.NewStore(db)
	policies.SetPolicyValidator(svcs.Rules.(service.TransactionalRulesService).ValidatePolicyTx)
	core, e := New(db, svcs.Rules, policies, "http://127.0.0.1:8080/v1")
	if e != nil {
		t.Fatal("native Core fixture constructor failed")
	}
	cursor := management.New(db, core, nil)
	core.Collections, e = NewCollectionAdapter(svcs.Collection, repository.NewCollectionRepository(db), cursor)
	if e != nil {
		t.Fatal("native collection fixture constructor failed")
	}
	core.Indexes, e = NewIndexAdapter(svcs.Index, repository.NewIndexRepository(db), cursor)
	if e != nil {
		t.Fatal("native index fixture constructor failed")
	}
	prepared, e := NewPreparedAdapter(core)
	if e != nil {
		t.Fatal("native prepared fixture constructor failed")
	}
	var adapter management.PreparedAdapter = prepared
	if target != nil {
		adapter = &nativeExitAfterPrepare{prepared, expected.ProjectID, *target}
	}
	coordinator := management.New(db, adapter, func(_ context.Context, actual management.Actor) error {
		if actual.ProjectID != expected.ProjectID || actual.ActorID != expected.ActorID || actual.GrantID != expected.GrantID || actual.PrincipalID != nil || actual.DashboardIntentID != nil {
			return errors.New("synthetic native fixture identity mismatch")
		}
		return nil
	})
	core.Cursor, core.Collections.Cursor, core.Indexes.Cursor = coordinator, coordinator, coordinator
	core.Indexes.Service.SetPreparationAuthorizer(coordinator.AuthorizePreparation)
	return coordinator, core
}

func nativeProcessSchema(raw string) bool {
	return regexp.MustCompile(`^core_[0-9a-f]{32}$`).MatchString(raw)
}

func TestNativePreparedProcessChild(t *testing.T) {
	if os.Getenv(nativeProcessFixture) != "1" {
		return
	}
	schema := os.Getenv("SUPERSO_NATIVE_PREPARED_SCHEMA")
	if !nativeProcessSchema(schema) {
		t.Fatal("refusing nonfixture native schema")
	}
	ids := make([]uuid.UUID, 3)
	for n, key := range []string{"PROJECT", "OPERATION", "PLAN"} {
		raw := os.Getenv("SUPERSO_NATIVE_PREPARED_" + key)
		id, e := uuid.Parse(raw)
		if e != nil || id == uuid.Nil || id.String() != raw {
			t.Fatal("refusing invalid native fixture identity")
		}
		ids[n] = id
	}
	q := url.Values{"host": {"/Users/abdullahi/Desktop/superso_live/.run/p10/socket"}, "port": {"55510"}, "user": {"postgres"}, "sslmode": {"disable"}, "search_path": {schema}}
	db, e := database.Connect("postgres:///prog12_core?" + q.Encode())
	if e != nil {
		t.Fatal("native child fixture unavailable")
	}
	defer db.Close()
	var actorRaw []byte
	var valid bool
	if e = db.QueryRow(`SELECT current_schema()=$1 AND (SELECT count(*) FROM management_operations WHERE state='queued')=1`, schema).Scan(&valid); e != nil || !valid {
		t.Fatal("native child fixture scope mismatch")
	}
	if e = db.QueryRow(`SELECT o.actor FROM management_operations o JOIN management_plans p ON p.id=o.plan_id AND p.project_id=o.project_id AND p.actor_id=o.actor_id AND p.grant_id=o.grant_id JOIN projects pr ON pr.id=o.project_id AND pr.developer_id=o.actor_id WHERE o.id=$1 AND o.project_id=$2 AND o.plan_id=$3 AND o.state='queued'`, ids[1], ids[0], ids[2]).Scan(&actorRaw); e != nil {
		t.Fatal("native child lacks exact queued stored binding")
	}
	var actor management.Actor
	if json.Unmarshal(actorRaw, &actor) != nil || actor.ProjectID != ids[0] || actor.ActorID == uuid.Nil || actor.GrantID == uuid.Nil || actor.PrincipalID != nil || actor.DashboardIntentID != nil {
		t.Fatal("native child actor binding invalid")
	}
	s, _ := nativeProcessCoordinator(t, db, actor, &ids[1])
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, _ = s.RunOnce(ctx)
	t.Fatal("native child did not reach successful post-Prepare boundary")
}

func TestPGNativePreparedProcessLossRequiresBoundCleanup(t *testing.T) {
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit disposable native Core fixture required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture native-process database")
	}
	for key, values := range u.Query() {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			t.Fatal("refusing native-process fixture options")
		}
	}
	db, project, owner, collection, _, _ := coreFixture(t)
	actor := management.Actor{ProjectID: project, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "collections.read", "rules.read", "indexes.read", "indexes.write", "policies.read", "security.read", "resources.delete"}}
	s, core := nativeProcessCoordinator(t, db, actor, nil)
	command := func(name, field string) management.Command {
		b, e := json.Marshal(map[string]any{"collection_id": collection, "name": name, "index_type": "single_field", "fields": []map[string]string{{"field": field, "type": "string", "order": "ASC"}}})
		if e != nil {
			t.Fatal(e)
		}
		return management.Command{ID: name, Method: "POST", Route: "/database/indexes", ExpectedRevision: "0", Spec: b}
	}
	submit := func(s *management.Service, input management.PlanInput) *management.Operation {
		t.Helper()
		plan, e := s.Plan(context.Background(), actor, input, "native-process-fixture")
		if e != nil {
			t.Fatal("native plan rejected", e)
		}
		approval, e := s.ConfirmOwner(context.Background(), owner, project, plan.ID, plan.Digest, plan.BaseRevision, "native-process-fixture")
		if e != nil {
			t.Fatal("native owner receipt rejected", e)
		}
		op, e := s.Apply(context.Background(), actor, plan.ID, approval.ID, uuid.New(), plan.BaseRevision, "native-process-fixture")
		if e != nil {
			t.Fatal("native apply rejected", e)
		}
		return op
	}
	other := submit(s, management.PlanInput{BaseRevision: "0", Commands: []management.Command{command("unrelated_native", "untouched")}})
	if worked, e := s.RunOnce(context.Background()); e != nil || !worked {
		t.Fatal("unrelated native index setup failed", e)
	}
	other, e = s.GetOperation(context.Background(), actor, other.ID)
	if e != nil || other.State != "succeeded" || len(other.Steps) != 1 {
		t.Fatal("unrelated native index not terminal", e)
	}
	otherID, e := uuid.Parse(other.Steps[0].ResourceID)
	if e != nil {
		t.Fatal(e)
	}
	otherIndex, e := core.Indexes.Service.Status(context.Background(), project, otherID)
	if e != nil || !otherIndex.PhysicalVerified || len(otherIndex.PhysicalNames) != 1 {
		t.Fatal("unrelated native index not verified", e)
	}
	otherName := otherIndex.PhysicalNames[0]
	otherOID := nativeCatalogOID(t, db, otherName, true)
	base := other.ProjectRevision
	op := submit(s, management.PlanInput{BaseRevision: base, Commands: []management.Command{command("interrupted_native", "title")}})
	var schema string
	if e = db.QueryRow(`SELECT current_schema()`).Scan(&schema); e != nil || !nativeProcessSchema(schema) {
		t.Fatal("native parent fixture schema invalid")
	}
	before := nativeSnapshotRecord(t, db, project, base)
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	// Timeout targets only this stored owned child handle, never a DB process.
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestNativePreparedProcessChild$", "-test.count=1", "-test.timeout=25s")
	cmd.Env = []string{nativeProcessFixture + "=1", "SUPERSO_NATIVE_PREPARED_SCHEMA=" + schema, "SUPERSO_NATIVE_PREPARED_PROJECT=" + project.String(), "SUPERSO_NATIVE_PREPARED_OPERATION=" + op.ID.String(), "SUPERSO_NATIVE_PREPARED_PLAN=" + op.PlanID.String()}
	output, e := cmd.CombinedOutput()
	var exited *exec.ExitError
	if !errors.As(e, &exited) || exited.ExitCode() != 86 {
		t.Fatalf("owned native child missed post-Prepare exit: %v, fixture output: %s", e, output)
	}
	op, e = s.GetOperation(ctx, actor, op.ID)
	if e != nil || op.State != "running" || op.Phase != "staged" || len(op.ResidualResources) != 1 || len(op.Steps) != 1 {
		t.Fatal("native interruption lost staged binding", e)
	}
	jobs, e := core.Indexes.Service.Jobs(ctx, project, op.ID)
	if e != nil || len(jobs) != 1 || jobs[0].State != "prepared" || jobs[0].OperationID != op.ID || len(jobs[0].PhysicalNames) != 1 || jobs[0].LeaseID != nil || jobs[0].LeaseUntil != nil {
		t.Fatal("native prepared job not durable", e)
	}
	job := jobs[0]
	if op.Steps[0].ResourceID != job.IndexID.String() || op.ResidualResources[0] != job.IndexID.String() {
		t.Fatal("native candidate not bound to exact staged resource")
	}
	candidate := job.PhysicalNames[0]
	if candidate == otherName || nativeCatalogOID(t, db, candidate, true) == 0 {
		t.Fatal("native candidate missing or aliased unrelated index")
	}
	idx, e := core.Indexes.Service.Status(ctx, project, job.IndexID)
	if e != nil || idx.State == "ready" || idx.PhysicalVerified || idx.Generation != 0 {
		t.Fatal("unactivated native candidate advertised ready", e)
	}
	if nativeSnapshotRecord(t, db, project, base) != before {
		t.Fatal("native prepare changed immutable configuration snapshots")
	}
	if _, e = db.ExecContext(ctx, `UPDATE management_operations SET lease_until=clock_timestamp()-interval '1 second' WHERE project_id=$1 AND id=$2`, project, op.ID); e != nil {
		t.Fatal(e)
	}
	fresh, freshCore := nativeProcessCoordinator(t, db, actor, nil)
	if worked, e := fresh.RunOnce(ctx); e != nil || worked {
		t.Fatal("native restart replayed interrupted operation", e)
	}
	old, e := fresh.GetOperation(ctx, actor, op.ID)
	if e != nil || old.State != "recovery_required" || old.Phase != "staged" || len(old.ResidualResources) != 1 {
		t.Fatal("native restart discarded recovery barrier", e)
	}
	_, e = fresh.Plan(ctx, actor, management.PlanInput{BaseRevision: base, Commands: []management.Command{command("blocked_native", "blocked")}}, "native-process-barrier")
	var classified *management.Fault
	if !errors.As(e, &classified) || classified.Code != "RECOVERY_REQUIRED" {
		t.Fatal("ordinary native plan did not preserve exact residual barrier", e)
	}
	if nativeCatalogOID(t, db, candidate, true) == 0 || nativeSnapshotRecord(t, db, project, base) != before {
		t.Fatal("native restart implicitly cleaned or snapshotted candidate")
	}
	recovery := submit(fresh, management.PlanInput{BaseRevision: base, RecoveryOperationID: &op.ID})
	if worked, e := fresh.RunOnce(ctx); e != nil || !worked {
		t.Fatal("approved exact native cleanup failed", e)
	}
	result, e := fresh.GetOperation(ctx, actor, recovery.ID)
	if e != nil || result.State != "succeeded" || result.Phase != "retired" || len(result.ResidualResources) != 0 {
		t.Fatal("native cleanup did not reach verified terminal state", e)
	}
	old, e = fresh.GetOperation(ctx, actor, op.ID)
	if e != nil || old.Phase != "recovered" || len(old.ResidualResources) != 0 {
		t.Fatal("native old receipt not resolved", e)
	}
	if nativeCatalogOID(t, db, candidate, false) != 0 || nativeCatalogOID(t, db, otherName, true) != otherOID {
		t.Fatal("native cleanup retained candidate or replaced unrelated physical index")
	}
	idx, e = freshCore.Indexes.Service.Status(ctx, project, job.IndexID)
	if e != nil || idx.State != "cancelled" || idx.PhysicalVerified || idx.Generation != 0 {
		t.Fatal("cancelled reserved native definition not discoverable", e)
	}
	_, e = fresh.Plan(ctx, actor, management.PlanInput{BaseRevision: result.ProjectRevision, Commands: []management.Command{command("interrupted_native", "title")}}, "native-reservation")
	if !errors.As(e, &classified) || classified.Code != "INDEX_EXISTS" {
		t.Fatal("cleanup did not retain exact cancelled definition reservation", e)
	}
	var snapshotted, active bool
	if e = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM management_snapshots s,jsonb_array_elements(s.configuration->'observed'->'indexes') i WHERE s.project_id=$1 AND s.revision=$2::bigint AND i->>'id'=$3 AND i->>'state'='cancelled')`, project, result.ProjectRevision, job.IndexID.String()).Scan(&snapshotted); e != nil || !snapshotted {
		t.Fatal("cleanup cleared native residual before cancelled inventory snapshot", e)
	}
	if e = db.QueryRow(`SELECT active_operation IS NOT NULL FROM management_project_heads WHERE project_id=$1`, project).Scan(&active); e != nil || active {
		t.Fatal("native recovery retained active project claim", e)
	}
	if nativeSnapshotRecord(t, db, project, base) != before {
		t.Fatal("native cleanup rewrote historical snapshots")
	}
	otherAfter, e := freshCore.Indexes.Service.Status(ctx, project, otherID)
	if e != nil || otherAfter.State != "ready" || !otherAfter.PhysicalVerified || otherAfter.Generation != otherIndex.Generation || otherAfter.Revision != otherIndex.Revision {
		t.Fatal("native cleanup changed unrelated logical index", e)
	}
}

func nativeCatalogOID(t *testing.T, db *database.DB, name string, requireValid bool) int64 {
	t.Helper()
	var oid int64
	if e := db.QueryRow(`SELECT COALESCE((SELECT c.oid::bigint FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_index i ON i.indexrelid=c.oid WHERE n.nspname=current_schema() AND c.relname=$1 AND i.indrelid='db_documents'::regclass AND (NOT $2 OR (i.indisvalid AND i.indisready))),0)`, name, requireValid).Scan(&oid); e != nil {
		t.Fatal("native catalog observation failed")
	}
	return oid
}

func nativeSnapshotRecord(t *testing.T, db *database.DB, project uuid.UUID, through string) string {
	t.Helper()
	var record string
	if e := db.QueryRow(`SELECT COALESCE(jsonb_agg(jsonb_build_object('revision',revision,'configuration',configuration,'digest',digest,'operation_id',operation_id) ORDER BY revision),'[]'::jsonb)::text FROM management_snapshots WHERE project_id=$1 AND revision<=$2::bigint`, project, through).Scan(&record); e != nil {
		t.Fatal(e)
	}
	return record
}
