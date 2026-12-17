package stripehandler

import (
	"context"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	stripeerrors "superso.io/core/internal/modules/stripe/errors"
	stripemodel "superso.io/core/internal/modules/stripe/model"
	striperepo "superso.io/core/internal/modules/stripe/repository"
	stripeservice "superso.io/core/internal/modules/stripe/service"
)

type stripeRequestContextKey struct{}
type stripeContextObservation struct {
	ctx     context.Context
	project uuid.UUID
	kind    string
}
type stripeContextRepository struct {
	striperepo.StripeRepository
	mu   sync.Mutex
	seen []stripeContextObservation
}

func (r *stripeContextRepository) record(ctx context.Context, project uuid.UUID, kind string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen = append(r.seen, stripeContextObservation{ctx, project, kind})
}
func (r *stripeContextRepository) GetGateway(ctx context.Context, project uuid.UUID) (*stripemodel.StripeGateway, error) {
	r.record(ctx, project, "gateway")
	return nil, stripeerrors.ErrGatewayNotFound
}
func (r *stripeContextRepository) GetPaymentIntentOwner(ctx context.Context, project uuid.UUID, _ string) (string, error) {
	r.record(ctx, project, "owner")
	return "", nil
}

// Exercise both framework-to-service surfaces without database/provider calls.
// A missing gateway terminates SDK lookup before any provider client is built.
func TestStripeHandlersPreserveMiddlewareRequestContext(t *testing.T) {
	for _, surface := range []string{"admin", "sdk"} {
		t.Run(surface, func(t *testing.T) {
			deadline := time.Now().Add(time.Minute)
			supplied, cancel := context.WithDeadline(context.WithValue(context.Background(), stripeRequestContextKey{}, "synthetic-request-trace"), deadline)
			defer cancel()
			project := uuid.New()
			repo := &stripeContextRepository{}
			svc := stripeservice.New(repo, "synthetic-context-test-secret")
			app := fiber.New(fiber.Config{DisableStartupMessage: true})
			app.Use(func(c *fiber.Ctx) error {
				c.SetUserContext(supplied)
				c.Locals(extMiddleware.LocalProjectID, project)
				return c.Next()
			})
			path := "/projects/" + project.String() + "/stripe/gateway"
			expected := []string{"gateway"}
			if surface == "admin" {
				app.Get("/projects/:projectId/stripe/gateway", NewAdminStripeHandler(svc).GetGateway)
			} else {
				path = "/stripe/payment-intents/pi_fixture"
				expected = []string{"owner", "gateway"}
				app.Get("/stripe/payment-intents/:piId", NewSDKStripeHandler(svc).GetPaymentIntent)
			}
			response, err := app.Test(httptest.NewRequest("GET", path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != 404 {
				t.Fatalf("expected missing-gateway boundary, got %d", response.StatusCode)
			}
			repo.mu.Lock()
			seen := append([]stripeContextObservation(nil), repo.seen...)
			repo.mu.Unlock()
			if len(seen) != len(expected) {
				t.Fatalf("wrong repository boundaries: %d", len(seen))
			}
			for i, observation := range seen {
				if observation.kind != expected[i] || observation.project != project {
					t.Fatal("repository method or project scope changed")
				}
				if observation.ctx != supplied || observation.ctx.Value(stripeRequestContextKey{}) != "synthetic-request-trace" {
					t.Error("middleware context identity/value lost")
				}
				if actual, ok := observation.ctx.Deadline(); !ok || !actual.Equal(deadline) {
					t.Error("middleware deadline lost")
				}
			}
			cancel()
			for _, observation := range seen {
				select {
				case <-observation.ctx.Done():
					if observation.ctx.Err() != context.Canceled {
						t.Error("wrong context cancellation")
					}
				default:
					t.Error("middleware cancellation lost")
				}
			}
		})
	}
}
