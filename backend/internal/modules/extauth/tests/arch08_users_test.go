package tests

// ARCH-08 (workstream C): /v1/users/* authorization (trusted server keys,
// legacy users:admin keys, users.* project policies with application-owned
// role documents), guardrails (self-action, AUD-019 cross-project 404),
// POST /v1/users and the owner API trusted_server toggle. Real HTTP, real
// migrations, disposable PostgreSQL.

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"superso.io/core/internal/authz"
	"superso.io/core/internal/migrations"
	akHandler "superso.io/core/internal/modules/apikey/handler"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	akRoutes "superso.io/core/internal/modules/apikey/routes"
	akService "superso.io/core/internal/modules/apikey/service"
	authRepository "superso.io/core/internal/modules/auth/repository"
	authService "superso.io/core/internal/modules/auth/service"
	dbService "superso.io/core/internal/modules/database/service"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	extRoutes "superso.io/core/internal/modules/extauth/routes"
	extSvc "superso.io/core/internal/modules/extauth/service"
	projectRepository "superso.io/core/internal/modules/project/repository"
	"superso.io/core/pkg/policy"
)

var (
	a08Once sync.Once
	a08Val  *env
	a08Err  error
)

// Match startup's policy/rules graph integration. Every writable fixture
// policy store validates inside the authoritative graph transaction.
func fixturePolicyStore(t *testing.T, e *env) *authz.Store {
	t.Helper()
	rules, ok := dbService.NewDatabaseServices(e.db).Rules.(dbService.TransactionalRulesService)
	if !ok {
		t.Fatal("canonical transactional rules validator unavailable")
	}
	store := authz.NewStore(e.db)
	store.SetPolicyValidator(rules.ValidatePolicyTx)
	return store
}

// getARCH08Env mounts the extauth routes and the owner API key routes on
// their own app, with the authz migrations and the process policy checker
// (database role documents) installed as cmd/api does.
func getARCH08Env(t *testing.T) *env {
	t.Helper()
	base := getEnv(t)
	a08Once.Do(func() {
		db := base.db
		if err := migrations.NewRunner(db).Run(context.Background(), authz.Migrations); err != nil {
			a08Err = err
			return
		}
		authz.SetDefault(&authz.Checker{Store: fixturePolicyStore(t, base), Roles: dbService.NewDatabaseServices(db).Roles})

		pRepo := projectRepository.NewProjectRepository(db)
		akRepo := apiKeyRepository.NewAPIKeyRepository(db)
		settingsRepo := authRepository.NewSettingsRepository(db)
		otpRepo := extRepo.NewOTPRepository(db)
		sessionRepo := extRepo.NewSessionRepository(db)
		authSvcs := authService.NewAuthServices(db, pRepo, sessionRepo, testSecret)
		engine := policy.New(authRepository.NewOTPPolicyRepository(db), authRepository.NewSecurityPolicyRepository(db),
			authRepository.NewNotificationPolicyRepository(db), sessionRepo, otpRepo)
		extSvcs := extSvc.NewExtAuthServices(authRepository.NewUserRepository(db), authRepository.NewTemplateRepository(db),
			settingsRepo, otpRepo, sessionRepo, authSvcs.MessageLog, authRepository.NewDeviceRepository(db),
			authRepository.NewActivityRepository(db), testSecret, engine, authSvcs.Webhook,
			authRepository.NewIntegrationRepository(db), authRepository.NewProviderRepository(db), authSvcs.Identity)
		cipher, err := akService.NewSecretCipher("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
		if err != nil {
			a08Err = err
			return
		}

		app := fiber.New(fiber.Config{DisableStartupMessage: true})
		akRoutes.RegisterAPIKeyRoutes(app.Group("/api/v1"), akHandler.NewAPIKeyHandler(akService.NewAPIKeyService(akRepo, pRepo, cipher)), testSecret)
		extRoutes.RegisterExtAuthRoutes(app, extSvcs, akRepo, authRepository.NewProviderRepository(db), testSecret)
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			a08Err = err
			return
		}
		go func() { _ = app.Listener(ln) }()
		a08Val = &env{db: db, base: "http://" + ln.Addr().String(), client: &http.Client{Timeout: 30 * time.Second}}
	})
	if a08Err != nil {
		t.Fatalf("ARCH-08 environment: %v", a08Err)
	}
	return a08Val
}

// code returns the machine-readable code of either error envelope
// ({"error":{"code":..}} or the extauth {"error":"CODE"}).
func code(r resp) string {
	if c := r.errCode(); c != "" {
		return c
	}
	s, _ := r.Body["error"].(string)
	return s
}

