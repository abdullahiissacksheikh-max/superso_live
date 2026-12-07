package tests

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extHandler "superso.io/core/internal/modules/extauth/handler"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/crypto"
	"superso.io/core/pkg/policy"
)

func TestOAuthStartIsLimitedPerClientIPPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	enc, err := crypto.Encrypt(crypto.DeriveKey(testSecret), "fake-secret")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, e, `INSERT INTO auth_integrations (project_id,provider,type,enabled,status,credentials)
		VALUES ($1,'google','oauth',TRUE,'active',jsonb_build_object('client_id','fake-client','client_secret_enc',$2::text))`, tn.ProjectID, enc)
	mustExec(t, e, `INSERT INTO auth_provider_configs (project_id,provider,is_enabled,config) VALUES ($1,'google',TRUE,'{"redirect_urls":["com.example.app://callback"]}'::jsonb)`, tn.ProjectID)
	sessionRepo := extRepo.NewSessionRepository(e.db)
	tracking := extSvc.NewTrackingService(authRepo.NewDeviceRepository(e.db), authRepo.NewActivityRepository(e.db))
	engine := policy.New(authRepo.NewOTPPolicyRepository(e.db), authRepo.NewSecurityPolicyRepository(e.db),
		authRepo.NewNotificationPolicyRepository(e.db), sessionRepo, extRepo.NewOTPRepository(e.db))
	h := extHandler.NewOAuthHandler(extHandler.OAuthDeps{
		DB: e.db, Providers: authRepo.NewProviderRepository(e.db), Integrations: authRepo.NewIntegrationRepository(e.db),
		Sessions: extSvc.NewSessionService(sessionRepo, authRepo.NewSettingsRepository(e.db), testSecret, tracking, engine),
		Tracking: tracking, MasterSecret: testSecret, CallbackBase: "http://localhost:8080",
	})
	// The test stands in for a trusted proxy that sets X-Real-IP.
	app := fiber.New(fiber.Config{ProxyHeader: "X-Real-IP"})
	app.Post("/v1/auth/google/start", extMiddleware.APIKeyMiddleware(apiKeyRepo.NewAPIKeyRepository(e.db), "write"), h.Start("google"))
	sum := sha256.Sum256([]byte(strings.Repeat("v", 50)))
	body, _ := json.Marshal(map[string]string{"redirect_uri": "com.example.app://callback", "code_challenge": base64.RawURLEncoding.EncodeToString(sum[:])})
	start := func(ip string) (int, string, string) {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/google/start", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", tn.Key)
		req.Header.Set("X-Real-IP", ip)
		res, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		var out struct {
			Error struct{ Code string } `json:"error"`
		}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out.Error.Code, res.Header.Get("Retry-After")
	}
	for i := 0; i < 10; i++ {
		if s, code, _ := start("203.0.113.7"); s != 200 {
			t.Fatalf("start %d: %d %s", i, s, code)
		}
	}
	if s, code, retry := start("203.0.113.7"); s != 429 || code != "RATE_LIMITED" || retry == "" {
		t.Fatalf("11th start from one address: %d %s retry=%q", s, code, retry)
	}
	if s, _, _ := start("203.0.113.8"); s != 200 {
		t.Fatalf("other address refused: %d", s)
	}
}

func TestContactChangePasswordRecheckIsThrottledPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	s := login(t, e, tn, u)
	change := func(password string) resp {
		return call(t, e, http.MethodPost, "/v1/auth/phone/change", map[string]string{"new_phone": "+252616666666", "password": password},
			map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + s.Access})
	}
	for i := 0; i < 5; i++ {
		if r := change("wrong"); r.Status != 401 {
			t.Fatalf("attempt %d: %d %s", i, r.Status, r.Raw)
		}
	}
	r := change(u.Password)
	if r.Status != 429 || r.Body["error"] != "LOGIN_RATE_LIMIT" || r.Body["retry_after"] == nil {
		t.Fatalf("throttled re-check: %d %s", r.Status, r.Raw)
	}
	// Temporary: after the window the owner's correct password works again.
	mustExec(t, e, `UPDATE auth_login_throttle SET window_started_at=NOW()-INTERVAL '16 minutes' WHERE project_id=$1`, tn.ProjectID)
	if r := change(u.Password); r.Status == 401 || r.Status == 429 || r.Status == 403 {
		t.Fatalf("after window: %d %s", r.Status, r.Raw)
	}
}

func TestProviderCallbackURLIsNullWithoutServerOAuthPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	base := "/api/v1/projects/" + tn.ProjectID.String() + "/auth/providers"
	headers := map[string]string{"Authorization": "Bearer " + tn.AdminJWT}
	for _, path := range []string{base + "/google", base + "/facebook"} {
		r := call(t, e, http.MethodGet, path, nil, headers)
		if r.Status != 200 || !strings.Contains(r.Raw, `"callback_url":null`) {
			t.Fatalf("%s: %d %s", path, r.Status, r.Raw)
		}
	}
	if r := call(t, e, http.MethodGet, base, nil, headers); r.Status != 200 || strings.Count(r.Raw, `"callback_url":null`) != 2 {
		t.Fatalf("list: %d %s", r.Status, r.Raw)
	}
}
