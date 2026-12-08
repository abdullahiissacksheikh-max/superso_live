// Package tests contains the Auth access-token expiry integration suite.
//
// It runs the REAL Admin auth-settings routes, the REAL public /v1/auth routes
// and the REAL Database SDK routes (an external token validator), with every
// platform migration applied to a REAL PostgreSQL database. It is skipped
// unless MEDIA_TEST_DATABASE_URL points at a disposable database (the same
// variable the Media suite and acceptance/media/run_automated.sh use). It
// refuses to run against DATABASE_URL. Run packages serially (-p 1) when
// sharing one database with other integration suites.
package tests

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	aiMigrations "superso.io/core/internal/modules/ai/migrations"
	apiKeyMigrations "superso.io/core/internal/modules/apikey/migrations"
	apiKeyRepository "superso.io/core/internal/modules/apikey/repository"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepository "superso.io/core/internal/modules/auth/repository"
	authRoutes "superso.io/core/internal/modules/auth/routes"
	authService "superso.io/core/internal/modules/auth/service"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	dbSDKRoutes "superso.io/core/internal/modules/database/sdk/routes"
	dbService "superso.io/core/internal/modules/database/service"
	extauthMigrations "superso.io/core/internal/modules/extauth/migrations"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	extRoutes "superso.io/core/internal/modules/extauth/routes"
	extSvc "superso.io/core/internal/modules/extauth/service"
	mediaMigrations "superso.io/core/internal/modules/media/migrations"
	notificationMigrations "superso.io/core/internal/modules/notification/migrations"
	paymentMigrations "superso.io/core/internal/modules/payment/migrations"
	projectMigrations "superso.io/core/internal/modules/project/migrations"
	projectRepository "superso.io/core/internal/modules/project/repository"
	rtMigrations "superso.io/core/internal/modules/realtime/migrations"
	storageMigrations "superso.io/core/internal/modules/storage/migrations"
	stripeMigrations "superso.io/core/internal/modules/stripe/migrations"
	"superso.io/core/internal/testsupport"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/policy"
	"superso.io/core/pkg/tokenkeys"
)

const testSecret = "auth-expiry-integration-secret-0123456789abcdef"

type env struct {
	db     *database.DB
	base   string
	client *http.Client
}

var (
	envOnce sync.Once
	envVal  *env
	envErr  error
)

func getEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("MEDIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set — Auth integration tests skipped")
	}
	if prod := os.Getenv("DATABASE_URL"); prod != "" && prod == dsn {
		t.Fatal("MEDIA_TEST_DATABASE_URL equals DATABASE_URL — refusing to run against a non-disposable database")
	}
	envOnce.Do(func() { envVal, envErr = setupEnv(dsn) })
	if envErr != nil {
		t.Fatalf("environment setup failed: %v", envErr)
	}
	return envVal
}

func platformMigrations() []migrations.Migration {
	all := make([]migrations.Migration, 0)
	all = append(all, adminMigrations.All...)
	all = append(all, projectMigrations.All...)
	all = append(all, apiKeyMigrations.All...)
	// Same order as cmd/api/main.go (extauth between auth_004 and auth_005).
	all = append(all, authMigrations.All[:4]...)
	all = append(all, extauthMigrations.All...)
	all = append(all, authMigrations.All[4:]...)
	all = append(all, dbMigrations.All...)
	all = append(all, rtMigrations.All...)
	all = append(all, mediaMigrations.All...)
	all = append(all, storageMigrations.All...)
	all = append(all, notificationMigrations.All...)
	all = append(all, paymentMigrations.All...)
	all = append(all, stripeMigrations.All...)
	all = append(all, aiMigrations.All...)
	return all
}

// setupEnv wires the Auth modules exactly as cmd/api/main.go does.
func setupEnv(dsn string) (*env, error) {
	db, err := database.Connect(dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	testsupport.ConfigureDashboardAuth(db)
	if err := migrations.NewRunner(db).Run(context.Background(), platformMigrations()); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}

	pRepo := projectRepository.NewProjectRepository(db)
	akRepo := apiKeyRepository.NewAPIKeyRepository(db)
	userRepo := authRepository.NewUserRepository(db)
	templateRepo := authRepository.NewTemplateRepository(db)
	settingsRepo := authRepository.NewSettingsRepository(db)
	otpRepo := extRepo.NewOTPRepository(db)
	sessionRepo := extRepo.NewSessionRepository(db)
	deviceRepo := authRepository.NewDeviceRepository(db)
	activityRepo := authRepository.NewActivityRepository(db)
	authSvcs := authService.NewAuthServices(db, pRepo, sessionRepo, testSecret)
	engine := policy.New(
		authRepository.NewOTPPolicyRepository(db),
		authRepository.NewSecurityPolicyRepository(db),
		authRepository.NewNotificationPolicyRepository(db),
		sessionRepo, otpRepo,
	)
	extSvcs := extSvc.NewExtAuthServices(userRepo, templateRepo, settingsRepo, otpRepo, sessionRepo,
		authSvcs.MessageLog, deviceRepo, activityRepo, testSecret, engine, authSvcs.Webhook,
		authRepository.NewIntegrationRepository(db), authRepository.NewProviderRepository(db), authSvcs.Identity)

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	authRoutes.RegisterAuthRoutes(app.Group("/api/v1"), authSvcs, testSecret)
	extRoutes.RegisterExtAuthRoutes(app, extSvcs, akRepo, authRepository.NewProviderRepository(db), testSecret)
	dbSDKRoutes.RegisterSDKDatabaseRoutes(app, dbService.NewDatabaseServices(db), akRepo, testSecret)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	go func() { _ = app.Listener(ln) }()
	return &env{db: db, base: "http://" + ln.Addr().String(), client: &http.Client{Timeout: 15 * time.Second}}, nil
}