func errDetails(r resp) map[string]interface{} {
	if e, ok := r.Body["error"].(map[string]interface{}); ok {
		d, _ := e["details"].(map[string]interface{})
		return d
	}
	return nil
}

type a08Tenant struct {
	*tenant
	legacy, trusted string
	admin, target   *user
	adminTok        string
}

func newA08Tenant(t *testing.T, e *env) *a08Tenant {
	t.Helper()
	tn := newTenant(t, e)
	at := &a08Tenant{tenant: tn}
	at.legacy = addKey(t, e, tn, `["read","write","delete","users:admin"]`)
	at.trusted = addKey(t, e, tn, `["read","write","delete"]`)
	// Direct row update: the owner API validation is covered separately.
	mustExec(t, e, `UPDATE api_keys SET trusted_server = TRUE WHERE key_hash = encode(sha256($1::bytea),'hex')`, at.trusted)
	at.admin, at.target = newUser(t, e, tn), newUser(t, e, tn)
	at.adminTok = login(t, e, tn, at.admin).Access
	return at
}

func setPolicy(t *testing.T, e *env, projectID uuid.UUID, name string, expr interface{}) {
	t.Helper()
	if err := fixturePolicyStore(t, e).SetPolicy(context.Background(), projectID, name, expr, "test"); err != nil {
		t.Fatalf("set policy %s: %v", name, err)
	}
}

func setRoleDoc(t *testing.T, e *env, projectID, uid uuid.UUID, role string) {
	t.Helper()
	mustExec(t, e, `INSERT INTO db_documents (project_id, collection, doc_id, path, data) VALUES ($1,'members',$2,'members/'||$2::text,jsonb_build_object('role',$3::text))
		ON CONFLICT DO NOTHING`, projectID, uid.String(), role)
}

func delRoleDoc(t *testing.T, e *env, projectID, uid uuid.UUID) {
	t.Helper()
	mustExec(t, e, `DELETE FROM db_documents WHERE project_id=$1 AND path='members/'||$2::text`, projectID, uid.String())
}

var adminRole = map[string]interface{}{"role": map[string]interface{}{"collection": "members", "field": "role", "in": []interface{}{"admin"}}}

type a08Route struct {
	name, method, path string
	body               interface{}
	policy             string
}

// a08Routes returns every /v1/users route against target (non-destructive
// order: delete last).
func a08Routes(target uuid.UUID) []a08Route {
	id := target.String()
	return []a08Route{
		{"list", http.MethodGet, "/v1/users", nil, authz.PolicyUsersRead},
		{"get", http.MethodGet, "/v1/users/" + id, nil, authz.PolicyUsersRead},
		{"update", http.MethodPatch, "/v1/users/" + id, map[string]interface{}{"full_name": "Renamed"}, authz.PolicyUsersUpdate},
		{"disable", http.MethodPost, "/v1/users/disable", map[string]string{"user_id": id}, authz.PolicyUsersDisable},
		{"enable", http.MethodPost, "/v1/users/enable", map[string]string{"user_id": id}, authz.PolicyUsersDisable},
		{"create", http.MethodPost, "/v1/users", map[string]interface{}{"email": "new-" + uuid.NewString()[:8] + "@example.test"}, authz.PolicyUsersCreate},
		{"delete", http.MethodDelete, "/v1/users/" + id, nil, authz.PolicyUsersDelete},
	}
}

func wantOK(t *testing.T, r resp, what string) {
	t.Helper()
	if r.Status != 200 && r.Status != 201 {
		t.Fatalf("%s: want 2xx, got %d %s", what, r.Status, r.Raw)
	}
	if strings.Contains(r.Raw, "password_hash") {
		t.Fatalf("%s: response contains password_hash", what)
	}
}

func TestARCH08OrdinaryKeyDenied(t *testing.T) {
	e := getARCH08Env(t)
	at := newA08Tenant(t, e)
	for _, rt := range a08Routes(at.target.ID) {
		r := call(t, e, rt.method, rt.path, rt.body, hdr(at.Key, ""))
		if r.Status != 403 || code(r) != "INSUFFICIENT_PERMISSIONS" || errDetails(r)["required_permission"] != "users:admin" {
			t.Fatalf("%s: ordinary key must get 403 INSUFFICIENT_PERMISSIONS users:admin, got %d %s", rt.name, r.Status, r.Raw)
		}
	}
	// The user still exists and is enabled.
	var disabled, deleted bool
	if err := e.db.QueryRow(`SELECT disabled, deleted_at IS NOT NULL FROM auth_users WHERE id=$1`, at.target.ID).Scan(&disabled, &deleted); err != nil || disabled || deleted {
		t.Fatalf("ordinary key changed the user: disabled=%v deleted=%v err=%v", disabled, deleted, err)
	}
}

