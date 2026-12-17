package control

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/modules/functions/deletion"
	"testing"
	"time"
)

// Wire-only fixture. Native JWT/actual-store tests are in update_test.go.
type reviewDeleteWire struct {
	DeletionService
	calls int
}

func (s *reviewDeleteWire) DeleteFunction(_ context.Context, p deletion.Principal, f, key uuid.UUID, generation int64) (deletion.Operation, error) {
	s.calls++
	return deletion.Operation{ID: uuid.New(), ProjectID: p.ProjectID, Environment: "development", CreatedAt: time.Now().UTC(), ResourceID: f, Kind: "function_delete", State: "draining"}, nil
}
func TestReviewDeleteRejectsOverrideBodiesAndUnknownQueries(t *testing.T) {
	s := &reviewDeleteWire{}
	a := fiber.New()
	a.Use(NoStore, rejectEncodedBody, func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.New()); return c.Next() })
	registerDeletion(a, s)
	base := "/projects/" + uuid.NewString() + "/functions/" + uuid.NewString()
	cases := []struct {
		query, body string
		want        int
	}{{"?expected_generation=0", "", 202}, {"?expected_generation=0", `{"force":true}`, 400}, {"?expected_generation=0&force=true", "", 400}, {"?expected_generation=0&expected_generation=0", "", 400}, {"?expected_generation=-1", "", 400}, {"?expected_generation=1.0", "", 400}, {"", "", 400}}
	for _, tt := range cases {
		req := httptest.NewRequest("DELETE", base+tt.query, strings.NewReader(tt.body))
		req.Header.Set("Idempotency-Key", uuid.NewString())
		r, e := a.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		r.Body.Close()
		if r.StatusCode != tt.want || r.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("invalid deletion boundary", tt.query, r.StatusCode, tt.want)
		}
	}
	if s.calls != 1 {
		t.Fatal("invalid delete reached service", s.calls)
	}
}