// ── Fixtures ──────────────────────────────────────────────────────────────────

type tenant struct {
	AdminID   uuid.UUID
	AdminJWT  string
	ProjectID uuid.UUID
	Key       string // read+write+delete
}

func newTenant(t *testing.T, e *env) *tenant {
	t.Helper()
	tn := &tenant{AdminID: uuid.New(), ProjectID: uuid.New()}
	sfx := tn.AdminID.String()[:8]
	mustExec(t, e, `INSERT INTO admins (id, username, email, password_hash, full_name) VALUES ($1,$2,$3,'x','Test Admin')`,
		tn.AdminID, "adm"+sfx, "adm"+sfx+"@example.test")
	mustExec(t, e, `INSERT INTO projects (id, developer_id, name, slug) VALUES ($1,$2,$3,$4)`,
		tn.ProjectID, tn.AdminID, "Proj "+sfx, "proj-"+sfx)
	plain := "sk_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	sum := sha256.Sum256([]byte(plain))
	mustExec(t, e, `INSERT INTO api_keys (project_id, name, created_by, key_prefix, key_hash, permissions)
		VALUES ($1,'k',$2,$3,$4,'["read","write","delete"]'::jsonb)`, tn.ProjectID, tn.AdminID, plain[:12], hex.EncodeToString(sum[:]))
	tn.Key = plain
	tok, err := pkgauth.GenerateToken(tn.AdminID, "adm"+sfx+"@example.test", "admin", testSecret)
	if err != nil {
		t.Fatal(err)
	}
	tn.AdminJWT = tok
	return tn
}

type user struct {
	ID       uuid.UUID
	Email    string
	Password string
}

func newUser(t *testing.T, e *env, tn *tenant) *user {
	t.Helper()
	u := &user{ID: uuid.New(), Password: "Correct-Horse-9"}
	u.Email = "user-" + u.ID.String()[:8] + "@example.test"
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, e, `INSERT INTO auth_users (id, public_id, project_id, email, password_hash, full_name, verified, provider)
		VALUES ($1,$2,$3,$4,$5,'Test User',TRUE,'email')`, u.ID, authModel.GeneratePublicID(), tn.ProjectID, u.Email, string(hash))
	return u
}

func mustExec(t *testing.T, e *env, q string, args ...interface{}) {
	t.Helper()
	if _, err := e.db.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

// ── HTTP ──────────────────────────────────────────────────────────────────────

type resp struct {
	Status int
	Body   map[string]interface{}
	Raw    string
}

func (r resp) data() map[string]interface{} {
	d, _ := r.Body["data"].(map[string]interface{})
	return d
}

func (r resp) errCode() string {
	if e, ok := r.Body["error"].(map[string]interface{}); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

func (r resp) reason() string {
	if e, ok := r.Body["error"].(map[string]interface{}); ok {
		if d, ok := e["details"].(map[string]interface{}); ok {
			s, _ := d["reason"].(string)
			return s
		}
	}
	return ""
}

func call(t *testing.T, e *env, method, path string, body interface{}, headers map[string]string) resp {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.base+path, rd)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: string(raw)}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

func admin(t *testing.T, e *env, tn *tenant, method string, body interface{}) resp {
	t.Helper()
	return adminFor(t, e, tn.AdminJWT, tn.ProjectID, method, body)
}

func adminFor(t *testing.T, e *env, jwtTok string, projectID uuid.UUID, method string, body interface{}) resp {
	t.Helper()
	return call(t, e, method, "/api/v1/projects/"+projectID.String()+"/auth/settings/", body,
		map[string]string{"Authorization": "Bearer " + jwtTok})
}

// fullSettings returns a complete PUT body from the current GET response.
func fullSettings(t *testing.T, e *env, tn *tenant) map[string]interface{} {
	t.Helper()
	r := admin(t, e, tn, http.MethodGet, nil)
	if r.Status != 200 {
		t.Fatalf("GET settings: %d %s", r.Status, r.Raw)
	}
	d := r.data()
	out := map[string]interface{}{}
	for _, k := range []string{"access_token_expiry_mode", "jwt_expiration_minutes", "refresh_token_days",
		"require_email_verification", "require_phone_verification", "min_password_length", "password_policy",
		"allow_password_reset", "session_timeout_minutes", "rate_limit_attempts", "allowed_origins"} {
		out[k] = d[k]
	}
	return out
}

func putSettings(t *testing.T, e *env, tn *tenant, patch map[string]interface{}) resp {
	t.Helper()
	body := fullSettings(t, e, tn)
	if _, mode := patch["access_token_expiry_mode"]; mode {
		if _, minutes := patch["jwt_expiration_minutes"]; !minutes {
			delete(body, "jwt_expiration_minutes")
		}
	}
	for k, v := range patch {
		if v == nil {
			delete(body, k)
			continue
		}
		body[k] = v
	}
	return admin(t, e, tn, http.MethodPut, body)
}

func mustPut(t *testing.T, e *env, tn *tenant, patch map[string]interface{}) map[string]interface{} {
	t.Helper()
	r := putSettings(t, e, tn, patch)
	if r.Status != 200 {
		t.Fatalf("PUT settings %v: %d %s", patch, r.Status, r.Raw)
	}
	return r.data()
}

type tokens struct {
	Access    string
	Refresh   string
	ExpiresIn int
}

func login(t *testing.T, e *env, tn *tenant, u *user) tokens {
	t.Helper()
	r := call(t, e, http.MethodPost, "/v1/auth/login", map[string]string{"email": u.Email, "password": u.Password},
		map[string]string{"X-API-Key": tn.Key})
	if r.Status != 200 {
		t.Fatalf("login: %d %s", r.Status, r.Raw)
	}
	return tokensFrom(t, r)
}

func refresh(t *testing.T, e *env, tn *tenant, rt string) resp {
	t.Helper()
	return call(t, e, http.MethodPost, "/v1/auth/refresh", map[string]string{"refresh_token": rt}, map[string]string{"X-API-Key": tn.Key})
}

func tokensFrom(t *testing.T, r resp) tokens {
	t.Helper()
	d := r.data()
	at, _ := d["access_token"].(string)
	rt, _ := d["refresh_token"].(string)
	ei, _ := d["expires_in"].(float64)
	if at == "" || rt == "" {
		t.Fatalf("missing tokens in %s", r.Raw)
	}
	return tokens{Access: at, Refresh: rt, ExpiresIn: int(ei)}
}

func me(t *testing.T, e *env, tn *tenant, access string) resp {
	t.Helper()
	return call(t, e, http.MethodGet, "/v1/auth/me", nil, map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + access})
}

