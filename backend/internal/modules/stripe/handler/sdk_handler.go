// Package stripehandler provides HTTP handlers for the external Stripe SDK API.
//
// SDK handlers are called by Flutter / mobile / web apps using an API key.
// The project is identified by the API key (via extMiddleware.GetProjectID).
//
// Binding pipeline:
//  1. Read raw body
//  2. c.BodyParser into DTO
//  3. Validate and pass to service
//  4. Map service errors to HTTP status codes
package stripehandler

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	stripedto "superso.io/core/internal/modules/stripe/dto"
	stripeerrors "superso.io/core/internal/modules/stripe/errors"
	stripeservice "superso.io/core/internal/modules/stripe/service"
	"superso.io/core/pkg/response"
)

// SDKStripeHandler handles all external SDK Stripe requests.
type SDKStripeHandler struct {
	svc *stripeservice.StripeService
}

// NewSDKStripeHandler creates an SDKStripeHandler.
func NewSDKStripeHandler(svc *stripeservice.StripeService) *SDKStripeHandler {
	return &SDKStripeHandler{svc: svc}
}

// sdkProjectID reads the project UUID set by APIKeyMiddleware.
func sdkProjectID(c *fiber.Ctx) (uuid.UUID, error) {
	pid := extMiddleware.GetProjectID(c)
	if pid == uuid.Nil {
		return uuid.Nil, fiber.ErrUnauthorized
	}
	return pid, nil
}

// mapSDKErr maps Stripe service errors to HTTP status codes for SDK consumers.
func mapSDKErr(c *fiber.Ctx, err error) error {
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
		return response.Error(c, fiber.StatusServiceUnavailable, err.Error())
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

// ── PaymentIntent ─────────────────────────────────────────────────────────────

// CreatePaymentIntent creates a Stripe PaymentIntent and returns the client_secret
// needed by Flutter's Payment Sheet.
//
// POST /v1/stripe/payment-intents
//
// The client_secret is included in the response — pass it to
// Stripe.instance.initPaymentSheet(paymentIntentClientSecret: clientSecret).
// After presentPaymentSheet() completes, poll GET /v1/stripe/payment-intents/:piId
// to get the authoritative payment status — the backend queries Stripe live on every call.
func (h *SDKStripeHandler) CreatePaymentIntent(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	var req stripedto.CreatePaymentIntentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	slog.Debug("stripe SDK: create payment intent", "project_id", pid,
		"amount_minor", req.AmountMinor, "currency", req.Currency, "order_id", req.OrderID)
	pi, err := h.svc.CreatePaymentIntent(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: create payment intent failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "Payment intent created", pi)
}

// GetPaymentIntent retrieves a PaymentIntent by its Stripe ID.
//
// GET /v1/stripe/payment-intents/:piId
func (h *SDKStripeHandler) GetPaymentIntent(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	piID := c.Params("piId")
	if piID == "" {
		return response.Error(c, fiber.StatusBadRequest, "payment intent id is required")
	}
	pi, err := h.svc.GetPaymentIntent(c.Context(), pid, piID)
	if err != nil {
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Payment intent retrieved", pi)
}

// CapturePaymentIntent captures a manually-authorized PaymentIntent.
//
// POST /v1/stripe/payment-intents/:piId/capture
func (h *SDKStripeHandler) CapturePaymentIntent(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	piID := c.Params("piId")
	if piID == "" {
		return response.Error(c, fiber.StatusBadRequest, "payment intent id is required")
	}
	var req stripedto.CapturePaymentIntentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.StripePaymentIntentID = piID
	slog.Debug("stripe SDK: capture payment intent", "project_id", pid, "pi_id", piID)
	pi, err := h.svc.CapturePaymentIntent(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: capture failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Payment intent captured", pi)
}

// CancelPaymentIntent cancels an uncaptured PaymentIntent.
//
// POST /v1/stripe/payment-intents/:piId/cancel
func (h *SDKStripeHandler) CancelPaymentIntent(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	piID := c.Params("piId")
	if piID == "" {
		return response.Error(c, fiber.StatusBadRequest, "payment intent id is required")
	}
	req := stripedto.CancelPaymentIntentRequest{StripePaymentIntentID: piID}
	slog.Debug("stripe SDK: cancel payment intent", "project_id", pid, "pi_id", piID)
	pi, err := h.svc.CancelPaymentIntent(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: cancel failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Payment intent cancelled", pi)
}

// ── Customer ──────────────────────────────────────────────────────────────────

// CreateCustomer creates a Stripe Customer object.
//
// POST /v1/stripe/customers
func (h *SDKStripeHandler) CreateCustomer(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	var req stripedto.CreateCustomerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	slog.Debug("stripe SDK: create customer", "project_id", pid, "email", req.Email)
	cust, err := h.svc.CreateCustomer(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: create customer failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "Customer created", cust)
}

// GetCustomer retrieves a Stripe Customer by its Stripe customer ID.
//
// GET /v1/stripe/customers/:customerId
func (h *SDKStripeHandler) GetCustomer(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	customerID := c.Params("customerId")
	if customerID == "" {
		return response.Error(c, fiber.StatusBadRequest, "customer id is required")
	}
	cust, err := h.svc.GetCustomer(c.Context(), pid, customerID)
	if err != nil {
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Customer retrieved", cust)
}

// ── SetupIntent ───────────────────────────────────────────────────────────────

// CreateSetupIntent creates a SetupIntent for saving a payment method without charging.
//
// POST /v1/stripe/setup-intents
//
// Returns client_secret — pass to initPaymentSheet(setupIntentClientSecret: ...).
// Use this for an "Add Payment Method" screen before any purchase.
func (h *SDKStripeHandler) CreateSetupIntent(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	var req stripedto.CreateSetupIntentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	slog.Debug("stripe SDK: create setup intent", "project_id", pid, "customer_id", req.StripeCustomerID)
	si, err := h.svc.CreateSetupIntent(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: create setup intent failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "Setup intent created", si)
}

// ── CheckoutSession ───────────────────────────────────────────────────────────

// CreateCheckoutSession creates a Stripe Checkout Session and returns its URL.
//
// POST /v1/stripe/checkout-sessions
//
// Returns url — redirect the browser or WebView to this URL.
// Do not fulfill the order on the browser redirect to success_url alone —
// poll GET /v1/stripe/checkout-sessions/:csId to confirm the session status.
func (h *SDKStripeHandler) CreateCheckoutSession(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	var req stripedto.CreateCheckoutSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	slog.Debug("stripe SDK: create checkout session", "project_id", pid, "mode", req.Mode)
	cs, err := h.svc.CreateCheckoutSession(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: create checkout session failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "Checkout session created", cs)
}

// ── Refund ────────────────────────────────────────────────────────────────────

// Refund issues a full or partial refund against a PaymentIntent.
//
// POST /v1/stripe/refund
//
// If amount_minor is omitted or null, a full refund is issued.
// The order_id is used as the idempotency key — safe to retry.
func (h *SDKStripeHandler) Refund(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	var req stripedto.RefundRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	slog.Debug("stripe SDK: refund", "project_id", pid,
		"pi_id", req.StripePaymentIntentID, "amount_minor", req.AmountMinor)
	ref, err := h.svc.Refund(c.Context(), pid, req)
	if err != nil {
		slog.Warn("stripe SDK: refund failed", "error", err)
		return mapSDKErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Refund issued", ref)
}

