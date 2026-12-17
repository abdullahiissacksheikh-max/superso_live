// Package stripehandler provides HTTP handlers for the Stripe Gateway admin dashboard API.
//
// All admin handlers require JWT authentication.
// Project ID is taken from the URL parameter :projectId.
package stripehandler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	stripedto "superso.io/core/internal/modules/stripe/dto"
	stripeerrors "superso.io/core/internal/modules/stripe/errors"
	stripeservice "superso.io/core/internal/modules/stripe/service"
	"superso.io/core/pkg/response"
)

// AdminStripeHandler handles all admin dashboard Stripe requests.
type AdminStripeHandler struct {
	svc *stripeservice.StripeService
}

// NewAdminStripeHandler creates an AdminStripeHandler.
func NewAdminStripeHandler(svc *stripeservice.StripeService) *AdminStripeHandler {
	return &AdminStripeHandler{svc: svc}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func adminProjectID(c *fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("projectId"))
}

func adminPagination(c *fiber.Ctx) (int, int) {
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)
	if limit < 1 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}
	return limit, offset
}

// mapAdminErr maps service errors to HTTP status codes for admin API consumers.
func mapAdminErr(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, stripeerrors.ErrGatewayNotFound),
		errors.Is(err, stripeerrors.ErrPaymentIntentNotFound),
		errors.Is(err, stripeerrors.ErrCustomerNotFound),
		errors.Is(err, stripeerrors.ErrSetupIntentNotFound),
		errors.Is(err, stripeerrors.ErrCheckoutSessionNotFound),
		errors.Is(err, stripeerrors.ErrRefundNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, stripeerrors.ErrGatewayNotActive),
		errors.Is(err, stripeerrors.ErrCredentialsNotSet),
		errors.Is(err, stripeerrors.ErrWebhookSecretNotSet):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	// Environment / key validation errors — 422 Unprocessable Entity with precise messages.
	case errors.Is(err, stripeerrors.ErrInvalidPublishableKey),
		errors.Is(err, stripeerrors.ErrTestPublishableKeyInProduction),
		errors.Is(err, stripeerrors.ErrLivePublishableKeyInSandbox),
		errors.Is(err, stripeerrors.ErrInvalidRestrictedKey),
		errors.Is(err, stripeerrors.ErrTestRestrictedKeyInProduction),
		errors.Is(err, stripeerrors.ErrLiveRestrictedKeyInSandbox),
		errors.Is(err, stripeerrors.ErrInvalidWebhookSecret),
		errors.Is(err, stripeerrors.ErrProductionGatewayUsingTestKeys),
		errors.Is(err, stripeerrors.ErrSandboxGatewayUsingLiveKeys):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, stripeerrors.ErrInvalidAmountMinor),
		errors.Is(err, stripeerrors.ErrMissingCurrency),
		errors.Is(err, stripeerrors.ErrInvalidCurrency),
		errors.Is(err, stripeerrors.ErrMissingOrderID),
		errors.Is(err, stripeerrors.ErrMissingPaymentIntentID),
		errors.Is(err, stripeerrors.ErrMissingSuccessURL),
		errors.Is(err, stripeerrors.ErrMissingCancelURL),
		errors.Is(err, stripeerrors.ErrMissingLineItems),
		errors.Is(err, stripeerrors.ErrStripeInvalidRequest):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, stripeerrors.ErrStripeCardDeclined):
		return response.Error(c, fiber.StatusPaymentRequired, err.Error())
	case errors.Is(err, stripeerrors.ErrStripeAPIError):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// CheckGatewayHealth validates that the stored Stripe keys are consistent with the
// configured environment (sandbox ↔ test keys, production ↔ live keys).
//
// GET /api/v1/projects/:projectId/stripe/gateway/health
func (h *AdminStripeHandler) CheckGatewayHealth(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	health, err := h.svc.CheckGatewayHealth(c.UserContext(), pid)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Gateway health checked", health)
}

// ── Gateway ───────────────────────────────────────────────────────────────────

// SaveGateway creates or updates the Stripe gateway credentials for a project.
//
// POST /api/v1/projects/:projectId/stripe/gateway
func (h *AdminStripeHandler) SaveGateway(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req stripedto.SaveGatewayRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	gw, err := h.svc.SaveGateway(c.UserContext(), pid, req)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Stripe gateway saved", gw)
}

// GetGateway returns the Stripe gateway configuration (credentials redacted).
//
// GET /api/v1/projects/:projectId/stripe/gateway
func (h *AdminStripeHandler) GetGateway(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	gw, err := h.svc.GetGateway(c.UserContext(), pid)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Stripe gateway retrieved", gw)
}

