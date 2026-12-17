package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

type legacyIndexHandlerService struct {
	dbSvc.IndexService
	invoke func(context.Context, uuid.UUID) error
}

func (s legacyIndexHandlerService) Create(ctx context.Context, p uuid.UUID, idx *model.Index) (*model.Index, error) {
	return idx, s.invoke(ctx, p)
}
func (s legacyIndexHandlerService) Rename(ctx context.Context, p, id uuid.UUID, name string) (*model.Index, error) {
	return &model.Index{ID: id, ProjectID: p, Name: name}, s.invoke(ctx, p)
}
func (s legacyIndexHandlerService) Enable(ctx context.Context, p, id uuid.UUID) error {
	return s.invoke(ctx, p)
}
func (s legacyIndexHandlerService) Disable(ctx context.Context, p, id uuid.UUID) error {
	return s.invoke(ctx, p)
}
func (s legacyIndexHandlerService) Delete(ctx context.Context, p, id uuid.UUID) error {
	return s.invoke(ctx, p)
}

func TestLegacyIndexHandlerAttributionAndSafeConflicts(t *testing.T) {
	owner, project, index := uuid.New(), uuid.New(), uuid.New()
	forged := uuid.New().String()
	operations := []struct {
		name, method, suffix, body string
		handler                    func(*IndexHandler) fiber.Handler
	}{
		{"create", "POST", "", `{"collection":"notes","name":"by_value","index_type":"single_field","fields":[{"field":"value","order":"asc"}],"actor_id":"` + forged + `"}`, func(h *IndexHandler) fiber.Handler { return h.CreateIndex }},
		{"rename", "PATCH", "/" + index.String(), `{"name":"renamed","actor_id":"` + forged + `"}`, func(h *IndexHandler) fiber.Handler { return h.UpdateIndex }},
		{"enable", "POST", "/" + index.String() + "/enable", "{}", func(h *IndexHandler) fiber.Handler { return h.EnableIndex }},
		{"disable", "POST", "/" + index.String() + "/disable", "{}", func(h *IndexHandler) fiber.Handler { return h.DisableIndex }},
		{"delete", "DELETE", "/" + index.String(), "{}", func(h *IndexHandler) fiber.Handler { return h.DeleteIndex }},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			cases := []struct {
				name   string
				actor  any
				err    error
				status int
				code   string
			}{
				{name: "missing_actor", status: 401},
				{name: "string_actor_rejected", actor: owner.String(), status: 401},
				{name: "nil_uuid_rejected", actor: uuid.Nil, status: 401},
				{name: "busy", actor: owner, err: fmt.Errorf("private details: %w", &management.Fault{Status: 409, Code: "PROJECT_BUSY", Message: "private"}), status: 409, code: "PROJECT_BUSY"},
				{name: "drift", actor: owner, err: &management.Fault{Status: 409, Code: "CONFIGURATION_DRIFT", Message: "private"}, status: 409, code: "CONFIGURATION_DRIFT"},
				{name: "managed_lifecycle", actor: owner, err: &dbErrors.DatabaseError{Code: "INDEX_MANAGEMENT_REQUIRED", Message: "use the managed index lifecycle", StatusCode: 409}, status: 409, code: "INDEX_MANAGEMENT_REQUIRED"},
				{name: "foreign_index", actor: owner, err: dbErrors.ErrIndexNotFound, status: 404, code: "INDEX_NOT_FOUND"},
				{name: "version", actor: owner, err: model.ErrIndexVersionConflict, status: 409, code: "VERSION_CONFLICT"},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					calls := 0
					svc := legacyIndexHandlerService{invoke: func(ctx context.Context, p uuid.UUID) error {
						calls++
						details, ok := authz.MutationDetails(ctx)
						if !ok || details.Actor != owner.String() || details.Actor == forged || p != project {
							t.Fatal("handler lost authenticated attribution/project")
						}
						return tc.err
					}}
					app := fiber.New()
					app.Use(func(c *fiber.Ctx) error {
						if tc.actor != nil {
							c.Locals("admin_id", tc.actor)
						}
						return c.Next()
					})
					path := "/projects/" + project.String() + "/indexes" + op.suffix
					app.Add(op.method, "/projects/:projectId/indexes"+strings.ReplaceAll(op.suffix, index.String(), ":indexId"), op.handler(NewIndexHandler(svc)))
					req := httptest.NewRequest(op.method, path, strings.NewReader(op.body))
					req.Header.Set("Content-Type", "application/json")
					res, err := app.Test(req)
					if err != nil {
						t.Fatal(err)
					}
					defer res.Body.Close()
					var body response.Response
					if err = json.NewDecoder(res.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					if res.StatusCode != tc.status {
						t.Fatalf("unexpected status %d", res.StatusCode)
					}
					if tc.status == 401 && calls != 0 {
						t.Fatal("unauthenticated mutation reached service")
					}
					if tc.status != 401 && (calls != 1 || body.Error == nil || body.Error.Code != tc.code || strings.Contains(body.Error.Message, "private")) {
						t.Fatalf("unsafe error mapping: %+v", body)
					}
				})
			}
		})
	}
}
