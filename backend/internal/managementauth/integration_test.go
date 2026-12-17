package managementauth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

// This test requires an explicitly supplied, disposable nonproduction database.
// It never reads application .env files or starts the API/migration runner.
func authFixture(t *testing.T, catalogs ...[]migrations.Migration) (*Service, uuid.UUID, uuid.UUID, *time.Time) {
	t.Helper()
	dsn := os.Getenv("MGMT_AUTH_TEST_DSN")
	if dsn == "" {
		t.Skip("MGMT_AUTH_TEST_DSN not supplied")
	}
	parsed, parseErr := url.Parse(dsn)
	if parseErr != nil || parsed.Host != "" || parsed.User != nil || parsed.Path != "/prog11_auth" || parsed.Query().Get("user") != "postgres" || !filepath.IsAbs(parsed.Query().Get("host")) || !strings.Contains(filepath.Clean(parsed.Query().Get("host")), "/superso_live/.run/") {
		t.Fatal("test requires designated workspace Unix-socket fixture, not a shared database")
	}
	admin, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := "mauth_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec(`CREATE SCHEMA ` + schema); e != nil {
		t.Fatal(e)
	}
	db, e := sql.Open("pgx", dsn+"&search_path="+schema)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close(); admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`); admin.Close() })
	if _, e = db.Exec(`CREATE TABLE admins(id UUID PRIMARY KEY,version BIGINT NOT NULL DEFAULT 1,active BOOLEAN NOT NULL DEFAULT true);CREATE TABLE projects(id UUID PRIMARY KEY,developer_id UUID REFERENCES admins(id),active BOOLEAN NOT NULL DEFAULT true)`); e != nil {
		t.Fatal(e)
	}
	catalog := Migrations
	if len(catalogs) > 1 {
		t.Fatal("one fixture migration catalog permitted")
	}
	if len(catalogs) == 1 {
		catalog = catalogs[0]
	}
	for _, m := range catalog {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatal(e)
		}
	}
	actor, pid := uuid.New(), uuid.New()
	if _, e = db.Exec(`INSERT INTO admins(id) VALUES($1)`, actor); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO projects(id,developer_id) VALUES($1,$2)`, pid, actor); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC().Truncate(time.Second)
	s, e := New(&database.DB{DB: db}, Options{Audience: "isolated-development", HashKey: bytes.Repeat([]byte{7}, 32), JWTSecret: "synthetic-test-secret-not-production", DashboardBaseURL: "http://localhost:5173", CurrentOwner: func(ctx context.Context, p, a uuid.UUID, v int64) error {
		var ok bool
		e := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projects p JOIN admins a ON a.id=p.developer_id WHERE p.id=$1 AND a.id=$2 AND a.version=$3 AND a.active AND p.active)`, p, a, v).Scan(&ok)
		if e != nil {
			return e
		}
		if !ok {
			return errors.New("owner unavailable")
		}
		return nil
	}})
	if e != nil {
		t.Fatal(e)
	}
	s.now = func() time.Time { return now }
	return s, pid, actor, &now
}

const testVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"

func newDevice(t *testing.T, s *Service, pid uuid.UUID, scopes []string, ip string) StartResponse {
	t.Helper()
	out, e := s.Start(context.Background(), StartRequest{pid, scopes, "isolated test tool", challenge(testVerifier)}, ip, uuid.NewString())
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func approvedToken(t *testing.T, s *Service, pid, actor uuid.UUID, ip string) TokenResponse {
	t.Helper()
	d := newDevice(t, s, pid, []string{"configuration.read", "rules.read"}, ip)
	if e := s.Confirm(context.Background(), pid, actor, d.AuthorizationID, 1, ConfirmRequest{UserCode: d.UserCode, Decision: "approve"}, uuid.NewString()); e != nil {
		t.Fatal(e)
	}
	tok, e := s.Token(context.Background(), TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, ip, uuid.NewString())
	if e != nil {
		t.Fatal(e)
	}
	return tok
}
func errorCode(e error) string {
	var f *failure
	if errors.As(e, &f) {
		return f.code
	}
	if errors.Is(e, errValidation) {
		return "VALIDATION_FAILED"
	}
	return ""
}

func TestPGDeviceGrantLifecycleAndRawHTTPBoundaries(t *testing.T) {
	s, pid, actor, now := authFixture(t)
	ctx := context.Background()
	d := newDevice(t, s, pid, []string{"configuration.read", "rules.read"}, "192.0.2.1")
	if _, e := s.Token(ctx, TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: strings.Repeat("x", 43)}, "192.0.2.1", "wrong-verifier"); errorCode(e) != "MANAGEMENT_UNAUTHENTICATED" {
		t.Fatalf("wrong verifier: %v", e)
	}
	if _, e := s.Token(ctx, TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, "192.0.2.1", "pending"); errorCode(e) != "authorization_pending" {
		t.Fatalf("pending: %v", e)
	}
	if e := s.Confirm(ctx, pid, actor, d.AuthorizationID, 1, ConfirmRequest{UserCode: "wrong", Decision: "approve"}, "bad-code"); errorCode(e) != "AUTHORIZATION_DENIED" {
		t.Fatal(e)
	}
	if e := s.Confirm(ctx, pid, actor, d.AuthorizationID, 1, ConfirmRequest{UserCode: d.UserCode, Scopes: []string{"rules.deploy"}, Decision: "approve"}, "scope-escalation"); errorCode(e) != "VALIDATION_FAILED" {
		t.Fatal(e)
	}
	if e := s.Confirm(ctx, pid, actor, d.AuthorizationID, 1, ConfirmRequest{UserCode: d.UserCode, Scopes: []string{"configuration.read"}, Decision: "approve"}, "approve"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Token(ctx, TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, "192.0.2.1", "fast"); errorCode(e) != "slow_down" {
		t.Fatal(e)
	}
	*now = now.Add(6 * time.Second)
	tok, e := s.Token(ctx, TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, "192.0.2.1", "redeem")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Token(ctx, TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, "192.0.2.1", "again"); errorCode(e) != "MANAGEMENT_UNAUTHENTICATED" {
		t.Fatalf("double redeem: %v", e)
	}
	g, e := s.authenticate(ctx, tok.AccessToken, "192.0.2.1")
	if e != nil {
		t.Fatal(e)
	}
	if len(g.Scopes) != 1 || g.Scopes[0] != "configuration.read" {
		t.Fatal("approval subset lost")
	}
	var stored string
	if e = s.db.QueryRow(`SELECT token_hash FROM management_grants WHERE id=$1`, g.ID).Scan(&stored); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(stored, tok.AccessToken) || strings.Contains(stored, "smg_") {
		t.Fatal("raw bearer persisted")
	}
	app := fiber.New()
	app.Get("/projects/:projectId/config", s.Require("configuration.read"), func(c *fiber.Ctx) error { return c.SendStatus(200) })
	app.Get("/projects/:projectId/rules", s.Require("rules.deploy"), func(c *fiber.Ctx) error { return c.SendStatus(200) })
	for _, tt := range []struct {
		path   string
		status int
	}{{"/projects/" + pid.String() + "/config?limit=50", 200}, {"/projects/" + uuid.NewString() + "/config", 403}, {"/projects/" + pid.String() + "/rules", 403}, {"/projects/" + pid.String() + "/config?api_key=ignored", 401}} {
		req := httptest.NewRequest("GET", tt.path, nil)
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != tt.status {
			t.Fatalf("path %s expected %d got%d", tt.path, tt.status, r.StatusCode)
		}
		r.Body.Close()
	}
	if e = s.Revoke(ctx, pid, actor, g.ID, false, "revoke"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.authenticate(ctx, tok.AccessToken, "192.0.2.1"); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal(e)
	}
	if e = s.Revoke(ctx, pid, actor, g.ID, false, "repeat"); e != nil {
		t.Fatal("idempotent revoke failed", e)
	}
}
func TestPGCIPrincipalExpiryRevocationAndSourceConstraints(t *testing.T) {
	s, pid, actor, now := authFixture(t)
	ctx := context.Background()
	p, e := s.CreatePrincipal(ctx, pid, actor, 1, PrincipalRequest{Name: "test CI", Scopes: []string{"configuration.read", "configuration.plan"}, ExpiresAt: now.Add(time.Hour), SourceRestrictions: &SourceRestrictions{AllowedIPs: []string{"192.0.2.0/24"}}}, "create")
	if e != nil {
		t.Fatal(e)
	}
	req := TokenRequest{GrantType: "client_credentials", PrincipalID: p.ID, ClientSecret: p.ClientSecret, Scopes: []string{"configuration.read"}}
	if _, e = s.Token(ctx, req, "198.51.100.1", "foreign-IP"); errorCode(e) != "INSUFFICIENT_SCOPE" {
		t.Fatal(e)
	}
	req.Scopes = []string{"configuration.apply"}
	if _, e = s.Token(ctx, req, "192.0.2.1", "scope-escalation"); errorCode(e) != "INSUFFICIENT_SCOPE" {
		t.Fatal(e)
	}
	req.Scopes = []string{"configuration.read"}
	tok, e := s.Token(ctx, req, "192.0.2.1", "exchange")
	if e != nil {
		t.Fatal(e)
	}
	g, e := s.authenticate(ctx, tok.AccessToken, "192.0.2.1")
	if e != nil || g.PrincipalID == nil || *g.PrincipalID != p.ID {
		t.Fatal(e)
	}
	if _, e = s.authenticate(ctx, tok.AccessToken, "198.51.100.2"); errorCode(e) != "INSUFFICIENT_SCOPE" {
		t.Fatal(e)
	}
	if e = s.Revoke(ctx, pid, actor, p.ID, true, "revoke-principal"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.authenticate(ctx, tok.AccessToken, "192.0.2.1"); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal(e)
	}
	if _, e = s.Token(ctx, req, "192.0.2.1", "revoked-exchange"); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal(e)
	}
	tok = approvedToken(t, s, pid, actor, "192.0.2.3")
	*now = now.Add(16 * time.Minute)
	if _, e = s.authenticate(ctx, tok.AccessToken, "192.0.2.3"); errorCode(e) != "MANAGEMENT_EXPIRED" {
		t.Fatal(e)
	}
}
func TestPGActorVersionInvalidatesGrantAndPrincipal(t *testing.T) {
	s, pid, actor, _ := authFixture(t)
	tok := approvedToken(t, s, pid, actor, "192.0.2.5")
	if _, e := s.db.Exec(`UPDATE admins SET version=version+1 WHERE id=$1`, actor); e != nil {
		t.Fatal(e)
	}
	if _, e := s.authenticate(context.Background(), tok.AccessToken, "192.0.2.5"); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal(e)
	}
}
func TestPGConcurrentRedemptionExactlyOnce(t *testing.T) {
	s, pid, actor, _ := authFixture(t)
	d := newDevice(t, s, pid, []string{"configuration.read"}, "192.0.2.6")
	if e := s.Confirm(context.Background(), pid, actor, d.AuthorizationID, 1, ConfirmRequest{UserCode: d.UserCode, Decision: "approve"}, "approve"); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	out := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := s.Token(context.Background(), TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, "192.0.2.6", "redeem")
			out <- e
		}()
	}
	wg.Wait()
	close(out)
	success := 0
	for e := range out {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("got %d successful redemptions", success)
	}
}
func TestPGAuditFailureRollsBackGrantAndRedemption(t *testing.T) {
	s, pid, actor, _ := authFixture(t)
	ctx := context.Background()
	d := newDevice(t, s, pid, []string{"configuration.read"}, "192.0.2.7")
	if e := s.Confirm(ctx, pid, actor, d.AuthorizationID, 1, ConfirmRequest{UserCode: d.UserCode, Decision: "approve"}, "approve"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.db.Exec(`CREATE FUNCTION reject_grant_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='grant.issued' THEN RAISE EXCEPTION 'synthetic audit failure'; END IF; RETURN NEW; END $$;CREATE TRIGGER reject_grant_audit BEFORE INSERT ON management_identity_audit FOR EACH ROW EXECUTE FUNCTION reject_grant_audit()`); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Token(ctx, TokenRequest{GrantType: "device", DeviceCode: d.DeviceCode, CodeVerifier: testVerifier}, "192.0.2.7", "fail"); e == nil {
		t.Fatal("grant issued without audit")
	}
	var count int
	var state string
	s.db.QueryRow(`SELECT COUNT(*) FROM management_grants`).Scan(&count)
	s.db.QueryRow(`SELECT state FROM management_authorizations WHERE id=$1`, d.AuthorizationID).Scan(&state)
	if count != 0 || state != "approved" {
		t.Fatalf("audit failure not atomic %d %s", count, state)
	}
}
func TestPGPublicBootstrapHTTPResponseContainsNoCredentialFallback(t *testing.T) {
	s, pid, _, _ := authFixture(t)
	app := fiber.New()
	s.Register(app, app.Group("/api/v1"))
	raw, _ := json.Marshal(StartRequest{pid, []string{"configuration.read"}, "test", challenge(testVerifier)})
	req := httptest.NewRequest("POST", "/v1/management/authorizations", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	r, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	if r.StatusCode != 202 {
		t.Fatal(r.StatusCode)
	}
	if r.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("bootstrap cached")
	}
}

func TestPGDashboardConfirmationRecentIdentityAndOrigin(t *testing.T) {
	s, pid, actor, now := authFixture(t)
	middleware.ConfigureAccountLookup(func(context.Context, uuid.UUID) (middleware.AccountState, error) {
		return middleware.AccountState{Role: "developer", Email: "test@example.test", Status: "active", SessionVersion: 1}, nil
	})
	token, e := pkgauth.GenerateVersionedToken(actor, "test@example.test", "developer", 1, s.opt.JWTSecret)
	if e != nil {
		t.Fatal(e)
	}
	d := newDevice(t, s, pid, []string{"configuration.read"}, "192.0.2.9")
	app := fiber.New()
	s.Register(app, app.Group("/api/v1"))
	path := "/api/v1/projects/" + pid.String() + "/management/authorizations/" + d.AuthorizationID.String() + "/confirm"
	body, _ := json.Marshal(ConfirmRequest{UserCode: d.UserCode, Decision: "approve"})
	call := func(origin string, cookie bool) int {
		req := httptest.NewRequest("POST", path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		if cookie {
			req.Header.Set("Cookie", middleware.DashboardCookieName()+"="+token)
		} else {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		return r.StatusCode
	}
	if code := call("https://evil.invalid", true); code != 403 {
		t.Fatalf("CSRF accepted %d", code)
	}
	*now = now.Add(6 * time.Minute)
	if code := call("", false); code != 403 {
		t.Fatalf("stale reauth accepted %d", code)
	}
	*now = now.Add(-6 * time.Minute)
	if code := call("", false); code != 200 {
		t.Fatalf("recent owner rejected %d", code)
	}
}

func TestPGSelfRevocationIsIdempotentAndOnlyRevokesPossessedGrant(t *testing.T) {
	s, pid, actor, _ := authFixture(t)
	tok := approvedToken(t, s, pid, actor, "192.0.2.11")
	other := approvedToken(t, s, pid, actor, "192.0.2.12")
	app := fiber.New()
	s.Register(app, app.Group("/api/v1"))
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/v1/management/revoke", nil)
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != 204 {
			t.Fatalf("self-revoke %d returned %d", i, r.StatusCode)
		}
		r.Body.Close()
	}
	if _, e := s.authenticate(context.Background(), tok.AccessToken, "192.0.2.11"); errorCode(e) != "MANAGEMENT_REVOKED" {
		t.Fatal(e)
	}
	if _, e := s.authenticate(context.Background(), other.AccessToken, "192.0.2.12"); e != nil {
		t.Fatal("self revoke affected another grant", e)
	}
}