func TestARCH08LegacyAndTrustedKeysAllowed(t *testing.T) {
	e := getARCH08Env(t)
	at := newA08Tenant(t, e)
	for _, k := range []struct{ name, key string }{{"legacy users:admin", at.legacy}, {"trusted server", at.trusted}} {
		target := newUser(t, e, at.tenant)
		for _, rt := range a08Routes(target.ID) {
			wantOK(t, call(t, e, rt.method, rt.path, rt.body, hdr(k.key, "")), k.name+" "+rt.name)
		}
	}
	// A legacy key keeps exactly its authority: an unrelated policy-gated
	// mutation elsewhere is not tested here (payments: ARCH-07); on /v1/users
	// a user token is ignored when the key suffices.
	wantOK(t, call(t, e, http.MethodGet, "/v1/users", nil, hdr(at.legacy, at.adminTok)), "legacy key + token")
}

func TestARCH08UserTokenPolicy(t *testing.T) {
	e := getARCH08Env(t)
	at := newA08Tenant(t, e)
	h := hdr(at.Key, at.adminTok) // ordinary client key + admin's token

	// Defaults deny every users.* policy.
	for _, rt := range a08Routes(at.target.ID) {
		r := call(t, e, rt.method, rt.path, rt.body, h)
		if r.Status != 403 || code(r) != "POLICY_DENIED" || errDetails(r)["policy"] != rt.policy {
			t.Fatalf("%s default: want 403 POLICY_DENIED %s, got %d %s", rt.name, rt.policy, r.Status, r.Raw)
		}
		if strings.Contains(r.Raw, at.admin.Email) || strings.Contains(r.Raw, "members") {
			t.Fatalf("%s: error body leaks data: %s", rt.name, r.Raw)
		}
	}

	for _, name := range []string{authz.PolicyUsersRead, authz.PolicyUsersCreate, authz.PolicyUsersUpdate, authz.PolicyUsersDisable, authz.PolicyUsersDelete} {
		setPolicy(t, e, at.ProjectID, name, adminRole)
	}
	// Policy set, but no role document → denied.
	if r := call(t, e, http.MethodGet, "/v1/users", nil, h); r.Status != 403 || code(r) != "POLICY_DENIED" {
		t.Fatalf("no role doc: want 403 POLICY_DENIED, got %d %s", r.Status, r.Raw)
	}
	// User metadata is never a role source.
	mustExec(t, e, `UPDATE auth_users SET metadata='{"role":"admin"}'::jsonb WHERE id=$1`, at.admin.ID)
	if r := call(t, e, http.MethodGet, "/v1/users", nil, h); r.Status != 403 {
		t.Fatalf("metadata role must not grant access, got %d", r.Status)
	}
	// A different role value → denied.
	setRoleDoc(t, e, at.ProjectID, at.admin.ID, "teacher")
	if r := call(t, e, http.MethodGet, "/v1/users", nil, h); r.Status != 403 {
		t.Fatalf("non-admin role: want 403, got %d", r.Status)
	}
	delRoleDoc(t, e, at.ProjectID, at.admin.ID)

	setRoleDoc(t, e, at.ProjectID, at.admin.ID, "admin")
	for _, rt := range a08Routes(at.target.ID) {
		wantOK(t, call(t, e, rt.method, rt.path, rt.body, h), "policy admin "+rt.name)
	}

	// Self-actions are refused.
	self := at.admin.ID.String()
	for _, rt := range []a08Route{
		{"self update", http.MethodPatch, "/v1/users/" + self, map[string]string{"full_name": "x"}, ""},
		{"self disable", http.MethodPost, "/v1/users/disable", map[string]string{"user_id": self}, ""},
		{"self delete", http.MethodDelete, "/v1/users/" + self, nil, ""},
	} {
		if r := call(t, e, rt.method, rt.path, rt.body, h); r.Status != 409 || code(r) != "SELF_ACTION_NOT_ALLOWED" {
			t.Fatalf("%s: want 409 SELF_ACTION_NOT_ALLOWED, got %d %s", rt.name, r.Status, r.Raw)
		}
	}

	// Removing the role document revokes on the next request.
	delRoleDoc(t, e, at.ProjectID, at.admin.ID)
	if r := call(t, e, http.MethodGet, "/v1/users", nil, h); r.Status != 403 || code(r) != "POLICY_DENIED" {
		t.Fatalf("after role removal: want 403 POLICY_DENIED, got %d %s", r.Status, r.Raw)
	}

	// A token of another project is rejected before any policy.
	other := newA08Tenant(t, e)
	if r := call(t, e, http.MethodGet, "/v1/users", nil, hdr(at.Key, other.adminTok)); r.Status != 401 {
		t.Fatalf("foreign token: want 401, got %d %s", r.Status, r.Raw)
	}

	// A disabled admin cannot act even with a still-valid token.
	setRoleDoc(t, e, at.ProjectID, at.admin.ID, "admin")
	mustExec(t, e, `UPDATE auth_users SET disabled=TRUE WHERE id=$1`, at.admin.ID)
	if r := call(t, e, http.MethodGet, "/v1/users", nil, h); r.Status != 401 && r.Status != 403 {
		t.Fatalf("disabled admin: want 401/403, got %d %s", r.Status, r.Raw)
	}
}

