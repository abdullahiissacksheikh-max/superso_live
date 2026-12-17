package paymenthandler

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
	paymentservice "superso.io/core/internal/modules/payment/service"
)

type adminPaymentContextKey struct{}
type adminPaymentObservation struct {
	ctx     context.Context
	project uuid.UUID
	filter  paymentdto.TransactionFilter
}
type adminPaymentContextService struct {
	paymentservice.PaymentService
	seen chan adminPaymentObservation
}

func (s *adminPaymentContextService) GetGateway(ctx context.Context, p uuid.UUID) (*paymentmodel.PaymentGateway, error) {
	s.seen <- adminPaymentObservation{ctx: ctx, project: p}
	return nil, paymenterrors.ErrGatewayNotFound
}
func (s *adminPaymentContextService) ListTransactions(ctx context.Context, p uuid.UUID, f paymentdto.TransactionFilter) ([]*paymentmodel.PaymentTransaction, int, error) {
	s.seen <- adminPaymentObservation{ctx: ctx, project: p, filter: f}
	return nil, 0, nil
}

func TestAdminPaymentRequestContext(t *testing.T) {
	for _, kind := range []string{"gateway", "transactions"} {
		t.Run(kind, func(t *testing.T) {
			deadline := time.Now().Add(time.Minute)
			base, cancel := context.WithDeadline(context.WithValue(context.Background(), adminPaymentContextKey{}, "synthetic-payment-trace"), deadline)
			defer cancel()
			project := uuid.New()
			seen := make(chan adminPaymentObservation, 1)
			svc := &adminPaymentContextService{seen: seen}
			handler := NewPaymentHandler(svc)
			app := fiber.New(fiber.Config{DisableStartupMessage: true})
			app.Use(func(c *fiber.Ctx) error { c.SetUserContext(base); return c.Next() })
			route := "/projects/:projectId/payment/" + kind
			path := "/projects/" + project.String() + "/payment/" + kind
			expected := 404
			if kind == "gateway" {
				app.Get(route, handler.GetGateway)
			} else {
				app.Get(route, handler.ListTransactions)
				path += "?operation=purchase&status=pending&limit=7&offset=3"
				expected = 200
			}
			response, err := app.Test(httptest.NewRequest("GET", path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != expected {
				t.Fatalf("unexpected fixture status %d", response.StatusCode)
			}
			var observation adminPaymentObservation
			select {
			case observation = <-seen:
			default:
				t.Fatal("service boundary not called")
			}
			if observation.project != project {
				t.Fatal("project scope changed")
			}
			if observation.ctx != base || observation.ctx.Value(adminPaymentContextKey{}) != "synthetic-payment-trace" {
				t.Error("middleware context identity/value lost")
			}
			if got, ok := observation.ctx.Deadline(); !ok || !got.Equal(deadline) {
				t.Error("middleware deadline lost")
			}
			if kind == "transactions" && (observation.filter.Operation != "purchase" || observation.filter.Status != "pending" || observation.filter.Limit != 7 || observation.filter.Offset != 3) {
				t.Error("transaction filters changed")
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