// dbQuery exercises a second, independent validator: the Database SDK's
// OptionalUserAuthMiddleware.
func dbQuery(t *testing.T, e *env, tn *tenant, access string) resp {
	t.Helper()
	return call(t, e, http.MethodPost, "/v1/database/query", map[string]interface{}{"collection": "notes"},
		map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + access})
}

func expectRejected(t *testing.T, r resp, reason, what string) {
	t.Helper()
	if r.Status != 401 || r.errCode() != "INVALID_ACCESS_TOKEN" || r.reason() != reason {
		t.Fatalf("%s: want 401 INVALID_ACCESS_TOKEN reason=%s, got %d code=%s reason=%s body=%s",
			what, reason, r.Status, r.errCode(), r.reason(), r.Raw)
	}
}

func unverifiedClaims(t *testing.T, tok string) *extSvc.EndUserClaims {
	t.Helper()
	c := &extSvc.EndUserClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(tok, c); err != nil {
		t.Fatalf("parse: %v", err)
	}
	return c
}

func signFor(t *testing.T, projectID uuid.UUID, c extSvc.EndUserClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(tokenkeys.ProjectAccessKey(testSecret, projectID.String()))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// ── 1. Settings read/write path ───────────────────────────────────────────────

func TestSettingsDefaultsAndFinitePersist(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	d := admin(t, e, tn, http.MethodGet, nil).data()
	if d["access_token_expiry_mode"] != "finite" || d["jwt_expiration_minutes"] != float64(60) {
		t.Fatalf("defaults: %v", d)
	}
	saved := mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "finite", "jwt_expiration_minutes": 120})
	if saved["access_token_expiry_mode"] != "finite" || saved["jwt_expiration_minutes"] != float64(120) {
		t.Fatalf("PUT response: %v", saved)
	}
	again := admin(t, e, tn, http.MethodGet, nil).data()
	if again["jwt_expiration_minutes"] != float64(120) || again["access_token_expiry_mode"] != "finite" {
		t.Fatalf("reload: %v", again)
	}
}

func TestIndependentEmailOTPPolicyPersistsAndIsOwnerScoped(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	path := "/api/v1/projects/" + tn.ProjectID.String() + "/auth/settings/otp"
	headers := map[string]string{"Authorization": "Bearer " + tn.AdminJWT}
	initial := call(t, e, http.MethodGet, path, nil, headers)
	if initial.Status != http.StatusOK {
		t.Fatalf("initial OTP policy: %d %s", initial.Status, initial.Raw)
	}
	policy := initial.data()
	email, ok := policy["email_policy"].(map[string]interface{})
	if !ok {
		t.Fatalf("new project missing independent email policy: %v", policy)
	}
	email["min_resend_interval_seconds"] = float64(47)
	email["max_per_day"] = float64(17)
	email["project_day_cap"] = float64(50)
	updated := call(t, e, http.MethodPut, path, policy, headers)
	if updated.Status != http.StatusOK {
		t.Fatalf("update email OTP policy: %d %s", updated.Status, updated.Raw)
	}
	reloaded := call(t, e, http.MethodGet, path, nil, headers)
	got, ok := reloaded.data()["email_policy"].(map[string]interface{})
	if reloaded.Status != http.StatusOK || !ok || got["min_resend_interval_seconds"] != float64(47) || got["max_per_day"] != float64(17) || got["project_day_cap"] != float64(50) {
		t.Fatalf("email OTP policy did not persist: %d %s", reloaded.Status, reloaded.Raw)
	}
	other := newTenant(t, e)
	denied := call(t, e, http.MethodGet, path, nil, map[string]string{"Authorization": "Bearer " + other.AdminJWT})
	if denied.Status == http.StatusOK {
		t.Fatalf("other project owner read OTP policy: %d %s", denied.Status, denied.Raw)
	}
	email["max_per_day"] = float64(0)
	invalid := call(t, e, http.MethodPut, path, policy, headers)
	if invalid.Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid independent email policy: %d %s", invalid.Status, invalid.Raw)
	}
}

