package handler

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
)

type dashboardDBContextKey struct{}
type dashboardDBObservation struct {
	ctx        context.Context
	project    uuid.UUID
	path, name string
}
type dashboardContextCollections struct {
	dbSvc.CollectionService
	seen chan dashboardDBObservation
}

func (s *dashboardContextCollections) List(ctx context.Context, p uuid.UUID, _ *string) ([]*model.Collection, error) {
	s.seen <- dashboardDBObservation{ctx: ctx, project: p}
	return nil, nil
}
func (s *dashboardContextCollections) Create(ctx context.Context, p uuid.UUID, path, name string, _ *string) (*model.Collection, error) {
	s.seen <- dashboardDBObservation{ctx: ctx, project: p, path: path, name: name}
	return nil, errors.New("synthetic fixture stop")
}

type dashboardContextRules struct {
	dbSvc.RulesService
	seen chan dashboardDBObservation
}

func (s *dashboardContextRules) ListAll(ctx context.Context, p uuid.UUID) ([]*model.Rules, error) {
	s.seen <- dashboardDBObservation{ctx: ctx, project: p}
	return nil, nil
}

func TestDashboardDatabaseRequestContext(t *testing.T) {
	for _, kind := range []string{"collections", "rules", "collection_mutation"} {
		t.Run(kind, func(t *testing.T) {
			deadline := time.Now().Add(time.Minute)
			base, cancel := context.WithDeadline(context.WithValue(context.Background(), dashboardDBContextKey{}, "synthetic-db-trace"), deadline)
			defer cancel()
			project, actor := uuid.New(), uuid.New()
			seen := make(chan dashboardDBObservation, 1)
			app := fiber.New(fiber.Config{DisableStartupMessage: true})
			app.Use(func(c *fiber.Ctx) error { c.SetUserContext(base); c.Locals("admin_id", actor); return c.Next() })
			method, path, body := "GET", "/projects/"+project.String()+"/database/"+kind, ""
			switch kind {
			case "collections":
				app.Get("/projects/:projectId/database/collections", NewCollectionHandler(&dashboardContextCollections{seen: seen}).ListCollections)
			case "rules":
				app.Get("/projects/:projectId/database/rules", NewRulesHandler(&dashboardContextRules{seen: seen}).ListRules)
			default:
				method = "POST"
				path = "/projects/" + project.String() + "/database/collections"
				body = `{"name":"fixture","path":"fixture","actor":"untrusted-body"}`
				app.Post("/projects/:projectId/database/collections", NewCollectionHandler(&dashboardContextCollections{seen: seen}).CreateCollection)
			}
			request := httptest.NewRequest(method, path, strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			expected := 200
			if kind == "collection_mutation" {
				expected = 500
			}
			if response.StatusCode != expected {
				t.Fatalf("unexpected fixture status %d", response.StatusCode)
			}
			var observation dashboardDBObservation
			select {
			case observation = <-seen:
			default:
				t.Fatal("service boundary not called")
			}
			if observation.project != project {
				t.Fatal("project scope changed")
			}
			if observation.ctx.Value(dashboardDBContextKey{}) != "synthetic-db-trace" {
				t.Error("middleware context value lost")
			}
			if got, ok := observation.ctx.Deadline(); !ok || !got.Equal(deadline) {
				t.Error("middleware deadline lost")
			}
			if kind == "collection_mutation" {
				details, ok := authz.MutationDetails(observation.ctx)
				if !ok || details.Actor != actor.String() || details.Action != "collections.upsert" || details.Name != "fixture" || observation.path != "fixture" || observation.name != "fixture" {
					t.Error("server mutation attribution changed")
				}
			} else if observation.ctx != base {
				t.Error("middleware context identity lost")
			}
			cancel()
			select {
			case <-observation.ctx.Done():
				if observation.ctx.Err() != context.Canceled {
					t.Error("wrong cancellation")
				}
			default:
				t.Error("middleware cancellation lost")
			}
		})
	}
}