func TestARCH08CrossProjectIs404(t *testing.T) {
	e := getARCH08Env(t)
	a, b := newA08Tenant(t, e), newA08Tenant(t, e)
	for _, id := range []uuid.UUID{b.target.ID, uuid.New()} {
		s := id.String()
		for _, rt := range []a08Route{
			{"get", http.MethodGet, "/v1/users/" + s, nil, ""},
			{"update", http.MethodPatch, "/v1/users/" + s, map[string]interface{}{"full_name": "x"}, ""},
			{"update metadata", http.MethodPatch, "/v1/users/" + s, map[string]interface{}{"metadata": map[string]interface{}{"undeclared": 1}}, ""},
			{"disable", http.MethodPost, "/v1/users/disable", map[string]string{"user_id": s}, ""},
			{"enable", http.MethodPost, "/v1/users/enable", map[string]string{"user_id": s}, ""},
			{"delete", http.MethodDelete, "/v1/users/" + s, nil, ""},
		} {
			if r := call(t, e, rt.method, rt.path, rt.body, hdr(a.legacy, "")); r.Status != 404 {
				t.Fatalf("%s %s: want 404, got %d %s", rt.name, s, r.Status, r.Raw)
			}
		}
	}
	var disabled, deleted bool
	if err := e.db.QueryRow(`SELECT disabled, deleted_at IS NOT NULL FROM auth_users WHERE id=$1`, b.target.ID).Scan(&disabled, &deleted); err != nil || disabled || deleted {
		t.Fatalf("cross-project request changed the user")
	}
}

func TestARCH08CreateUser(t *testing.T) {
	e := getARCH08Env(t)
	at := newA08Tenant(t, e)
	email := "created-" + uuid.NewString()[:8] + "@example.test"
	r := call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"email": email, "full_name": "New Person", "password": "Correct-Horse-9"}, hdr(at.trusted, ""))
	wantOK(t, r, "create")
	if r.Status != 201 || r.data()["email"] != email || r.data()["role"] != "user" || r.data()["verified"] != false {
		t.Fatalf("create: unexpected %d %s", r.Status, r.Raw)
	}
	// The password works through the normal login.
	login(t, e, at.tenant, &user{Email: email, Password: "Correct-Horse-9"})

	if r := call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"email": email}, hdr(at.trusted, "")); r.Status != 409 {
		t.Fatalf("duplicate email: want 409, got %d %s", r.Status, r.Raw)
	}
	ph := "+" + phone()
	if r := call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"phone": ph}, hdr(at.trusted, "")); r.Status != 201 {
		t.Fatalf("create by phone: want 201, got %d %s", r.Status, r.Raw)
	}
	if r := call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"phone": ph}, hdr(at.trusted, "")); r.Status != 409 {
		t.Fatalf("duplicate phone: want 409, got %d %s", r.Status, r.Raw)
	}
	if r := call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"full_name": "x"}, hdr(at.trusted, "")); r.Status != 422 || code(r) != "CONTACT_REQUIRED" {
		t.Fatalf("no contact: want 422 CONTACT_REQUIRED, got %d %s", r.Status, r.Raw)
	}
	if r := call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"email": "weak-" + email, "password": "x"}, hdr(at.trusted, "")); r.Status != 422 || code(r) != "PASSWORD_POLICY" {
		t.Fatalf("weak password: want 422 PASSWORD_POLICY, got %d %s", r.Status, r.Raw)
	}
	// Role/verification fields are ignored on create and update.
	r = call(t, e, http.MethodPost, "/v1/users", map[string]interface{}{"email": "r-" + email, "role": "admin", "verified": true}, hdr(at.trusted, ""))
	if r.Status != 201 || r.data()["role"] != "user" || r.data()["verified"] != false {
		t.Fatalf("create must ignore role/verified: %d %s", r.Status, r.Raw)
	}
	id, _ := r.data()["id"].(string)
	r = call(t, e, http.MethodPatch, "/v1/users/"+id, map[string]interface{}{"role": "admin", "verified": true, "phone_verified": true, "password": "Other-Horse-9"}, hdr(at.trusted, ""))
	if r.Status != 200 || r.data()["role"] != "user" || r.data()["verified"] != false || r.data()["phone_verified"] != false {
		t.Fatalf("update must ignore role/verified: %d %s", r.Status, r.Raw)
	}
}

