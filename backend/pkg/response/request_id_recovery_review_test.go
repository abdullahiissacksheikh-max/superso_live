package response_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

// Real in-memory Fiber only, no listener/SQL/provider or global credentials.
func TestResponseRequestIDRecoveryRejectsSpoofAndRepairsResponseHeader(t *testing.T) {
	spoof := uuid.NewString()
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		c.Locals("request_id", spoof)
		c.Locals("db_request_id", spoof)
		id := response.EnsureRequestID(c)
		if id == spoof {
			t.Error("accepted untrusted marker/header")
		}
		c.Set(response.RequestIDHeader, "overwritten-fixture")
		return response.CodedErrorWithDetails(c, 409, "FIXTURE", "fixture", map[string]interface{}{"request_id": spoof})
	})
	req := httptest.NewRequest("GET", "http://fixture.invalid/", nil)
	req.Header.Set(response.RequestIDHeader, spoof)
	r, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	var body response.Response
	if e = json.NewDecoder(r.Body).Decode(&body); e != nil {
		t.Fatal(e)
	}
	id := r.Header.Get(response.RequestIDHeader)
	if parsed, e := uuid.Parse(id); e != nil || parsed == uuid.Nil || id == spoof || id == "overwritten-fixture" || body.Error.Details["request_id"] != id {
		t.Fatal("opted-in error did not preserve backend correlation")
	}
}
func TestResponseRequestIDRecoveryDoesNotCrossOptInBoundaries(t *testing.T) {
	app := fiber.New()
	app.Get("/opt", func(c *fiber.Ctx) error {
		response.EnsureRequestID(c)
		return response.CodedError(c, 400, "FIXTURE", "fixture")
	})
	app.Get("/plain", func(c *fiber.Ctx) error {
		if response.RequestID(c) != "" {
			t.Error("previous request identity escaped")
		}
		return response.CodedError(c, 400, "FIXTURE", "fixture")
	})
	for i := 0; i < 12; i++ {
		for _, path := range []string{"/opt", "/plain"} {
			r, e := app.Test(httptest.NewRequest("GET", "http://fixture.invalid"+path, nil))
			if e != nil {
				t.Fatal(e)
			}
			var body response.Response
			e = json.NewDecoder(r.Body).Decode(&body)
			r.Body.Close()
			if e != nil {
				t.Fatal(e)
			}
			if path == "/plain" && (r.Header.Get(response.RequestIDHeader) != "" || body.Error.Details != nil) {
				t.Fatal("unopted request gained correlation")
			}
		}
	}
}
func TestResponseRequestIDRecoveryConcurrentSharedDetails(t *testing.T) {
	shared := map[string]interface{}{"request_id": "caller-original", "field": "fixture"}
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		response.EnsureRequestID(c)
		return response.AuthErrorWithDetails(c, 403, "FIXTURE", "fixture", 2, map[string]any{"mode": "fixture"}, shared)
	})
	results := make(chan string, 16)
	errs := make(chan error, 16)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := app.Test(httptest.NewRequest("GET", "http://fixture.invalid/", nil))
			if e != nil {
				errs <- e
				return
			}
			defer r.Body.Close()
			var body response.Response
			if e = json.NewDecoder(r.Body).Decode(&body); e != nil {
				errs <- e
				return
			}
			id := r.Header.Get(response.RequestIDHeader)
			if body.Error == nil || body.Error.Details["request_id"] != id || body.Error.Details["field"] != "fixture" || body.Error.RetryAfter != 2 || body.Error.Policy["mode"] != "fixture" {
				errs <- fmt.Errorf("shared detail/identity mismatch")
				return
			}
			results <- id
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	seen := map[string]bool{}
	for id := range results {
		if _, e := uuid.Parse(id); e != nil || seen[id] {
			t.Error("invalid/reused request UUID")
		}
		seen[id] = true
	}
	if len(seen) != 16 || len(shared) != 2 || shared["request_id"] != "caller-original" {
		t.Fatal("caller map alias or cross-request identity changed")
	}
}
