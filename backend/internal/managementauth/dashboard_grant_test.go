package managementauth_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/dashboardmanagement"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/testsupport"
)

const dashboardAudience = "synthetic-dashboard-grants"

var dashboardHashKey = bytes.Repeat([]byte{23}, 32)

type dashboardFixture struct {
	db                                  *database.DB
	service                             *managementauth.Service
	owner, other, project, otherProject uuid.UUID
}

func dashboardOwnerTx(ctx context.Context, tx *sql.Tx, project, actor uuid.UUID, version int64) error {
	// Same canonical policy/account/project lock order and AccountStateActive
	// decision as Core's configured CurrentOwnerTx; no alternate auth engine.
	var enabled bool
	if e := tx.QueryRowContext(ctx, `SELECT enabled FROM admin_developer_login_policy WHERE singleton FOR SHARE`).Scan(&enabled); e != nil {
		return e
	}
	var state middleware.AccountState
	if e := tx.QueryRowContext(ctx, `SELECT role,status,session_version,deactivated_at IS NOT NULL,must_change_password FROM admins WHERE id=$1 FOR SHARE`, actor).Scan(&state.Role, &state.Status, &state.SessionVersion, &state.Deactivated, &state.MustChangePassword); e != nil {
		return e
	}
	state.DeveloperLoginBlocked = !enabled
	if !middleware.AccountStateActive(state, version) {
		return errors.New("synthetic owner unavailable")
	}
	var actual uuid.UUID
	var status string
	var archived bool
	if e := tx.QueryRowContext(ctx, `SELECT developer_id,status,is_archived FROM projects WHERE id=$1 FOR SHARE`, project).Scan(&actual, &status, &archived); e != nil {
		return e
	}
	if actual != actor || status != "active" || archived {
		return errors.New("synthetic project unavailable")
	}
	return nil
}
func dashboardService(t *testing.T, db *database.DB, audience string, owner func(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int64) error) *managementauth.Service {
	t.Helper()
	s, e := managementauth.New(db, managementauth.Options{Audience: audience, HashKey: dashboardHashKey, JWTSecret: "synthetic-not-production", DashboardBaseURL: "http://localhost:5173", CurrentOwner: func(context.Context, uuid.UUID, uuid.UUID, int64) error {
		return errors.New("nontransactional fallback forbidden")
	}, CurrentOwnerTx: owner})
	if e != nil {
		t.Fatal("fixture service failed")
	}
	return s
}
func newDashboardFixture(t *testing.T) dashboardFixture {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace MGMT_CORE_TEST_DSN required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture dashboard grant database")
	}
	for k, v := range u.Query() {
		if len(v) != 1 || (k != "host" && k != "port" && k != "user" && k != "sslmode") {
			t.Fatal("invalid fixture options")
		}
	}
	admin, e := database.Connect(raw)
	if e != nil {
		t.Fatal("fixture unavailable")
	}
	if e = testsupport.EnsurePublicUUIDExtension(context.Background(), admin); e != nil {
		admin.Close()
		t.Fatal(e)
	}
	schema := "dashboard_grants_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec("CREATE SCHEMA " + schema); e != nil {
		admin.Close()
		t.Fatal("fixture schema unavailable")
	}
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		admin.Close()
		t.Fatal("fixture connection unavailable")
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	for _, catalog := range [][]migrations.Migration{adminmigrations.All, projectmigrations.All, managementauth.Migrations, management.Migrations, dashboardmanagement.Migrations} {
		for _, m := range catalog {
			if _, e = db.Exec(m.SQL); e != nil {
				t.Fatalf("canonical fixture migration failed: %s", m.Name)
			}
		}
	}
	f := dashboardFixture{db: db, owner: uuid.New(), other: uuid.New(), project: uuid.New(), otherProject: uuid.New()}
	for _, id := range []uuid.UUID{f.owner, f.other} {
		if _, e = db.Exec(`INSERT INTO admins(id,username,email,password_hash,full_name,role) VALUES($1,$2,$3,'synthetic-not-a-password','Grant fixture','developer')`, id, "grant_"+id.String()[:8], id.String()+"@example.invalid"); e != nil {
			t.Fatal("fixture owner unavailable")
		}
	}
	for _, pair := range [][2]uuid.UUID{{f.project, f.owner}, {f.otherProject, f.other}} {
		if _, e = db.Exec(`INSERT INTO projects(id,developer_id,name,slug)VALUES($1,$2,'Grant fixture',$3)`, pair[0], pair[1], "grant-"+pair[0].String()); e != nil {
			t.Fatal("fixture project unavailable")
		}
	}
	f.service = dashboardService(t, db, dashboardAudience, dashboardOwnerTx)
	return f
}
func (f dashboardFixture) request() managementauth.DashboardIntentGrantRequest {
	return managementauth.DashboardIntentGrantRequest{ProjectID: f.project, ActorID: f.owner, DashboardIntentID: uuid.New(), Scopes: []string{"indexes.write", "configuration.plan"}}
}
func dashboardTx(t *testing.T, db *database.DB) *sql.Tx {
	t.Helper()
	tx, e := db.Begin()
	if e != nil {
		t.Fatal("fixture transaction unavailable")
	}
	t.Cleanup(func() { tx.Rollback() })
	return tx
}
func addDashboardIntent(tx *sql.Tx, r managementauth.DashboardIntentGrantRequest, g managementauth.Grant) error {
	_, e := tx.Exec(`INSERT INTO management_dashboard_intents(id,project_id,owner_id,session_version,grant_id,kind,request,request_digest,base_revision,create_idempotency_key,apply_idempotency_key,expires_at)VALUES($1,$2,$3,$4,$5,'index.create','{"name":"fixture-index"}',repeat('a',64),0,$6,$7,$8)`, r.DashboardIntentID, r.ProjectID, r.ActorID, r.SessionVersion, g.ID, uuid.New(), uuid.New(), g.ExpiresAt)
	return e
}
func issueDashboardPair(t *testing.T, f dashboardFixture) (managementauth.DashboardIntentGrantRequest, managementauth.Grant) {
	t.Helper()
	r := f.request()
	tx := dashboardTx(t, f.db)
	g, e := f.service.IssueDashboardIntentGrantTx(context.Background(), tx, r, "synthetic-issue")
	if e != nil {
		t.Fatal("valid issuance failed", e)
	}
	if e = addDashboardIntent(tx, r, g); e != nil {
		t.Fatal("matching intent rejected")
	}
	if e = tx.Commit(); e != nil {
		t.Fatal("reciprocal pair rejected")
	}
	return r, g
}
func dashboardCount(t *testing.T, f dashboardFixture, table string) int {
	t.Helper()
	var n int
	if e := f.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); e != nil {
		t.Fatal("fixture count unavailable")
	}
	return n
}

