package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

func TestStrictJSONAndCanonicalDigest(t *testing.T) {
	for _, raw := range []string{`{"x":1,"x":2}`, `{"x":{"y":1,"y":2}}`, `{} {}`, `{"x":NaN}`, strings.Repeat("[", 66) + "0" + strings.Repeat("]", 66)} {
		var v any
		if decodeStrict([]byte(raw), &v) == nil {
			t.Fatal("accepted ambiguous input")
		}
	}
	var v struct {
		X int `json:"x"`
	}
	if decodeStrict([]byte(`{"x":1,"unknown":2}`), &v) == nil {
		t.Fatal("unknown field accepted")
	}
	a, e := canonical([]byte(`{"b":2,"a":[1,2]}`))
	if e != nil {
		t.Fatal(e)
	}
	b, _ := canonical([]byte(`{"a":[1,2],"b":2}`))
	if string(a) != string(b) {
		t.Fatal("unstable object order")
	}
	c, _ := canonical([]byte(`{"a":[2,1],"b":2}`))
	if string(c) == string(b) {
		t.Fatal("semantic array order lost")
	}
}
func TestCommandScopeDerivationAndDAG(t *testing.T) {
	id := uuid.NewString()
	cmds, e := normalizeCommands([]Command{{ID: "later", Method: "PUT", Route: "/database/rules/" + id + "/draft", Spec: json.RawMessage(`{"rules":{"read":false,"write":false}}`), Dependencies: []string{"first"}, RequiredScopes: []string{"made.up"}}, {ID: "first", Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"notes"}`)}})
	if e != nil {
		t.Fatal(e)
	}
	if cmds[0].ID != "first" || cmds[1].RequiredScopes[0] != "rules.write" {
		t.Fatal("caller scopes or wrong dependency order")
	}
	for _, c := range []Command{{Method: "GET", Route: "/policies/x"}, {Method: "POST", Route: "/database/collections?project_id=x"}, {Method: "PUT", Route: "/database/rules/../draft"}, {Method: "PUT", Route: "/database/rules/not-a-uuid/draft"}} {
		if _, e = normalizeCommands([]Command{c}); e == nil {
			t.Fatalf("accepted route %s", c.Route)
		}
	}
	if _, e = normalizeCommands([]Command{{ID: "x", Method: "POST", Route: "/database/collections", Dependencies: []string{"x"}}}); e == nil {
		t.Fatal("cycle accepted")
	}
	ttl, e := normalizeCommands([]Command{{Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(`{"index_type":"ttl"}`)}})
	if e != nil {
		t.Fatal(e)
	}
	if ttl[0].RequiredScopes[1] != "resources.delete" {
		t.Fatal("TTL missing deletion authority")
	}
}

type probeAdapter struct{ fail bool }

func (p *probeAdapter) Snapshot(ctx context.Context, tx *sql.Tx, project uuid.UUID) (json.RawMessage, map[string]any, error) {
	var count int
	if e := tx.QueryRowContext(ctx, "SELECT count(*) FROM probe WHERE project_id=$1", project).Scan(&count); e != nil {
		return nil, nil, e
	}
	b, e := json.Marshal(map[string]any{"count": count})
	return b, map[string]any{"probe": true}, e
}
func (p *probeAdapter) Plan(context.Context, *sql.Tx, uuid.UUID, json.RawMessage) ([]Command, error) {
	return nil, fault(422, "CAPABILITY_UNSUPPORTED")
}
func (p *probeAdapter) Validate(context.Context, *sql.Tx, uuid.UUID, []Command) (map[string]any, error) {
	return map[string]any{"weakening": false, "destructive": false}, nil
}
func (p *probeAdapter) Apply(ctx context.Context, tx *sql.Tx, project uuid.UUID, c Command) (Step, error) {
	if p.fail && c.ID == "second" {
		return Step{}, fault(422, "ROLE_SOURCE_UNSAFE")
	}
	_, e := tx.ExecContext(ctx, "INSERT INTO probe(project_id,command)VALUES($1,$2)", project, c.ID)
	return Step{ResourceID: c.ID}, e
}
func coordinatorFixture(t *testing.T) (*database.DB, uuid.UUID, uuid.UUID) {
	t.Helper()
	dsn := os.Getenv("MGMT_COORDINATOR_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated workspace PostgreSQL MGMT_COORDINATOR_TEST_DSN")
	}
	u, e := url.Parse(dsn)
	if e != nil || u.Host != "" || u.Path != "/prog12_coordinator" || u.Query().Get("user") != "postgres" || !filepath.IsAbs(u.Query().Get("host")) || !strings.Contains(u.Query().Get("host"), "/superso_live/.run/") {
		t.Fatal("test DSN must be isolated workspace Unix socket/database")
	}
	master, e := database.Connect(dsn)
	if e != nil {
		t.Fatal("local PostgreSQL unavailable")
	}
	schema := "coord_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	if _, e = db.Exec(`CREATE TABLE projects(id UUID PRIMARY KEY, developer_id UUID NOT NULL,status TEXT DEFAULT 'active');CREATE TABLE probe(project_id UUID,command TEXT)`); e != nil {
		t.Fatal(e)
	}
	for _, m := range Migrations {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatal(e)
		}
	}
	project, owner := uuid.New(), uuid.New()
	if _, e = db.Exec("INSERT INTO projects(id,developer_id)VALUES($1,$2)", project, owner); e != nil {
		t.Fatal(e)
	}
	return db, project, owner
}
func testActor(p, o uuid.UUID) Actor {
	return Actor{GrantID: uuid.New(), ProjectID: p, ActorID: o, Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "configuration.approve", "operations.read", "operations.cancel", "collections.write", "collections.read", "rules.read", "indexes.read", "policies.read", "security.read"}, ExpiresAt: time.Now().Add(15 * time.Minute)}
}
func planProbe(t *testing.T, s *Service, a Actor, commands []Command) *Plan {
	t.Helper()
	p, e := s.Plan(context.Background(), a, PlanInput{Commands: commands, BaseRevision: "0"}, "test-request")
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func TestPostgresPlanApproveApplyIdempotencyAndIsolation(t *testing.T) {
	db, p, o := coordinatorFixture(t)
	a := testActor(p, o)
	s := New(db, &probeAdapter{}, func(context.Context, Actor) error { return nil })
	ctx := context.Background()
	plan := planProbe(t, s, a, []Command{{ID: "first", Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"notes"}`)}})
	if _, e := s.Apply(ctx, a, plan.ID, uuid.New(), uuid.New(), "0", ""); safeError(e) != "APPROVAL_INVALID" {
		t.Fatalf("unapproved apply %v", e)
	}
	if _, e := s.ConfirmOwner(ctx, uuid.New(), p, plan.ID, plan.Digest, "0", ""); safeError(e) != "RESOURCE_NOT_FOUND" {
		t.Fatalf("nonowner confirm %v", e)
	}
	approval, e := s.ConfirmOwner(ctx, o, p, plan.ID, plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	retrieved, e := s.GetApproval(ctx, a, plan.ID)
	if e != nil || retrieved.ID != approval.ID {
		t.Fatal("owner approval not retrievable")
	}
	key := uuid.New()
	op, e := s.Apply(ctx, a, plan.ID, approval.ID, key, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	again, e := s.Apply(ctx, a, plan.ID, approval.ID, key, "0", "")
	if e != nil || again.ID != op.ID {
		t.Fatal("idempotent apply mismatch")
	}
	if _, e = s.Apply(ctx, a, plan.ID, uuid.New(), key, "0", ""); safeError(e) != "IDEMPOTENCY_CONFLICT" {
		t.Fatal("key substitution accepted")
	}
	if worked, e := s.RunOnce(ctx); e != nil || !worked {
		t.Fatal(e)
	}
	result, e := s.GetOperation(ctx, a, op.ID)
	if e != nil || result.State != "succeeded" || result.ProjectRevision != "1" {
		t.Fatalf("result %#v %v", result, e)
	}
	again, e = s.Apply(ctx, a, plan.ID, approval.ID, key, "0", "")
	if e != nil || again.State != "succeeded" {
		t.Fatal("completed idempotent replay mismatch")
	}
	foreign := a
	foreign.ProjectID = uuid.New()
	if _, e = s.GetOperation(ctx, foreign, op.ID); safeError(e) != "RESOURCE_NOT_FOUND" {
		t.Fatal("foreign operation disclosed")
	}
	var count int
	if e = db.QueryRow("SELECT count(*)FROM management_audit").Scan(&count); e != nil || count != 5 {
		t.Fatalf("audit count %d %v", count, e)
	}
	if _, e = db.Exec("UPDATE management_audit SET result='tampered'"); e == nil {
		t.Fatal("audit mutable")
	}
}
func TestPostgresPartialMetadataFailurePreservesPreviousState(t *testing.T) {
	db, p, o := coordinatorFixture(t)
	a := testActor(p, o)
	s := New(db, &probeAdapter{fail: true}, func(context.Context, Actor) error { return nil })
	ctx := context.Background()
	plan := planProbe(t, s, a, []Command{{ID: "first", Method: "POST", Route: "/database/collections"}, {ID: "second", Method: "POST", Route: "/database/collections"}})
	approval, e := s.ConfirmOwner(ctx, o, p, plan.ID, plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	op, e := s.Apply(ctx, a, plan.ID, approval.ID, uuid.New(), "0", "")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.RunOnce(ctx); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetOperation(ctx, a, op.ID)
	if e != nil || got.State != "failed" {
		t.Fatal("failure not recorded")
	}
	var count int
	if e = db.QueryRow("SELECT count(*)FROM probe").Scan(&count); e != nil || count != 0 {
		t.Fatal("partial state leaked")
	}
	var rev int64
	var active uuid.NullUUID
	if e = db.QueryRow("SELECT revision,active_operation FROM management_project_heads WHERE project_id=$1", p).Scan(&rev, &active); e != nil || rev != 0 || active.Valid {
		t.Fatal("revision or lock leaked")
	}
}
func TestPostgresRevocationAndExpiredApprovalRequireRecovery(t *testing.T) {
	db, p, o := coordinatorFixture(t)
	a := testActor(p, o)
	revoked := false
	s := New(db, &probeAdapter{}, func(context.Context, Actor) error {
		if revoked {
			return fault(401, "MANAGEMENT_REVOKED")
		}
		return nil
	})
	ctx := context.Background()
	plan := planProbe(t, s, a, []Command{{Method: "POST", Route: "/database/collections"}})
	approval, e := s.ConfirmOwner(ctx, o, p, plan.ID, plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	op, e := s.Apply(ctx, a, plan.ID, approval.ID, uuid.New(), "0", "")
	if e != nil {
		t.Fatal(e)
	}
	revoked = true
	if _, e = s.RunOnce(ctx); e != nil {
		t.Fatal(e)
	}
	revoked = false
	got, e := s.GetOperation(ctx, a, op.ID)
	if e != nil || got.State != "recovery_required" {
		t.Fatal("revocation did not fence activation")
	}
	var count int
	db.QueryRow("SELECT count(*)FROM probe").Scan(&count)
	if count != 0 {
		t.Fatal("revoked mutation applied")
	}
	fresh := a
	fresh.GrantID = uuid.New()
	recovery, e := s.Plan(ctx, fresh, PlanInput{Commands: plan.Commands, BaseRevision: "0", RecoveryOperationID: &op.ID}, "")
	if e != nil || recovery.ID == plan.ID {
		t.Fatal("fresh recovery plan unavailable")
	}
}

func TestPostgresDeferredExpiryFenceRollsBackSlowSuccessAudit(t *testing.T) {
	db, p, o := coordinatorFixture(t)
	a := testActor(p, o)
	s := New(db, &probeAdapter{}, func(context.Context, Actor) error { return nil })
	ctx := context.Background()
	plan := planProbe(t, s, a, []Command{{Method: "POST", Route: "/database/collections"}})
	approval, e := s.ConfirmOwner(ctx, o, p, plan.ID, plan.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	op, e := s.Apply(ctx, a, plan.ID, approval.ID, uuid.New(), "0", "")
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(`CREATE SEQUENCE audit_delay_seen;
 CREATE FUNCTION slow_success_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.event='operation.succeeded' THEN PERFORM nextval('audit_delay_seen');PERFORM pg_sleep(0.25);END IF; RETURN NEW;END $$;
 CREATE TRIGGER audit_delay BEFORE INSERT ON management_audit FOR EACH ROW EXECUTE FUNCTION slow_success_audit()`)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE management_approvals SET expires_at=clock_timestamp()+interval '200 milliseconds' WHERE id=$1`, approval.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RunOnce(ctx); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetOperation(ctx, a, op.ID)
	if e != nil || got.State != "recovery_required" {
		t.Fatalf("expired audit-delay result=%+v error=%v", got, e)
	}
	var count int
	if e = db.QueryRow("SELECT count(*) FROM probe").Scan(&count); e != nil || count != 0 {
		t.Fatal("expired transaction committed metadata")
	}
	var called bool
	if e = db.QueryRow("SELECT is_called FROM audit_delay_seen").Scan(&called); e != nil || !called {
		t.Fatal("did not exercise deferred commit expiry boundary")
	}
	var baseline int
	if e = db.QueryRow("SELECT count(*)FROM management_snapshots WHERE project_id=$1 AND revision=0 AND operation_id IS NULL", p).Scan(&baseline); e != nil || baseline != 1 {
		t.Fatal("initial baseline not preserved")
	}
}
