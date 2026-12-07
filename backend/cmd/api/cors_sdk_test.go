package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apiKeyModel "superso.io/core/internal/modules/apikey/model"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

// memKeys is an in-memory APIKeyRepository: FindByKeyHash reads the current
// state on every call, like the real repository (no caching), so edits to a
// key take effect on the next request.
type memKeys struct {
	apiKeyRepo.APIKeyRepository
	mu   sync.Mutex
	keys map[string]*apiKeyModel.APIKey
}

func (m *memKeys) FindByKeyHash(_ context.Context, h string) (*apiKeyModel.APIKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[h]
	if !ok || !k.IsActive { // the real query filters is_active
		return nil, errors.New("not found")
	}
	cp := *k
	return &cp, nil
}
func (m *memKeys) UpdateLastUsed(context.Context, uuid.UUID) error { return nil }

func (m *memKeys) put(raw string, k apiKeyModel.APIKey) {
	sum := sha256.Sum256([]byte(raw))
	m.mu.Lock()
	defer m.mu.Unlock()
	if k.ID == uuid.Nil {
		k.ID = uuid.New()
	}
	if k.ProjectID == uuid.Nil {
		k.ProjectID = uuid.New()
	}
	k.IsActive, k.ProjectActive = true, true
	m.keys[hex.EncodeToString(sum[:])] = &k
}

func (m *memKeys) edit(raw string, f func(*apiKeyModel.APIKey)) {
	sum := sha256.Sum256([]byte(raw))
	m.mu.Lock()
	defer m.mu.Unlock()
	f(m.keys[hex.EncodeToString(sum[:])])
}

// sdkApp mounts the production CORS middleware and the real API key
// middleware on representative SDK and dashboard routes.
func sdkApp(repo *memKeys) *fiber.App {
	app := fiber.New()
	app.Use(corsMiddleware())
	ok := func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"project": extMiddleware.GetProjectID(c).String()})
	}
	app.Get("/v1/database/items", extMiddleware.APIKeyMiddleware(repo, "read"), ok)
	app.Post("/v1/database/items", extMiddleware.APIKeyMiddleware(repo, "write"), ok)
	app.Delete("/v1/database/items/1", extMiddleware.APIKeyMiddleware(repo, "delete"), ok)
	app.Post("/v1/auth/phone/send-otp", extMiddleware.APIKeyMiddleware(repo, "write"), ok)
	app.Delete("/v1/users/1", extMiddleware.APIKeyMiddleware(repo, "delete"), extMiddleware.PrivilegedUserKey(), ok)
	app.Get("/api/v1/projects", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	return app
}

type call struct {
	method, path, origin, key, ip string
}

func do(t *testing.T, app *fiber.App, c call) (int, map[string]string) {
	t.Helper()
	req := httptest.NewRequest(c.method, c.path, nil)
	if c.origin != "" {
		req.Header.Set("Origin", c.origin)
	}
	if c.key != "" {
		req.Header.Set("x-api-key", c.key)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	h := map[string]string{}
	for _, n := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Credentials", "Access-Control-Allow-Headers", "Vary"} {
		h[n] = res.Header.Get(n)
	}
	return res.StatusCode, h
}

