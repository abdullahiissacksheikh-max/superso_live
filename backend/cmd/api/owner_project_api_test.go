package main

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestOwnerProjectAPIProfile(t *testing.T) {
	for k, v := range map[string]string{"SUPERSO_LIMITED_SERVICE": "owner-project-api", "BIND_ADDRESS": "127.0.0.1", "FUNCTIONS_CONTROL_PLANE_ENABLED": "false", "FUNCTIONS_NATIVE_RUNTIME_ENABLED": "false", "SUPERSO_STORAGE_ENABLED": "false", "SUPER_ADMIN_SETUP_SHA256": "", "SUPERSO_BACKGROUND_WORKERS": "", "TRUSTED_PROXIES": "127.0.0.1", "TRUSTED_PROXY_HEADER": "X-Real-IP"} {
		t.Setenv(k, v)
	}
	if !ownerProjectsProfile(true) || ownerProjectsMode() {
		t.Fatal("profile mismatch")
	}
	for k, v := range map[string]string{"SUPERSO_LIMITED_SERVICE": "owner-projects", "TRUSTED_PROXIES": "0.0.0.0/0", "TRUSTED_PROXY_HEADER": "X-Forwarded-For", "FUNCTIONS_CONTROL_PLANE_ENABLED": "true", "SUPERSO_STORAGE_ENABLED": "true", "SUPER_ADMIN_SETUP_SHA256": "fixture"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, v)
			if ownerProjectsProfile(true) {
				t.Fatal("conflicting setting admitted")
			}
		})
	}
}

func TestOwnerProjectAPIPaths(t *testing.T) {
	const p = "/api/v1/projects/5baee219-0f22-47cc-8018-3404b324a75b/api-keys"
	const item = p + "/5698f338-1c6a-4b82-ac69-475faa3bf989"
	const sdk = "/v1/database/collections"
	app := fiber.New(fiber.Config{ProxyHeader: "X-Real-IP"})
	app.Use(ownerProjectAPISurface)
	app.Use(func(c *fiber.Ctx) error { return c.SendStatus(204) })
	for _, tt := range []struct {
		method, path string
		status       int
	}{
		{"GET", p + "?sort=newest&status=active&q=First+key&env=production", 204}, {"GET", p + "?sort=newest&sort=oldest", 404}, {"POST", p + "?sort=newest", 404},
		{"POST", p, 204}, {"GET", item, 204}, {"PUT", item, 204}, {"DELETE", item, 204}, {"POST", item + "/copy", 204}, {"GET", item + "/copy", 404},
		{"PUT", item + "/status", 204}, {"PUT", item + "/rotate", 204}, {"GET", p + "/00000000-0000-0000-0000-000000000000", 404},
		{"GET", p + "/../functions", 404}, {"GET", p + "/%2e%2e", 404}, {"GET", item + "/", 404},
		{"GET", sdk, 204}, {"GET", sdk + "?parent_path=alpha%2Fbeta", 204}, {"GET", sdk + "/books", 204}, {"POST", sdk, 404},
		{"GET", sdk + "?api_key=synthetic", 404}, {"GET", sdk + "/books%2Fraw", 404}, {"GET", sdk + "/books/documents", 404},
		{"GET", "/v1/database/query", 404}, {"GET", "/v1/functions", 404}, {"GET", "/v1/storage", 404}, {"POST", "/v1/payment", 404},
		{"GET", "/v1/auth/me", 404}, {"POST", "/api/v1/admin/setup", 404}, {"GET", "/v1/ai", 404},
	} {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		req.Header.Set("X-Real-IP", "192.0.2.30")
		r, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		r.Body.Close()
		if r.StatusCode != tt.status || r.Header.Get("X-Superso-Profile") != "owner-project-api" || r.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s got %d", tt.method, tt.path, r.StatusCode)
		}
	}
}
