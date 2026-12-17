package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

// Synthetic binding callbacks qualify coordinator transaction/identity-marker
// plumbing only. They are not a production origin/grant/session implementation.
type probeIntentBindings struct {
	failPlan, failOperation, mutatePlan, denyFence, denyPlan, allowRecovery bool
	fenceCalls, recoveryCalls                                               int
}

func (b *probeIntentBindings) Access(context.Context, Actor) error               { return nil }
func (b *probeIntentBindings) AuthorizeTx(context.Context, *sql.Tx, Actor) error { return nil }
func (b *probeIntentBindings) BindPlanTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO intent_probe(intent,grant_id,project,actor,plan,digest)VALUES($1,$2,$3,$4,$5,$6)`, a.DashboardIntentID, a.GrantID, a.ProjectID, a.ActorID, p.ID, p.Digest)
	if e != nil {
		return e
	}
	if b.failPlan {
		return errors.New("synthetic plan binding failure")
	}
	if b.mutatePlan {
		p.Digest = "mutated"
		p.Commands[0].Spec = json.RawMessage(`{"path":"mutated"}`)
	}
	return nil
}
func (b *probeIntentBindings) CheckPlanTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan, owner uuid.UUID) error {
	if b.denyPlan {
		return intentDenied()
	}
	if owner != uuid.Nil && owner != a.ActorID {
		return intentDenied()
	}
	var bound bool
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM intent_probe WHERE intent=$1 AND grant_id=$2 AND project=$3 AND actor=$4 AND plan=$5 AND digest=$6 AND operation IS NULL)`, a.DashboardIntentID, a.GrantID, a.ProjectID, a.ActorID, p.ID, p.Digest).Scan(&bound)
	if e != nil {
		return e
	}
	if !bound {
		return intentDenied()
	}
	return nil
}
func (b *probeIntentBindings) BindOperationTx(ctx context.Context, tx *sql.Tx, a Actor, p *Plan, op *Operation) error {
	if e := b.CheckPlanTx(ctx, tx, a, p, uuid.Nil); e != nil {
		return e
	}
	if _, e := tx.ExecContext(ctx, `INSERT INTO intent_probe(intent,grant_id,project,actor,plan,digest,operation)VALUES($1,$2,$3,$4,$5,$6,$7)`, a.DashboardIntentID, a.GrantID, a.ProjectID, a.ActorID, p.ID, p.Digest, op.ID); e != nil {
		return e
	}
	if b.failOperation {
		return errors.New("synthetic operation binding failure")
	}
	return nil
}
func (b *probeIntentBindings) FenceOperationTx(ctx context.Context, tx *sql.Tx, a Actor, op *Operation) error {
	b.fenceCalls++
	if b.denyFence {
		return intentDenied()
	}
	var bound bool
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM intent_probe WHERE intent=$1 AND grant_id=$2 AND project=$3 AND actor=$4 AND plan=$5 AND operation=$6)`, a.DashboardIntentID, a.GrantID, a.ProjectID, a.ActorID, op.PlanID, op.ID).Scan(&bound)
	if e != nil {
		return e
	}
	if !bound {
		return intentDenied()
	}
	return nil
}
func (b *probeIntentBindings) CheckRecoveryTx(ctx context.Context, tx *sql.Tx, current Actor, p *Plan, op *Operation, prior Actor) error {
	b.recoveryCalls++
	if !b.allowRecovery {
		return intentDenied()
	}
	if p.RecoveryOperationID == nil || *p.RecoveryOperationID != op.ID || sameIntentMarker(current.DashboardIntentID, prior.DashboardIntentID) {
		return intentDenied()
	}
	var bound bool
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM intent_probe WHERE intent=$1 AND grant_id=$2 AND project=$3 AND actor=$4 AND plan=$5 AND operation=$6)`, prior.DashboardIntentID, prior.GrantID, prior.ProjectID, prior.ActorID, op.PlanID, op.ID).Scan(&bound)
	if e != nil {
		return e
	}
	if !bound {
		return intentDenied()
	}
	return nil
}
func intentFixture(t *testing.T) (*Service, *probeIntentBindings, Actor, *database.DB) {
	t.Helper()
	db, p, owner := coordinatorFixture(t)
	if _, e := db.Exec(`CREATE TABLE intent_probe(intent UUID,grant_id UUID,project UUID,actor UUID,plan UUID,digest TEXT,operation UUID)`); e != nil {
		t.Fatal(e)
	}
	s := New(db, &probeAdapter{}, func(context.Context, Actor) error {
		return errors.New("generic external authorizer must not accept internal identity")
	})
	if e := s.SetCommitFence(func(context.Context, *sql.Tx, Actor) error {
		return errors.New("generic external fence must not accept internal identity")
	}); e != nil {
		t.Fatal(e)
	}
	b := &probeIntentBindings{}
	if e := s.SetDashboardIntentBindings(b); e != nil {
		t.Fatal(e)
	}
	a := testActor(p, owner)
	id := uuid.New()
	a.DashboardIntentID = &id
	a.Scopes = append(a.Scopes, "operations.cancel")
	return s, b, a, db
}
func intentCommand() []Command {
	return []Command{{ID: "collection", Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"intent_notes"}`)}}
}
func intentPlanApproval(t *testing.T, s *Service, a Actor) (*Plan, *Approval) {
	t.Helper()
	p, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := s.ConfirmOwner(context.Background(), a.ActorID, a.ProjectID, p.ID, p.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	return p, approval
}
func TestDashboardIntentDefaultDenyAndCanonicalIndexNormalization(t *testing.T) {
	a := testActor(uuid.New(), uuid.New())
	id := uuid.New()
	a.DashboardIntentID = &id
	s := New(nil, &probeAdapter{}, func(context.Context, Actor) error { return nil })
	if _, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, ""); safeError(e) != "DASHBOARD_INTENT_BINDING_REQUIRED" {
		t.Fatalf("nil private port accepted: %v", e)
	}
	if e := s.SetDashboardIntentBindings(&probeIntentBindings{}); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, ""); safeError(e) != "DASHBOARD_INTENT_BINDING_REQUIRED" {
		t.Fatal("missing commit fence accepted")
	}
	s.SetCommitFence(func(context.Context, *sql.Tx, Actor) error { return nil })
	zero := uuid.Nil
	a.DashboardIntentID = &zero
	if _, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, ""); safeError(e) != "DASHBOARD_INTENT_BINDING_REQUIRED" {
		t.Fatal("zero marker accepted")
	}
	a.DashboardIntentID = &id
	if _, e := s.Discover(context.Background(), a); safeError(e) != "DASHBOARD_INTENT_BINDING_REQUIRED" {
		t.Fatal("internal actor gained generic inventory access")
	}
	c, e := NormalizeDashboardIntentCommand(Command{Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(`{"index_type":"ttl"}`), RequiredScopes: []string{"client-forged"}})
	if e != nil || len(c.RequiredScopes) != 2 || c.RequiredScopes[0] != "indexes.write" || c.RequiredScopes[1] != "resources.delete" {
		t.Fatal("normalizer trusted client scopes", e)
	}
	if _, e = NormalizeDashboardIntentCommand(intentCommand()[0]); e == nil {
		t.Fatal("non-index intent normalization accepted")
	}
}
func TestDashboardIntentPlanBindingFailureAndMutationRollback(t *testing.T) {
	for _, mutate := range []bool{false, true} {
		t.Run(map[bool]string{false: "binding_failure", true: "readonly_integrity"}[mutate], func(t *testing.T) {
			s, b, a, db := intentFixture(t)
			b.failPlan = !mutate
			b.mutatePlan = mutate
			_, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, "")
			if e == nil {
				t.Fatal("invalid binding committed")
			}
			if mutate && safeError(e) != "DASHBOARD_INTENT_BINDING_INVALID" {
				t.Fatal("mutation not detected", e)
			}
			var n int
			if e = db.QueryRow(`SELECT (SELECT count(*) FROM management_plans)+(SELECT count(*) FROM management_snapshots)+(SELECT count(*) FROM management_audit)+(SELECT count(*) FROM management_project_heads)+(SELECT count(*) FROM intent_probe)`).Scan(&n); e != nil || n != 0 {
				t.Fatal("failed binding left durable plan/baseline/audit/intent", e)
			}
		})
	}
}
func TestDashboardIntentOperationBindingIsAtomicAndReadsAreExact(t *testing.T) {
	s, b, a, db := intentFixture(t)
	p, approval := intentPlanApproval(t, s, a)
	ctx := context.Background()
	b.failOperation = true
	if _, e := s.Apply(ctx, a, p.ID, approval.ID, uuid.New(), "0", ""); e == nil {
		t.Fatal("failed operation binding queued work")
	}
	var n int
	var consumed, active bool
	if e := db.QueryRow(`SELECT (SELECT count(*) FROM management_operations),(SELECT consumed_by IS NOT NULL FROM management_approvals WHERE id=$1),(SELECT active_operation IS NOT NULL FROM management_project_heads WHERE project_id=$2)`, approval.ID, a.ProjectID).Scan(&n, &consumed, &active); e != nil || n != 0 || consumed || active {
		t.Fatal("operation escaped binding transaction", e)
	}
	if e := db.QueryRow(`SELECT count(*) FROM intent_probe WHERE operation IS NOT NULL`).Scan(&n); e != nil || n != 0 {
		t.Fatal("failed binding row survived", e)
	}
	b.failOperation = false
	key := uuid.New()
	op, e := s.Apply(ctx, a, p.ID, approval.ID, key, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	replay, e := s.Apply(ctx, a, p.ID, approval.ID, key, "0", "")
	if e != nil || replay.ID != op.ID {
		t.Fatal("bound idempotency replay failed", e)
	}
	wrong := a
	id := uuid.New()
	wrong.DashboardIntentID = &id
	if _, e = s.GetPlan(ctx, wrong, p.ID); e == nil {
		t.Fatal("foreign intent read plan")
	}
	if _, e = s.GetOperation(ctx, wrong, op.ID); e == nil {
		t.Fatal("foreign intent read operation")
	}
	if _, e = s.Cancel(ctx, wrong, op.ID, ""); e == nil {
		t.Fatal("foreign intent cancelled operation")
	}
	external := a
	external.DashboardIntentID = nil
	s.authorize = func(context.Context, Actor) error { return nil }
	if _, e = s.GetPlan(ctx, external, p.ID); e == nil {
		t.Fatal("external actor read internal plan")
	}
	if _, e = s.GetOperation(ctx, external, op.ID); e == nil {
		t.Fatal("external actor read internal operation")
	}
	b.denyPlan = true
	if _, e = s.GetOwnerPlan(ctx, a.ActorID, a.ProjectID, p.ID); e == nil {
		t.Fatal("owner read bypassed binding")
	}
	if _, e = s.ConfirmOwner(ctx, a.ActorID, a.ProjectID, p.ID, p.Digest, "0", ""); e == nil {
		t.Fatal("owner confirm bypassed binding")
	}
	b.denyPlan = false
	if _, e = s.GetOperation(ctx, a, op.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Cancel(ctx, a, op.ID, ""); e != nil {
		t.Fatal(e)
	}
}
func TestDashboardIntentWorkerDenialAllowsFailureBookkeeping(t *testing.T) {
	for _, physical := range []bool{false, true} {
		t.Run(map[bool]string{false: "metadata", true: "physical"}[physical], func(t *testing.T) {
			s, b, a, db := intentFixture(t)
			if physical {
				if _, e := db.Exec(`CREATE TABLE physical_probe(project_id UUID PRIMARY KEY,operation_id UUID,state TEXT NOT NULL)`); e != nil {
					t.Fatal(e)
				}
				probe := &preparedProbe{db: db, service: s, resource: uuid.New()}
				s.SetPreparedAdapter(probe)
			}
			commands := intentCommand()
			if physical {
				a.Scopes = append(a.Scopes, "indexes.write")
				commands = physicalCommand()
			}
			p, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "0", Commands: commands}, "")
			if e != nil {
				t.Fatal(e)
			}
			approval, e := s.ConfirmOwner(context.Background(), a.ActorID, a.ProjectID, p.ID, p.Digest, "0", "")
			if e != nil {
				t.Fatal(e)
			}
			op, e := s.Apply(context.Background(), a, p.ID, approval.ID, uuid.New(), "0", "")
			if e != nil {
				t.Fatal(e)
			}
			b.denyFence = true
			if done, e := s.RunOnce(context.Background()); e != nil || !done {
				t.Fatal("denied worker bookkeeping failed", e)
			}
			var state string
			var liveLease, active bool
			if e := db.QueryRow(`SELECT state,lease_id IS NOT NULL OR lease_until IS NOT NULL FROM management_operations WHERE id=$1`, op.ID).Scan(&state, &liveLease); e != nil || state != "failed" || liveLease {
				t.Fatal("binding denial stuck worker lease", e)
			}
			if e := db.QueryRow(`SELECT active_operation IS NOT NULL FROM management_project_heads WHERE project_id=$1`, a.ProjectID).Scan(&active); e != nil || active {
				t.Fatal("binding denial stuck project", e)
			}
			var n int
			if e := db.QueryRow(`SELECT count(*) FROM probe WHERE project_id=$1`, a.ProjectID).Scan(&n); e != nil || n != 0 {
				t.Fatal("unauthorized metadata effect", e)
			}
			if physical {
				if e := db.QueryRow(`SELECT count(*) FROM physical_probe`).Scan(&n); e != nil || n != 0 {
					t.Fatal("unauthorized physical staging effect", e)
				}
			}
		})
	}
}
func TestDashboardIntentRecoveryUsesHistoricalBindingNotOldAuthority(t *testing.T) {
	s, b, old, db := intentFixture(t)
	p, approval := intentPlanApproval(t, s, old)
	op, e := s.Apply(context.Background(), old, p.ID, approval.ID, uuid.New(), "0", "")
	if e != nil {
		t.Fatal(e)
	}
	b.denyFence = true
	if _, e = s.RunOnce(context.Background()); e != nil {
		t.Fatal(e)
	}
	b.denyFence = false
	expired := old
	expired.ExpiresAt = time.Now().Add(-time.Hour)
	raw, _ := json.Marshal(expired)
	if _, e = db.Exec(`UPDATE management_operations SET actor=$1 WHERE id=$2`, raw, op.ID); e != nil {
		t.Fatal(e)
	}
	fresh := old
	intent := uuid.New()
	fresh.DashboardIntentID = &intent
	fresh.GrantID = uuid.New()
	input := PlanInput{BaseRevision: "0", RecoveryOperationID: &op.ID}
	if _, e = s.Plan(context.Background(), fresh, input, ""); e == nil {
		t.Fatal("unconfigured recovery permission accepted")
	}
	b.allowRecovery = true
	if _, e = s.Plan(context.Background(), fresh, input, ""); e != nil {
		t.Fatal("old expired identity wrongly required as active cleanup actor", e)
	}
	if b.recoveryCalls < 2 {
		t.Fatal("structural recovery hook omitted")
	}
}

func TestDashboardIntentGenericHTTPRemainsClosedWithConfiguredPrivatePort(t *testing.T) {
	a := testActor(uuid.New(), uuid.New())
	intent := uuid.New()
	a.DashboardIntentID = &intent
	s := New(nil, &probeAdapter{}, func(context.Context, Actor) error { return nil })
	s.SetCommitFence(func(context.Context, *sql.Tx, Actor) error { return nil })
	s.SetDashboardIntentBindings(&probeIntentBindings{})
	app := fiber.New()
	passthrough := func(c *fiber.Ctx) error { return c.Next() }
	Register(app, app.Group("/api/v1"), s, HTTPAuth{Require: func(...string) fiber.Handler { return passthrough }, Owner: func(bool) fiber.Handler { return passthrough }, Subject: func(*fiber.Ctx) (Actor, bool) { return a, true }})
	prefix := "/v1/management/projects/" + a.ProjectID.String()
	for _, path := range []string{"/configuration", "/configuration/export", "/configuration/history", "/audit", "/database/collections", "/database/indexes", "/database/indexes/" + uuid.NewString() + "/status", "/configuration/plans/" + uuid.NewString(), "/operations/" + uuid.NewString()} {
		response, e := app.Test(httptest.NewRequest("GET", prefix+path, nil))
		if e != nil {
			t.Fatal(e)
		}
		response.Body.Close()
		if response.StatusCode != 403 {
			t.Fatal("private actor entered generic management HTTP", response.StatusCode)
		}
	}
}
func TestDashboardIntentConfiguredProbeExecutionDoesNotRelaxExternalFences(t *testing.T) {
	s, _, a, db := intentFixture(t)
	p, approval := intentPlanApproval(t, s, a)
	op, e := s.Apply(context.Background(), a, p.ID, approval.ID, uuid.New(), "0", "")
	if e != nil {
		t.Fatal(e)
	}
	if done, e := s.RunOnce(context.Background()); e != nil || !done {
		t.Fatal(e)
	}
	result, e := s.GetOperation(context.Background(), a, op.ID)
	if e != nil || result.State != "succeeded" {
		t.Fatal("configured synthetic operation failed", e)
	}
	var count int
	if e = db.QueryRow(`SELECT count(*) FROM probe WHERE project_id=$1`, a.ProjectID).Scan(&count); e != nil || count != 1 {
		t.Fatal("configured probe effect missing", e)
	}
	// Fixture's generic external CheckGrant/Fence callbacks always reject; this
	// success belongs solely to explicit synthetic private callbacks, not auth DI.
}

func TestDashboardIntentStoredMarkersDefaultDenyOwnerAndMissingPort(t *testing.T) {
	s, b, a, db := intentFixture(t)
	ctx := context.Background()
	p, e := s.Plan(ctx, a, PlanInput{BaseRevision: "0", Commands: intentCommand()}, "")
	if e != nil {
		t.Fatal(e)
	}
	s.intentBindings = nil
	if _, e = s.GetPlan(ctx, a, p.ID); e == nil {
		t.Fatal("missing port read internal plan")
	}
	if _, e = s.GetOwnerPlan(ctx, a.ActorID, a.ProjectID, p.ID); e == nil {
		t.Fatal("missing port permitted owner preview")
	}
	if _, e = s.ConfirmOwner(ctx, a.ActorID, a.ProjectID, p.ID, p.Digest, "0", ""); e == nil {
		t.Fatal("missing port confirmed owner plan")
	}
	var n int
	if e = db.QueryRow(`SELECT count(*) FROM management_approvals`).Scan(&n); e != nil || n != 0 {
		t.Fatal("missing binding port recorded approval", e)
	}
	s.SetDashboardIntentBindings(b)
	stripped := a
	stripped.DashboardIntentID = nil
	raw, _ := json.Marshal(stripped)
	if _, e = db.Exec(`UPDATE management_plans SET actor=$1 WHERE id=$2`, raw, p.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.GetOwnerPlan(ctx, a.ActorID, a.ProjectID, p.ID); e == nil {
		t.Fatal("private Plan marker ignored stripped Actor marker")
	}
	if _, e = s.ConfirmOwner(ctx, a.ActorID, a.ProjectID, p.ID, p.Digest, "0", ""); e == nil {
		t.Fatal("stripped marker confirmed owner plan")
	}
	if e = db.QueryRow(`SELECT count(*) FROM management_approvals`).Scan(&n); e != nil || n != 0 {
		t.Fatal("mismatched marker recorded approval", e)
	}
}
