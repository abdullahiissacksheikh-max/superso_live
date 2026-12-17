package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	recoverer "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

func TestRequestCompletionRecoveryUsesConfiguredFinalStatus(t *testing.T) {
	for _, mode := range []string{"wrapped-error", "handler-selected-status"} {
		t.Run(mode, func(t *testing.T) {
			var output completionBuffer
			calls := 0
			want := 500
			if mode == "handler-selected-status" {
				want = 418
			}
			app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, e error) error {
				calls++
				status := 500
				if fe, ok := e.(*fiber.Error); ok {
					status = fe.Code
				}
				if mode == "handler-selected-status" {
					status = 418
				}
				return response.Error(c, status, "private-response-body-canary")
			}})
			app.Use(requestCompletion(completionLogger(&output)))
			app.Use(recoverer.New())
			app.Get("/owned", func(c *fiber.Ctx) error {
				response.EnsureRequestID(c)
				return fmt.Errorf("private-wrapped-error-canary: %w", fiber.NewError(422, "private-inner-canary"))
			})
			r, e := app.Test(httptest.NewRequest("GET", "/owned?private-query-canary", nil))
			if e != nil {
				t.Fatal(e)
			}
			r.Body.Close()
			records := completionRecords(t, &output)
			if r.StatusCode != want || calls != 1 || len(records) != 1 {
				t.Fatal("configured handler bypassed or called twice", r.StatusCode, calls, len(records))
			}
			checkCompletion(t, records[0], want, r.Header.Get(response.RequestIDHeader))
			if strings.Contains(output.String(), "canary") {
				t.Fatal("handler/error material logged")
			}
		})
	}
}
func TestRequestCompletionRecoveryNeverUsesOverwrittenResponseHeader(t *testing.T) {
	var output completionBuffer
	var trustedID string
	app := fiber.New()
	app.Use(requestCompletion(completionLogger(&output)))
	app.Get("/", func(c *fiber.Ctx) error {
		trustedID = response.EnsureRequestID(c)
		c.Set(response.RequestIDHeader, "private-response-header-canary")
		return c.SendStatus(202)
	})
	r, e := app.Test(httptest.NewRequest("GET", "/", nil))
	if e != nil {
		t.Fatal(e)
	}
	r.Body.Close()
	records := completionRecords(t, &output)
	if len(records) != 1 {
		t.Fatal("missing completion")
	}
	checkCompletion(t, records[0], 202, trustedID)
	if strings.Contains(output.String(), "canary") {
		t.Fatal("outgoing header used as log identity")
	}
}

type recoveryDeferredRecords struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *recoveryDeferredRecords) Enabled(context.Context, slog.Level) bool { return true }
func (h *recoveryDeferredRecords) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append(h.records, r.Clone())
	return nil
}
func (h *recoveryDeferredRecords) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *recoveryDeferredRecords) WithGroup(string) slog.Handler      { return h }
func TestRequestCompletionRecoveryRecordsDetachedAcrossContextReuse(t *testing.T) {
	h := &recoveryDeferredRecords{}
	app := fiber.New()
	app.Use(requestCompletion(slog.New(h)))
	app.Get("/opt", func(c *fiber.Ctx) error { response.EnsureRequestID(c); return c.SendStatus(204) })
	app.Get("/plain", func(c *fiber.Ctx) error { return c.SendStatus(200) })
	expected := map[string]bool{}
	for i := 0; i < 12; i++ {
		for _, path := range []string{"/opt", "/plain"} {
			req := httptest.NewRequest("GET", path+"?private-query-canary", nil)
			req.Header.Set(response.RequestIDHeader, uuid.NewString())
			r, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			r.Body.Close()
			if path == "/opt" {
				expected[r.Header.Get(response.RequestIDHeader)] = true
			}
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.records) != 12 {
		t.Fatal("missing/stale records", len(h.records))
	}
	for _, record := range h.records {
		attrs := map[string]any{}
		record.Attrs(func(a slog.Attr) bool { attrs[a.Key] = a.Value.Any(); return true })
		if record.Message != "http_request_completed" || len(attrs) != 2 || attrs["status"] != int64(204) {
			t.Fatal("record shape/status changed")
		}
		id, ok := attrs["request_id"].(string)
		if !ok || !expected[id] {
			t.Fatal("record identity aliased pooled context")
		}
		delete(expected, id)
		raw, _ := json.Marshal(attrs)
		if strings.Contains(string(raw), "canary") {
			t.Fatal("request material retained")
		}
	}
	if len(expected) != 0 {
		t.Fatal("record ownership changed")
	}
}
func TestRequestCompletionRecoveryUnoptedPanicKeepsFrameworkFinalization(t *testing.T) {
	var output completionBuffer
	calls := 0
	app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, e error) error { calls++; return response.Error(c, 500, "static") }})
	app.Use(requestCompletion(completionLogger(&output)))
	app.Use(recoverer.New())
	app.Get("/plain", func(c *fiber.Ctx) error { panic("private-panic-canary") })
	req := httptest.NewRequest("GET", "/plain", nil)
	req.Header.Set(response.RequestIDHeader, uuid.NewString())
	r, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	r.Body.Close()
	if calls != 1 || r.StatusCode != 500 || r.Header.Get(response.RequestIDHeader) != "" || len(completionRecords(t, &output)) != 0 {
		t.Fatal("unopted panic handling/identity changed")
	}
}
