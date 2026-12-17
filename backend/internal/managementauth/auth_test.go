package managementauth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

func TestScopeSeparationAndPKCE(t *testing.T) {
	if _, e := normalizeScopes([]string{"read"}, false); e == nil {
		t.Fatal("runtime scope admitted")
	}
	for _, v := range []string{"configuration.approve", "security.weaken", "resources.delete"} {
		if _, e := normalizeScopes([]string{v}, true); e == nil {
			t.Fatalf("CI elevated scope admitted %s", v)
		}
	}
	if _, e := normalizeScopes([]string{"configuration.plan", "rules.write"}, true); e != nil {
		t.Fatal(e)
	}
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	if challenge(verifier) != "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM" || !validVerifier(verifier) {
		t.Fatal("RFC7636 vector mismatch")
	}
	if validVerifier(strings.Repeat("a", 42)) || validChallenge("not-S256") {
		t.Fatal("invalid PKCE admitted")
	}
}
func TestStrictBodyRejectsAmbiguity(t *testing.T) {
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		var dst struct {
			Value  string         `json:"value"`
			Nested map[string]any `json:"nested"`
		}
		if strictBody(c, &dst) != nil {
			return c.SendStatus(400)
		}
		return c.SendStatus(200)
	})
	cases := []struct {
		body   string
		status int
	}{{`{"value":"a"}`, 200}, {`{"value":"a","value":"b"}`, 400}, {`{"value":"a","nested":{"x":1,"x":2}}`, 400}, {`{"unknown":true}`, 400}, {`{"value":"a"} {}`, 400}, {`{"value":2}`, 400}, {strings.Repeat("[", 80) + "0" + strings.Repeat("]", 80), 400}, {strings.Repeat(" ", 256*1024+1), 400}}
	for _, tt := range cases {
		r, e := app.Test(httptest.NewRequest("POST", "/", strings.NewReader(tt.body)))
		if e != nil {
			t.Fatal(e)
		}
		r.Body.Close()
		if r.StatusCode != tt.status {
			t.Fatalf("expected %d got %d for %.70s", tt.status, r.StatusCode, tt.body)
		}
	}
}
func TestCredentialClassesDeniedBeforeDatabase(t *testing.T) {
	s := &Service{opt: Options{Audience: "dev", HashKey: bytes.Repeat([]byte{1}, 32)}, now: time.Now}
	app := fiber.New()
	app.Get("/projects/:projectId/config", s.Require("configuration.read"), func(c *fiber.Ctx) error { return c.SendStatus(200) })
	for _, credential := range []string{"", "Bearer public_key", "Bearer eyJhbGciOiJIUzI1NiJ9.test.jwt", "Bearer smg_contains space", "Basic smg_abc"} {
		req := httptest.NewRequest("GET", "/projects/"+uuid.NewString()+"/config", nil)
		req.Header.Set("Authorization", credential)
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != 401 {
			t.Fatal(r.StatusCode)
		}
		if r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("X-Request-ID") == "" {
			t.Fatal("missing credential response protections")
		}
		r.Body.Close()
	}
	for _, h := range []string{"Cookie", "X-API-Key", "Origin"} {
		req := httptest.NewRequest("GET", "/projects/"+uuid.NewString()+"/config", nil)
		req.Header.Set("Authorization", "Bearer smg_example")
		req.Header.Set(h, "present")
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != 401 {
			t.Fatalf("%s accepted", h)
		}
		r.Body.Close()
	}
}
func TestAudienceAndPurposeHashesAndCursors(t *testing.T) {
	s := &Service{opt: Options{Audience: "dev", HashKey: bytes.Repeat([]byte{1}, 32)}}
	other := &Service{opt: Options{Audience: "stage", HashKey: bytes.Repeat([]byte{1}, 32)}}
	if s.hash("grant", "same") == other.hash("grant", "same") || s.hash("grant", "same") == s.hash("principal", "same") {
		t.Fatal("purpose/audience collision")
	}
	pid := uuid.New()
	id := uuid.New()
	cursor := s.cursor(pid, "grants", id)
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		got, _, e := s.page(c, pid, c.Query("kind"))
		if e != nil {
			return c.SendStatus(400)
		}
		return c.JSON(got)
	})
	for _, tt := range []struct {
		cursor, kind string
		status       int
	}{{cursor, "grants", 200}, {cursor, "principals", 400}, {cursor + "x", "grants", 400}} {
		req := httptest.NewRequest("GET", "/?kind="+tt.kind+"&cursor="+tt.cursor, nil)
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != tt.status {
			t.Fatal(r.StatusCode)
		}
		r.Body.Close()
	}
}
func TestNetworkRestrictions(t *testing.T) {
	ips, e := normalizeIPs([]string{"192.0.2.17/24", "2001:db8::/32"})
	if e != nil {
		t.Fatal(e)
	}
	if !ipAllowed(ips, "192.0.2.1") || !ipAllowed(ips, "2001:db8::1") || ipAllowed(ips, "198.51.100.1") {
		t.Fatal("network restriction mismatch")
	}
	if _, e = normalizeIPs([]string{"https://provider"}); e == nil {
		t.Fatal("invalid IP admitted")
	}
}
func TestConfigurationFailsClosed(t *testing.T) {
	_, e := New(&database.DB{}, Options{Audience: "dev", HashKey: bytes.Repeat([]byte{1}, 32), JWTSecret: "fake", DashboardBaseURL: "https://example.test", CurrentOwner: func(context.Context, uuid.UUID, uuid.UUID, int64) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	_, e = New(&database.DB{}, Options{Audience: "dev", HashKey: []byte("short"), JWTSecret: "fake", DashboardBaseURL: "https://example.test"})
	if e == nil {
		t.Fatal("incomplete security configuration admitted")
	}
}
func TestErrorsNeverEchoCredentialOrSQL(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error { return writeErr(c, errValidation) })
	r, e := app.Test(httptest.NewRequest("GET", "/", nil))
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	var body map[string]any
	if e = json.NewDecoder(r.Body).Decode(&body); e != nil {
		t.Fatal(e)
	}
	if body["success"] != false || body["error"] == nil {
		t.Fatal(body)
	}
}
