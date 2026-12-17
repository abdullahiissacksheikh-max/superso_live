package middleware

import (
	"context"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
	"net/http/httptest"
	apiKeyModel "superso.io/core/internal/modules/apikey/model"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	"testing"
	"time"
)

type recoveryContextMarker struct{}
type recoveryLookupObservation struct {
	ctx  context.Context
	at   time.Time
	hash string
}
type recoveryLookupRepository struct {
	apiKeyRepo.APIKeyRepository
	key     *apiKeyModel.APIKey
	failure bool
	lookup  chan recoveryLookupObservation
	stamp   chan recoveryLookupObservation
}

func (r *recoveryLookupRepository) FindByKeyHash(ctx context.Context, hash string) (*apiKeyModel.APIKey, error) {
	r.lookup <- recoveryLookupObservation{ctx: ctx, at: time.Now(), hash: hash}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if r.failure {
		return nil, errors.New("synthetic lookup failure")
	}
	return r.key, nil
}
func (r *recoveryLookupRepository) UpdateLastUsed(ctx context.Context, _ uuid.UUID) error {
	r.stamp <- recoveryLookupObservation{ctx: ctx, at: time.Now()}
	return nil
}

func TestAPIKeyRecoveryLookupOwnsBoundedCancelableStandardContext(t *testing.T) {
	for _, mode := range []string{"default", "lookup-error", "canceled-parent", "earlier-deadline", "policy-denial"} {
		t.Run(mode, func(t *testing.T) {
			parent := context.WithValue(context.Background(), recoveryContextMarker{}, "reviewer-marker")
			var cancel context.CancelFunc
			if mode == "canceled-parent" {
				parent, cancel = context.WithCancel(parent)
				cancel()
			}
			if mode == "earlier-deadline" {
				parent, cancel = context.WithTimeout(parent, time.Second)
				defer cancel()
			}
			key := &apiKeyModel.APIKey{ID: uuid.New(), ProjectID: uuid.New(), Permissions: []string{"read"}, ProjectActive: true, IsActive: true}
			if mode == "policy-denial" {
				expired := time.Now().Add(-time.Hour)
				key.ExpiresAt = &expired
			}
			repo := &recoveryLookupRepository{key: key, failure: mode == "lookup-error", lookup: make(chan recoveryLookupObservation, 1), stamp: make(chan recoveryLookupObservation, 1)}
			app := fiber.New()
			t.Cleanup(func() { app.Shutdown() })
			if mode != "default" {
				app.Use(func(c *fiber.Ctx) error { c.SetUserContext(parent); return c.Next() })
			}
			app.Get("/review", APIKeyMiddleware(repo, "read"), func(c *fiber.Ctx) error { return c.SendStatus(204) })
			req := httptest.NewRequest("GET", "/review", nil)
			req.Header.Set("X-API-Key", "synthetic-reviewer-context-key")
			response, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			response.Body.Close()
			want := 204
			if mode == "lookup-error" || mode == "canceled-parent" || mode == "policy-denial" {
				want = 401
			}
			if response.StatusCode != want {
				t.Fatal("lookup context changed auth outcome", response.StatusCode, want)
			}
			seen := <-repo.lookup
			if _, bad := seen.ctx.(*fasthttp.RequestCtx); bad {
				t.Fatal("lookup retained reusable fasthttp RequestCtx")
			}
			deadline, ok := seen.ctx.Deadline()
			if !ok || deadline.After(seen.at.Add(3*time.Second)) {
				t.Fatal("lookup lacks three-second bound")
			}
			if mode == "earlier-deadline" && deadline.After(seen.at.Add(time.Second)) {
				t.Fatal("lookup extended caller deadline")
			}
			if mode != "default" && seen.ctx.Value(recoveryContextMarker{}) != "reviewer-marker" {
				t.Fatal("lookup discarded UserContext values")
			}
			if !errors.Is(seen.ctx.Err(), context.Canceled) {
				t.Fatal("lookup context not canceled immediately on return", seen.ctx.Err())
			}
			select {
			case <-seen.ctx.Done():
			default:
				t.Fatal("lookup Done still open after handler")
			}
			if seen.hash != hashKey("synthetic-reviewer-context-key") {
				t.Fatal("lookup hash input changed")
			}
			if want == 204 {
				select {
				case stamp := <-repo.stamp:
					if _, bad := stamp.ctx.(*fasthttp.RequestCtx); bad {
						t.Fatal("stamp retained request context")
					}
					if stamp.ctx.Value(recoveryContextMarker{}) != nil {
						t.Fatal("background stamp inherited caller context")
					}
				case <-time.After(time.Second):
					t.Fatal("background stamp did not finish")
				}
			}
		})
	}
}