func preflightTo(t *testing.T, app *fiber.App, path, origin, method string) (int, map[string]string) {
	t.Helper()
	req := httptest.NewRequest("OPTIONS", path, nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", method)
	req.Header.Set("Access-Control-Request-Headers", "content-type,x-api-key,authorization")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, map[string]string{
		"Access-Control-Allow-Origin":      res.Header.Get("Access-Control-Allow-Origin"),
		"Access-Control-Allow-Credentials": res.Header.Get("Access-Control-Allow-Credentials"),
		"Access-Control-Allow-Headers":     res.Header.Get("Access-Control-Allow-Headers"),
		"Vary":                             res.Header.Get("Vary"),
	}
}

// The incident: preflight for POST /v1/auth/phone/send-otp from an origin
// that is not on the dashboard list (http://127.0.0.1:5173) had no
// Access-Control-Allow-Origin. Any well-formed origin must now negotiate,
// without credentials and without an API key.
func TestSDKPreflightAcceptsAnyValidOriginWithoutCredentials(t *testing.T) {
	app := sdkApp(&memKeys{keys: map[string]*apiKeyModel.APIKey{}})
	for _, origin := range []string{"http://127.0.0.1:5173", "http://localhost:5173", "http://localhost:8081", "https://miftax.com", "https://customer.example.org", "https://superso.live"} {
		status, h := preflightTo(t, app, "/v1/auth/phone/send-otp", origin, "POST")
		if status != fiber.StatusNoContent || h["Access-Control-Allow-Origin"] != origin {
			t.Errorf("%s: status %d allow-origin %q", origin, status, h["Access-Control-Allow-Origin"])
		}
		if h["Access-Control-Allow-Credentials"] != "" {
			t.Errorf("%s: SDK preflight must not allow credentials", origin)
		}
		if !allowed(h["Access-Control-Allow-Headers"], "x-api-key") {
			t.Errorf("%s: x-api-key not allowed", origin)
		}
	}
}

func TestSDKPreflightRefusesMalformedOrigins(t *testing.T) {
	app := sdkApp(&memKeys{keys: map[string]*apiKeyModel.APIKey{}})
	for _, origin := range []string{"null", "file://", "ftp://example.com", "https://example.com/path", "https://user@example.com", "javascript:alert(1)", "https://"} {
		_, h := preflightTo(t, app, "/v1/auth/phone/send-otp", origin, "POST")
		if h["Access-Control-Allow-Origin"] != "" {
			t.Errorf("%q must not be allowed, got %q", origin, h["Access-Control-Allow-Origin"])
		}
	}
}

// Dashboard (cookie) routes keep the fixed credentialed allowlist.
func TestDashboardCORSStaysRestricted(t *testing.T) {
	app := sdkApp(&memKeys{keys: map[string]*apiKeyModel.APIKey{}})
	_, h := preflightTo(t, app, "/api/v1/projects", "https://attacker.example", "GET")
	if h["Access-Control-Allow-Origin"] != "" || h["Access-Control-Allow-Credentials"] != "" {
		t.Fatalf("unauthorized origin got dashboard CORS: %+v", h)
	}
	_, h = preflightTo(t, app, "/api/v1/projects", "http://127.0.0.1:5173", "GET")
	if h["Access-Control-Allow-Origin"] != "" {
		t.Fatalf("127.0.0.1 is not a dashboard origin: %+v", h)
	}
	_, h = preflightTo(t, app, "/api/v1/projects", "https://superso.live", "GET")
	if h["Access-Control-Allow-Origin"] != "https://superso.live" || h["Access-Control-Allow-Credentials"] != "true" {
		t.Fatalf("dashboard origin lost credentialed CORS: %+v", h)
	}
	// Path variants outside the exact /v1 prefix fall back to the restrictive
	// dashboard policy (fail closed): no reflection of arbitrary origins.
	for _, p := range []string{"/V1/database/items", "//v1/database/items", "/api/v1/v1/x"} {
		if _, h := preflightTo(t, app, p, "https://attacker.example", "GET"); h["Access-Control-Allow-Origin"] != "" {
			t.Errorf("%s: arbitrary origin reflected outside the SDK prefix", p)
		}
	}
	// A path that merely starts with "v1" text is not an SDK route.
	if isSDKPath("/v1x/a") || isSDKPath("/api/v1/x") || !isSDKPath("/v1/auth") || !isSDKPath("/v1") {
		t.Fatal("isSDKPath boundary wrong")
	}
}

func TestSDKKeyAuthorizationMatrix(t *testing.T) {
	repo := &memKeys{keys: map[string]*apiKeyModel.APIKey{}}
	past := time.Now().Add(-time.Hour)
	repo.put("open", apiKeyModel.APIKey{Permissions: []string{"write"}})
	repo.put("read", apiKeyModel.APIKey{Permissions: []string{"read"}})
	repo.put("write", apiKeyModel.APIKey{Permissions: []string{"write"}})
	repo.put("delete", apiKeyModel.APIKey{Permissions: []string{"delete"}})
	repo.put("miftax", apiKeyModel.APIKey{Permissions: []string{"write"}, AllowedDomains: []string{"miftax.com"}})
	repo.put("local", apiKeyModel.APIKey{Permissions: []string{"write"}, AllowedDomains: []string{"localhost", "127.0.0.1"}})
	repo.put("wild", apiKeyModel.APIKey{Permissions: []string{"read"}, AllowedDomains: []string{"*.example.com"}})
	repo.put("expired", apiKeyModel.APIKey{Permissions: []string{"delete"}, ExpiresAt: &past})
	repo.put("revoked", apiKeyModel.APIKey{Permissions: []string{"delete"}})
	repo.edit("revoked", func(k *apiKeyModel.APIKey) { k.IsActive = false })
	// app.Test always presents the peer as 0.0.0.0 (fasthttp test conn).
	repo.put("ipkey", apiKeyModel.APIKey{Permissions: []string{"read"}, AllowedIPs: []string{"0.0.0.0"}})
	repo.put("ipother", apiKeyModel.APIKey{Permissions: []string{"read"}, AllowedIPs: []string{"203.0.113.7"}})
	repo.put("admin", apiKeyModel.APIKey{Permissions: []string{"delete", "users:admin"}})
	app := sdkApp(repo)

	const post, get, del = "POST", "GET", "DELETE"
	otp, items, item, user := "/v1/auth/phone/send-otp", "/v1/database/items", "/v1/database/items/1", "/v1/users/1"
	cases := []struct {
		name string
		c    call
		want int
	}{
		{"empty domains + localhost", call{post, otp, "http://localhost:5173", "open", ""}, 200},
		{"empty domains + 127.0.0.1", call{post, otp, "http://127.0.0.1:5173", "open", ""}, 200},
		{"empty domains + production domain", call{post, otp, "https://superso.live", "open", ""}, 200},
		{"empty domains + unrelated origin", call{post, otp, "https://unrelated.example.net", "open", ""}, 200},
		{"empty domains + no Origin", call{post, otp, "", "open", ""}, 200},
		{"restricted + matching domain", call{post, otp, "https://miftax.com", "miftax", ""}, 200},
		{"restricted + unauthorized domain", call{post, otp, "https://evil.example", "miftax", ""}, 403},
		{"restricted + unauthorized localhost", call{post, otp, "http://localhost:5173", "miftax", ""}, 403},
		{"restricted + unlisted subdomain", call{post, otp, "https://www.miftax.com", "miftax", ""}, 403},
		{"restricted + missing Origin", call{post, otp, "", "miftax", ""}, 403},
		{"local key + 127.0.0.1 any port", call{post, otp, "http://127.0.0.1:5173", "local", ""}, 200},
		{"local key + production origin", call{post, otp, "https://superso.live", "local", ""}, 403},
		{"wildcard + subdomain", call{get, items, "https://app.example.com", "wild", ""}, 200},
		{"wildcard + deep subdomain", call{get, items, "https://a.b.example.com", "wild", ""}, 200},
		{"wildcard + apex not included", call{get, items, "https://example.com", "wild", ""}, 403},
		{"wildcard + suffix lookalike", call{get, items, "https://evilexample.com", "wild", ""}, 403},
		{"wildcard + prefix lookalike", call{get, items, "https://example.com.evil.net", "wild", ""}, 403},
		{"invalid key", call{get, items, "https://a.test", "nope", ""}, 401},
		{"missing key", call{get, items, "https://a.test", "", ""}, 401},
		{"revoked key", call{get, items, "https://a.test", "revoked", ""}, 401},
		{"expired key", call{get, items, "https://a.test", "expired", ""}, 401},
		{"read key + read", call{get, items, "https://a.test", "read", ""}, 200},
		{"read key + write", call{post, items, "https://a.test", "read", ""}, 403},
		{"read key + delete", call{del, item, "https://a.test", "read", ""}, 403},
		{"write key + write", call{post, items, "https://a.test", "write", ""}, 200},
		{"write key + read", call{get, items, "https://a.test", "write", ""}, 200},
		{"write key + delete", call{del, item, "https://a.test", "write", ""}, 403},
		{"delete key + delete", call{del, item, "https://a.test", "delete", ""}, 200},
		{"ordinary delete key + user administration", call{del, user, "", "delete", ""}, 403},
		{"users:admin key + user administration", call{del, user, "", "admin", ""}, 200},
		{"IP allowed", call{get, items, "", "ipkey", ""}, 200},
		{"IP mismatch", call{get, items, "", "ipother", ""}, 403},
	}
	for _, tc := range cases {
		status, h := do(t, app, tc.c)
		if status != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, status, tc.want)
		}
		// Every SDK response to a browser (including 401/403) carries the
		// reflected origin, so the SDK can read the JSON error instead of a
		// bare "Failed to fetch".
		if tc.c.origin != "" && h["Access-Control-Allow-Origin"] != tc.c.origin {
			t.Errorf("%s: response lacks Access-Control-Allow-Origin (got %q)", tc.name, h["Access-Control-Allow-Origin"])
		}
		if tc.c.origin != "" && h["Access-Control-Allow-Credentials"] != "" {
			t.Errorf("%s: SDK response must not allow credentials", tc.name)
		}
	}
}