// UpdateGatewayStatus enables or disables the Stripe gateway.
//
// PATCH /api/v1/projects/:projectId/stripe/gateway/status
func (h *AdminStripeHandler) UpdateGatewayStatus(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req stripedto.UpdateGatewayStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Status != "active" && req.Status != "inactive" {
		return response.Error(c, fiber.StatusBadRequest, "status must be 'active' or 'inactive'")
	}
	if err := h.svc.UpdateGatewayStatus(c.UserContext(), pid, req.Status); err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Stripe gateway status updated", nil)
}

// ── PaymentIntents ────────────────────────────────────────────────────────────

// ListPaymentIntents returns all PaymentIntents for a project.
//
// GET /api/v1/projects/:projectId/stripe/payment-intents
func (h *AdminStripeHandler) ListPaymentIntents(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := adminPagination(c)
	pis, err := h.svc.ListPaymentIntents(c.UserContext(), pid, limit, offset)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Payment intents retrieved", pis)
}

// GetPaymentIntent returns a single PaymentIntent by its Stripe ID.
//
// GET /api/v1/projects/:projectId/stripe/payment-intents/:piId
func (h *AdminStripeHandler) GetPaymentIntent(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	piID := c.Params("piId")
	if piID == "" {
		return response.Error(c, fiber.StatusBadRequest, "payment intent id is required")
	}
	pi, err := h.svc.GetPaymentIntent(c.UserContext(), pid, piID)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Payment intent retrieved", pi)
}

// ── Customers ─────────────────────────────────────────────────────────────────

// ListCustomers returns all Stripe Customers for a project.
//
// GET /api/v1/projects/:projectId/stripe/customers
func (h *AdminStripeHandler) ListCustomers(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := adminPagination(c)
	customers, err := h.svc.ListCustomers(c.UserContext(), pid, limit, offset)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Customers retrieved", customers)
}

// GetCustomer returns a single Stripe Customer by its Stripe customer ID.
//
// GET /api/v1/projects/:projectId/stripe/customers/:customerId
func (h *AdminStripeHandler) GetCustomer(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	customerID := c.Params("customerId")
	if customerID == "" {
		return response.Error(c, fiber.StatusBadRequest, "customer id is required")
	}
	customer, err := h.svc.GetCustomer(c.UserContext(), pid, customerID)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Customer retrieved", customer)
}

// ── SetupIntents ──────────────────────────────────────────────────────────────

// ListSetupIntents returns all SetupIntents for a project.
//
// GET /api/v1/projects/:projectId/stripe/setup-intents
func (h *AdminStripeHandler) ListSetupIntents(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := adminPagination(c)
	sis, err := h.svc.ListSetupIntents(c.UserContext(), pid, limit, offset)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Setup intents retrieved", sis)
}

// GetSetupIntent returns a single SetupIntent by its Stripe ID.
//
// GET /api/v1/projects/:projectId/stripe/setup-intents/:siId
func (h *AdminStripeHandler) GetSetupIntent(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	siID := c.Params("siId")
	if siID == "" {
		return response.Error(c, fiber.StatusBadRequest, "setup intent id is required")
	}
	si, err := h.svc.GetSetupIntent(c.UserContext(), pid, siID)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Setup intent retrieved", si)
}

// ── CheckoutSessions ──────────────────────────────────────────────────────────

// ListCheckoutSessions returns all Checkout Sessions for a project.
//
// GET /api/v1/projects/:projectId/stripe/checkout-sessions
func (h *AdminStripeHandler) ListCheckoutSessions(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := adminPagination(c)
	sessions, err := h.svc.ListCheckoutSessions(c.UserContext(), pid, limit, offset)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Checkout sessions retrieved", sessions)
}

// GetCheckoutSession returns a single Checkout Session by its Stripe ID.
//
// GET /api/v1/projects/:projectId/stripe/checkout-sessions/:csId
func (h *AdminStripeHandler) GetCheckoutSession(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	csID := c.Params("csId")
	if csID == "" {
		return response.Error(c, fiber.StatusBadRequest, "checkout session id is required")
	}
	cs, err := h.svc.GetCheckoutSession(c.UserContext(), pid, csID)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Checkout session retrieved", cs)
}

// ── Refunds ───────────────────────────────────────────────────────────────────

// ListRefunds returns all Refunds for a project.
//
// GET /api/v1/projects/:projectId/stripe/refunds
func (h *AdminStripeHandler) ListRefunds(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := adminPagination(c)
	refunds, err := h.svc.ListRefunds(c.UserContext(), pid, limit, offset)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Refunds retrieved", refunds)
}
