package main

import (
	"github.com/gofiber/fiber/v2"
	"net/http/httptest"
	"testing"
)

func TestProjectsRequireClosedProfile(t *testing.T) {
	for k, v := range map[string]string{"SUPERSO_LIMITED_SERVICE": "owner-projects", "BIND_ADDRESS": "127.0.0.1", "FUNCTIONS_CONTROL_PLANE_ENABLED": "false", "FUNCTIONS_NATIVE_RUNTIME_ENABLED": "false", "SUPERSO_STORAGE_ENABLED": "false", "SUPER_ADMIN_SETUP_SHA256": "", "SUPERSO_BACKGROUND_WORKERS": ""} {
		t.Setenv(k, v)
	}
	if !ownerProjectsMode() {
		t.Fatal("profile rejected")
	}
	for k, bad := range map[string]string{"SUPERSO_LIMITED_SERVICE": "owner-access", "BIND_ADDRESS": "0.0.0.0", "FUNCTIONS_CONTROL_PLANE_ENABLED": "true", "FUNCTIONS_NATIVE_RUNTIME_ENABLED": "true", "SUPERSO_STORAGE_ENABLED": "", "SUPER_ADMIN_SETUP_SHA256": "fixture", "SUPERSO_BACKGROUND_WORKERS": "all"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, bad)
			if ownerProjectsMode() {
				t.Fatal("conflicting setting accepted")
			}
		})
	}
	for _, flag := range []bool{true, false} {
		if _, err := limitedServiceMode(flag); err == nil {
			t.Fatal("profile mismatch accepted")
		}
	}
}
func TestOwnerProjectsExactTargets(t *testing.T) {
	const p = "/api/v1/projects/5baee219-0f22-47cc-8018-3404b324a75b"
	app := fiber.New()
	app.Use(ownerProjectsSurface)
	app.Use(func(c *fiber.Ctx) error { return c.SendStatus(204) })
	for _, test := range []struct {
		method, target string
		want           int
	}{
		{"GET", p, 204}, {"PUT", p, 204}, {"DELETE", p, 204}, {"POST", "/api/v1/projects", 204},
		{"GET", p + "/security/modes?versioned=1", 404}, {"GET", p + "/security/would-deny?days=7", 404},
		{"PUT", p + "/security/modes?versioned=1", 404}, {"GET", p + "/security/modes?versioned=1&versioned=1", 404},
		{"GET", p + "/functions", 404}, {"GET", p + "/storage", 404}, {"POST", "/api/v1/admin/setup", 404}, {"GET", "/api/v1/admin/setup", 404},
		{"POST", "/api/v1/admin/register", 404}, {"GET", "/api/v1/admin/developers", 404}, {"GET", "/v1/projects", 404},
		{"GET", p + "/../admin", 404}, {"GET", p + "%2f", 404}, {"GET", p + "/", 404}, {"POST", p, 404}, {"POST", p + "/archive", 204}, {"POST", p + "/restore", 204}, {"PUT", p + "/archive", 404},
	} {
		resp, err := app.Test(httptest.NewRequest(test.method, test.target, nil))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != test.want || resp.Header.Get("X-Superso-Profile") != "owner-projects" || resp.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("rejected boundary %v: %d", test, resp.StatusCode)
		}
	}
}
