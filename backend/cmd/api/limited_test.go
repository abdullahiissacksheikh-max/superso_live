package main

import (
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestLimitedExplicitConfiguration(t *testing.T) {
	t.Setenv("SUPERSO_LIMITED_SERVICE", "")
	if err := os.Unsetenv("SUPERSO_LIMITED_SERVICE"); err != nil {
		t.Fatal(err)
	}
	if enabled, err := limitedServiceMode(false); enabled || err != nil {
		t.Fatal("changed default")
	}
	if enabled, err := limitedServiceMode(true); enabled || err == nil {
		t.Fatal("lost service marker enabled normal startup")
	}
	for key, value := range map[string]string{
		"SUPERSO_LIMITED_SERVICE": "owner-access", "BIND_ADDRESS": "127.0.0.1",
		"FUNCTIONS_NATIVE_RUNTIME_ENABLED": "false", "FUNCTIONS_CONTROL_PLANE_ENABLED": "false",
		"SUPERSO_BACKGROUND_WORKERS": "",
	} {
		t.Setenv(key, value)
	}
	if enabled, err := limitedServiceMode(false); enabled || err == nil {
		t.Fatal("lost command flag enabled normal startup")
	}
	if enabled, err := limitedServiceMode(true); !enabled || err != nil {
		t.Fatal("valid profile rejected")
	}
	for k, values := range map[string][]string{
		"SUPERSO_LIMITED_SERVICE":          {"", "false", "owner-Access", "owner-access "},
		"BIND_ADDRESS":                     {"", "::", "0.0.0.0"},
		"FUNCTIONS_NATIVE_RUNTIME_ENABLED": {"", "true"},
		"FUNCTIONS_CONTROL_PLANE_ENABLED":  {"", "true"},
		"SUPERSO_BACKGROUND_WORKERS":       {"all", "infrastructure", "none"},
	} {
		for _, value := range values {
			t.Run(k+"="+value, func(t *testing.T) {
				t.Setenv(k, value)
				if enabled, err := limitedServiceMode(true); enabled || err == nil {
					t.Fatal("accepted conflicting profile")
				}
			})
		}
	}
}
func TestLimitedSurface(t *testing.T) {
	app := fiber.New()
	app.Use(limitedSurface)
	app.Use(func(c *fiber.Ctx) error { return c.SendStatus(204) })
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/ready", 204}, {"GET", "/api/v1/projects", 204}, {"POST", "/api/v1/admin/login", 204},
		{"POST", "/api/v1/projects", 503}, {"PUT", "/api/v1/admin/profile", 503}, {"GET", "/api/v1/projects/", 503},
		{"GET", "/api/v1/projects?foo=1", 503}, {"GET", "/api/v1/projects%2F", 503}, {"GET", "/API/v1/projects", 503},
		{"GET", "/api/v1/projects/../projects", 503}, {"GET", "/v1/v1/storage/files", 503}, {"GET", "/api/v1/admin/me/other", 503},
		{"DELETE", "/api/v1/admin/account", 503}, {"OPTIONS", "/v1/storage", 503},
	} {
		r, err := app.Test(httptest.NewRequest(tc.method, tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != tc.status || r.Header.Get("X-Superso-Profile") != "owner-access" {
			t.Errorf("%s %s got %d", tc.method, tc.path, r.StatusCode)
		}
	}
}
