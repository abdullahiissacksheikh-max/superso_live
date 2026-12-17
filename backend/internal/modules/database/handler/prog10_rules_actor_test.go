package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	dbSvc "superso.io/core/internal/modules/database/service"
)

type prog10DeployRecorder struct {
	dbSvc.RulesService
	actor string
	calls int
}

func (s *prog10DeployRecorder) Deploy(_ context.Context, _ uuid.UUID, _ *string, actor string) error {
	s.actor = actor
	s.calls++
	return nil
}
func TestPROG10RulesDeploymentBindsTypedDeveloperIdentity(t *testing.T) {
	actor := uuid.New()
	for _, tc := range []struct {
		name       string
		principal  interface{}
		wantStatus int
		wantCalls  int
	}{
		{"authenticated developer", actor, 200, 1},
		{"missing identity", nil, 401, 0},
		{"nil UUID", uuid.Nil, 401, 0},
		{"string identity is not middleware UUID", actor.String(), 401, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &prog10DeployRecorder{}
			app := fiber.New()
			app.Post("/projects/:projectId/rules/deploy", func(c *fiber.Ctx) error {
				if tc.principal != nil {
					c.Locals("admin_id", tc.principal)
				}
				return c.Next()
			}, NewRulesHandler(recorder).DeployRules)
			req := httptest.NewRequest("POST", "/projects/"+uuid.NewString()+"/rules/deploy", strings.NewReader(`{"collection":"records"}`))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus || recorder.calls != tc.wantCalls {
				t.Fatalf("status=%d calls=%d; want %d/%d", resp.StatusCode, recorder.calls, tc.wantStatus, tc.wantCalls)
			}
			if tc.wantCalls > 0 && recorder.actor != actor.String() {
				t.Fatalf("deployment actor=%q; want %q", recorder.actor, actor.String())
			}
		})
	}
}