func TestDashboardGrantMetadataOnlyAndReciprocalCommit(t *testing.T) {
	f := newDashboardFixture(t)
	r, g := issueDashboardPair(t, f)
	if g.ID == uuid.Nil || g.PrincipalID != nil || g.RevokedAt != nil || g.ExpiresAt.Sub(g.CreatedAt) != 15*time.Minute || g.SessionVersion != 0 || !reflect.DeepEqual(g.Scopes, []string{"configuration.plan", "indexes.write"}) {
		t.Fatal("incorrect private handle metadata")
	}
	data, e := json.Marshal(g)
	if e != nil || strings.Contains(string(data), "smg_") || strings.Contains(string(data), "token") || strings.Contains(string(data), "hash") {
		t.Fatal("credential material in metadata handle")
	}
	var hash, origin string
	var id uuid.UUID
	var created, expiry time.Time
	var device, principal uuid.NullUUID
	if e = f.db.QueryRow(`SELECT token_hash,origin,dashboard_intent_id,created_at,expires_at,authorization_id,principal_id FROM management_grants WHERE id=$1`, g.ID).Scan(&hash, &origin, &id, &created, &expiry, &device, &principal); e != nil {
		t.Fatal("stored handle unavailable")
	}
	if len(hash) != 64 || strings.Contains(hash, "smg_") || origin != "dashboard_intent" || id != r.DashboardIntentID || device.Valid || principal.Valid || !created.Equal(g.CreatedAt) || !expiry.Equal(g.ExpiresAt) {
		t.Fatal("incorrect stored private handle")
	}
	tx := dashboardTx(t, f.db)
	got, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, r)
	// PostgreSQL timestamp locations may differ while denoting the same instant.
	got.CreatedAt, got.ExpiresAt = got.CreatedAt.UTC(), got.ExpiresAt.UTC()
	if e != nil || !reflect.DeepEqual(g, got) {
		t.Fatal("actual grant metadata not returned")
	}
	tx.Rollback()
	if dashboardCount(t, f, "management_identity_audit") != 1 {
		t.Fatal("issuance audit missing")
	}
	t.Run("unbound-cannot-commit", func(t *testing.T) {
		tx := dashboardTx(t, f.db)
		if _, e := f.service.IssueDashboardIntentGrantTx(context.Background(), tx, f.request(), "unbound"); e != nil {
			t.Fatal("deferred insertion rejected early")
		}
		if tx.Commit() == nil {
			t.Fatal("unbound grant committed")
		}
		if dashboardCount(t, f, "management_grants") != 1 || dashboardCount(t, f, "management_identity_audit") != 1 {
			t.Fatal("failed commit leaked grant or audit")
		}
	})
	t.Run("intent-failure-rolls-back", func(t *testing.T) {
		tx := dashboardTx(t, f.db)
		req := f.request()
		g, e := f.service.IssueDashboardIntentGrantTx(context.Background(), tx, req, "rollback")
		if e != nil {
			t.Fatal("issuance failed")
		}
		req.ActorID = f.other
		if addDashboardIntent(tx, req, g) != nil {
			tx.Rollback()
		} else if tx.Commit() == nil {
			t.Fatal("mismatched intent committed")
		}
		if dashboardCount(t, f, "management_grants") != 1 || dashboardCount(t, f, "management_identity_audit") != 1 {
			t.Fatal("mismatch leaked records")
		}
	})
}

