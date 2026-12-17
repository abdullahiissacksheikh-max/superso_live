package main

// Composite qualification uses real root registration, identity/coordinator/Core
// and isolated synthetic PostgreSQL. It never starts a listener or loads .env.
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/config"
	"superso.io/core/internal/dashboardmanagement"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
	"superso.io/core/internal/middleware"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	dbservice "superso.io/core/internal/modules/database/service"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/tokenkeys"
)

const compositeSigningSecret = "synthetic-composite-test-key-not-a-real-credential"

type compositeManagementFixture struct {
	app                        *fiber.App
	db                         *database.DB
	coordinator                *management.Service
	services                   *dbservice.DatabaseServices
	project, owner, otherOwner uuid.UUID
	dashboardJWT               string
}
type compositeResponse struct {
	status int
	header http.Header
	data   json.RawMessage
	code   string
}

func (f *compositeManagementFixture) request(t *testing.T, method, path, bearer string, body any, headers map[string]string) compositeResponse {
	t.Helper()
	var input io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		input = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, input)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := f.app.Test(req, 10000)
	if err != nil {
		t.Fatal("in-memory HTTP failed", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	// Successful 204 revocation intentionally has no JSON body.
	if len(raw) > 0 {
		if err = json.Unmarshal(raw, &envelope); err != nil {
			t.Fatalf("non-JSON HTTP response status%d", res.StatusCode)
		}
	}
	return compositeResponse{res.StatusCode, res.Header, envelope.Data, envelope.Error.Code}
}
func requireCompositeStatus(t *testing.T, r compositeResponse, want int) {
	t.Helper()
	if r.status != want {
		t.Fatalf("HTTP status%d want%d code=%s", r.status, want, r.code)
	}
}
func compositeObject(t *testing.T, r compositeResponse) map[string]any {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal(r.data, &data); err != nil {
		t.Fatal("invalid data envelope", err)
	}
	return data
}
func newCompositeManagementFixture(t *testing.T) *compositeManagementFixture {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace MGMT_CORE_TEST_DSN required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" || u.User != nil || u.Host != "" || u.Path != "/prog12_core" || u.Query().Get("user") != "postgres" || !filepath.IsAbs(u.Query().Get("host")) || !strings.Contains(filepath.Clean(u.Query().Get("host")), "/superso_live/.run/") {
		t.Fatal("refusing nonfixture composite database")
	}
	master, err := database.Connect(raw)
	if err != nil {
		t.Fatal("workspace fixture unavailable")
	}
	schema := "composite_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = master.Exec("CREATE SCHEMA " + schema); err != nil {
		master.Close()
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(u.String())
	if err != nil {
		master.Exec("DROP SCHEMA " + schema + " CASCADE")
		master.Close()
		t.Fatal(err)
	}
	// No parallel tests: these startup configuration hooks are process globals.
	// cmd/api has no other AccountLookup configurator; restore fail-closed nil.
	t.Cleanup(func() {
		middleware.ConfigureAccountLookup(nil)
		middleware.ConfigureBrowserOrigins(dashboardOrigins)
		db.Close()
		master.Exec("DROP SCHEMA " + schema + " CASCADE")
		master.Close()
	})
	_, err = db.Exec(`CREATE TABLE admins(id UUID PRIMARY KEY,email TEXT NOT NULL DEFAULT 'fixture@example.invalid',role TEXT NOT NULL DEFAULT 'developer',status TEXT NOT NULL DEFAULT 'active',session_version BIGINT NOT NULL DEFAULT 1,deactivated_at TIMESTAMPTZ,must_change_password BOOLEAN NOT NULL DEFAULT FALSE);
 CREATE TABLE admin_developer_login_policy(singleton BOOLEAN PRIMARY KEY,enabled BOOLEAN NOT NULL);INSERT INTO admin_developer_login_policy VALUES(TRUE,TRUE);
 CREATE TABLE projects(id UUID PRIMARY KEY,developer_id UUID NOT NULL REFERENCES admins(id),status TEXT NOT NULL DEFAULT 'active',is_archived BOOLEAN NOT NULL DEFAULT FALSE);`)
	if err != nil {
		t.Fatal(err)
	}
	owner, other, p := uuid.New(), uuid.New(), uuid.New()
	if _, err = db.Exec(`INSERT INTO admins(id)VALUES($1),($2);`, owner, other); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO projects(id,developer_id)VALUES($1,$2)`, p, owner); err != nil {
		t.Fatal(err)
	}
	for _, m := range dbmigrations.All {
		if _, err = db.Exec(m.SQL); err != nil {
			t.Fatalf("synthetic migration%s: %v", m.Name, err)
		}
	}
	for _, m := range authz.Migrations {
		if _, err = db.Exec(m.SQL); err != nil {
			t.Fatalf("synthetic migration%s: %v", m.Name, err)
		}
	}
	for _, m := range managementauth.Migrations {
		if _, err = db.Exec(m.SQL); err != nil {
			t.Fatalf("synthetic migration%s: %v", m.Name, err)
		}
	}
	for _, m := range management.Migrations {
		if _, err = db.Exec(m.SQL); err != nil {
			t.Fatalf("synthetic migration%s: %v", m.Name, err)
		}
	}
	for _, m := range dashboardmanagement.Migrations {
		if _, err = db.Exec(m.SQL); err != nil {
			t.Fatalf("synthetic migration%s: %v", m.Name, err)
		}
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var s middleware.AccountState
		err := db.QueryRowContext(ctx, `SELECT role,email,status,session_version,deactivated_at IS NOT NULL,must_change_password,(NOT (SELECT enabled FROM admin_developer_login_policy WHERE singleton)) FROM admins WHERE id=$1`, id).Scan(&s.Role, &s.Email, &s.Status, &s.SessionVersion, &s.Deactivated, &s.MustChangePassword, &s.DeveloperLoginBlocked)
		return s, err
	})
	middleware.ConfigureBrowserOrigins(dashboardOrigins)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(corsMiddleware())
	api := app.Group("/api/v1")
	// Mirror main's existing dashboard gate before root management registration.
	api.Use("/projects/:projectId", middleware.JWTProtected(compositeSigningSecret), middleware.ProjectOwner(func(ctx context.Context, p, owner uuid.UUID) error {
		var exists bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projects WHERE id=$1 AND developer_id=$2)`, p, owner).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("not owned")
		}
		return nil
	}))
	services := dbservice.NewDatabaseServices(db)
	policies := authz.NewStore(db)
	coordinator, err := registerManagement(app, api, db, &config.Config{AppEnv: "development", Port: "8080", JWTSecret: compositeSigningSecret}, services, policies)
	if err != nil {
		t.Fatal(err)
	}
	dashboardJWT, err := pkgauth.GenerateVersionedToken(owner, "fixture@example.invalid", "developer", 1, compositeSigningSecret)
	if err != nil {
		t.Fatal(err)
	}
	return &compositeManagementFixture{app, db, coordinator, services, p, owner, other, dashboardJWT}
}
func (f *compositeManagementFixture) grant(t *testing.T, scopes []string) string {
	t.Helper()
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	hash := sha256.Sum256([]byte(verifier))
	start := f.request(t, "POST", "/v1/management/authorizations", "", map[string]any{"project_id": f.project, "requested_scopes": scopes, "client_label": "independent composite fixture", "code_challenge": base64.RawURLEncoding.EncodeToString(hash[:])}, nil)
	requireCompositeStatus(t, start, 202)
	d := compositeObject(t, start)
	confirm := f.request(t, "POST", "/api/v1/projects/"+f.project.String()+"/management/authorizations/"+d["authorization_id"].(string)+"/confirm", f.dashboardJWT, map[string]any{"user_code": d["user_code"], "decision": "approve", "scopes": scopes, "ttl_seconds": 900}, nil)
	requireCompositeStatus(t, confirm, 200)
	token := f.request(t, "POST", "/v1/management/token", "", map[string]any{"grant_type": "device", "device_code": d["device_code"], "code_verifier": verifier}, nil)
	requireCompositeStatus(t, token, 200)
	return compositeObject(t, token)["access_token"].(string)
}
func (f *compositeManagementFixture) runPlan(t *testing.T, token, base string, request map[string]any) map[string]any {
	t.Helper()
	prefix := "/v1/management/projects/" + f.project.String()
	request["base_revision"] = base
	planned := f.request(t, "POST", prefix+"/configuration/plans", token, request, nil)
	requireCompositeStatus(t, planned, 201)
	p := compositeObject(t, planned)
	id := p["id"].(string)
	if base == "0" {
		pending := f.request(t, "GET", prefix+"/configuration/plans/"+id+"/approval", token, nil, nil)
		requireCompositeStatus(t, pending, 200)
		if compositeObject(t, pending)["status"] != "pending" {
			t.Fatal("unconfirmed plan already approved")
		}
		requireCompositeStatus(t, f.request(t, "POST", prefix+"/configuration/plans/"+id+"/approvals", token, map[string]any{"digest": p["digest"], "receipt_id": uuid.NewString()}, nil), 403)
	}
	approved := f.request(t, "POST", "/api/v1/projects/"+f.project.String()+"/management/plans/"+id+"/confirm", f.dashboardJWT, map[string]any{"digest": p["digest"], "expected_revision": base, "decision": "approve", "confirmation_names": []string{}}, nil)
	requireCompositeStatus(t, approved, 200)
	approval := compositeObject(t, approved)
	key := uuid.NewString()
	applyPath := prefix + "/configuration/plans/" + id + "/apply"
	applyBody := map[string]any{"approval_id": approval["id"]}
	applyHeaders := map[string]string{"If-Match": "\"" + base + "\"", "Idempotency-Key": key}
	if base == "0" {
		requireCompositeStatus(t, f.request(t, "POST", applyPath, token, applyBody, nil), 428)
		requireCompositeStatus(t, f.request(t, "POST", applyPath, token, applyBody, map[string]string{"If-Match": "\"9999\"", "Idempotency-Key": uuid.NewString()}), 409)
	}
	accepted := f.request(t, "POST", applyPath, token, applyBody, applyHeaders)
	requireCompositeStatus(t, accepted, 202)
	op := compositeObject(t, accepted)
	if base == "0" {
		replayed := f.request(t, "POST", applyPath, token, applyBody, applyHeaders)
		requireCompositeStatus(t, replayed, 202)
		if compositeObject(t, replayed)["id"] != op["id"] {
			t.Fatal("exact replay created second operation")
		}
	}
	if _, err := f.coordinator.RunOnce(context.Background()); err != nil {
		t.Fatal("composite worker failed", err)
	}
	read := f.request(t, "GET", prefix+"/operations/"+op["id"].(string), token, nil, nil)
	requireCompositeStatus(t, read, 200)
	got := compositeObject(t, read)
	if got["state"] != "succeeded" {
		t.Fatalf("composite operation state=%v", got["state"])
	}
	return p
}

