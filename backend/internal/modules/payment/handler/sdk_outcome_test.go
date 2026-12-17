package paymenthandler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymentservice "superso.io/core/internal/modules/payment/service"
)

// The service result is deliberately supplied independently of HTTP success.
// No provider, database, or merchant credentials are involved in this boundary test.
type outcomeService struct {
	paymentservice.PaymentService
	result *paymentdto.PaymentResult
	calls  int
}

func (s *outcomeService) returned() (*paymentdto.PaymentResult, error) {
	s.calls++
	return s.result, nil
}
func (s *outcomeService) Purchase(context.Context, uuid.UUID, paymentdto.PurchaseRequest) (*paymentdto.PaymentResult, error) {
	return s.returned()
}
func (s *outcomeService) Reversal(context.Context, uuid.UUID, paymentdto.ReversalRequest) (*paymentdto.PaymentResult, error) {
	return s.returned()
}
func (s *outcomeService) Refund(context.Context, uuid.UUID, paymentdto.RefundRequest) (*paymentdto.PaymentResult, error) {
	return s.returned()
}
func (s *outcomeService) Preauthorize(context.Context, uuid.UUID, paymentdto.PreauthorizeRequest) (*paymentdto.PaymentResult, error) {
	return s.returned()
}
func (s *outcomeService) Commit(context.Context, uuid.UUID, paymentdto.CommitRequest) (*paymentdto.PaymentResult, error) {
	return s.returned()
}
func (s *outcomeService) Cancel(context.Context, uuid.UUID, paymentdto.CancelRequest) (*paymentdto.PaymentResult, error) {
	return s.returned()
}

func TestSDKHTTPAcceptanceDoesNotClaimFinancialOutcome(t *testing.T) {
	for _, operation := range []string{"purchase", "reversal", "refund", "preauthorize", "commit", "cancel"} {
		for _, status := range []string{"pending", "unknown", "approved"} {
			t.Run(operation+"/"+status, func(t *testing.T) {
				svc := &outcomeService{result: &paymentdto.PaymentResult{Status: status}}
				h := NewSDKPaymentHandler(NewPaymentHandler(svc), nil)
				app := fiber.New(fiber.Config{DisableStartupMessage: true})
				project := uuid.New()
				app.Use(func(c *fiber.Ctx) error { c.Locals(extMiddleware.LocalProjectID, project); return c.Next() })
				routes := map[string]fiber.Handler{"purchase": h.Purchase, "reversal": h.Reversal, "refund": h.Refund, "preauthorize": h.Preauthorize, "commit": h.Commit, "cancel": h.CancelHold}
				app.Post("/operation", routes[operation])
				req := httptest.NewRequest("POST", "/operation", strings.NewReader(`{}`))
				req.Header.Set("Content-Type", "application/json")
				resp, err := app.Test(req)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				var body struct {
					Success bool   `json:"success"`
					Message string `json:"message"`
					Data    struct {
						Status string `json:"status"`
					} `json:"data"`
				}
				if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if resp.StatusCode != 200 || !body.Success || body.Data.Status != status || svc.calls != 1 {
					t.Fatalf("HTTP acceptance changed service outcome: code=%d success=%t status=%q calls=%d", resp.StatusCode, body.Success, body.Data.Status, svc.calls)
				}
				message := strings.ToLower(body.Message)
				for _, claim := range []string{"successful", "paid", "approved", "cancelled", "completed"} {
					if strings.Contains(message, claim) {
						t.Fatalf("HTTP envelope claims financial outcome %q for service status %q", claim, status)
					}
				}
			})
		}
	}
}