func TestDashboardGrantInputOwnerAndMissingPortDenials(t *testing.T) {
	f := newDashboardFixture(t)
	cases := []struct {
		name   string
		change func(*managementauth.DashboardIntentGrantRequest)
	}{{"zero-project", func(r *managementauth.DashboardIntentGrantRequest) { r.ProjectID = uuid.Nil }}, {"zero-actor", func(r *managementauth.DashboardIntentGrantRequest) { r.ActorID = uuid.Nil }}, {"zero-intent", func(r *managementauth.DashboardIntentGrantRequest) { r.DashboardIntentID = uuid.Nil }}, {"negative-session", func(r *managementauth.DashboardIntentGrantRequest) { r.SessionVersion = -1 }}, {"empty-scopes", func(r *managementauth.DashboardIntentGrantRequest) { r.Scopes = nil }}, {"invalid-scopes", func(r *managementauth.DashboardIntentGrantRequest) { r.Scopes = []string{"indexes.admin"} }}, {"wrong-owner", func(r *managementauth.DashboardIntentGrantRequest) { r.ActorID = f.other }}, {"wrong-project", func(r *managementauth.DashboardIntentGrantRequest) { r.ProjectID = f.otherProject }}, {"wrong-session", func(r *managementauth.DashboardIntentGrantRequest) { r.SessionVersion = 1 }}}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			r := f.request()
			item.change(&r)
			tx := dashboardTx(t, f.db)
			if _, e := f.service.IssueDashboardIntentGrantTx(context.Background(), tx, r, "invalid"); e == nil {
				t.Fatal("invalid issue accepted")
			}
			if _, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, uuid.New(), r); e == nil {
				t.Fatal("invalid fence accepted")
			}
			tx.Rollback()
		})
	}
	t.Run("missing-transactional-owner", func(t *testing.T) {
		s := dashboardService(t, f.db, dashboardAudience, nil)
		tx := dashboardTx(t, f.db)
		r := f.request()
		if _, e := s.IssueDashboardIntentGrantTx(context.Background(), tx, r, "missing"); e == nil {
			t.Fatal("missing owner callback accepted")
		}
		if _, e := s.FenceDashboardIntentGrantTx(context.Background(), tx, uuid.New(), r); e == nil {
			t.Fatal("missing owner fence accepted")
		}
	})
	t.Run("nil-transaction", func(t *testing.T) {
		if _, e := f.service.IssueDashboardIntentGrantTx(context.Background(), nil, f.request(), "nil"); e == nil {
			t.Fatal("nil transaction accepted")
		}
	})
	if dashboardCount(t, f, "management_grants") != 0 || dashboardCount(t, f, "management_identity_audit") != 0 {
		t.Fatal("denied input wrote records")
	}
}

