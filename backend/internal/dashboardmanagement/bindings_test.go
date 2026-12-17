package dashboardmanagement

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
)

// Synthetic inert rows permit deliberate clock and scope variants without
// modifying immutable production grants or exposing bearer credentials.
func inertFixture(t *testing.T, f fixture, s *Service, intentExpiry, grantExpiry time.Time, scopesExtra bool) uuid.UUID {
	t.Helper()
	r := createRequest()
	in, e := normalizeRequest(r)
	if e != nil {
		t.Fatal(e)
	}
	raw, h, e := encode(in)
	if e != nil {
		t.Fatal(e)
	}
	id, gid := uuid.New(), uuid.New()
	scopes := scopesFor(in.Commands)
	if scopesExtra {
		scopes = append(scopes, "configuration.approve")
	}
	encoded, _ := json.Marshal(scopes)
	e = transact(t, f.db, func(tx *sql.Tx) error {
		_, e := tx.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,created_at,expires_at,origin,dashboard_intent_id)VALUES($1,$2,$3,0,'fixture',$4,$5,'synthetic-clock',NOW()-INTERVAL '2 hours',$6,'dashboard_intent',$7)`, gid, f.project, f.owner, "synthetic-"+gid.String(), encoded, grantExpiry, id)
		if e != nil {
			return e
		}
		_, e = tx.Exec(`INSERT INTO management_dashboard_intents(id,project_id,owner_id,session_version,grant_id,kind,request,request_digest,base_revision,create_idempotency_key,apply_idempotency_key,created_at,expires_at)VALUES($1,$2,$3,0,$4,'index.create',$5,$6,0,$7,$8,NOW()-INTERVAL '2 hours',$9)`, id, f.project, f.owner, gid, raw, h, r.IdempotencyKey, uuid.New(), intentExpiry)
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	return id
}
func TestPGIntentMinDeadlineAndExpiredAuthority(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	ctx := context.Background()
	o := ownerSession(f)
	for _, tc := range []struct {
		name  string
		i, g  time.Time
		allow bool
	}{{"intent-min", now.Add(time.Minute), now.Add(2 * time.Minute), true}, {"grant-min", now.Add(2 * time.Minute), now.Add(time.Minute), true}, {"expired-intent", now.Add(-time.Minute), now.Add(time.Minute), false}, {"expired-grant", now.Add(time.Minute), now.Add(-time.Minute), false}} {
		t.Run(tc.name, func(t *testing.T) {
			id := inertFixture(t, f, s, tc.i, tc.g, false)
			_, a, e := s.owned(ctx, o, id)
			if !tc.allow {
				if e == nil {
					t.Fatal("expired authority accepted")
				}
				if _, e = s.Get(ctx, o, id); e == nil {
					t.Fatal("owner session renewed authority")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			want := tc.i
			if tc.g.Before(want) {
				want = tc.g
			}
			if !a.ExpiresAt.Equal(want) {
				t.Fatal("deadline not min")
			}
			if e = s.Access(ctx, a); e != nil {
				t.Fatal(e)
			}
		})
	}
	id := inertFixture(t, f, s, now.Add(time.Minute), now.Add(time.Minute), true)
	if _, _, e := s.owned(ctx, o, id); e == nil {
		t.Fatal("overscoped persisted grant accepted")
	}
}
func TestPGIntentPreinsertBindingRollbackAndSubstitution(t *testing.T) {
	f, s, c, a := serviceFixture(t)
	ctx := context.Background()
	r := createRequest()
	a.reject = true
	_, _ = s.Create(ctx, ownerSession(f), r, "")
	var id uuid.UUID
	if e := f.db.QueryRow(`SELECT id FROM management_dashboard_intents WHERE create_idempotency_key=$1`, r.IdempotencyKey).Scan(&id); e != nil {
		t.Fatal(e)
	}
	i, actor, e := s.owned(ctx, ownerSession(f), id)
	if e != nil {
		t.Fatal(e)
	}
	in, _ := normalizeRequest(r)
	p := &management.Plan{DashboardIntentID: &id, ID: uuid.New(), ProjectID: f.project, ActorID: f.owner, GrantID: i.GrantID, BaseRevision: "0", Commands: in.Commands, Digest: "synthetic", Status: "prepared", ExpiresAt: time.Now().Add(time.Minute)}
	tx, e := s.begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.BindPlanTx(ctx, tx, actor, p); e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = tx.Commit(); e == nil {
		t.Fatal("uninserted plan committed")
	}
	i, _, e = s.owned(ctx, ownerSession(f), id)
	if e != nil || i.PlanID != nil || i.State != StatePlanning {
		t.Fatal("preinsert rollback lost")
	}
	bad := *p
	bad.Commands = append([]management.Command(nil), p.Commands...)
	bad.Commands[0].Spec = json.RawMessage(`{"name":"substituted"}`)
	tx, _ = s.begin(ctx)
	if e = s.BindPlanTx(ctx, tx, actor, &bad); e == nil {
		tx.Rollback()
		t.Fatal("request substituted")
	}
	tx.Rollback()
	a.reject = false
	v, e := s.Create(ctx, ownerSession(f), r, "")
	if e != nil {
		t.Fatal(e)
	}
	p, e = c.GetPlan(ctx, actor, v.Plan.ID)
	if e != nil {
		t.Fatal(e)
	}
	tx, _ = s.begin(ctx)
	op := &management.Operation{ID: uuid.New(), PlanID: p.ID, ProjectID: f.project, State: "queued"}
	if e = s.BindOperationTx(ctx, tx, actor, p, op); e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = tx.Commit(); e == nil {
		t.Fatal("uninserted operation committed")
	}
	i, _, e = s.owned(ctx, ownerSession(f), id)
	if e != nil || i.OperationID != nil || i.State != StatePlanned {
		t.Fatal("operation rollback lost")
	}
}
func TestPGIntentFreshRecoveryPreservesHistoricalRevocation(t *testing.T) {
	f, s, c, _ := serviceFixture(t)
	ctx := context.Background()
	o := ownerSession(f)
	v, e := s.Create(ctx, o, createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	receipt, e := c.ConfirmOwner(ctx, f.owner, f.project, v.Plan.ID, v.Plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	v, e = s.Apply(ctx, o, v.ID, receipt.ID, v.Plan.Digest, "")
	if e != nil {
		t.Fatal(e)
	}
	// Simulate only canonical recovery metadata after a failed physical stage.
	// No DDL, provider, worker or real physical build is exercised by this fixture.
	op := *v.Operation
	op.State = "recovery_required"
	op.Phase = "staged"
	op.ResidualResources = []string{"synthetic-index"}
	raw, _ := json.Marshal(op)
	if _, e = f.db.Exec(`UPDATE management_operations SET state='recovery_required',document=$2 WHERE id=$1`, op.ID, raw); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1`, f.project); e != nil {
		t.Fatal(e)
	}
	var priorGrant uuid.UUID
	if e = f.db.QueryRow(`SELECT grant_id FROM management_dashboard_intents WHERE id=$1`, v.ID).Scan(&priorGrant); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE management_grants SET revoked_at=NOW() WHERE id=$1`, priorGrant); e != nil {
		t.Fatal(e)
	}
	r := CreateRequest{Kind: KindIndexRecover, BaseRevision: "0", IdempotencyKey: uuid.New(), PriorRecoveryOperationID: &op.ID}
	recovery, e := s.Create(ctx, o, r, "")
	if e != nil {
		t.Fatal(e)
	}
	if recovery.Plan == nil || len(recovery.Plan.Commands) != 0 || recovery.Plan.RecoveryOperationID == nil || *recovery.Plan.RecoveryOperationID != op.ID || recovery.Operation != nil {
		t.Fatal("recovery replayed commands or autoapplied")
	}
	if _, e = s.Get(ctx, o, v.ID); e == nil {
		t.Fatal("old authority revived")
	}
	var revoked bool
	if e = f.db.QueryRow(`SELECT revoked_at IS NOT NULL FROM management_grants WHERE id=$1`, priorGrant).Scan(&revoked); e != nil || !revoked {
		t.Fatal("prior revocation lost")
	}
	if _, e = s.Apply(ctx, o, recovery.ID, uuid.New(), recovery.Plan.Digest, ""); e == nil {
		t.Fatal("unapproved recovery applied")
	}
	_, fresh, e := s.owned(ctx, o, recovery.ID)
	if e != nil {
		t.Fatal(e)
	}
	if !slices.Contains(fresh.Scopes, "resources.delete") {
		t.Fatal("recovery missing destructive scope")
	}
	// Grant primitive remains the sole fresh-authorization implementation.
}

func TestPGIntentBindingKeepsStrongIntentLock(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	v, e := s.Create(ctx, ownerSession(f), createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	_, a, e := s.owned(ctx, ownerSession(f), v.ID)
	if e != nil {
		t.Fatal(e)
	}
	tx, e := s.begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = s.AuthorizeTx(ctx, tx, a); e != nil {
		t.Fatal(e)
	}
	other, e := f.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Rollback()
	var id uuid.UUID
	e = other.QueryRowContext(ctx, `SELECT id FROM management_dashboard_intents WHERE id=$1 FOR UPDATE NOWAIT`, v.ID).Scan(&id)
	var state interface{ SQLState() string }
	if !errors.As(e, &state) || state.SQLState() != "55P03" {
		t.Fatal("strong intent row lock not retained")
	}
}
func TestIntentUnsupportedAndRecoveryShape(t *testing.T) {
	for _, mutate := range []func(*CreateRequest){func(r *CreateRequest) { r.Kind = "rules.deploy" }, func(r *CreateRequest) { r.Kind = KindIndexRecover }, func(r *CreateRequest) { id := uuid.New(); r.PriorRecoveryOperationID = &id }, func(r *CreateRequest) { r.Command.Dependencies = []string{"other"} }, func(r *CreateRequest) { r.Command.Route = "/database/collections" }, func(r *CreateRequest) { r.Command.Method = "GET" }} {
		r := createRequest()
		mutate(&r)
		if _, e := normalizeRequest(r); e == nil {
			t.Fatal("unsupported request accepted")
		}
	}
	id := uuid.New()
	r := CreateRequest{Kind: KindIndexRecover, BaseRevision: "0", PriorRecoveryOperationID: &id}
	in, e := normalizeRequest(r)
	if e != nil || len(in.Commands) != 0 || len(in.Configuration) != 0 {
		t.Fatal("cleanup request not isolated")
	}
}

func TestPGIntentRecoveryHistoricalExpiredGrant(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := inertFixture(t, f, s, now.Add(-time.Minute), now.Add(-time.Minute), false)
	tx, e := s.begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	i, e := load(ctx, tx, id, false)
	if e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	var in management.PlanInput
	if e = json.Unmarshal(i.Request, &in); e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	a := management.Actor{DashboardIntentID: &id, GrantID: i.GrantID, ProjectID: f.project, ActorID: f.owner, Scopes: scopesFor(in.Commands), ExpiresAt: i.ExpiresAt}
	p := management.Plan{DashboardIntentID: &id, ID: uuid.New(), ProjectID: f.project, GrantID: i.GrantID, ActorID: f.owner, Digest: strings.Repeat("b", 64), BaseRevision: "0", Commands: in.Commands, Impact: map[string]any{}, ExpiresAt: i.ExpiresAt, Status: "prepared"}
	op := management.Operation{ID: uuid.New(), PlanID: p.ID, ProjectID: f.project, State: "recovery_required", Phase: "staged", ResidualResources: []string{"synthetic-expired-index"}}
	approval := uuid.New()
	pr, _ := json.Marshal(p)
	ar, _ := json.Marshal(a)
	or, _ := json.Marshal(op)
	// Deliberately synthesize historical scalar/documents under canonical FKs;
	// this is structural recovery evidence, not proof of an old execution.
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE management_dashboard_intents SET state='planned',plan_id=$2 WHERE id=$1`, []any{id, p.ID}},
		{`INSERT INTO management_plans(id,project_id,grant_id,actor_id,base_revision,digest,document,actor,expires_at)VALUES($1,$2,$3,$4,0,$5,$6,$7,$8)`, []any{p.ID, f.project, i.GrantID, f.owner, p.Digest, pr, ar, p.ExpiresAt}},
		{`INSERT INTO management_approvals(id,project_id,plan_id,grant_id,approver_id,receipt_id,digest,scopes,expires_at)VALUES($1,$2,$3,$4,$5,$6,$7,'[]',$8)`, []any{approval, f.project, p.ID, i.GrantID, f.owner, uuid.New(), p.Digest, p.ExpiresAt}},
		{`UPDATE management_dashboard_intents SET state='queued',operation_id=$2 WHERE id=$1`, []any{id, op.ID}},
		{`INSERT INTO management_operations(id,project_id,plan_id,approval_id,grant_id,actor_id,idempotency_key,request_digest,state,document,actor)VALUES($1,$2,$3,$4,$5,$6,$7,$8,'recovery_required',$9,$10)`, []any{op.ID, f.project, p.ID, approval, i.GrantID, f.owner, i.ApplyIdempotencyKey, p.Digest, or, ar}},
	} {
		if _, e = tx.ExecContext(ctx, q.sql, q.args...); e != nil {
			tx.Rollback()
			t.Fatal(e)
		}
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Get(ctx, ownerSession(f), id); e == nil {
		t.Fatal("expired historical authority reactivated")
	}
	r := CreateRequest{Kind: KindIndexRecover, BaseRevision: "0", PriorRecoveryOperationID: &op.ID, IdempotencyKey: uuid.New()}
	v, e := s.Create(ctx, ownerSession(f), r, "")
	if e != nil || v.Plan == nil || v.Operation != nil {
		t.Fatalf("fresh structural recovery: %v", e)
	}
	// Same prior ID cannot cross the project's owner boundary.
	bad := OwnerSession{ProjectID: f.otherProject, OwnerID: f.otherOwner, SessionVersion: 0}
	r.IdempotencyKey = uuid.New()
	if _, e = s.Create(ctx, bad, r, ""); e == nil {
		t.Fatal("cross-project recovery accepted")
	}
}