func TestSDKKeyProjectIsolation(t *testing.T) {
	repo := &memKeys{keys: map[string]*apiKeyModel.APIKey{}}
	a, b := uuid.New(), uuid.New()
	repo.put("ka", apiKeyModel.APIKey{ProjectID: a, Permissions: []string{"read"}})
	repo.put("kb", apiKeyModel.APIKey{ProjectID: b, Permissions: []string{"read"}})
	app := sdkApp(repo)
	for raw, want := range map[string]uuid.UUID{"ka": a, "kb": b} {
		req := httptest.NewRequest("GET", "/v1/database/items", nil)
		req.Header.Set("x-api-key", raw)
		res, _ := app.Test(req)
		buf := make([]byte, 256)
		n, _ := res.Body.Read(buf)
		if res.StatusCode != 200 || !contains(string(buf[:n]), want.String()) {
			t.Errorf("key %s resolved to wrong project: %s", raw, buf[:n])
		}
	}
}

func contains(s, sub string) bool { return len(sub) > 0 && len(s) >= len(sub) && indexOf(s, sub) >= 0 }
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// Allowed Domains edits apply to the next request (no restart, no cache).
func TestSDKAllowedDomainsChangeTakesEffectImmediately(t *testing.T) {
	repo := &memKeys{keys: map[string]*apiKeyModel.APIKey{}}
	repo.put("k", apiKeyModel.APIKey{Permissions: []string{"write"}})
	app := sdkApp(repo)
	req := call{"POST", "/v1/auth/phone/send-otp", "http://127.0.0.1:5173", "k", ""}
	other := call{"POST", "/v1/auth/phone/send-otp", "https://miftax.com", "k", ""}
	step := func(name string, c call, want int) {
		if s, _ := do(t, app, c); s != want {
			t.Errorf("%s: status %d, want %d", name, s, want)
		}
	}
	step("unrestricted", req, 200)
	repo.edit("k", func(k *apiKeyModel.APIKey) { k.AllowedDomains = []string{"miftax.com"} })
	step("restricted, nonmatching", req, 403)
	step("restricted, matching", other, 200)
	repo.edit("k", func(k *apiKeyModel.APIKey) { k.AllowedDomains = nil })
	step("restriction removed", req, 200)
	repo.edit("k", func(k *apiKeyModel.APIKey) { k.Permissions = []string{"read"} })
	step("permission downgraded", req, 403)
	repo.edit("k", func(k *apiKeyModel.APIKey) { k.IsActive = false })
	step("revoked", req, 401)
}
