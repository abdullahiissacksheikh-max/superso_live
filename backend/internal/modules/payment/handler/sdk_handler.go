// Package paymenthandler — SDK handler for external application payment operations.
//
// External apps call these endpoints with their project API key (x-api-key header).
// Credentials are never exposed; the Superso backend is the sole intermediary to WaafiPay.
//
// Binding pipeline for every operation:
//
//  1. Read raw body (c.Body())
//  2. slog.Debug log — incoming payload
//  3. json.Unmarshal into flexible SDK DTO (accepts snake_case, camelCase, string/number amounts)
//     – FlexFloat64 handles "0.01" (string) and 0.01 (number) transparently
//     – Field aliases resolved by separate struct fields with different json tags
//  4. .Normalize() — resolve aliases, produce canonical internal DTO
//  5. slog.Debug log — normalized DTO
//  6. Pass canonical DTO to service (service runs business validation)
//  7. If validation fails, slog.Warn log with exact error
package paymenthandler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
	"superso.io/core/pkg/response"
)

// StripeGatewayProvider is a minimal interface satisfied by *stripeservice.StripeService.
// Defined here so the payment handler does not import the stripe module directly.
//
// notFound is true when no gateway row exists for the project (HTTP 404).
// err is non-nil only for unexpected failures (DB error, etc.) — HTTP 500.
// Both notFound and err can never be true at the same time.
type StripeGatewayProvider interface {
	GetPublicGatewayConfig(ctx context.Context, projectID uuid.UUID) (publishableKey, environment, status string, notFound bool, err error)
}

// SDKPaymentHandler handles all external SDK payment requests.
type SDKPaymentHandler struct {
	inner    *PaymentHandler
	stripeGw StripeGatewayProvider // may be nil if no Stripe module is wired
}

// NewSDKPaymentHandler creates an SDKPaymentHandler backed by the same PaymentService.
// stripeGw is optional — pass nil to disable Stripe gateway discovery.
func NewSDKPaymentHandler(inner *PaymentHandler, stripeGw StripeGatewayProvider) *SDKPaymentHandler {
	return &SDKPaymentHandler{inner: inner, stripeGw: stripeGw}
}

// sdkProjectID reads the project UUID from Fiber locals set by APIKeyMiddleware.
func sdkProjectID(c *fiber.Ctx) (uuid.UUID, error) {
	pid := extMiddleware.GetProjectID(c)
	if pid == uuid.Nil {
		return uuid.Nil, fiber.ErrUnauthorized
	}
	return pid, nil
}

// bindSDK unmarshals the raw body into dst and logs the incoming payload.
// Returns the exact json.Unmarshal error so callers can surface a meaningful message.
func bindSDK(c *fiber.Ctx, op string, dst interface{}) error {
	body := c.Body()
	slog.Debug("payment SDK: incoming payload", "op", op, "body", string(body))
	if err := json.Unmarshal(body, dst); err != nil {
		slog.Warn("payment SDK: bind error", "op", op, "error", err)
		return err
	}
	return nil
}

// ── Direct API operations ─────────────────────────────────────────────────────