// A normal client key can register/login but cannot administer the user
// directory. The extra scope is exact and can be revoked without rotating
// the key; APIKeyMiddleware reads persisted permissions on every request.
func TestUserAdministrationRequiresExplicitServerScope(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	headers := map[string]string{"x-api-key": tn.Key}
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/v1/users/"},
		{http.MethodGet, "/v1/users/" + uuid.NewString()},
		{http.MethodPatch, "/v1/users/" + uuid.NewString()},
		{http.MethodDelete, "/v1/users/" + uuid.NewString()},
		{http.MethodPost, "/v1/users/disable"},
		{http.MethodPost, "/v1/users/enable"},
	} {
		r := call(t, e, route.method, route.path, map[string]string{}, headers)
		if r.Status != http.StatusForbidden || r.errCode() != "INSUFFICIENT_PERMISSIONS" {
			t.Fatalf("%s %s with client key: %d %s", route.method, route.path, r.Status, r.Raw)
		}
	}
	mustExec(t, e, `UPDATE api_keys SET permissions='["read","write","delete","users:admin"]'::jsonb WHERE project_id=$1`, tn.ProjectID)
	r := call(t, e, http.MethodGet, "/v1/users/", nil, headers)
	if r.Status != http.StatusOK {
		t.Fatalf("explicit privileged scope: %d %s", r.Status, r.Raw)
	}
	mustExec(t, e, `UPDATE api_keys SET permissions='["read","write","delete"]'::jsonb WHERE project_id=$1`, tn.ProjectID)
	r = call(t, e, http.MethodGet, "/v1/users/", nil, headers)
	if r.Status != http.StatusForbidden {
		t.Fatalf("revoked privileged scope: %d %s", r.Status, r.Raw)
	}
}

func TestDisabledProviderRoutesRejectBeforeSideEffects(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	for _, provider := range []string{"email", "phone", "google", "facebook"} {
		mustExec(t, e, `INSERT INTO auth_provider_configs(project_id,provider,is_enabled,config) VALUES($1,$2,FALSE,'{}'::jsonb)`, tn.ProjectID, provider)
	}
	headers := map[string]string{"X-API-Key": tn.Key}
	for _, route := range []struct {
		method, path string
		body         map[string]string
	}{
		{http.MethodPost, "/v1/auth/register", map[string]string{"email": "new@example.test", "password": "Password-123"}},
		{http.MethodPost, "/v1/auth/email/register", map[string]string{"email": "new@example.test", "password": "Password-123"}},
		{http.MethodPost, "/v1/auth/login", map[string]string{"email": "new@example.test", "password": "Password-123"}},
		{http.MethodPost, "/v1/auth/email/login", map[string]string{"email": "new@example.test", "password": "Password-123"}},
		{http.MethodPost, "/v1/auth/email/send-otp", map[string]string{"email": "new@example.test", "purpose": "verify_email"}},
		{http.MethodPost, "/v1/auth/phone/send-otp", map[string]string{"phone": "+252615000001", "purpose": "phone_login"}},
		{http.MethodPost, "/v1/auth/phone/login", map[string]string{"phone": "+252615000001", "code": "123456"}},
		{http.MethodGet, "/v1/auth/google", nil},
		{http.MethodGet, "/v1/auth/google/callback", nil},
		{http.MethodGet, "/v1/auth/facebook", nil},
		{http.MethodGet, "/v1/auth/facebook/callback", nil},
	} {
		r := call(t, e, route.method, route.path, route.body, headers)
		if r.Status != http.StatusForbidden || r.errCode() != "AUTH_PROVIDER_DISABLED" {
			t.Fatalf("disabled provider %s %s: %d %s", route.method, route.path, r.Status, r.Raw)
		}
	}
	var users, challenges int
	if err := e.db.QueryRowContext(context.Background(), `SELECT count(*) FROM auth_users WHERE project_id=$1`, tn.ProjectID).Scan(&users); err != nil || users != 0 {
		t.Fatalf("disabled routes created users: %d %v", users, err)
	}
	if err := e.db.QueryRowContext(context.Background(), `SELECT count(*) FROM auth_otps WHERE project_id=$1`, tn.ProjectID).Scan(&challenges); err != nil || challenges != 0 {
		t.Fatalf("disabled routes created OTPs: %d %v", challenges, err)
	}
}

func TestProjectKeyNegativeMatrixPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	if r := call(t, e, http.MethodGet, "/v1/auth/me", nil, nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("missing key: %d %s", r.Status, r.Raw)
	}
	if r := call(t, e, http.MethodGet, "/v1/auth/me", nil, map[string]string{"X-API-Key": "invalid-key"}); r.Status != http.StatusUnauthorized {
		t.Fatalf("invalid key: %d %s", r.Status, r.Raw)
	}
	headers := map[string]string{"X-API-Key": tn.Key}
	mustExec(t, e, `UPDATE api_keys SET expires_at=NOW()-INTERVAL '1 second' WHERE project_id=$1`, tn.ProjectID)
	if r := call(t, e, http.MethodGet, "/v1/auth/me", nil, headers); r.Status != http.StatusUnauthorized {
		t.Fatalf("expired key: %d %s", r.Status, r.Raw)
	}
	mustExec(t, e, `UPDATE api_keys SET expires_at=NULL,is_active=FALSE WHERE project_id=$1`, tn.ProjectID)
	if r := call(t, e, http.MethodGet, "/v1/auth/me", nil, headers); r.Status != http.StatusUnauthorized {
		t.Fatalf("revoked key: %d %s", r.Status, r.Raw)
	}
	mustExec(t, e, `UPDATE api_keys SET is_active=TRUE,permissions='["read"]'::jsonb WHERE project_id=$1`, tn.ProjectID)
	if r := call(t, e, http.MethodPost, "/v1/auth/login", map[string]string{"email": "x@example.test", "password": "invalid"}, headers); r.Status != http.StatusForbidden {
		t.Fatalf("read-only key wrote: %d %s", r.Status, r.Raw)
	}
	mustExec(t, e, `UPDATE api_keys SET permissions='["read","write","delete"]'::jsonb WHERE project_id=$1`, tn.ProjectID)
	u := newUser(t, e, tn)
	tokens := login(t, e, tn, u)
	other := newTenant(t, e)
	if r := call(t, e, http.MethodGet, "/v1/auth/me", nil, map[string]string{"X-API-Key": other.Key, "Authorization": "Bearer " + tokens.Access}); r.Status != http.StatusUnauthorized {
		t.Fatalf("cross-project access: %d %s", r.Status, r.Raw)
	}
}

func TestPublicProfileCannotAssignRolePostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	tokens := login(t, e, tn, u)
	headers := map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + tokens.Access}
	r := call(t, e, http.MethodPatch, "/v1/auth/profile", map[string]interface{}{"metadata": map[string]string{"role": "admin"}}, headers)
	if r.Status != http.StatusUnprocessableEntity {
		t.Fatalf("public role metadata assignment: %d %s", r.Status, r.Raw)
	}
	rolePath := "/api/v1/projects/" + tn.ProjectID.String() + "/auth/users/" + u.ID.String() + "/role"
	r = call(t, e, http.MethodPatch, rolePath, map[string]string{"role": "admin"}, map[string]string{"Authorization": "Bearer " + tokens.Access})
	if r.Status == http.StatusOK {
		t.Fatalf("end-user token changed role: %d %s", r.Status, r.Raw)
	}
	var stored string
	if err := e.db.QueryRowContext(context.Background(), `SELECT role FROM auth_users WHERE id=$1`, u.ID).Scan(&stored); err != nil || stored != "user" {
		t.Fatalf("role changed despite denial: %q %v", stored, err)
	}
}

func TestSettingsUnlimitedPersistsAndLegacyModeWorks(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	mustPut(t, e, tn, map[string]interface{}{"jwt_expiration_minutes": 90})
	saved := mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "unlimited", "jwt_expiration_minutes": nil})
	if saved["access_token_expiry_mode"] != "unlimited" || saved["jwt_expiration_minutes"] != float64(0) {
		t.Fatalf("unlimited PUT: %v", saved)
	}
	// A save that omits mode and minutes (e.g. an older client) keeps both —
	// no silent revert to finite or to 60.
	body := fullSettings(t, e, tn)
	delete(body, "access_token_expiry_mode")
	delete(body, "jwt_expiration_minutes")
	body["rate_limit_attempts"] = 7
	if r := admin(t, e, tn, http.MethodPut, body); r.Status != 200 {
		t.Fatalf("partial PUT: %d %s", r.Status, r.Raw)
	}
	got := admin(t, e, tn, http.MethodGet, nil).data()
	if got["access_token_expiry_mode"] != "unlimited" || got["jwt_expiration_minutes"] != float64(0) || got["rate_limit_attempts"] != float64(7) {
		t.Fatalf("after partial PUT: %v", got)
	}
	back := mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "finite"})
	if back["access_token_expiry_mode"] != "finite" || back["jwt_expiration_minutes"] != float64(60) {
		t.Fatalf("back to finite: %v", back)
	}
}

func TestSettingsInvalidValuesRejected(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	mustPut(t, e, tn, map[string]interface{}{"jwt_expiration_minutes": 30})
	for _, patch := range []map[string]interface{}{
		{"jwt_expiration_minutes": 4},
		{"jwt_expiration_minutes": 43201},
		{"jwt_expiration_minutes": -1},
		{"refresh_token_days": -1}, {"refresh_token_days": 366},
		{"session_timeout_minutes": -1}, {"session_timeout_minutes": 4}, {"session_timeout_minutes": 100001},
		{"jwt_expiration_minutes": 1.5}, {"refresh_token_days": "0"},
		{"min_password_length": 0}, {"rate_limit_attempts": 0},
		{"access_token_expiry_mode": "forever"},
		{"access_token_expiry_mode": "unlimited", "jwt_expiration_minutes": 2},
	} {
		r := putSettings(t, e, tn, patch)
		if r.Status != 422 && r.Status != 400 {
			t.Fatalf("%v: want rejection, got %d %s", patch, r.Status, r.Raw)
		}
	}
	got := admin(t, e, tn, http.MethodGet, nil).data()
	if got["jwt_expiration_minutes"] != float64(30) || got["access_token_expiry_mode"] != "finite" {
		t.Fatalf("persisted value changed by rejected updates: %v", got)
	}
}

func TestSettingsAuthorizationAndProjectIsolation(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	// Admin B can neither read nor write project A's settings.
	if r := adminFor(t, e, b.AdminJWT, a.ProjectID, http.MethodGet, nil); r.Status == 200 {
		t.Fatalf("cross-tenant GET allowed: %s", r.Raw)
	}
	body := fullSettings(t, e, a)
	body["access_token_expiry_mode"] = "unlimited"
	if r := adminFor(t, e, b.AdminJWT, a.ProjectID, http.MethodPut, body); r.Status == 200 {
		t.Fatalf("cross-tenant PUT allowed: %s", r.Raw)
	}
	// No admin token at all.
	if r := call(t, e, http.MethodGet, "/api/v1/projects/"+a.ProjectID.String()+"/auth/settings/", nil, nil); r.Status != 401 {
		t.Fatalf("anonymous GET: %d", r.Status)
	}
	// A's change does not affect B's issued tokens.
	mustPut(t, e, a, map[string]interface{}{"jwt_expiration_minutes": 7})
	ub := newUser(t, e, b)
	tb := login(t, e, b, ub)
	if tb.ExpiresIn != 3600 {
		t.Fatalf("project B expires_in=%d, want its own 60 minutes", tb.ExpiresIn)
	}
	if got := admin(t, e, a, http.MethodGet, nil).data()["access_token_expiry_mode"]; got != "finite" {
		t.Fatalf("A mode changed by B's attempt: %v", got)
	}
	// A token of project A is not valid with project B's API key.
	ua := newUser(t, e, a)
	ta := login(t, e, a, ua)
	expectRejected(t, me(t, e, b, ta.Access), "invalid", "project A token on project B")
}

