package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

type completionBuffer struct {
	mu sync.Mutex
	bytes.Buffer
}

func (b *completionBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.Write(p)
}
func completionRecords(t *testing.T, b *completionBuffer) []map[string]any {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	var result []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(b.Bytes()), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal(err)
		}
		result = append(result, record)
	}
	return result
}
func completionLogger(b *completionBuffer) *slog.Logger { return slog.New(slog.NewJSONHandler(b, nil)) }
func completionError(c *fiber.Ctx, err error) error {
	status := 500
	var fe *fiber.Error
	if errors.As(err, &fe) {
		status = fe.Code
	}
	return response.Error(c, status, "Static failure")
}
func checkCompletion(t *testing.T, record map[string]any, status int, id string) {
	t.Helper()
	if len(record) != 5 || record["msg"] != "http_request_completed" || record["level"] != "INFO" || record["status"] != float64(status) || record["request_id"] != id {
		t.Fatalf("unexpected record shape: %v", record)
	}
	if parsed, err := uuid.Parse(id); err != nil || parsed.Version() != 4 {
		t.Fatal("not a generated UUIDv4")
	}
}

func TestRequestCompletionFinalStatus(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		handler fiber.Handler
		calls   int
	}{
		{"success", 201, func(c *fiber.Ctx) error { return c.SendStatus(201) }, 0},
		{"coded", 409, func(c *fiber.Ctx) error { return response.CodedError(c, 409, "CONFLICT", "Static conflict") }, 0},
		{"returned_fiber_error", 422, func(c *fiber.Ctx) error { return fiber.NewError(422, "private-error-canary") }, 1},
		{"returned_error", 500, func(c *fiber.Ctx) error { return errors.New("private-error-canary") }, 1},
		{"recovered_panic", 500, func(c *fiber.Ctx) error { panic("private-panic-canary") }, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output completionBuffer
			calls := 0
			app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error { calls++; return completionError(c, err) }})
			app.Use(requestCompletion(completionLogger(&output)))
			app.Use(recoverer.New())
			app.Use(func(c *fiber.Ctx) error { response.EnsureRequestID(c); return c.Next() })
			app.Post("/owned", tc.handler)
			req := httptest.NewRequest("POST", "http://fixture.invalid/owned?secret-query-canary", strings.NewReader("private-body-canary"))
			req.Header.Set(response.RequestIDHeader, "spoof-header-canary")
			req.Header.Set("Authorization", "private-token-canary")
			r, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			if r.StatusCode != tc.status || calls != tc.calls {
				t.Fatalf("status %d calls %d", r.StatusCode, calls)
			}
			records := completionRecords(t, &output)
			if len(records) != 1 {
				t.Fatalf("records %d", len(records))
			}
			checkCompletion(t, records[0], tc.status, r.Header.Get(response.RequestIDHeader))
			if strings.Contains(output.String(), "canary") || strings.Contains(output.String(), "/owned") {
				t.Fatal("request/error material leaked")
			}
		})
	}
}
func TestRequestCompletionFallbackClearsPartialBody(t *testing.T) {
	var output completionBuffer
	calls := 0
	app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		calls++
		_ = c.Status(418).SendString("partial-private-canary")
		return errors.New("handler-private-canary")
	}})
	app.Use(requestCompletion(completionLogger(&output)))
	app.Get("/owned", func(c *fiber.Ctx) error { response.EnsureRequestID(c); return errors.New("route-private-canary") })
	r, err := app.Test(httptest.NewRequest("GET", "/owned", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || r.StatusCode != 500 || bytes.Contains(body, []byte("canary")) || !bytes.Contains(body, []byte("Internal server error")) {
		t.Fatal("fallback not static500 / single invocation")
	}
	records := completionRecords(t, &output)
	if len(records) != 1 {
		t.Fatal("missing completion")
	}
	checkCompletion(t, records[0], 500, r.Header.Get(response.RequestIDHeader))
}
func TestRequestCompletionUnoptedErrorUnchanged(t *testing.T) {
	var output completionBuffer
	sentinel := errors.New("original")
	calls := 0
	app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		calls++
		if err != sentinel {
			t.Error("error identity changed")
		}
		return c.SendStatus(503)
	}})
	app.Use(requestCompletion(completionLogger(&output)))
	app.Get("/plain", func(c *fiber.Ctx) error { return sentinel })
	req := httptest.NewRequest("GET", "/plain", nil)
	req.Header.Set(response.RequestIDHeader, uuid.NewString())
	r, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if calls != 1 || r.StatusCode != 503 || len(completionRecords(t, &output)) != 0 {
		t.Fatal("unopted logging/handling changed")
	}
}
func TestRequestCompletionNestedOptInsAndContextReuse(t *testing.T) {
	var output completionBuffer
	app := fiber.New()
	app.Use(requestCompletion(completionLogger(&output)))
	opt := func(c *fiber.Ctx) error { response.EnsureRequestID(c); return c.Next() }
	app.Get("/opt", opt, opt, func(c *fiber.Ctx) error { return c.SendStatus(204) })
	app.Get("/plain", func(c *fiber.Ctx) error { return c.SendStatus(200) })
	ids := map[string]bool{}
	for i := 0; i < 20; i++ {
		for _, path := range []string{"/opt", "/plain"} {
			r, err := app.Test(httptest.NewRequest("GET", path, nil))
			if err != nil {
				t.Fatal(err)
			}
			r.Body.Close()
			id := r.Header.Get(response.RequestIDHeader)
			if path == "/opt" {
				if ids[id] {
					t.Fatal("reused id")
				}
				ids[id] = true
			} else if id != "" {
				t.Fatal("cross-request stale id")
			}
		}
	}
	records := completionRecords(t, &output)
	if len(records) != 20 {
		t.Fatalf("duplicate logs: %d", len(records))
	}
	for _, record := range records {
		checkCompletion(t, record, 204, record["request_id"].(string))
	}
}
func TestRequestCompletionConcurrentRequests(t *testing.T) {
	var output completionBuffer
	app := fiber.New()
	app.Use(requestCompletion(completionLogger(&output)))
	app.Get("/opt", func(c *fiber.Ctx) error { response.EnsureRequestID(c); return c.SendStatus(202) })
	var wg sync.WaitGroup
	failures := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := app.Test(httptest.NewRequest("GET", "/opt", nil))
			if err != nil {
				failures <- err
				return
			}
			r.Body.Close()
			if r.StatusCode != 202 {
				failures <- fmt.Errorf("status %d", r.StatusCode)
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
	records := completionRecords(t, &output)
	if len(records) != 16 {
		t.Fatalf("records %d", len(records))
	}
	ids := map[string]bool{}
	for _, r := range records {
		id := r["request_id"].(string)
		if ids[id] {
			t.Fatal("duplicate id")
		}
		ids[id] = true
		checkCompletion(t, r, 202, id)
	}
}
