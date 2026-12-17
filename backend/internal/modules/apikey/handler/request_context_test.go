package handler

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/apikey/dto"
	"superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/apikey/service"
)

type requestContextService struct {
	service.APIKeyService
	seen context.Context
}

func (s *requestContextService) List(ctx context.Context, _, _ uuid.UUID, _ repository.ListParams) ([]*dto.APIKeyResponse, error) {
	s.seen = ctx
	return nil, nil
}

type requestContextKey struct{}

func TestListPreservesMiddlewareContextAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), requestContextKey{}, "fixture-request-trace"))
	defer cancel()
	svc := &requestContextService{}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/projects/:projectId/api-keys", func(c *fiber.Ctx) error { c.SetUserContext(ctx); c.Locals("admin_id", uuid.New()); return c.Next() }, NewAPIKeyHandler(svc).List)
	res, e := app.Test(httptest.NewRequest("GET", "/projects/"+uuid.NewString()+"/api-keys", nil))
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || svc.seen == nil || svc.seen.Value(requestContextKey{}) != "fixture-request-trace" {
		t.Fatal("middleware request context was lost")
	}
	cancel()
	select {
	case <-svc.seen.Done():
		if svc.seen.Err() != context.Canceled {
			t.Fatal("context cancellation lost")
		}
	default:
		t.Fatal("service outlived its supplied context")
	}
}