// Purchase charges the customer's mobile wallet.
//
// POST /v1/payment/purchase
//
// Accepted phone aliases   : phone | account_no | accountNo | customer_phone | customerPhone
// Accepted reference aliases: reference_id | referenceId | invoice_id | invoiceId
// Accepted amount formats  : "0.01" (JSON string) or 0.01 (JSON number)
func (h *SDKPaymentHandler) Purchase(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKPurchaseRequest
	if err := bindSDK(c, "purchase", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "purchase",
		"phone", req.Phone, "amount", req.Amount,
		"currency", req.Currency, "reference_id", req.ReferenceID,
		"invoice_id", req.InvoiceID)

	result, err := h.inner.svc.Purchase(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "purchase", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Purchase successful", result)
}

// Reversal reverses a purchase within 24 hours.
//
// POST /v1/payment/reversal
//
// Accepted transaction aliases: transaction_id | transactionId
func (h *SDKPaymentHandler) Reversal(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKReversalRequest
	if err := bindSDK(c, "reversal", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "reversal", "transaction_id", req.TransactionID)

	result, err := h.inner.svc.Reversal(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "reversal", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Reversal successful", result)
}

// Refund refunds a completed transaction (full or partial).
//
// POST /v1/payment/refund
//
// Accepted transaction aliases: transaction_id | transactionId
// Accepted reference aliases  : reference_id | referenceId
// Accepted amount formats     : "0.01" (JSON string) or 0.01 (JSON number)
func (h *SDKPaymentHandler) Refund(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKRefundRequest
	if err := bindSDK(c, "refund", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "refund",
		"transaction_id", req.TransactionID, "amount", req.Amount)

	result, err := h.inner.svc.Refund(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "refund", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Refund successful", result)
}

// Preauthorize reserves funds without deducting them.
//
// POST /v1/payment/preauthorize
//
// Accepted phone aliases   : phone | account_no | accountNo | customer_phone | customerPhone
// Accepted reference aliases: reference_id | referenceId
// Accepted amount formats  : "0.01" (JSON string) or 0.01 (JSON number)
func (h *SDKPaymentHandler) Preauthorize(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKPreauthorizeRequest
	if err := bindSDK(c, "preauthorize", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "preauthorize",
		"phone", req.Phone, "amount", req.Amount, "currency", req.Currency)

	result, err := h.inner.svc.Preauthorize(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "preauthorize", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Preauthorization successful", result)
}

// Commit captures a preauthorized hold.
//
// POST /v1/payment/commit
//
// Accepted transaction aliases: transaction_id | transactionId
func (h *SDKPaymentHandler) Commit(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKCommitRequest
	if err := bindSDK(c, "commit", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "commit", "transaction_id", req.TransactionID)

	result, err := h.inner.svc.Commit(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "commit", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Commit successful", result)
}

// CancelHold releases a preauthorized hold.
//
// POST /v1/payment/cancel
//
// Accepted transaction aliases: transaction_id | transactionId
func (h *SDKPaymentHandler) CancelHold(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKCancelRequest
	if err := bindSDK(c, "cancel", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "cancel", "transaction_id", req.TransactionID)

	result, err := h.inner.svc.Cancel(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "cancel", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Hold cancelled", result)
}

// HPPPurchase creates a Hosted Payment Page session and returns the HPP URL.
//
// POST /v1/payment/hpp/purchase
//
// Accepted phone aliases   : phone | account_no | accountNo | customer_phone | customerPhone
// Accepted reference aliases: reference_id | referenceId | invoice_id | invoiceId
// Accepted amount formats  : "0.01" (JSON string) or 0.01 (JSON number)
func (h *SDKPaymentHandler) HPPPurchase(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var raw paymentdto.SDKHPPPurchaseRequest
	if err := bindSDK(c, "hpp/purchase", &raw); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body: "+err.Error())
	}

	req := raw.Normalize()
	slog.Debug("payment SDK: normalized", "op", "hpp/purchase",
		"phone", req.Phone, "amount", req.Amount, "reference_id", req.ReferenceID)

	result, err := h.inner.svc.HPPPurchase(c.Context(), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "hpp/purchase", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "HPP session created", result)
}

// GetTransaction retrieves a transaction by its internal ID.
//
// GET /v1/payment/transaction/:id
func (h *SDKPaymentHandler) GetTransaction(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	tid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid transaction id")
	}
	t, err := h.inner.svc.GetTransaction(c.Context(), pid, tid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Transaction retrieved", t)
}

// GetStatus performs a transaction lookup via WaafiPay and returns live status.
//
// GET /v1/payment/status?reference_id=X or ?transaction_id=X
func (h *SDKPaymentHandler) GetStatus(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	req := paymentdto.TransactionLookupRequest{
		ReferenceID:   c.Query("reference_id"),
		TransactionID: c.Query("transaction_id"),
	}
	result, err := h.inner.svc.TransactionLookup(c.Context(), pid, req)
	if err != nil {
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Status retrieved", result)
}

// GetGatewayConfig returns the public configuration for a specific payment gateway.
//
// GET /v1/payment/gateway?gateway=stripe
// GET /v1/payment/gateway?gateway=waafipay
//
// Authentication: X-API-Key (read scope).
//
// The ?gateway= parameter tells the backend which gateway table to query.
// Multiple gateways can be active simultaneously for the same project — the external
// SDK chooses which gateway it intends to use; the backend returns only that gateway's
// configuration without affecting any other gateway.
//
// No credentials, encrypted keys, or merchant secrets are ever included in the response.
// publishable_key is returned only for Stripe (it is designed to be public).
//
// When ?gateway= is omitted, the endpoint preserves backward-compatible behaviour:
// WaafiPay is checked first; if not active, Stripe is checked.
//
// Future gateways (paypal, mpesa, razorpay, etc.) are handled by extending the switch
// below once the corresponding module is implemented.
func (h *SDKPaymentHandler) GetGatewayConfig(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	requested := strings.ToLower(strings.TrimSpace(c.Query("gateway")))
	slog.Debug("payment/gateway: request", "project_id", pid, "gateway_param", requested)

	switch requested {
	case paymentmodel.GatewayStripe:
		return h.serveStripeGateway(c, pid)
	case paymentmodel.GatewayWaafipay:
		return h.serveWaafiGateway(c, pid)
	case "":
		// Backward-compatible: no ?gateway= param — WaafiPay → Stripe priority.
		return h.serveDefaultGateway(c, pid)
	default:
		return response.Error(c, fiber.StatusBadRequest,
			fmt.Sprintf("unsupported gateway %q — valid values: 'stripe', 'waafipay'", requested))
	}
}

// serveWaafiGateway queries the payment_gateways table and returns WaafiPay public config.
// No API keys, HPP keys, or merchant credentials are ever included in the response.
func (h *SDKPaymentHandler) serveWaafiGateway(c *fiber.Ctx, pid uuid.UUID) error {
	gw, err := h.inner.svc.GetGateway(c.Context(), pid)
	if err != nil {
		if errors.Is(err, paymenterrors.ErrGatewayNotFound) {
			return response.Error(c, fiber.StatusNotFound,
				"WaafiPay gateway is not configured for this project — save credentials in the dashboard first")
		}
		slog.Error("payment/gateway: waafipay DB error", "project_id", pid, "error", err)
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	slog.Debug("payment/gateway: waafipay found", "project_id", pid, "status", gw.Status, "env", gw.Environment)
	return response.Success(c, fiber.StatusOK, "Gateway configuration", &paymentdto.PublicGatewayResponse{
		Active:      gw.Status == paymentmodel.GatewayStatusActive,
		Gateway:     paymentmodel.GatewayWaafipay,
		Environment: gw.Environment,
	})
}

// serveStripeGateway queries the stripe_gateways table and returns Stripe public config.
// Only publishable_key is returned — restricted keys and webhook secrets are never exposed.
func (h *SDKPaymentHandler) serveStripeGateway(c *fiber.Ctx, pid uuid.UUID) error {
	if h.stripeGw == nil {
		return response.Error(c, fiber.StatusNotFound,
			"Stripe gateway is not configured for this project — save credentials in the dashboard first")
	}
	pubKey, env, status, notFound, err := h.stripeGw.GetPublicGatewayConfig(c.Context(), pid)
	if err != nil {
		slog.Error("payment/gateway: stripe DB error", "project_id", pid, "error", err)
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	if notFound {
		return response.Error(c, fiber.StatusNotFound,
			"Stripe gateway is not configured for this project — save credentials in the dashboard first")
	}
	slog.Debug("payment/gateway: stripe found", "project_id", pid, "status", status, "env", env)
	return response.Success(c, fiber.StatusOK, "Gateway configuration", &paymentdto.PublicGatewayResponse{
		Active:         status == paymentmodel.GatewayStatusActive,
		Gateway:        paymentmodel.GatewayStripe,
		Environment:    env,
		PublishableKey: pubKey,
	})
}

// serveDefaultGateway preserves backward-compatible behaviour when no ?gateway= param
// is supplied. Checks WaafiPay first; falls through to Stripe if WaafiPay is not active.
func (h *SDKPaymentHandler) serveDefaultGateway(c *fiber.Ctx, pid uuid.UUID) error {
	waafiGw, waafiErr := h.inner.svc.GetGateway(c.Context(), pid)
	if waafiErr == nil && waafiGw.Status == paymentmodel.GatewayStatusActive {
		return response.Success(c, fiber.StatusOK, "Active gateway configuration", &paymentdto.PublicGatewayResponse{
			Active:      true,
			Gateway:     paymentmodel.GatewayWaafipay,
			Environment: waafiGw.Environment,
		})
	}

	if h.stripeGw != nil {
		pubKey, env, status, _, stripeErr := h.stripeGw.GetPublicGatewayConfig(c.Context(), pid)
		if stripeErr == nil && status == paymentmodel.GatewayStatusActive {
			return response.Success(c, fiber.StatusOK, "Active gateway configuration", &paymentdto.PublicGatewayResponse{
				Active:         true,
				Gateway:        paymentmodel.GatewayStripe,
				Environment:    env,
				PublishableKey: pubKey,
			})
		}
	}

	if errors.Is(waafiErr, paymenterrors.ErrGatewayNotFound) {
		return response.Error(c, fiber.StatusNotFound, "no payment gateway configured for this project")
	}
	return response.Error(c, fiber.StatusServiceUnavailable,
		"no active payment gateway configured — enable a gateway in the dashboard first")
}

// ── SDK error mapper ──────────────────────────────────────────────────────────

// mapSDKErr maps service errors to HTTP responses for SDK consumers.
// When result is non-nil (WaafiPay responded but declined), it is included in the body.
// Uses errors.Is so wrapped errors (fmt.Errorf("%w", sentinel)) are matched correctly.
func mapSDKErr(c *fiber.Ctx, err error, result interface{}) error {
	switch {
	case errors.Is(err, paymenterrors.ErrGatewayNotFound),
		errors.Is(err, paymenterrors.ErrTransactionNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, paymenterrors.ErrGatewayNotActive),
		errors.Is(err, paymenterrors.ErrCredentialsNotSet),
		errors.Is(err, paymenterrors.ErrHPPCredentialsNotSet),
		errors.Is(err, paymenterrors.ErrInvalidAPIURL):
		return response.Error(c, fiber.StatusServiceUnavailable, err.Error())
	case errors.Is(err, paymenterrors.ErrMissingPhone),
		errors.Is(err, paymenterrors.ErrMissingAmount),
		errors.Is(err, paymenterrors.ErrInvalidAmount),
		errors.Is(err, paymenterrors.ErrMissingReference),
		errors.Is(err, paymenterrors.ErrMissingTransaction),
		errors.Is(err, paymenterrors.ErrInvalidCurrency):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, paymenterrors.ErrWaafiDeclined),
		errors.Is(err, paymenterrors.ErrWaafiTimeout),
		errors.Is(err, paymenterrors.ErrWaafiCancelled):
		// Include the partial result (status, transaction_id, etc.) with the error.
		if result != nil {
			return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
				"data":    result,
			})
		}
		return response.Error(c, fiber.StatusPaymentRequired, err.Error())
	case errors.Is(err, paymenterrors.ErrWaafiAPIError):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}
