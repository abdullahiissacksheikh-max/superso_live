package handler

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestOwnerSetupConfiguration(t *testing.T) {
	app := fiber.New()
	if err := RegisterOwnerSetup(app, nil, "malformed"); err == nil {
		t.Fatal("invalid digest accepted")
	}
	if err := RegisterOwnerSetup(app, nil, ""); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method string
		status int
	}{{"POST", 404}} {
		r, err := app.Test(httptest.NewRequest(tc.method, "/admin/setup", nil))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != tc.status || r.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("unconfigured %s: %d", tc.method, r.StatusCode)
		}
	}
}

func TestOwnerSetupRejectsBeforeDatabase(t *testing.T) {
	app := fiber.New()
	code := strings.Repeat("a", 64)
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(code)))
	if err := RegisterOwnerSetup(app, nil, digest); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body, origin string
		status       int
	}{
		{`{}`, "", 403},
		{`{"setup_code":"wrong"}`, "", 403},
		{fmt.Sprintf(`{"setup_code":%q,"role":"super_admin"}`, code), "", 400},
		{fmt.Sprintf(`{"setup_code":%q}`, code), "https://untrusted.invalid", 403},
	} {
		req := httptest.NewRequest("POST", "/admin/setup", strings.NewReader(tc.body))
		req.Header.Set("Origin", tc.origin)
		r, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != tc.status {
			t.Fatalf("got %d, want %d", r.StatusCode, tc.status)
		}
	}
}