// ── 2. Issuance follows the persisted setting ─────────────────────────────────

func TestIssuedExpMatchesConfiguredMinutes(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	for _, minutes := range []int{7, 60, 1440} {
		mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "finite", "jwt_expiration_minutes": minutes})
		tk := login(t, e, tn, u)
		c := unverifiedClaims(t, tk.Access)
		if c.ExpiresAt == nil || c.IssuedAt == nil {
			t.Fatalf("%d min: token without exp/iat", minutes)
		}
		if got := c.ExpiresAt.Sub(c.IssuedAt.Time); got != time.Duration(minutes)*time.Minute {
			t.Fatalf("%d min: exp-iat=%v", minutes, got)
		}
		if tk.ExpiresIn != minutes*60 {
			t.Fatalf("%d min: expires_in=%d", minutes, tk.ExpiresIn)
		}
		if r := me(t, e, tn, tk.Access); r.Status != 200 {
			t.Fatalf("%d min: /me %d %s", minutes, r.Status, r.Raw)
		}
		// Refresh issues with the same configured lifetime.
		rr := refresh(t, e, tn, tk.Refresh)
		if rr.Status != 200 || tokensFrom(t, rr).ExpiresIn != minutes*60 {
			t.Fatalf("%d min: refresh %d %s", minutes, rr.Status, rr.Raw)
		}
	}
}

func TestPolicyChangeAppliesToNewTokensOnly(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	old := login(t, e, tn, u) // 60 minutes
	mustPut(t, e, tn, map[string]interface{}{"jwt_expiration_minutes": 5})
	if r := me(t, e, tn, old.Access); r.Status != 200 {
		t.Fatalf("already-issued token must keep its own exp: %d %s", r.Status, r.Raw)
	}
	if c := unverifiedClaims(t, old.Access); c.ExpiresAt.Sub(c.IssuedAt.Time) != time.Hour {
		t.Fatal("old token changed")
	}
	if n := login(t, e, tn, u); n.ExpiresIn != 300 {
		t.Fatalf("new token expires_in=%d want 300", n.ExpiresIn)
	}
}

// ── 3. Expiry, refresh and session independence ───────────────────────────────

func TestExpiredAccessTokenRejectedWhileRefreshStillValid(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	tk := login(t, e, tn, u)
	c := unverifiedClaims(t, tk.Access)
	c.IssuedAt = jwt.NewNumericDate(time.Now().Add(-2 * time.Hour))
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
	expired := signFor(t, tn.ProjectID, *c)
	expectRejected(t, me(t, e, tn, expired), "expired", "expired access token on /v1/auth/me")
	expectRejected(t, dbQuery(t, e, tn, expired), "expired", "expired access token on the Database SDK")

	rr := refresh(t, e, tn, tk.Refresh)
	if rr.Status != 200 {
		t.Fatalf("refresh with valid refresh token: %d %s", rr.Status, rr.Raw)
	}
	if r := me(t, e, tn, tokensFrom(t, rr).Access); r.Status != 200 {
		t.Fatalf("refreshed token: %d %s", r.Status, r.Raw)
	}
}

func TestBothExpired(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	tk := login(t, e, tn, u)
	mustExec(t, e, `UPDATE auth_sessions SET expires_at = NOW() - INTERVAL '1 minute' WHERE user_id = $1`, u.ID)
	if r := refresh(t, e, tn, tk.Refresh); r.Status != 401 {
		t.Fatalf("expired refresh token: want 401, got %d %s", r.Status, r.Raw)
	}
}

func TestRefreshLifetimeFollowsSettingAndSessionTimeoutIsIndependent(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	mustPut(t, e, tn, map[string]interface{}{"refresh_token_days": 3, "jwt_expiration_minutes": 15, "session_timeout_minutes": 5})
	tk := login(t, e, tn, u)
	var exp time.Time
	if err := e.db.QueryRowContext(context.Background(),
		`SELECT expires_at FROM auth_sessions WHERE user_id=$1`, u.ID).Scan(&exp); err != nil {
		t.Fatal(err)
	}
	if d := time.Until(exp); d < 71*time.Hour || d > 73*time.Hour {
		t.Fatalf("session lifetime %v, want ~3 days", d)
	}
	// session_timeout_minutes (5) changes neither the access-token expiry (15)
	// nor the absolute session lifetime (3 days); idle expiry is separate.
	if tk.ExpiresIn != 15*60 {
		t.Fatalf("expires_in=%d", tk.ExpiresIn)
	}
}

func TestLogoutRevokesRefreshAndNewFiniteAccessToken(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	tk := login(t, e, tn, u)
	if r := call(t, e, http.MethodPost, "/v1/auth/logout", map[string]string{"refresh_token": tk.Refresh},
		map[string]string{"X-API-Key": tn.Key}); r.Status != 200 {
		t.Fatalf("logout: %d %s", r.Status, r.Raw)
	}
	if r := refresh(t, e, tn, tk.Refresh); r.Status != 401 {
		t.Fatalf("refresh after logout: want 401, got %d", r.Status)
	}
	// Newly issued finite access tokens bind to their session for idle expiry and revocation.
	if r := me(t, e, tn, tk.Access); r.Status != 401 {
		t.Fatalf("finite access token after logout: %d", r.Status)
	}
}

// ── 4. Unlimited mode ─────────────────────────────────────────────────────────

