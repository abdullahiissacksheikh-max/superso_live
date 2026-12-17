package control

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
)

// Reviewer wire fixture only; no JWT/database/worker/runtime acceptance claim.
// Embedded unused methods deliberately panic if a different route dispatches.
type reviewBuildService struct {
	BuildService
	calls   int
	failure error
}

func (s *reviewBuildService) CancelBuild(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, uuid.UUID, string) (buildplane.Build, error) {
	s.calls++
	return buildplane.Build{}, s.failure
}
func (s *reviewBuildService) CreateBuild(context.Context, buildplane.Principal, uuid.UUID, uuid.UUID, uuid.UUID) (buildplane.Build, error) {
	s.calls++
	return buildplane.Build{}, s.failure
}
func reviewBuildApp(s BuildService) *fiber.App {
	app := fiber.New(fiber.Config{DisablePreParseMultipartForm: true})
	app.Use(NoStore, rejectEncodedBody, func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.New()); return c.Next() })
	registerBuild(app, s)
	return app
}
func TestReviewBuildCancelCountsUnicodeCharacters(t *testing.T) {
	service := &reviewBuildService{}
	app := reviewBuildApp(service)
	path := "/projects/" + uuid.NewString() + "/functions/" + uuid.NewString() + "/builds/" + uuid.NewString() + "/cancel"
	for _, n := range []int{200, 201} {
		body, _ := json.Marshal(map[string]string{"reason": strings.Repeat("界", n)})
		req := httptest.NewRequest("POST", path, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.NewString())
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		want := 202
		if n > 200 {
			want = 400
		}
		if resp.StatusCode != want {
			t.Fatalf("%d Unicode characters: status=%d want=%d", n, resp.StatusCode, want)
		}
	}
	if service.calls != 1 {
		t.Fatal("invalid cancellation reached service", service.calls)
	}
}
func TestReviewBuildRateRetryAfterWire(t *testing.T) {
	service := &reviewBuildService{failure: &buildplane.RateError{RetryAfterSeconds: 17}}
	app := reviewBuildApp(service)
	path := "/projects/" + uuid.NewString() + "/functions/" + uuid.NewString() + "/builds"
	req := httptest.NewRequest("POST", path, strings.NewReader(`{"source_id":"`+uuid.NewString()+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", uuid.NewString())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") != "17" || resp.Header.Get("Cache-Control") != "no-store" || !strings.Contains(string(body), `"retry_after":17`) {
		t.Fatalf("rate wire: status=%d headers=%v body=%s", resp.StatusCode, resp.Header, body)
	}
}

func TestReviewBuildCapacityQuotaRetryAfterHint(t *testing.T) {
	service := &reviewBuildService{failure: buildplane.ErrQuota}
	app := reviewBuildApp(service)
	path := "/projects/" + uuid.NewString() + "/functions/" + uuid.NewString() + "/builds"
	req := httptest.NewRequest("POST", path, strings.NewReader(`{"source_id":"`+uuid.NewString()+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", uuid.NewString())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") != "60" || !strings.Contains(string(body), `"retry_after":60`) {
		t.Fatalf("quota retry hint: status=%d header=%s body=%s", resp.StatusCode, resp.Header.Get("Retry-After"), body)
	}
}
