package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func TestFunctionsRequestIDRecoveryPreflightKeepsRequestHeaderBoundary(t *testing.T) {
	for _, sdk := range []bool{false, true} {
		name := "dashboard"
		cfg := corsConfig()
		origin := "https://superso.live"
		if sdk {
			name = "sdk"
			cfg = sdkCORSConfig()
			origin = "https://fixture.example.invalid"
		}
		t.Run(name, func(t *testing.T) {
			if strings.Contains(strings.ToLower(cfg.AllowHeaders), "x-request-id") {
				t.Fatal("response exposure widened request-header policy")
			}
			app := fiber.New()
			calls := 0
			app.Use(cors.New(cfg))
			app.Post("/", func(c *fiber.Ctx) error { calls++; return c.SendStatus(200) })
			req := httptest.NewRequest("OPTIONS", "http://fixture.invalid/", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", "POST")
			req.Header.Set("Access-Control-Request-Headers", "X-Request-ID")
			r, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			defer r.Body.Close()
			if calls != 0 || r.Header.Get("Access-Control-Allow-Origin") != origin || strings.Contains(strings.ToLower(r.Header.Get("Access-Control-Allow-Headers")), "x-request-id") {
				t.Fatal("preflight invoked handler or widened incoming header allowance")
			}
			if sdk && r.Header.Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("SDK gained credentials")
			}
		})
	}
}
func TestFunctionsRequestIDRecoveryDeniedOriginsNeverGainAllowOrigin(t *testing.T) {
	for _, origin := range []string{"null", "https://user:pass@fixture.invalid", "https://fixture.invalid/path"} {
		t.Run(origin, func(t *testing.T) {
			app := fiber.New()
			app.Use(cors.New(sdkCORSConfig()))
			app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(403) })
			req := httptest.NewRequest("GET", "http://fixture.invalid/", nil)
			req.Header.Set("Origin", origin)
			r, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			defer r.Body.Close()
			if r.Header.Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("invalid SDK origin gained response access")
			}
		})
	}
}
