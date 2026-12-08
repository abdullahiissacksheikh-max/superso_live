package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	apiKeyModel "superso.io/core/internal/modules/apikey/model"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

// ARCH-06: the alias reaches the canonical handler with the same method,
// query, body and API key enforcement; nothing else is rewritten.
func TestLegacyV1V1Alias(t *testing.T) {
	keys := &memKeys{keys: map[string]*apiKeyModel.APIKey{}}
	keys.put("read", apiKeyModel.APIKey{Permissions: []string{"read"}})
	keys.put("write", apiKeyModel.APIKey{Permissions: []string{"write"}})
	app := fiber.New()
	app.Use(legacyV1V1Alias())
	app.Use(corsMiddleware())
	echo := func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"path": c.Path(), "method": c.Method(), "q": c.Query("reference_id"), "body": string(c.Body())})
	}
	app.Get("/v1/payment/status", extMiddleware.APIKeyMiddleware(keys, "read"), echo)
	app.Post("/v1/payment/purchase", extMiddleware.APIKeyMiddleware(keys, "write"), echo)
	app.Post("/v1/stripe/refund", extMiddleware.APIKeyMiddleware(keys, "write"), echo)
	app.Get("/v1/database/items", extMiddleware.APIKeyMiddleware(keys, "read"), echo)

	do := func(method, path, key, body string) (int, string, http.Header) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if key != "" {
			req.Header.Set("x-api-key", key)
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b), res.Header
	}

	st, b, h := do("GET", "/v1/v1/payment/status?reference_id=r%201", "write", "")
	if st != 200 || !strings.Contains(b, `"path":"/v1/payment/status"`) || !strings.Contains(b, `"q":"r 1"`) || h.Get("Deprecation") != "true" || h.Get("Sunset") == "" {
		t.Fatalf("status alias: %d %s %v", st, b, h)
	}
	st, b, _ = do("POST", "/v1/v1/payment/purchase", "write", `{"amount":1}`)
	if st != 200 || !strings.Contains(b, `"method":"POST"`) || !strings.Contains(b, `\"amount\":1`) {
		t.Fatalf("purchase alias: %d %s", st, b)
	}
	if st, _, _ = do("POST", "/v1/v1/stripe/refund", "write", `{}`); st != 200 {
		t.Fatalf("stripe alias: %d", st)
	}
	// Authorization still applies through the alias.
	if st, _, _ = do("POST", "/v1/v1/payment/purchase", "", `{}`); st != 401 {
		t.Fatalf("alias without key: %d", st)
	}
	if st, _, _ = do("POST", "/v1/v1/payment/purchase", "read", `{}`); st != 403 {
		t.Fatalf("alias with read key on a write route: %d", st)
	}
	// Only payment and stripe are aliased.
	if st, _, _ = do("GET", "/v1/v1/database/items", "write", ""); st != 404 {
		t.Fatalf("non-payment double prefix must stay 404: %d", st)
	}
	if st, _, h = do("GET", "/v1/payment/status", "write", ""); st != 200 || h.Get("Deprecation") != "" {
		t.Fatalf("canonical route must not be marked deprecated: %d %v", st, h)
	}
}
