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
	"superso.io/core/internal/managementauth"
)

// This adapter is metadata-only functional evidence, not physical index proof.
type intentAdapter struct{ reject bool }

func (a *intentAdapter) Snapshot(context.Context, *sql.Tx, uuid.UUID) (json.RawMessage, map[string]any, error) {
	return json.RawMessage(`{}`), map[string]any{}, nil
}
func (a *intentAdapter) Plan(context.Context, *sql.Tx, uuid.UUID, json.RawMessage) ([]management.Command, error) {
	return nil, errors.New("configuration unsupported")
}
func (a *intentAdapter) Validate(context.Context, *sql.Tx, uuid.UUID, []management.Command) (map[string]any, error) {
	if a.reject {
		return nil, errors.New("synthetic validation interruption")
	}
	return map[string]any{}, nil
}
func (a *intentAdapter) Apply(context.Context, *sql.Tx, uuid.UUID, management.Command) (management.Step, error) {
	return management.Step{}, nil
}
func serviceFixture(t *testing.T) (fixture, *Service, *management.Service, *intentAdapter) {
	t.Helper()
	f := setup(t)
	// Synthetic lifecycle callback locks canonical owner/project rows. Full
	// account-policy semantics belong to separately reviewed Core wiring.
	owner := func(ctx context.Context, tx *sql.Tx, p, o uuid.UUID, v int64) error {
		var id uuid.UUID
		return tx.QueryRowContext(ctx, `SELECT a.id FROM admins a JOIN projects p ON p.developer_id=a.id WHERE p.id=$1 AND a.id=$2 AND a.session_version=$3 AND a.status='active' AND p.status='active' FOR SHARE OF a,p`, p, o, v).Scan(&id)
	}
	auth, e := managementauth.New(f.db, managementauth.Options{Audience: "fixture", HashKey: []byte(strings.Repeat("x", 32)), DashboardBaseURL: "http://127.0.0.1", JWTSecret: "fixture-non-secret", CurrentOwner: func(context.Context, uuid.UUID, uuid.UUID, int64) error {
		return errors.New("nontransactional fallback forbidden")
	}, CurrentOwnerTx: owner})
	if e != nil {
		t.Fatal(e)
	}
	adapter := &intentAdapter{}
	coord := management.New(f.db, adapter, func(context.Context, management.Actor) error { return denied() })
	if e = coord.SetCommitFence(func(context.Context, *sql.Tx, management.Actor) error { return denied() }); e != nil {
		t.Fatal(e)
	}
	s, e := NewService(f.db.DB, auth, coord)
	if e != nil {
		t.Fatal(e)
	}
	if e = coord.SetDashboardIntentBindings(s); e != nil {
		t.Fatal(e)
	}
	return f, s, coord, adapter
}
func ownerSession(f fixture) OwnerSession { return OwnerSession{f.project, f.owner, 0} }
func createRequest() CreateRequest {
	return CreateRequest{Kind: KindIndexCreate, Command: &management.Command{Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(`{"index_type":"single_field","name":"fixture"}`)}, BaseRevision: "0", IdempotencyKey: uuid.New()}
}
func TestPGIntentServiceExplicitApprovalAndIdempotency(t *testing.T) {
	f, s, c, _ := serviceFixture(t)
	ctx := context.Background()
	o := ownerSession(f)
	r := createRequest()
	v, e := s.Create(ctx, o, r, "")
	if e != nil {
		t.Fatal(e)
	}
	if v.Plan == nil || v.Operation != nil || v.State != StatePlanned {
		t.Fatal("plan was not inert")
	}
	id := v.ID
	again, e := s.Create(ctx, o, r, "")
	if e != nil || again.ID != id || again.Plan.ID != v.Plan.ID {
		t.Fatalf("stable replay: %v", e)
	}
	changed := r
	changed.Command = &management.Command{Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(`{"name":"changed"}`)}
	if _, e = s.Create(ctx, o, changed, ""); e == nil {
		t.Fatal("idempotency request replacement")
	}
	if _, e = s.Apply(ctx, o, id, uuid.New(), v.Plan.Digest, ""); e == nil {
		t.Fatal("unapproved apply")
	}
	check, e := s.Get(ctx, o, id)
	if e != nil || check.Operation != nil {
		t.Fatal("unapproved mutation queued")
	}
	receipt, e := c.ConfirmOwner(ctx, f.owner, f.project, v.Plan.ID, v.Plan.Digest, "0", "synthetic-owner-confirmation")
	if e != nil {
		t.Fatal(e)
	}
	queued, e := s.Apply(ctx, o, id, receipt.ID, v.Plan.Digest, "")
	if e != nil {
		t.Fatal(e)
	}
	if queued.Operation == nil || queued.State != StateQueued {
		t.Fatal("missing operation binding")
	}
	repeat, e := s.Apply(ctx, o, id, receipt.ID, v.Plan.Digest, "")
	if e != nil || repeat.Operation.ID != queued.Operation.ID {
		t.Fatalf("stable apply: %v", e)
	}
	var count int
	if e = f.db.QueryRow(`SELECT count(*) FROM management_operations WHERE project_id=$1`, f.project).Scan(&count); e != nil || count != 1 {
		t.Fatal("duplicate operation")
	}
	b, _ := json.Marshal(queued)
	if strings.Contains(string(b), "grant_id") || strings.Contains(string(b), "dashboard_intent_id") || strings.Contains(string(b), "token") {
		t.Fatal("internal authority serialized")
	}
	cancelled, e := s.Cancel(ctx, o, id, "")
	if e != nil || cancelled.Operation.State != "cancelled" {
		t.Fatalf("canonical cancel: %v", e)
	}
}
func TestPGIntentServiceResumablePlanningAndOwnerIsolation(t *testing.T) {
	f, s, _, a := serviceFixture(t)
	ctx := context.Background()
	o := ownerSession(f)
	r := createRequest()
	a.reject = true
	if _, e := s.Create(ctx, o, r, ""); e == nil {
		t.Fatal("expected validation interruption")
	}
	var id uuid.UUID
	var state string
	if e := f.db.QueryRow(`SELECT id,state FROM management_dashboard_intents WHERE create_idempotency_key=$1`, r.IdempotencyKey).Scan(&id, &state); e != nil || state != "planning" {
		t.Fatal("unknown response destroyed resumability")
	}
	a.reject = false
	v, e := s.Create(ctx, o, r, "")
	if e != nil || v.ID != id || v.Plan == nil {
		t.Fatalf("resume: %v", e)
	}
	for _, bad := range []OwnerSession{{f.project, f.otherOwner, 0}, {f.otherProject, f.owner, 0}, {f.project, f.owner, 1}} {
		if _, e = s.Get(ctx, bad, id); e == nil {
			t.Fatal("wrong identity read")
		}
		if _, e = s.Cancel(ctx, bad, id, ""); e == nil {
			t.Fatal("wrong identity cancel")
		}
	}
}
func TestPGIntentBindingActorScopeAndDeadline(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	ctx := context.Background()
	v, e := s.Create(ctx, ownerSession(f), createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	_, a, e := s.owned(ctx, ownerSession(f), v.ID)
	if e != nil {
		t.Fatal(e)
	}
	cases := map[string]func(*management.Actor){"marker": func(a *management.Actor) { id := uuid.New(); a.DashboardIntentID = &id }, "grant": func(a *management.Actor) { a.GrantID = uuid.New() }, "project": func(a *management.Actor) { a.ProjectID = f.otherProject }, "owner": func(a *management.Actor) { a.ActorID = f.otherOwner }, "principal": func(a *management.Actor) { id := uuid.New(); a.PrincipalID = &id }, "excess-scope": func(a *management.Actor) { a.Scopes = append(a.Scopes, "configuration.approve") }, "missing-scope": func(a *management.Actor) { a.Scopes = a.Scopes[1:] }, "extended-deadline": func(a *management.Actor) { a.ExpiresAt = a.ExpiresAt.Add(time.Second) }}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			b := a
			b.Scopes = append([]string(nil), a.Scopes...)
			mutate(&b)
			if e = s.Access(ctx, b); e == nil {
				t.Fatal("actor mismatch accepted")
			}
		})
	}
	if e = s.Access(ctx, a); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE management_grants SET revoked_at=NOW() WHERE id=$1`, a.GrantID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Get(ctx, ownerSession(f), v.ID); e == nil {
		t.Fatal("revoked grant fallback")
	}
}
func TestPGIntentBindingCrossIntentPlanOperation(t *testing.T) {
	f, s, c, _ := serviceFixture(t)
	ctx := context.Background()
	o := ownerSession(f)
	first, e := s.Create(ctx, o, createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	second, e := s.Create(ctx, o, createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	_, a, e := s.owned(ctx, o, first.ID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.GetPlan(ctx, a, second.Plan.ID); e == nil {
		t.Fatal("cross intent plan read")
	}
	receipt, e := c.ConfirmOwner(ctx, f.owner, f.project, second.Plan.ID, second.Plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.Apply(ctx, o, second.ID, receipt.ID, second.Plan.Digest, "")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.GetOperation(ctx, a, v.Operation.ID); e == nil {
		t.Fatal("cross intent op read")
	}
	if _, e = c.Cancel(ctx, a, v.Operation.ID, ""); e == nil {
		t.Fatal("cross intent op cancel")
	}
}
func TestIntentRequestScopeDerivation(t *testing.T) {
	for _, kind := range []Kind{KindIndexCreate, KindIndexTTL, KindIndexRebuild, KindIndexDelete} {
		t.Run(string(kind), func(t *testing.T) {
			r := createRequest()
			r.Kind = kind
			switch kind {
			case KindIndexTTL:
				r.Command.Method = "PATCH"
				r.Command.Route = "/database/indexes/" + uuid.NewString() + "/ttl"
			case KindIndexRebuild:
				r.Command.Route = "/database/indexes/" + uuid.NewString() + "/rebuild"
			case KindIndexDelete:
				r.Command.Method = "DELETE"
				r.Command.Route = "/database/indexes/" + uuid.NewString()
			}
			r.Command.RequiredScopes = []string{"configuration.approve"}
			in, e := normalizeRequest(r)
			if e != nil {
				t.Fatal(e)
			}
			scopes := scopesFor(in.Commands)
			for _, x := range scopes {
				if x == "configuration.approve" {
					t.Fatal("caller scope granted")
				}
			}
			if kind == KindIndexTTL || kind == KindIndexDelete {
				if !slices.Contains(scopes, "resources.delete") {
					t.Fatal("destructive scope absent")
				}
			}
		})
	}
	for _, base := range []string{"01", "-1", "+1", "1.0", "1\n", "9223372036854775808"} {
		r := createRequest()
		r.BaseRevision = base
		if _, e := normalizeRequest(r); e == nil {
			t.Fatal("noncanonical revision")
		}
	}
}

func TestPGIntentCanonicalWorkerOutcome(t *testing.T) {
	f, s, c, _ := serviceFixture(t)
	ctx := context.Background()
	o := ownerSession(f)
	v, e := s.Create(ctx, o, createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := c.ConfirmOwner(ctx, f.owner, f.project, v.Plan.ID, v.Plan.Digest, "0", "synthetic-owner")
	if e != nil {
		t.Fatal(e)
	}
	v, e = s.Apply(ctx, o, v.ID, approval.ID, v.Plan.Digest, "")
	if e != nil {
		t.Fatal(e)
	}
	if worked, e := c.RunOnce(ctx); e != nil || !worked {
		t.Fatalf("canonical worker: %v", e)
	}
	v, e = s.Get(ctx, o, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	if v.Operation.State != "succeeded" || v.Operation.ProjectRevision != "1" {
		t.Fatal("service did not use canonical outcome")
	}
}
func TestPGIntentSessionAndIntentRevocation(t *testing.T) {
	for _, tc := range []string{"session", "intent"} {
		t.Run(tc, func(t *testing.T) {
			f, s, _, _ := serviceFixture(t)
			ctx := context.Background()
			o := ownerSession(f)
			v, e := s.Create(ctx, o, createRequest(), "")
			if e != nil {
				t.Fatal(e)
			}
			if tc == "session" {
				_, e = f.db.Exec(`UPDATE admins SET session_version=session_version+1 WHERE id=$1`, f.owner)
			} else {
				_, e = f.db.Exec(`UPDATE management_dashboard_intents SET state='revoked',revoked_at=NOW() WHERE id=$1`, v.ID)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.Get(ctx, o, v.ID); e == nil {
				t.Fatal("revocation fallback read")
			}
			if _, e = s.Apply(ctx, o, v.ID, uuid.New(), v.Plan.Digest, ""); e == nil {
				t.Fatal("revocation fallback apply")
			}
			if _, e = s.Create(ctx, o, createRequest(), ""); tc == "session" && e == nil {
				t.Fatal("stale session issued fresh authority")
			}
		})
	}
}
func TestPGIntentConcurrentCreateRetainsSingleBinding(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := createRequest()
	o := ownerSession(f)
	type result struct {
		v *View
		e error
	}
	out := make(chan result, 2)
	start := make(chan struct{})
	for n := 0; n < 2; n++ {
		go func() { <-start; v, e := s.Create(ctx, o, r, ""); out <- result{v, e} }()
	}
	close(start)
	a, b := <-out, <-out
	if a.e != nil && b.e != nil {
		t.Fatal("neither concurrent caller established binding")
	}
	var intents, grants, plans int
	if e := f.db.QueryRow(`SELECT count(*),count(DISTINCT grant_id),count(DISTINCT plan_id) FROM management_dashboard_intents WHERE create_idempotency_key=$1`, r.IdempotencyKey).Scan(&intents, &grants, &plans); e != nil {
		t.Fatal(e)
	}
	if intents != 1 || grants != 1 || plans != 1 {
		t.Fatal("duplicate immutable binding")
	}
	v, e := s.Create(ctx, o, r, "")
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []result{a, b} {
		if x.e == nil && (x.v.ID != v.ID || x.v.Plan.ID != v.Plan.ID) {
			t.Fatal("concurrent plan replaced")
		}
	}
}

// Deterministic transport-loss equivalents after canonical durable commits.
// This does not emulate a process crash or qualify HTTP response transport.
type uncertainCoordinator struct{ *management.Service }

func (c uncertainCoordinator) Plan(ctx context.Context, a management.Actor, in management.PlanInput, rid string) (*management.Plan, error) {
	_, e := c.Service.Plan(ctx, a, in, rid)
	if e != nil {
		return nil, e
	}
	return nil, errors.New("synthetic lost plan response")
}
func (c uncertainCoordinator) Apply(ctx context.Context, a management.Actor, plan, approval, key uuid.UUID, revision, rid string) (*management.Operation, error) {
	_, e := c.Service.Apply(ctx, a, plan, approval, key, revision, rid)
	if e != nil {
		return nil, e
	}
	return nil, errors.New("synthetic lost apply response")
}
func TestPGIntentUnknownResponseReadsDurableLinks(t *testing.T) {
	f, s, c, _ := serviceFixture(t)
	s.coordinator = uncertainCoordinator{c}
	ctx := context.Background()
	o := ownerSession(f)
	r := createRequest()
	v, e := s.Create(ctx, o, r, "")
	if e != nil || v.Plan == nil {
		t.Fatalf("committed plan response recovery: %v", e)
	}
	approval, e := c.ConfirmOwner(ctx, f.owner, f.project, v.Plan.ID, v.Plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	v, e = s.Apply(ctx, o, v.ID, approval.ID, v.Plan.Digest, "")
	if e != nil || v.Operation == nil {
		t.Fatalf("committed apply response recovery: %v", e)
	}
	if v.Operation.State != "queued" {
		t.Fatal("not canonical queued outcome")
	}
	var revoked bool
	var operations int
	if e = f.db.QueryRow(`SELECT g.revoked_at IS NOT NULL FROM management_grants g JOIN management_dashboard_intents i ON i.grant_id=g.id WHERE i.id=$1`, v.ID).Scan(&revoked); e != nil || revoked {
		t.Fatal("unknown response revoked queued authority")
	}
	if e = f.db.QueryRow(`SELECT count(*) FROM management_operations WHERE project_id=$1`, f.project).Scan(&operations); e != nil || operations != 1 {
		t.Fatal("unknown outcome duplicated operation")
	}
}