func TestDashboardGrantExactFenceAndRevocation(t *testing.T) {
	f := newDashboardFixture(t)
	r, g := issueDashboardPair(t, f)
	cases := []struct {
		name   string
		change func(*managementauth.DashboardIntentGrantRequest)
	}{{"wrong-intent", func(r *managementauth.DashboardIntentGrantRequest) { r.DashboardIntentID = uuid.New() }}, {"wrong-project", func(r *managementauth.DashboardIntentGrantRequest) { r.ProjectID = f.otherProject; r.ActorID = f.other }}, {"wrong-actor", func(r *managementauth.DashboardIntentGrantRequest) { r.ActorID = f.other }}, {"wrong-session", func(r *managementauth.DashboardIntentGrantRequest) { r.SessionVersion = 1 }}, {"scope-escalation", func(r *managementauth.DashboardIntentGrantRequest) {
		r.Scopes = []string{"indexes.write", "resources.delete"}
	}}}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			req := r
			item.change(&req)
			tx := dashboardTx(t, f.db)
			if _, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, req); e == nil {
				t.Fatal("mismatched fence accepted")
			}
		})
	}
	t.Run("subset-returns-actual-ceiling", func(t *testing.T) {
		req := r
		req.Scopes = []string{"indexes.write"}
		tx := dashboardTx(t, f.db)
		got, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, req)
		if e != nil || !reflect.DeepEqual(got.Scopes, g.Scopes) {
			t.Fatal("subset discarded actual stored scopes")
		}
	})
	t.Run("wrong-audience", func(t *testing.T) {
		s := dashboardService(t, f.db, "another-audience", dashboardOwnerTx)
		tx := dashboardTx(t, f.db)
		if _, e := s.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, r); e == nil {
			t.Fatal("other audience accepted")
		}
	})
	if e := f.service.Revoke(context.Background(), f.project, f.owner, g.ID, false, "synthetic-revoke"); e != nil {
		t.Fatal("owner revocation failed")
	}
	tx := dashboardTx(t, f.db)
	if _, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, r); e == nil {
		t.Fatal("revoked grant accepted")
	}
}