func TestARCH08TrustedToggleValidation(t *testing.T) {
	e := getARCH08Env(t)
	tn := newTenant(t, e)
	path := "/api/v1/projects/" + tn.ProjectID.String() + "/api-keys/"
	owner := map[string]string{"Authorization": "Bearer " + tn.AdminJWT}
	body := func(ips, domains []string) map[string]interface{} {
		return map[string]interface{}{"name": "srv", "permissions": []string{"read", "write"}, "allowed_ips": ips, "allowed_domains": domains, "trusted_server": true}
	}

	t.Setenv("TRUSTED_PROXIES", "127.0.0.1")
	for _, c := range []struct {
		name         string
		ips, domains []string
		code         string
	}{
		{"no IPs", nil, nil, "TRUSTED_KEY_IPS_REQUIRED"},
		{"domains set", []string{"203.0.113.7"}, []string{"app.example.com"}, "TRUSTED_KEY_DOMAINS_NOT_ALLOWED"},
		{"private IP", []string{"10.1.2.3"}, nil, "TRUSTED_KEY_IP_NOT_PUBLIC"},
		{"loopback", []string{"203.0.113.7", "127.0.0.1"}, nil, "TRUSTED_KEY_IP_NOT_PUBLIC"},
		{"catch-all", []string{"0.0.0.0/0"}, nil, "TRUSTED_KEY_IP_NOT_PUBLIC"},
		{"ipv6 link-local", []string{"fe80::1"}, nil, "TRUSTED_KEY_IP_NOT_PUBLIC"},
		{"ipv6 ULA range", []string{"fd00::/8"}, nil, "TRUSTED_KEY_IP_NOT_PUBLIC"},
	} {
		r := call(t, e, http.MethodPost, path, body(c.ips, c.domains), owner)
		if r.Status != 422 || code(r) != c.code {
			t.Fatalf("%s: want 422 %s, got %d %s", c.name, c.code, r.Status, r.Raw)
		}
		if strings.Contains(r.Raw, "10.1.2.3") || strings.Contains(r.Raw, "203.0.113.7") {
			t.Fatalf("%s: error echoes allowlist values: %s", c.name, r.Raw)
		}
	}

	t.Setenv("TRUSTED_PROXIES", "")
	if r := call(t, e, http.MethodPost, path, body([]string{"203.0.113.7"}, nil), owner); r.Status != 422 || code(r) != "TRUSTED_PROXIES_NOT_CONFIGURED" {
		t.Fatalf("proxies unset: want 422 TRUSTED_PROXIES_NOT_CONFIGURED, got %d %s", r.Status, r.Raw)
	}

	t.Setenv("TRUSTED_PROXIES", "127.0.0.1")
	r := call(t, e, http.MethodPost, path, body([]string{"203.0.113.7", "2001:db8::/32"}, nil), owner)
	if r.Status != 201 {
		t.Fatalf("valid trusted key: want 201, got %d %s", r.Status, r.Raw)
	}
	k, _ := r.data()["api_key"].(map[string]interface{})
	if k["trusted_server"] != true {
		t.Fatalf("trusted_server not persisted: %s", r.Raw)
	}
	id, _ := k["id"].(string)

	// Editing a trusted key re-validates the effective configuration even
	// when trusted_server is omitted.
	upd := map[string]interface{}{"name": "srv", "permissions": []string{"read", "write"}, "allowed_ips": []string{"203.0.113.7"}, "allowed_domains": []string{"app.example.com"}}
	if r := call(t, e, http.MethodPut, path+id, upd, owner); r.Status != 422 || code(r) != "TRUSTED_KEY_DOMAINS_NOT_ALLOWED" {
		t.Fatalf("loosen trusted key: want 422, got %d %s", r.Status, r.Raw)
	}
	upd["allowed_domains"] = []string{}
	if r := call(t, e, http.MethodPut, path+id, upd, owner); r.Status != 200 || r.data()["trusted_server"] != true {
		t.Fatalf("omitted trusted_server must keep it: %d %s", r.Status, r.Raw)
	}
	upd["trusted_server"] = false
	upd["allowed_ips"] = []string{}
	if r := call(t, e, http.MethodPut, path+id, upd, owner); r.Status != 200 || r.data()["trusted_server"] != false {
		t.Fatalf("turn off: %d %s", r.Status, r.Raw)
	}

	// A legacy users:admin key is never converted; opting in needs IPs.
	legacy := map[string]interface{}{"name": "legacy", "permissions": []string{"read", "users:admin"}}
	r = call(t, e, http.MethodPost, path, legacy, owner)
	if r.Status != 201 {
		t.Fatalf("legacy create: %d %s", r.Status, r.Raw)
	}
	k, _ = r.data()["api_key"].(map[string]interface{})
	lid, _ := k["id"].(string)
	if k["trusted_server"] != false {
		t.Fatalf("legacy key became trusted: %s", r.Raw)
	}
	if r := call(t, e, http.MethodPut, path+lid, legacy, owner); r.Status != 200 || r.data()["trusted_server"] != false {
		t.Fatalf("legacy edit: %d %s", r.Status, r.Raw)
	}
	legacy["trusted_server"] = true
	if r := call(t, e, http.MethodPut, path+lid, legacy, owner); r.Status != 422 || code(r) != "TRUSTED_KEY_IPS_REQUIRED" {
		t.Fatalf("legacy opt-in without IPs: want 422, got %d %s", r.Status, r.Raw)
	}
}