func TestManagementCompositeHTTPDevicePlanAndLiveDraft(t *testing.T) {
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "rules.write", "rules.deploy", "indexes.read", "policies.read", "security.read", "operations.read"})
	prefix := "/v1/management/projects/" + f.project.String()
	config := map[string]any{"schema": "superso.infrastructure/v1", "project_id": f.project, "base_url": "http://127.0.0.1:8080/v1", "collections": []any{map[string]any{"path": "notes"}}, "rules": []any{map[string]any{"scope": "ref:notes", "rules": map[string]any{"read": true, "write": false}, "deploy": true}}}
	f.runPlan(t, token, "0", map[string]any{"configuration": config})
	page := f.request(t, "GET", prefix+"/database/collections?path=notes", token, nil, nil)
	requireCompositeStatus(t, page, 200)
	data := compositeObject(t, page)
	if data["project_revision"] != "1" || data["next_cursor"] != nil {
		t.Fatal("collection page contract mismatch")
	}
	items := data["items"].([]any)
	if len(items) != 1 {
		t.Fatal("missing actual managed collection")
	}
	scope := items[0].(map[string]any)["id"].(string)
	if page.header.Get("Cache-Control") != "no-store" || page.header.Get("ETag") == "" || page.header.Get("X-Request-ID") == "" {
		t.Fatal("missing management transport metadata")
	}
	allowed, err := f.services.Rules.Evaluate(context.Background(), f.project, "notes", "read", nil)
	if err != nil || !allowed {
		t.Fatal("explicit deployed read not enforced", err)
	}
	get := f.request(t, "GET", prefix+"/database/rules/"+scope, token, nil, nil)
	requireCompositeStatus(t, get, 200)
	rules := compositeObject(t, get)
	f.runPlan(t, token, "1", map[string]any{"commands": []any{map[string]any{"method": "PUT", "route": "/database/rules/" + scope + "/draft", "spec": map[string]any{"rules": map[string]any{"read": false, "write": false}}, "expected_revision": rules["head_revision"]}}})
	allowed, err = f.services.Rules.Evaluate(context.Background(), f.project, "notes", "read", nil)
	if err != nil || !allowed {
		t.Fatal("saving draft disabled live read", err)
	}
	get = f.request(t, "GET", prefix+"/database/rules/"+scope, token, nil, nil)
	requireCompositeStatus(t, get, 200)
	rules = compositeObject(t, get)
	if rules["rules"].(map[string]any)["read"] != false || rules["live_rules"].(map[string]any)["read"] != true {
		t.Fatal("draft/live shape collapsed")
	}
	f.runPlan(t, token, "2", map[string]any{"commands": []any{map[string]any{"method": "POST", "route": "/database/rules/" + scope + "/deploy", "spec": map[string]any{"draft_revision": rules["draft_revision"]}, "expected_revision": rules["head_revision"]}}})
	allowed, err = f.services.Rules.Evaluate(context.Background(), f.project, "notes", "read", nil)
	if err != nil || allowed {
		t.Fatal("explicit deny deployment not enforced", err)
	}
	invalid := f.request(t, "POST", prefix+"/configuration/plans", token, map[string]any{"base_revision": "3", "configuration": map[string]any{"schema": "superso.infrastructure/v1", "project_id": f.project, "base_url": "http://127.0.0.1:8080/v1", "collections": map[string]any{"wrong": "dictionary"}}}, nil)
	requireCompositeStatus(t, invalid, 400)
}

