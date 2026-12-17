package authz

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

func TestPolicyMutationValidationBeforeDatabase(t *testing.T) {
	s := NewStore(nil)
	for _, expr := range []any{"owner", map[string]any{"owner_field": "user_id"}, map[string]any{"any": []any{false, "owner"}}} {
		if e := s.SetPolicy(context.Background(), uuid.New(), PolicyUsersRead, expr, "actor"); !errors.Is(e, ErrInvalid) {
			t.Fatalf("ownership expression admitted: %v", e)
		}
	}
	if e := s.SetPolicy(context.Background(), uuid.New(), "invented.policy", false, "actor"); !errors.Is(e, ErrUnknownPolicy) {
		t.Fatal(e)
	}
	if e := s.DeletePolicy(context.Background(), uuid.New(), "invented.policy"); !errors.Is(e, ErrUnknownPolicy) {
		t.Fatal(e)
	}
	for _, v := range []struct{ service, mode string }{{"payments", ModeEnforced}, {"database", ModeEnforced}, {ServiceAI, "permissive"}} {
		if e := s.SetMode(context.Background(), uuid.New(), v.service, v.mode); e == nil {
			t.Fatal("invented mode admitted")
		}
	}
}
func policyFixture(t *testing.T) (*Store, uuid.UUID, uuid.UUID) {
	t.Helper()
	dsn := os.Getenv("AUTHZ_STORE_TEST_DSN")
	if dsn == "" {
		t.Skip("AUTHZ_STORE_TEST_DSN not supplied; explicit disposable database required")
	}
	parsed, parseErr := url.Parse(dsn)
	if parseErr != nil || parsed.Host != "" || parsed.User != nil || parsed.Path != "/prog15_authz" || parsed.Query().Get("user") != "postgres" || !filepath.IsAbs(parsed.Query().Get("host")) || !strings.Contains(filepath.Clean(parsed.Query().Get("host")), "/superso_live/.run/") {
		t.Fatal("test requires designated workspace Unix-socket fixture, not a shared database")
	}
	admin, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := "authztx_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec(`CREATE SCHEMA ` + schema); e != nil {
		t.Fatal(e)
	}
	db, e := sql.Open("pgx", dsn+"&search_path="+schema)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close(); admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`); admin.Close() })
	existing, later := uuid.New(), uuid.New()
	if _, e = db.Exec(`CREATE TABLE projects(id UUID PRIMARY KEY);CREATE TABLE fixture_heads(project_id UUID PRIMARY KEY,revision BIGINT NOT NULL DEFAULT 0);CREATE TABLE fixture_audit(actor TEXT,action TEXT,name TEXT);CREATE TABLE fixture_role_guard(project_id UUID PRIMARY KEY,protected BOOLEAN NOT NULL)`); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO projects(id) VALUES($1)`, existing); e != nil {
		t.Fatal(e)
	}
	for _, m := range Migrations {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = db.Exec(`INSERT INTO projects(id) VALUES($1)`, later); e != nil {
		t.Fatal(e)
	}
	for _, pid := range []uuid.UUID{existing, later} {
		if _, e = db.Exec(`INSERT INTO fixture_heads(project_id) VALUES($1);`, pid); e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(`INSERT INTO fixture_role_guard(project_id,protected) VALUES($1,true)`, pid); e != nil {
			t.Fatal(e)
		}
	}
	return NewStore(&database.DB{DB: db}), existing, later
}
func i64(v int64) *int64 { return &v }
func TestPGPolicyCASResetAvoidsABAAndPreservesDefaults(t *testing.T) {
	s, _, pid := policyFixture(t)
	ctx := context.Background()
	if v, e := s.PolicyVersion(ctx, pid, PolicyAIChat); e != nil || v != 0 {
		t.Fatal(v, e)
	}
	if e := s.SetPolicyCAS(ctx, pid, PolicyAIChat, false, "actor", i64(0)); e != nil {
		t.Fatal(e)
	}
	if e := s.SetPolicyCAS(ctx, pid, PolicyAIChat, true, "actor", i64(0)); !errors.Is(e, ErrVersionConflict) {
		t.Fatal(e)
	}
	if e := s.DeletePolicyCAS(ctx, pid, PolicyAIChat, i64(1), "owner"); e != nil {
		t.Fatal(e)
	}
	if expr, e := s.Policy(ctx, pid, PolicyAIChat); e != nil || expr != "auth" {
		t.Fatal("reset did not restore actual default", expr, e)
	}
	list, e := s.Policies(ctx, pid)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, p := range list {
		if p.Name == PolicyAIChat {
			found = p.IsDefault && p.Version == 2
		}
	}
	if !found {
		t.Fatal("default resource revision lost")
	}
	if e = s.SetPolicyCAS(ctx, pid, PolicyAIChat, false, "actor", i64(2)); e != nil {
		t.Fatal(e)
	}
	if e = s.SetPolicyCAS(ctx, pid, PolicyAIChat, true, "stale", i64(1)); !errors.Is(e, ErrVersionConflict) {
		t.Fatal("ABA stale write allowed", e)
	}
	if v, e := s.PolicyVersion(ctx, pid, PolicyAIChat); e != nil || v != 3 {
		t.Fatal(v, e)
	}
	var foreign string
	if e = s.db.QueryRow(`SELECT expression::text FROM project_policies WHERE project_id=$1 AND name=$2`, pid, PolicyAIChat).Scan(&foreign); e != nil || foreign != "false" {
		t.Fatal(foreign, e)
	}
}
func fixtureHook(s *Store) {
	s.SetMutationHook(func(ctx context.Context, tx *sql.Tx, pid uuid.UUID) error {
		details, ok := MutationDetails(ctx)
		if !ok {
			return errors.New("missing mutation attribution")
		}
		if _, e := tx.ExecContext(ctx, `UPDATE fixture_heads SET revision=revision+1 WHERE project_id=$1`, pid); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, `INSERT INTO fixture_audit(actor,action,name) VALUES($1,$2,$3)`, details.Actor, details.Action, details.Name)
		return e
	})
}
func TestPGDashboardHookAtomicityAndTxSingleHead(t *testing.T) {
	s, _, pid := policyFixture(t)
	ctx := context.Background()
	fixtureHook(s)
	if e := s.SetPolicy(ctx, pid, PolicyUsersRead, false, "owner-id"); e != nil {
		t.Fatal(e)
	}
	if e := s.DeletePolicyCAS(ctx, pid, PolicyUsersRead, i64(1), "reset-owner"); e != nil {
		t.Fatal(e)
	}
	if e := s.SetModeCAS(ctx, pid, ServiceAI, ModeReportOnly, i64(0), "mode-owner"); e != nil {
		t.Fatal(e)
	}
	var rev, count int
	s.db.QueryRow(`SELECT revision FROM fixture_heads WHERE project_id=$1`, pid).Scan(&rev)
	s.db.QueryRow(`SELECT COUNT(*) FROM fixture_audit WHERE actor IN ('owner-id','reset-owner','mode-owner')`).Scan(&count)
	if rev != 3 || count != 3 {
		t.Fatal("attribution/head count", rev, count)
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = s.SetPolicyTx(ctx, tx, pid, PolicyUsersRead, true, "management-actor", i64(2)); e != nil {
		t.Fatal(e)
	}
	if e = s.SetModeTx(ctx, tx, pid, ServiceAI, ModeEnforced, i64(1)); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	s.db.QueryRow(`SELECT revision FROM fixture_heads WHERE project_id=$1`, pid).Scan(&rev)
	if rev != 3 {
		t.Fatal("Tx methods double-incremented managed head", rev)
	}
	// A failed hook must roll back the resource and any head increment.
	s.SetMutationHook(func(ctx context.Context, tx *sql.Tx, pid uuid.UUID) error {
		_, _ = tx.ExecContext(ctx, `UPDATE fixture_heads SET revision=revision+1 WHERE project_id=$1`, pid)
		return errors.New("synthetic audit unavailable")
	})
	if e = s.SetPolicy(ctx, pid, PolicyUsersRead, false, "owner"); e == nil {
		t.Fatal("write accepted without audit hook")
	}
	expr, e := s.Policy(ctx, pid, PolicyUsersRead)
	if e != nil || expr != true {
		t.Fatal(expr, e)
	}
	s.db.QueryRow(`SELECT revision FROM fixture_heads WHERE project_id=$1`, pid).Scan(&rev)
	if rev != 3 {
		t.Fatal("failed hook advanced head")
	}
}
func TestPGPolicyGraphValidationUnderSameTransactionAndLock(t *testing.T) {
	s, _, pid := policyFixture(t)
	ctx := context.Background()
	fixtureHook(s)
	role := map[string]any{"role": map[string]any{"collection": "members", "field": "role", "in": []any{"admin"}}}
	if e := s.SetPolicy(ctx, pid, PolicyUsersRead, role, "owner"); !errors.Is(e, ErrPolicyValidatorUnavailable) {
		t.Fatal("missing validator silently allowed role policy", e)
	}
	s.SetPolicyValidator(func(ctx context.Context, tx *sql.Tx, project uuid.UUID, name string, expr any) error {
		e, err := Parse(expr)
		if err != nil {
			return err
		}
		if len(e.RoleCollections()) > 0 {
			var safe bool
			if err = tx.QueryRowContext(ctx, `SELECT protected FROM fixture_role_guard WHERE project_id=$1`, project).Scan(&safe); err != nil {
				return err
			}
			if !safe {
				return ErrRoleSourceNotProtected
			}
		}
		return nil
	})
	// An earlier project-graph mutation commits an unsafe role source while the policy writer waits.
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = LockPolicyProject(ctx, tx, pid); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.ExecContext(ctx, `UPDATE fixture_role_guard SET protected=false WHERE project_id=$1`, pid); e != nil {
		t.Fatal(e)
	}
	out := make(chan error, 1)
	go func() { out <- s.SetPolicy(ctx, pid, PolicyUsersRead, role, "owner") }()
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	if e = <-out; !errors.Is(e, ErrRoleSourceNotProtected) {
		t.Fatal("stale/outside-transaction role validation", e)
	}
	if expr, e := s.Policy(ctx, pid, PolicyUsersRead); e != nil || expr != false {
		t.Fatal("unsafe policy persisted", expr, e)
	}
	var rev int
	s.db.QueryRow(`SELECT revision FROM fixture_heads WHERE project_id=$1`, pid).Scan(&rev)
	if rev != 0 {
		t.Fatal("failed validation advanced head")
	}
	if _, e = s.db.Exec(`UPDATE fixture_role_guard SET protected=true WHERE project_id=$1`, pid); e != nil {
		t.Fatal(e)
	}
	if e = s.SetPolicy(ctx, pid, PolicyUsersRead, role, "owner"); e != nil {
		t.Fatal(e)
	}
}
func TestPGEnforcementVersionsAndLegacyTransition(t *testing.T) {
	s, existing, later := policyFixture(t)
	ctx := context.Background()
	for _, svc := range []string{ServiceAI, ServiceStorage, ServiceNotifications} {
		if mode, e := s.Mode(ctx, existing, svc); e != nil || mode != ModeReportOnly {
			t.Fatal("existing project transition changed", mode, e)
		}
		if mode, e := s.Mode(ctx, later, svc); e != nil || mode != ModeEnforced {
			t.Fatal("new project default changed", mode, e)
		}
	}
	if e := s.SetModeCAS(ctx, later, ServiceStorage, ModeReportOnly, i64(0), "owner"); e != nil {
		t.Fatal(e)
	}
	if e := s.SetModeCAS(ctx, later, ServiceStorage, ModeEnforced, i64(0), "stale"); !errors.Is(e, ErrVersionConflict) {
		t.Fatal(e)
	}
	if v, e := s.ModeVersion(ctx, later, ServiceStorage); e != nil || v != 1 {
		t.Fatal(v, e)
	}
}
func TestPGConcurrentPolicyCASHasSingleWinner(t *testing.T) {
	s, _, pid := policyFixture(t)
	var wg sync.WaitGroup
	out := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out <- s.SetPolicyCAS(context.Background(), pid, PolicyUsersRead, true, "owner", i64(0))
		}()
	}
	wg.Wait()
	close(out)
	success, conflicts := 0, 0
	for e := range out {
		if e == nil {
			success++
		} else if errors.Is(e, ErrVersionConflict) {
			conflicts++
		} else {
			t.Fatal(e)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatal(success, conflicts)
	}
}