func TestUnlimitedTokenLifecycle(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "unlimited", "refresh_token_days": 30})

	tk := login(t, e, tn, u)
	c := unverifiedClaims(t, tk.Access)
	if c.ExpiresAt != nil || c.AccessMode != extSvc.AccessModeUnlimited || c.SessionID == "" {
		t.Fatalf("unlimited token shape: %+v", c)
	}
	if tk.ExpiresIn < 30*86400-120 || tk.ExpiresIn > 30*86400 {
		t.Fatalf("unlimited expires_in=%d, want the session lifetime (~30 days)", tk.ExpiresIn)
	}
	if r := me(t, e, tn, tk.Access); r.Status != 200 {
		t.Fatalf("/me: %d %s", r.Status, r.Raw)
	}
	if r := dbQuery(t, e, tn, tk.Access); r.Status == 401 {
		t.Fatalf("Database SDK rejected a live unlimited token: %s", r.Raw)
	}
	// The same validator Media and Realtime use.
	if _, err := extSvc.NewJWTService(testSecret, tn.ProjectID).ValidateAccessToken(tk.Access); err != nil {
		t.Fatalf("JWTService: %v", err)
	}

	// Refresh rotation: the old session (and its unlimited token) ends.
	rr := refresh(t, e, tn, tk.Refresh)
	if rr.Status != 200 {
		t.Fatalf("refresh: %d %s", rr.Status, rr.Raw)
	}
	next := tokensFrom(t, rr)
	expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "unlimited token after rotation")
	if r := me(t, e, tn, next.Access); r.Status != 200 {
		t.Fatalf("rotated unlimited token: %d", r.Status)
	}

	// Logout ends it.
	call(t, e, http.MethodPost, "/v1/auth/logout", map[string]string{"refresh_token": next.Refresh}, map[string]string{"X-API-Key": tn.Key})
	expectRejected(t, me(t, e, tn, next.Access), "session_ended", "unlimited token after logout")
	expectRejected(t, dbQuery(t, e, tn, next.Access), "session_ended", "Database SDK after logout")
	if _, err := extSvc.NewJWTService(testSecret, tn.ProjectID).ValidateAccessToken(next.Access); err == nil {
		t.Fatal("JWTService accepted a logged-out unlimited token")
	}
}

func TestUnlimitedTokenEndsOnAdminRevokeDisableExpiryAndPolicyChange(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "unlimited"})
	adminH := map[string]string{"Authorization": "Bearer " + tn.AdminJWT}

	// Admin revokes the session.
	tk := login(t, e, tn, u)
	sid := unverifiedClaims(t, tk.Access).SessionID
	r := call(t, e, http.MethodDelete, "/api/v1/projects/"+tn.ProjectID.String()+"/auth/users/"+u.ID.String()+"/sessions/"+sid, nil, adminH)
	if r.Status >= 300 {
		t.Fatalf("admin revoke: %d %s", r.Status, r.Raw)
	}
	expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "after admin revoke")

	// Admin disables the user.
	tk = login(t, e, tn, u)
	if r := call(t, e, http.MethodPost, "/api/v1/projects/"+tn.ProjectID.String()+"/auth/users/"+u.ID.String()+"/disable", nil, adminH); r.Status >= 300 {
		t.Fatalf("disable: %d %s", r.Status, r.Raw)
	}
	expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "after user disabled")
	mustExec(t, e, `UPDATE auth_users SET disabled = FALSE WHERE id = $1`, u.ID)

	// The session reaches its own lifetime.
	tk = login(t, e, tn, u)
	mustExec(t, e, `UPDATE auth_sessions SET expires_at = NOW() - INTERVAL '1 second' WHERE id = $1`, unverifiedClaims(t, tk.Access).SessionID)
	expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "after session lifetime")

	// The project switches back to finite: unlimited tokens stop working, the
	// refresh token still works and yields a finite token.
	tk = login(t, e, tn, u)
	mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "finite", "jwt_expiration_minutes": 10})
	expectRejected(t, me(t, e, tn, tk.Access), "policy_changed", "after switching to finite")
	rr := refresh(t, e, tn, tk.Refresh)
	if rr.Status != 200 {
		t.Fatalf("refresh after policy change: %d %s", rr.Status, rr.Raw)
	}
	fin := tokensFrom(t, rr)
	if c := unverifiedClaims(t, fin.Access); c.ExpiresAt == nil || fin.ExpiresIn != 600 {
		t.Fatalf("expected finite 10-minute token, got %+v expires_in=%d", c, fin.ExpiresIn)
	}
}

func TestForgedUnlimitedTokensRejected(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	mustPut(t, e, tn, map[string]interface{}{"access_token_expiry_mode": "unlimited"})
	tk := login(t, e, tn, u)
	c := unverifiedClaims(t, tk.Access)

	// Wrong signing key, with a real live sid.
	forged, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, *c).SignedString([]byte("attacker-key"))
	expectRejected(t, me(t, e, tn, forged), "invalid", "forged signature")

	// Correct key but a random (non-existent) session id.
	c2 := *c
	c2.SessionID = uuid.NewString()
	expectRejected(t, me(t, e, tn, signFor(t, tn.ProjectID, c2)), "session_ended", "unknown sid")

	// Another user's live session id.
	other := newUser(t, e, tn)
	otk := login(t, e, tn, other)
	c3 := *c
	c3.SessionID = unverifiedClaims(t, otk.Access).SessionID
	expectRejected(t, me(t, e, tn, signFor(t, tn.ProjectID, c3)), "session_ended", "sid of another user")

	// No exp and no unlimited marker.
	c4 := *c
	c4.AccessMode = ""
	expectRejected(t, me(t, e, tn, signFor(t, tn.ProjectID, c4)), "invalid", "token without exp or marker")
}