func TestManagementCompositeHTTPRawCredentialAndCurrentOwnerBoundaries(t *testing.T) {
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"collections.read"})
	path := "/v1/management/projects/" + f.project.String() + "/database/collections"
	endUser, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": uuid.NewString(), "project_id": f.project.String(), "typ": "access", "aud": tokenkeys.ProjectAudience(f.project.String()), "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix()}).SignedString(tokenkeys.ProjectAccessKey(compositeSigningSecret, f.project.String()))
	if err != nil {
		t.Fatal(err)
	}
	for _, bearer := range []string{"", f.dashboardJWT, endUser, "synthetic-runtime-key"} {
		r := f.request(t, "GET", path, bearer, nil, nil)
		requireCompositeStatus(t, r, 401)
		if r.code != "MANAGEMENT_UNAUTHENTICATED" {
			t.Fatal("wrong credential class code", r.code)
		}
	}
	for _, headers := range []map[string]string{{"X-API-Key": "synthetic-public-application-key"}, {"Cookie": middleware.DashboardCookieName() + "=" + f.dashboardJWT}} {
		requireCompositeStatus(t, f.request(t, "GET", path, token, nil, headers), 401)
	}
	requireCompositeStatus(t, f.request(t, "GET", path+"?access_token=synthetic", token, nil, nil), 401)
	for _, origin := range []string{"https://untrusted.invalid", "http://localhost:5173"} {
		r := f.request(t, "GET", path, token, nil, map[string]string{"Origin": origin})
		requireCompositeStatus(t, r, 403)
		if r.header.Get("Access-Control-Allow-Origin") != "" || r.header.Get("Access-Control-Allow-Credentials") != "" {
			t.Fatal("management origin granted CORS")
		}
	}
	requireCompositeStatus(t, f.request(t, "OPTIONS", path, "", nil, map[string]string{"Origin": "https://untrusted.invalid", "Access-Control-Request-Method": "GET"}), 403)
	requireCompositeStatus(t, f.request(t, "GET", "/v1/management/projects/"+uuid.NewString()+"/database/collections", token, nil, nil), 403)
	requireCompositeStatus(t, f.request(t, "GET", "/v1/management/projects/"+f.project.String()+"/database/rules/default", token, nil, nil), 403)
	requireCompositeStatus(t, f.request(t, "GET", path, token, nil, nil), 200)
	// Existing dashboard middleware must reject application JWTs and foreign owners.
	dashboardPath := "/api/v1/projects/" + f.project.String() + "/management/grants"
	requireCompositeStatus(t, f.request(t, "GET", dashboardPath, endUser, nil, nil), 401)
	foreignJWT, err := pkgauth.GenerateVersionedToken(f.otherOwner, "fixture@example.invalid", "developer", 1, compositeSigningSecret)
	if err != nil {
		t.Fatal(err)
	}
	requireCompositeStatus(t, f.request(t, "GET", dashboardPath, foreignJWT, nil, nil), 404)
	var grantID uuid.UUID
	if err = f.db.QueryRow(`SELECT id FROM management_grants WHERE project_id=$1`, f.project).Scan(&grantID); err != nil {
		t.Fatal(err)
	}
	requireCompositeStatus(t, f.request(t, "DELETE", dashboardPath+"/"+grantID.String(), f.dashboardJWT, nil, map[string]string{"Origin": "https://untrusted.invalid"}), 403)
	requireCompositeStatus(t, f.request(t, "DELETE", dashboardPath+"/"+grantID.String(), "", nil, map[string]string{"Cookie": middleware.DashboardCookieName() + "=" + f.dashboardJWT}), 403)
	if _, err = f.db.Exec(`UPDATE management_grants SET scopes='[]'::jsonb WHERE project_id=$1`, f.project); err != nil {
		t.Fatal(err)
	}
	requireCompositeStatus(t, f.request(t, "GET", path, token, nil, nil), 403)
	if _, err = f.db.Exec(`UPDATE management_grants SET scopes='["collections.read"]'::jsonb WHERE project_id=$1`, f.project); err != nil {
		t.Fatal(err)
	}
	// Current owner/account policy is rechecked from real fixture rows each request.
	for _, change := range []struct {
		sql     string
		arg     any
		restore string
	}{{"UPDATE admins SET status='disabled' WHERE id=$1", f.owner, "UPDATE admins SET status='active' WHERE id=$1"}, {"UPDATE admins SET session_version=2 WHERE id=$1", f.owner, "UPDATE admins SET session_version=1 WHERE id=$1"}, {"UPDATE admins SET must_change_password=TRUE WHERE id=$1", f.owner, "UPDATE admins SET must_change_password=FALSE WHERE id=$1"}, {"UPDATE admin_developer_login_policy SET enabled=FALSE", nil, "UPDATE admin_developer_login_policy SET enabled=TRUE"}, {"UPDATE projects SET is_archived=TRUE WHERE id=$1", f.project, "UPDATE projects SET is_archived=FALSE WHERE id=$1"}} {
		if change.arg == nil {
			_, err = f.db.Exec(change.sql)
		} else {
			_, err = f.db.Exec(change.sql, change.arg)
		}
		if err != nil {
			t.Fatal(err)
		}
		r := f.request(t, "GET", path, token, nil, nil)
		requireCompositeStatus(t, r, 401)
		if r.code != "MANAGEMENT_REVOKED" {
			t.Fatal("current owner gate wrong code", r.code)
		}
		if change.arg == nil {
			_, err = f.db.Exec(change.restore)
		} else {
			_, err = f.db.Exec(change.restore, change.arg)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err = f.db.Exec(`UPDATE projects SET developer_id=$1 WHERE id=$2`, f.otherOwner, f.project); err != nil {
		t.Fatal(err)
	}
	requireCompositeStatus(t, f.request(t, "GET", path, token, nil, nil), 401)
	if _, err = f.db.Exec(`UPDATE projects SET developer_id=$1 WHERE id=$2`, f.owner, f.project); err != nil {
		t.Fatal(err)
	}
	requireCompositeStatus(t, f.request(t, "POST", "/v1/management/revoke", token, nil, nil), 204)
	r := f.request(t, "GET", path, token, nil, nil)
	requireCompositeStatus(t, r, 401)
	if r.code != "MANAGEMENT_REVOKED" {
		t.Fatal("revocation did not reach raw HTTP", r.code)
	}
}

func TestManagementCompositeHTTPQueuedWorkRechecksRealDelegation(t *testing.T) {
	for _, mode := range []string{"revoked grant", "disabled current owner"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompositeManagementFixture(t)
			token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "indexes.read", "policies.read", "security.read", "operations.read"})
			prefix := "/v1/management/projects/" + f.project.String()
			planned := f.request(t, "POST", prefix+"/configuration/plans", token, map[string]any{"base_revision": "0", "commands": []any{map[string]any{"method": "POST", "route": "/database/collections", "spec": map[string]any{"path": "must-not-commit"}}}}, nil)
			requireCompositeStatus(t, planned, 201)
			plan := compositeObject(t, planned)
			confirmed := f.request(t, "POST", "/api/v1/projects/"+f.project.String()+"/management/plans/"+plan["id"].(string)+"/confirm", f.dashboardJWT, map[string]any{"digest": plan["digest"], "expected_revision": "0", "decision": "approve", "confirmation_names": []string{}}, nil)
			requireCompositeStatus(t, confirmed, 200)
			accepted := f.request(t, "POST", prefix+"/configuration/plans/"+plan["id"].(string)+"/apply", token, map[string]any{"approval_id": compositeObject(t, confirmed)["id"]}, map[string]string{"If-Match": "\"0\"", "Idempotency-Key": uuid.NewString()})
			requireCompositeStatus(t, accepted, 202)
			operation := compositeObject(t, accepted)
			if mode == "revoked grant" {
				requireCompositeStatus(t, f.request(t, "POST", "/v1/management/revoke", token, nil, nil), 204)
			} else if _, err := f.db.Exec(`UPDATE admins SET status='disabled' WHERE id=$1`, f.owner); err != nil {
				t.Fatal(err)
			}
			worked, err := f.coordinator.RunOnce(context.Background())
			if err != nil || !worked {
				t.Fatal("queued operation was not processed", err)
			}
			var state string
			var resources int
			var revision int64
			if err = f.db.QueryRow(`SELECT state FROM management_operations WHERE project_id=$1 AND id=$2`, f.project, operation["id"]).Scan(&state); err != nil {
				t.Fatal(err)
			}
			if err = f.db.QueryRow(`SELECT count(*) FROM db_collections WHERE project_id=$1`, f.project).Scan(&resources); err != nil {
				t.Fatal(err)
			}
			if err = f.db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, f.project).Scan(&revision); err != nil {
				t.Fatal(err)
			}
			if state != "recovery_required" || resources != 0 || revision != 0 {
				t.Fatalf("invalidated delegation outcome: state=%s resources=%d revision=%d", state, resources, revision)
			}
			requireCompositeStatus(t, f.request(t, "GET", prefix+"/operations/"+operation["id"].(string), token, nil, nil), 401)
		})
	}
}
