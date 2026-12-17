package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"superso.io/core/pkg/response"
)

func TestFunctionsRequestIDCORSPreservesOriginAndCredentialBoundaries(t *testing.T) {
	for _, mode := range []string{"dashboard", "sdk", "denied-dashboard"} {
		t.Run(mode, func(t *testing.T) {
			cfg := corsConfig()
			origin := "https://superso.live"
			if mode == "sdk" {
				cfg = sdkCORSConfig()
				origin = "https://fixture.example.invalid"
			}
			if mode == "denied-dashboard" {
				origin = "https://unrelated.example.invalid"
			}
			app := fiber.New()
			app.Use(cors.New(cfg))
			app.Get("/", func(c *fiber.Ctx) error {
				response.EnsureRequestID(c)
				return response.CodedError(c, 403, "FIXTURE_DENIED", "fixture")
			})
			req := httptest.NewRequest("GET", "http://fixture.invalid/", nil)
			req.Header.Set("Origin", origin)
			r, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			var body response.Response
			if json.NewDecoder(r.Body).Decode(&body) != nil || r.StatusCode != 403 || body.Error == nil || body.Error.Details["request_id"] != r.Header.Get(response.RequestIDHeader) {
				t.Fatal("error/header correlation changed")
			}
			if mode == "denied-dashboard" {
				// Expose-Headers alone grants no browser access. Fiber may emit
				// that metadata for an unmatched origin; Allow-Origin must stay absent.
				if r.Header.Get("Access-Control-Allow-Origin") != "" {
					t.Fatal("unapproved dashboard origin reflected")
				}
			} else {
				if r.Header.Get("Access-Control-Allow-Origin") != origin || !strings.Contains(strings.ToLower(r.Header.Get("Access-Control-Expose-Headers")), "x-request-id") {
					t.Fatal("approved browser cannot read response correlation")
				}
				if mode == "dashboard" && r.Header.Get("Access-Control-Allow-Credentials") != "true" || mode == "sdk" && r.Header.Get("Access-Control-Allow-Credentials") != "" {
					t.Fatal("credential boundary changed")
				}
			}
		})
	}
}
