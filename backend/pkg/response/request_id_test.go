package response_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

// In-memory Fiber requests only; no listener, credentials, SQL or provider.
func TestResponseRequestIDOptInCompatibility(t *testing.T) {
	for _, mode := range []string{"error", "coded", "details", "auth"} {
		for _, enabled := range []bool{false, true} {
			name := mode + "/plain"
			if enabled {
				name = mode + "/correlated"
			}
			t.Run(name, func(t *testing.T) {
				details := map[string]interface{}{"request_id": "legacy-opaque", "field": "fixture"}
				app := fiber.New()
				app.Get("/", func(c *fiber.Ctx) error {
					if enabled {
						first := response.EnsureRequestID(c)
						if first != response.EnsureRequestID(c) || first != response.RequestID(c) {
							t.Fatal("non-idempotent correlation")
						}
					}
					switch mode {
					case "error":
						return response.Error(c, 400, "fixture")
					case "coded":
						return response.CodedError(c, 400, "FIXTURE", "fixture")
					case "details":
						return response.CodedErrorWithDetails(c, 400, "FIXTURE", "fixture", details)
					default:
						return response.AuthErrorWithDetails(c, 400, "FIXTURE", "fixture", 2, map[string]any{"scope": "fixture"}, details)
					}
				})
				req := httptest.NewRequest("GET", "http://fixture.invalid/", nil)
				req.Header.Set(response.RequestIDHeader, "untrusted-incoming-fixture")
				r, err := app.Test(req)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Body.Close()
				var body response.Response
				if json.NewDecoder(r.Body).Decode(&body) != nil || body.Success || body.Error == nil || body.Error.Message != "fixture" || r.StatusCode != 400 {
					t.Fatal("error contract changed")
				}
				if mode == "error" && body.Error.Code != "ERROR" || mode != "error" && body.Error.Code != "FIXTURE" {
					t.Fatal("error code changed")
				}
				if details["request_id"] != "legacy-opaque" || len(details) != 2 {
					t.Fatal("caller-owned details mutated")
				}
				if mode == "auth" && (body.Error.RetryAfter != 2 || body.Error.Policy["scope"] != "fixture") {
					t.Fatal("auth metadata changed")
				}
				if enabled {
					id := r.Header.Get(response.RequestIDHeader)
					if parsed, e := uuid.Parse(id); e != nil || parsed == uuid.Nil || id == "untrusted-incoming-fixture" || body.Error.Details["request_id"] != id {
						t.Fatal("missing real matching backend UUID")
					}
				} else {
					if r.Header.Get(response.RequestIDHeader) != "" {
						t.Fatal("unopted response changed")
					}
					if mode == "error" || mode == "coded" {
						if body.Error.Details != nil {
							t.Fatal("unopted details added")
						}
					} else if body.Error.Details["request_id"] != "legacy-opaque" {
						t.Fatal("existing Database-style ID replaced")
					}
				}
			})
		}
	}
}

func TestResponseRequestIDIsFreshAndDoesNotChangeSuccessPayload(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		response.EnsureRequestID(c)
		return response.Success(c, 200, "fixture", map[string]string{"value": "fixture"})
	})
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		r, err := app.Test(httptest.NewRequest("GET", "http://fixture.invalid/", nil))
		if err != nil {
			t.Fatal(err)
		}
		var body response.Response
		err = json.NewDecoder(r.Body).Decode(&body)
		r.Body.Close()
		id := r.Header.Get(response.RequestIDHeader)
		if _, errID := uuid.Parse(id); errID != nil || seen[id] || err != nil || !body.Success || body.Error != nil {
			t.Fatal("request isolation/success contract changed")
		}
		seen[id] = true
	}
	if response.RequestID(nil) != "" || response.EnsureRequestID(nil) != "" {
		t.Fatal("nil context produced correlation")
	}
}
