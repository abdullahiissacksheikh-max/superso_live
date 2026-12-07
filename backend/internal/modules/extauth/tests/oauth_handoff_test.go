package tests

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// The whole handoff against a local fake provider; no real provider is called.
func TestOAuthHandoffPostgres(t *testing.T) {
	for _, providerName := range []string{"google", "facebook"} {
		t.Run(providerName, func(t *testing.T) {
			e := getEnv(t)
			tn := newTenant(t, e)

			var sentVerifier string
			fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/token":
					_ = r.ParseForm()
					sentVerifier = r.PostForm.Get("code_verifier")
					if r.PostForm.Get("code") != "good" || r.PostForm.Get("client_secret") != "fake-secret" {
						w.WriteHeader(400)
						return
					}
					_, _ = w.Write([]byte(`{"access_token":"provider-token"}`))
				case "/userinfo":
					_, _ = w.Write([]byte(`{"sub":"subject-1","id":"subject-1","email":"oauth-` + tn.ProjectID.String()[:8] + `@example.test","email_verified":true,"name":"OAuth User"}`))
				}
			}))
			defer fake.Close()

			enc, err := crypto.Encrypt(crypto.DeriveKey(testSecret), "fake-secret")
			if err != nil {
				t.Fatal(err)
			}
			credsMap := map[string]string{"client_id": "fake-client", "client_secret_enc": enc}
			if providerName == "facebook" {
				credsMap = map[string]string{"app_id": "fake-client", "app_secret_enc": enc}
			}
			creds, _ := json.Marshal(credsMap)
			mustExec(t, e, `INSERT INTO auth_integrations (project_id,provider,type,enabled,status,credentials) VALUES ($1,$3,'oauth',TRUE,'active',$2::jsonb)`, tn.ProjectID, string(creds), providerName)
			const appURL = "com.example.app://callback"
			mustExec(t, e, `INSERT INTO auth_provider_configs (project_id,provider,is_enabled,config) VALUES ($1,$2,TRUE,'{"redirect_urls":["com.example.app://callback"]}'::jsonb)`, tn.ProjectID, providerName)

			sessionRepo := extRepo.NewSessionRepository(e.db)
			tracking := extSvc.NewTrackingService(authRepo.NewDeviceRepository(e.db), authRepo.NewActivityRepository(e.db))
			engine := policy.New(authRepo.NewOTPPolicyRepository(e.db), authRepo.NewSecurityPolicyRepository(e.db),
				authRepo.NewNotificationPolicyRepository(e.db), sessionRepo, extRepo.NewOTPRepository(e.db))
			sessions := extSvc.NewSessionService(sessionRepo, authRepo.NewSettingsRepository(e.db), testSecret, tracking, engine)
			h := extHandler.NewOAuthHandler(extHandler.OAuthDeps{
				DB: e.db, Providers: authRepo.NewProviderRepository(e.db), Integrations: authRepo.NewIntegrationRepository(e.db),
				Sessions: sessions, Tracking: tracking, MasterSecret: testSecret, CallbackBase: "http://localhost:8080",
				Endpoints:  map[string]extHandler.OAuthEndpoints{providerName: {Authorize: fake.URL + "/authorize", Token: fake.URL + "/token", UserInfo: fake.URL + "/userinfo"}},
				HTTPClient: fake.Client(),
			})
			app := fiber.New()
			key := extMiddleware.APIKeyMiddleware(apiKeyRepo.NewAPIKeyRepository(e.db), "write")
			app.Post("/v1/auth/"+providerName+"/start", key, h.Start(providerName))
			app.Post("/v1/auth/"+providerName+"/complete", key, h.Complete(providerName))
			app.Get("/v1/auth/"+providerName+"", h.Redirect(providerName))
			app.Get("/v1/auth/"+providerName+"/callback", h.Callback(providerName))

			send := func(method, path string, body any) (int, map[string]any, string) {
				var reader io.Reader
				if body != nil {
					b, _ := json.Marshal(body)
					reader = strings.NewReader(string(b))
				}
				req := httptest.NewRequest(method, path, reader)
				req.Header.Set("Content-Type", "application/json")
				if method == http.MethodPost {
					req.Header.Set("X-API-Key", tn.Key)
				}
				resp, err := app.Test(req, -1)
				if err != nil {
					t.Fatal(err)
				}
				var out map[string]any
				_ = json.NewDecoder(resp.Body).Decode(&out)
				return resp.StatusCode, out, resp.Header.Get("Location")
			}
			verifier := strings.Repeat("v", 50)
			sum := sha256.Sum256([]byte(verifier))
			challenge := base64.RawURLEncoding.EncodeToString(sum[:])

			if s, _, _ := send("POST", "/v1/auth/"+providerName+"/start", map[string]string{"redirect_uri": "https://attacker.example/cb", "code_challenge": challenge}); s != 400 {
				t.Fatalf("unlisted return URL: %d", s)
			}
			// run starts a flow and walks the browser to the app's return URL.
			run := func(code string) (url.Values, string) {
				s, body, _ := send("POST", "/v1/auth/"+providerName+"/start", map[string]string{"redirect_uri": appURL, "code_challenge": challenge})
				if s != 200 {
					t.Fatalf("start: %d %v", s, body)
				}
				start, _ := url.Parse(body["data"].(map[string]any)["authorization_url"].(string))
				state := start.Query().Get("state")
				s, _, location := send("GET", start.RequestURI(), nil)
				provider, _ := url.Parse(location)
				if s != 302 || provider.Query().Get("state") != state || (providerName == "google" && provider.Query().Get("code_challenge") == "") {
					t.Fatalf("redirect: %d %s", s, location)
				}
				callback := "/v1/auth/" + providerName + "/callback?state=" + url.QueryEscape(state) + "&code=" + code
				s, _, location = send("GET", callback, nil)
				back, _ := url.Parse(location)
				if s != 302 || !strings.HasPrefix(location, appURL+"?") {
					t.Fatalf("callback: %d %s", s, location)
				}
				return back.Query(), callback
			}

			query, callback := run("good")
			if (providerName == "google" && sentVerifier == "") || query.Get("code") == "" {
				t.Fatalf("no code returned: %v", query)
			}
			if s, _, _ := send("GET", callback, nil); s != 400 {
				t.Fatalf("state replay accepted: %d", s)
			}
			// A wrong verifier (someone holding only the code) fails and burns it.
			if s, _, _ := send("POST", "/v1/auth/"+providerName+"/complete", map[string]string{"code": query.Get("code"), "code_verifier": strings.Repeat("x", 50)}); s != 400 {
				t.Fatalf("wrong verifier: %d", s)
			}
			if s, _, _ := send("POST", "/v1/auth/"+providerName+"/complete", map[string]string{"code": query.Get("code"), "code_verifier": verifier}); s != 400 {
				t.Fatalf("burned code accepted: %d", s)
			}
			query, _ = run("good")
			s, body, _ := send("POST", "/v1/auth/"+providerName+"/complete", map[string]string{"code": query.Get("code"), "code_verifier": verifier})
			if s != 200 || body["data"].(map[string]any)["access_token"] == "" {
				t.Fatalf("complete: %d %v", s, body)
			}
			if s, _, _ := send("POST", "/v1/auth/"+providerName+"/complete", map[string]string{"code": query.Get("code"), "code_verifier": verifier}); s != 400 {
				t.Fatalf("code reuse accepted: %d", s)
			}
			if failed, _ := run("bad"); failed.Get("error") != "provider_error" {
				t.Fatalf("provider failure: %v", failed)
			}
			// Disable during an in-flight browser flow. Callback must re-read
			// policy instead of issuing a code from stale start-time state.
			s, started, _ := send("POST", "/v1/auth/"+providerName+"/start", map[string]string{"redirect_uri": appURL, "code_challenge": challenge})
			if s != 200 {
				t.Fatalf("start before disable: %d %v", s, started)
			}
			startURL, _ := url.Parse(started["data"].(map[string]any)["authorization_url"].(string))
			mustExec(t, e, `UPDATE auth_provider_configs SET is_enabled=FALSE WHERE project_id=$1`, tn.ProjectID)
			if status, _, _ := send("GET", "/v1/auth/"+providerName+"/callback?state="+url.QueryEscape(startURL.Query().Get("state"))+"&code=good", nil); status != 403 {
				t.Fatalf("disabled in-flight callback accepted: %d", status)
			}
			mustExec(t, e, `UPDATE auth_provider_configs SET is_enabled=TRUE WHERE project_id=$1`, tn.ProjectID)
			// Registration closed: a new identity is refused, the existing one is not.
			mustExec(t, e, `UPDATE auth_provider_configs SET config=config||'{"allow_registration":false}'::jsonb WHERE project_id=$1`, tn.ProjectID)
			if again, _ := run("good"); again.Get("code") == "" {
				t.Fatalf("existing identity blocked: %v", again)
			}
			mustExec(t, e, `DELETE FROM auth_users WHERE project_id=$1 AND provider=$2`, tn.ProjectID, providerName)
			if closed, _ := run("good"); closed.Get("error") != "registration_disabled" {
				t.Fatalf("registration policy ignored: %v", closed)
			}
		})
	}
}