// F8 (closure review 2026-12-08): a policy-authorised user admin cannot
// change another user administrator; a trusted server key can.
func TestARCH08ProtectedAdminTarget(t *testing.T) {
	e := getARCH08Env(t)
	at := newA08Tenant(t, e)
	for _, name := range []string{authz.PolicyUsersRead, authz.PolicyUsersUpdate, authz.PolicyUsersDisable, authz.PolicyUsersDelete} {
		setPolicy(t, e, at.ProjectID, name, adminRole)
	}
	setRoleDoc(t, e, at.ProjectID, at.admin.ID, "admin")
	peer := newUser(t, e, at.tenant)
	setRoleDoc(t, e, at.ProjectID, peer.ID, "admin")
	h := hdr(at.Key, at.adminTok)
	pid := peer.ID.String()
	for _, rt := range []a08Route{
		{"update peer", http.MethodPatch, "/v1/users/" + pid, map[string]string{"full_name": "x"}, ""},
		{"disable peer", http.MethodPost, "/v1/users/disable", map[string]string{"user_id": pid}, ""},
		{"enable peer", http.MethodPost, "/v1/users/enable", map[string]string{"user_id": pid}, ""},
		{"delete peer", http.MethodDelete, "/v1/users/" + pid, nil, ""},
	} {
		if r := call(t, e, rt.method, rt.path, rt.body, h); r.Status != 403 || code(r) != "PROTECTED_TARGET" {
			t.Fatalf("%s: want 403 PROTECTED_TARGET, got %d %s", rt.name, r.Status, r.Raw)
		}
	}
	// Reading a peer stays allowed; an ordinary user stays manageable.
	wantOK(t, call(t, e, http.MethodGet, "/v1/users/"+pid, nil, h), "read peer")
	wantOK(t, call(t, e, http.MethodPatch, "/v1/users/"+at.target.ID.String(), map[string]string{"full_name": "y"}, h), "update ordinary user")
	// A trusted server key may change the peer.
	wantOK(t, call(t, e, http.MethodPatch, "/v1/users/"+pid, map[string]string{"full_name": "z"}, hdr(at.trusted, "")), "trusted updates peer")
	// Once the peer's role is removed, it is an ordinary target again.
	delRoleDoc(t, e, at.ProjectID, peer.ID)
	wantOK(t, call(t, e, http.MethodPost, "/v1/users/disable", map[string]string{"user_id": pid}, h), "disable former admin")
}