// All tests use disposable tenant rows, real HTTP routes, and real PostgreSQL.
func TestZeroDurationsPersistIssueRefreshAndRevoke(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	mustPut(t, e, tn, map[string]interface{}{"jwt_expiration_minutes": 0, "refresh_token_days": 0, "session_timeout_minutes": 0})
	got := admin(t, e, tn, http.MethodGet, nil).data()
	for _, field := range []string{"jwt_expiration_minutes", "refresh_token_days", "session_timeout_minutes"} {
		if got[field] != float64(0) {
			t.Fatalf("%s did not persist zero", field)
		}
	}
	tk := login(t, e, tn, u)
	c := unverifiedClaims(t, tk.Access)
	if c.ExpiresAt != nil || tk.ExpiresIn != 0 {
		t.Fatal("zero access lifetime imposed an expiry")
	}
	var expiry *time.Time
	var idle int
	if err := e.db.QueryRowContext(context.Background(), `SELECT expires_at,idle_timeout_minutes FROM auth_sessions WHERE id=$1`, c.SessionID).Scan(&expiry, &idle); err != nil {
		t.Fatal(err)
	}
	if expiry != nil || idle != 0 {
		t.Fatal("zero session durations imposed an expiry")
	}
	mustExec(t, e, `UPDATE auth_sessions SET last_seen_at=NOW()-INTERVAL '10 years' WHERE id=$1`, c.SessionID)
	if r := me(t, e, tn, tk.Access); r.Status != 200 {
		t.Fatalf("unlimited access after inactivity: %d", r.Status)
	}
	nextResponse := refresh(t, e, tn, tk.Refresh)
	if nextResponse.Status != 200 {
		t.Fatalf("unlimited refresh: %d", nextResponse.Status)
	}
	next := tokensFrom(t, nextResponse)
	if next.ExpiresIn != 0 || unverifiedClaims(t, next.Access).ExpiresAt != nil {
		t.Fatal("refresh imposed expiry")
	}
	expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "rotated zero-duration token")
	call(t, e, http.MethodPost, "/v1/auth/logout", map[string]string{"refresh_token": next.Refresh}, map[string]string{"X-API-Key": tn.Key})
	expectRejected(t, me(t, e, tn, next.Access), "session_ended", "logged-out zero-duration token")
	if r := refresh(t, e, tn, next.Refresh); r.Status != 401 {
		t.Fatal("logged-out refresh accepted")
	}
}

func TestIdleExpirySnapshotAndActivityForFiniteAndUnlimited(t *testing.T) {
	for _, minutes := range []int{0, 15} {
		t.Run(fmt.Sprint(minutes), func(t *testing.T) {
			e := getEnv(t)
			tn := newTenant(t, e)
			u := newUser(t, e, tn)
			mustPut(t, e, tn, map[string]interface{}{"jwt_expiration_minutes": minutes, "refresh_token_days": 0, "session_timeout_minutes": 5})
			tk := login(t, e, tn, u)
			sid := unverifiedClaims(t, tk.Access).SessionID
			if sid == "" {
				t.Fatal("new token missing session binding")
			}
			// A later setting does not alter this session's captured idle policy.
			mustPut(t, e, tn, map[string]interface{}{"session_timeout_minutes": 0})
			mustExec(t, e, `UPDATE auth_sessions SET last_seen_at=NOW()-INTERVAL '4 minutes' WHERE id=$1`, sid)
			if r := me(t, e, tn, tk.Access); r.Status != 200 {
				t.Fatalf("active session rejected: %d", r.Status)
			}
			var last time.Time
			if err := e.db.QueryRowContext(context.Background(), `SELECT last_seen_at FROM auth_sessions WHERE id=$1`, sid).Scan(&last); err != nil {
				t.Fatal(err)
			}
			if time.Since(last) > time.Minute {
				t.Fatal("successful request did not renew activity")
			}
			mustExec(t, e, `UPDATE auth_sessions SET last_seen_at=NOW()-INTERVAL '6 minutes' WHERE id=$1`, sid)
			expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "idle session")
			if r := refresh(t, e, tn, tk.Refresh); r.Status != 401 {
				t.Fatal("idle refresh accepted")
			}
			newTK := login(t, e, tn, u)
			mustExec(t, e, `UPDATE auth_sessions SET last_seen_at=NOW()-INTERVAL '10 years' WHERE id=$1`, unverifiedClaims(t, newTK.Access).SessionID)
			if r := me(t, e, tn, newTK.Access); r.Status != 200 {
				t.Fatalf("new zero-idle session rejected: %d", r.Status)
			}
		})
	}
}

func TestFiniteTokenWithZeroSessionDurationsIsRevocableAndLegacyPreserved(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	mustPut(t, e, tn, map[string]interface{}{"jwt_expiration_minutes": 15, "refresh_token_days": 0, "session_timeout_minutes": 0})
	tk := login(t, e, tn, u)
	mustExec(t, e, `UPDATE auth_sessions SET last_seen_at=NOW()-INTERVAL '10 years' WHERE id=$1`, unverifiedClaims(t, tk.Access).SessionID)
	if r := me(t, e, tn, tk.Access); r.Status != 200 {
		t.Fatal("finite token with unlimited session was rejected")
	}
	legacy, _, err := extSvc.NewJWTService(testSecret, tn.ProjectID).IssueAccessToken(&authModel.AuthUser{ID: u.ID, ProjectID: tn.ProjectID})
	if err != nil {
		t.Fatal(err)
	}
	call(t, e, http.MethodPost, "/v1/auth/logout", map[string]string{"refresh_token": tk.Refresh}, map[string]string{"X-API-Key": tn.Key})
	expectRejected(t, me(t, e, tn, tk.Access), "session_ended", "finite token with unlimited session after logout")
	if r := refresh(t, e, tn, tk.Refresh); r.Status != 401 {
		t.Fatal("refresh accepted after logout")
	}
	if r := me(t, e, tn, legacy); r.Status != 200 {
		t.Fatal("already-issued stateless token was retroactively changed")
	}
}