// These inert test rows permit expired/invalid-record boundary checks without
// weakening immutable reviewed DDL or exposing the issuer's discarded bearer.
func insertDashboardPair(t *testing.T, f dashboardFixture, scopes string, expiry time.Time, knownRaw string) (managementauth.DashboardIntentGrantRequest, managementauth.Grant) {
	t.Helper()
	r := f.request()
	g := managementauth.Grant{ID: uuid.New(), ProjectID: r.ProjectID, ActorID: r.ActorID, ExpiresAt: expiry}
	tx := dashboardTx(t, f.db)
	m := hmac.New(sha256.New, dashboardHashKey)
	m.Write([]byte(dashboardAudience + "\x00grant\x00" + knownRaw))
	hash := hex.EncodeToString(m.Sum(nil))
	if _, e := tx.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,expires_at,origin,dashboard_intent_id)VALUES($1,$2,$3,0,$4,$5,$6,'inert boundary fixture',$7,'dashboard_intent',$8)`, g.ID, r.ProjectID, r.ActorID, dashboardAudience, hash, scopes, expiry, r.DashboardIntentID); e != nil {
		t.Fatal("boundary grant fixture rejected")
	}
	intentGrant := g
	if intentGrant.ExpiresAt.Before(time.Now()) {
		intentGrant.ExpiresAt = time.Now().Add(15 * time.Minute)
	}
	if e := addDashboardIntent(tx, r, intentGrant); e != nil {
		t.Fatal("boundary intent fixture rejected")
	}
	if e := tx.Commit(); e != nil {
		t.Fatal("boundary pair rejected")
	}
	return r, g
}
func TestDashboardGrantStoredBoundariesAndPublicDenial(t *testing.T) {
	f := newDashboardFixture(t)
	for _, item := range []struct {
		name, scopes string
		expiry       time.Time
	}{{"expired", `["configuration.plan","indexes.write"]`, time.Now().Add(-time.Minute)}, {"empty-scopes", `[]`, time.Now().Add(time.Hour)}, {"unknown-scopes", `["configuration.plan","indexes.write","not.a.scope"]`, time.Now().Add(time.Hour)}} {
		t.Run(item.name, func(t *testing.T) {
			r, g := insertDashboardPair(t, f, item.scopes, item.expiry, "smg_synthetic-boundary-"+item.name)
			tx := dashboardTx(t, f.db)
			if _, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, r); e == nil {
				t.Fatal("invalid persisted grant accepted")
			}
		})
	}
	t.Run("external-origin", func(t *testing.T) {
		r := f.request()
		id := uuid.New()
		if _, e := f.db.Exec(`INSERT INTO management_grants(id,project_id,actor_id,session_version,audience,token_hash,scopes,client_label,expires_at)VALUES($1,$2,$3,0,$4,$5,'["indexes.write"]','external fixture',NOW()+INTERVAL '1 hour')`, id, r.ProjectID, r.ActorID, dashboardAudience, "external-"+id.String()); e != nil {
			t.Fatal("external fixture unavailable")
		}
		tx := dashboardTx(t, f.db)
		if _, e := f.service.FenceDashboardIntentGrantTx(context.Background(), tx, id, r); e == nil {
			t.Fatal("external origin accepted by private fence")
		}
	})
	t.Run("generic-paths-deny-valid-internal", func(t *testing.T) {
		raw := "smg_synthetic-private-boundary-not-a-real-credential"
		r, g := insertDashboardPair(t, f, `["configuration.plan","indexes.write"]`, time.Now().Add(time.Hour), raw)
		if f.service.CheckGrant(context.Background(), g.ID) == nil {
			t.Fatal("generic grant check accepted internal")
		}
		tx := dashboardTx(t, f.db)
		if f.service.FenceGrantTx(context.Background(), tx, g.ID, r.ProjectID, r.ActorID, r.Scopes) == nil {
			t.Fatal("generic fence accepted internal")
		}
		tx.Rollback()
		app := fiber.New(fiber.Config{DisableStartupMessage: true})
		f.service.Register(app, app.Group("/api/v1"))
		app.Get("/v1/management/projects/:projectId/probe", f.service.RequireProject("configuration.plan"), func(c *fiber.Ctx) error { return c.SendStatus(200) })
		for _, item := range []struct{ method, path string }{{"GET", "/v1/management/projects/" + f.project.String() + "/probe"}, {"POST", "/v1/management/revoke"}} {
			req := httptest.NewRequest(item.method, item.path, nil)
			req.Header.Set("Authorization", "Bearer "+raw)
			res, e := app.Test(req)
			if e != nil {
				t.Fatal("in-process request failed")
			}
			res.Body.Close()
			if res.StatusCode != 401 {
				t.Fatal("public path accepted internal bearer")
			}
		}
		var revoked bool
		if e := f.db.QueryRow(`SELECT revoked_at IS NOT NULL FROM management_grants WHERE id=$1`, g.ID).Scan(&revoked); e != nil || revoked {
			t.Fatal("public self revoke changed internal grant")
		}
	})
}

func TestDashboardGrantOwnerAndGrantLocks(t *testing.T) {
	f := newDashboardFixture(t)
	r, g := issueDashboardPair(t, f)
	// NOWAIT checks ordinary held-row invariants without races, sleeps, policy
	// changes or an authorization/preflight timing experiment.
	checked := false
	s := dashboardService(t, f.db, dashboardAudience, func(ctx context.Context, tx *sql.Tx, p, a uuid.UUID, v int64) error {
		probe := dashboardTx(t, f.db)
		if _, e := probe.Exec(`SELECT id FROM management_grants WHERE id=$1 FOR UPDATE NOWAIT`, g.ID); e != nil {
			probe.Rollback()
			return errors.New("grant locked before owner callback")
		}
		probe.Rollback()
		checked = true
		return dashboardOwnerTx(ctx, tx, p, a, v)
	})
	tx := dashboardTx(t, f.db)
	if _, e := s.FenceDashboardIntentGrantTx(context.Background(), tx, g.ID, r); e != nil || !checked {
		t.Fatal("canonical owner-before-grant order failed")
	}
	for _, item := range []struct {
		name, query string
		id          uuid.UUID
	}{{"account", `SELECT id FROM admins WHERE id=$1 FOR UPDATE NOWAIT`, f.owner}, {"project", `SELECT id FROM projects WHERE id=$1 FOR UPDATE NOWAIT`, f.project}, {"grant", `SELECT id FROM management_grants WHERE id=$1 FOR UPDATE NOWAIT`, g.ID}} {
		t.Run(item.name, func(t *testing.T) {
			probe := dashboardTx(t, f.db)
			if _, e := probe.Exec(item.query, item.id); e == nil {
				t.Fatal("required row lock absent")
			}
			probe.Rollback()
		})
	}
	tx.Rollback()
}

func TestDashboardGrantAuditFailureRollsBackIntentAndGrant(t *testing.T) {
	f := newDashboardFixture(t)
	if _, e := f.db.Exec(`ALTER TABLE management_identity_audit ADD CONSTRAINT synthetic_audit_failure CHECK(request_id <> 'synthetic-fail')`); e != nil {
		t.Fatal("audit failure fixture unavailable")
	}
	tx := dashboardTx(t, f.db)
	if _, e := f.service.IssueDashboardIntentGrantTx(context.Background(), tx, f.request(), "synthetic-fail"); e == nil {
		t.Fatal("audit failure accepted")
	}
	tx.Rollback()
	if dashboardCount(t, f, "management_grants") != 0 || dashboardCount(t, f, "management_dashboard_intents") != 0 || dashboardCount(t, f, "management_identity_audit") != 0 {
		t.Fatal("audit failure leaked durable records")
	}
}
