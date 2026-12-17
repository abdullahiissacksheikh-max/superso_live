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
	paymentservice "superso.io/core/internal/modules/payment/service"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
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
	slog.Debug("payment SDK: incoming payload", "op", op, "bytes", len(body))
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
	if raw.Order != nil {
		amt, oerr := ResolveOrder(c, pid, raw.Order.Collection, raw.Order.DocID)
		if oerr != nil {
			return mapSDKErr(c, oerr, nil)
		}
		req.Amount = amt.Amount
		if amt.Currency != "" {
			req.Currency = amt.Currency
		}
	}
	slog.Debug("payment SDK: normalized", "op", "purchase",
		"phone", paymentservice.MaskPhone(req.Phone), "amount", req.Amount,
		"currency", req.Currency, "reference_id", req.ReferenceID,
		"invoice_id", req.InvoiceID)

	if err := chargeRateLimit(pid, req.Phone, callMeta(c)); err != nil {
		return mapSDKErr(c, err, nil)
	}
	result, err := h.inner.svc.Purchase(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "purchase", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Purchase request processed", result)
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

	result, err := h.inner.svc.Reversal(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "reversal", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Reversal request processed", result)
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

	result, err := h.inner.svc.Refund(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "refund", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Refund request processed", result)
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
	if raw.Order != nil {
		amt, oerr := ResolveOrder(c, pid, raw.Order.Collection, raw.Order.DocID)
		if oerr != nil {
			return mapSDKErr(c, oerr, nil)
		}
		req.Amount = amt.Amount
		if amt.Currency != "" {
			req.Currency = amt.Currency
		}
	}
	slog.Debug("payment SDK: normalized", "op", "preauthorize",
		"phone", paymentservice.MaskPhone(req.Phone), "amount", req.Amount, "currency", req.Currency)

	if err := chargeRateLimit(pid, req.Phone, callMeta(c)); err != nil {
		return mapSDKErr(c, err, nil)
	}
	result, err := h.inner.svc.Preauthorize(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "preauthorize", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Preauthorization request processed", result)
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

	result, err := h.inner.svc.Commit(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "commit", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Commit request processed", result)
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

	result, err := h.inner.svc.Cancel(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
	if err != nil {
		slog.Warn("payment SDK: service error", "op", "cancel", "error", err)
		return mapSDKErr(c, err, result)
	}
	return response.Success(c, fiber.StatusOK, "Cancellation request processed", result)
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
	if raw.Order != nil {
		amt, oerr := ResolveOrder(c, pid, raw.Order.Collection, raw.Order.DocID)
		if oerr != nil {
			return mapSDKErr(c, oerr, nil)
		}
		req.Amount = amt.Amount
		if amt.Currency != "" {
			req.Currency = amt.Currency
		}
	}
	slog.Debug("payment SDK: normalized", "op", "hpp/purchase",
		"phone", paymentservice.MaskPhone(req.Phone), "amount", req.Amount, "reference_id", req.ReferenceID)

	if err := chargeRateLimit(pid, req.Phone, callMeta(c)); err != nil {
		return mapSDKErr(c, err, nil)
	}
	result, err := h.inner.svc.HPPPurchase(paymentservice.WithCallMeta(c.UserContext(), callMeta(c)), pid, req)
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
	t, err := h.inner.svc.GetTransaction(c.UserContext(), pid, tid)
	if err != nil {
		return mapErr(c, err)
	}
	m := callMeta(c)
	if !canRead(c, m, t.UserID) {
		return mapErr(c, paymenterrors.ErrTransactionNotFound)
	}
	return response.Success(c, fiber.StatusOK, "Transaction retrieved", publicTransaction(t, m.Trusted))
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
	m := callMeta(c)
	if !m.Trusted {
		// Only transactions recorded in this project, and never another
		// signed-in user's (ARCH-07; see canRead). Trusted server keys may look up
		// any merchant transaction.
		local, lerr := h.inner.svc.LocalTransaction(c.UserContext(), pid, req.ReferenceID, req.TransactionID)
		if lerr != nil || !canRead(c, m, local.UserID) {
			return mapSDKErr(c, paymenterrors.ErrTransactionNotFound, nil)
		}
		// Ask the provider only about the local row (never forward an
		// identifier the ownership check did not cover).
		req = paymentdto.TransactionLookupRequest{ReferenceID: local.ReferenceID, TransactionID: local.TransactionID}
	}
	result, err := h.inner.svc.TransactionLookup(paymentservice.WithCallMeta(c.UserContext(), m), pid, req)
	if err != nil {
		return mapSDKErr(c, err, publicResult(result, m.Trusted))
	}
	return response.Success(c, fiber.StatusOK, "Status retrieved", publicResult(result, m.Trusted))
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
	gw, err := h.inner.svc.GetGateway(c.UserContext(), pid)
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
	pubKey, env, status, notFound, err := h.stripeGw.GetPublicGatewayConfig(c.UserContext(), pid)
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
	waafiGw, waafiErr := h.inner.svc.GetGateway(c.UserContext(), pid)
	if waafiErr == nil && waafiGw.Status == paymentmodel.GatewayStatusActive {
		return response.Success(c, fiber.StatusOK, "Active gateway configuration", &paymentdto.PublicGatewayResponse{
			Active:      true,
			Gateway:     paymentmodel.GatewayWaafipay,
			Environment: waafiGw.Environment,
		})
	}

	if h.stripeGw != nil {
		pubKey, env, status, _, stripeErr := h.stripeGw.GetPublicGatewayConfig(c.UserContext(), pid)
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
	case errors.Is(err, paymenterrors.ErrInvalidTransactionState):
		return response.CodedError(c, fiber.StatusConflict, "INVALID_TRANSACTION_STATE", err.Error())
	case errors.Is(err, paymenterrors.ErrRefundExceedsOriginal):
		return response.CodedError(c, fiber.StatusUnprocessableEntity, "REFUND_EXCEEDS_ORIGINAL", err.Error())
	case errors.Is(err, paymenterrors.ErrCurrencyMismatch):
		return response.CodedError(c, fiber.StatusUnprocessableEntity, "CURRENCY_MISMATCH", err.Error())
	case errors.Is(err, paymenterrors.ErrIdempotencyKeyReused):
		return response.CodedError(c, fiber.StatusConflict, "IDEMPOTENCY_KEY_REUSED", err.Error())
	case errors.Is(err, paymenterrors.ErrIdempotencyInProgress):
		return response.CodedError(c, fiber.StatusConflict, "IN_PROGRESS", err.Error())
	case errors.Is(err, paymenterrors.ErrPersistence):
		return response.CodedError(c, fiber.StatusServiceUnavailable, "PAYMENT_NOT_RECORDED", err.Error())
	case errors.Is(err, paymenterrors.ErrCallbackHostNotAllowed):
		return response.CodedError(c, fiber.StatusUnprocessableEntity, "CALLBACK_HOST_NOT_ALLOWED", err.Error())
	case errors.Is(err, paymenterrors.ErrRateLimited):
		return response.CodedError(c, fiber.StatusTooManyRequests, "RATE_LIMITED", err.Error())
	case errors.Is(err, paymenterrors.ErrOrderNotPayable):
		return response.CodedError(c, fiber.StatusUnprocessableEntity, "ORDER_NOT_PAYABLE", err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// ── ARCH-07 helpers ────────────────────────────────────────────────────────────

// PaymentServerScope is the exact API key scope that authorizes merchant-side
// payment mutations (refund, reversal, commit, cancel, Stripe capture/cancel/
// refund). The ordinary read/write/delete hierarchy never implies it, and
// users:admin does not satisfy it.
const PaymentServerScope = "payments:server"

func hasScope(perms []string, scope string) bool {
	for _, p := range perms {
		if p == scope {
			return true
		}
	}
	return false
}

// callMeta builds the caller context from the request locals.
func callMeta(c *fiber.Ctx) paymentservice.CallMeta {
	m := paymentservice.CallMeta{IdempotencyKey: strings.TrimSpace(c.Get("Idempotency-Key"))}
	if uid, ok := c.Locals(extMiddleware.LocalUserID).(string); ok && uid != "" {
		m.UserID = uid
		m.Actor = "user:" + uid
	}
	if k := extMiddleware.GetAPIKey(c); k != nil {
		m.Trusted = hasScope(k.Permissions, PaymentServerScope) || k.TrustedServer
		if m.Actor == "" {
			m.Actor = "key:" + k.ID.String()
		}
	}
	return m
}

// RequirePaymentServer gates merchant-side mutations behind the
// payments:server scope (AUD-006). Runs after the API key middleware.
func RequirePaymentServer() fiber.Handler {
	return func(c *fiber.Ctx) error {
		k := extMiddleware.GetAPIKey(c)
		if k == nil {
			return response.CodedError(c, fiber.StatusUnauthorized, "INVALID_API_KEY", "Invalid or expired API key")
		}
		if hasScope(k.Permissions, PaymentServerScope) || k.TrustedServer {
			return c.Next()
		}
		// ARCH-08: a signed-in user whom the project's payments.merchant
		// policy allows (e.g. a role in the project's own role collection).
		if uid, _ := c.Locals(extMiddleware.LocalUserID).(string); uid != "" {
			if chk := authz.Default(); chk != nil {
				if d, err := chk.Check(c.UserContext(), k.ProjectID, authz.PolicyPaymentsMerchant, authz.Subject{UserID: uid}); err == nil && d.Allowed {
					return c.Next()
				}
			}
		}
		return response.CodedErrorWithDetails(c, fiber.StatusForbidden, "TRUSTED_KEY_REQUIRED",
			"this payment operation requires a trusted server key",
			map[string]interface{}{"required_permission": PaymentServerScope})
	}
}

// publicTransaction hides provider raw data and the full phone number from
// non-trusted callers.
func publicTransaction(t *paymentmodel.PaymentTransaction, trusted bool) *paymentmodel.PaymentTransaction {
	if t == nil || trusted {
		return t
	}
	cp := *t
	cp.RawResponse = nil
	cp.Phone = paymentservice.MaskPhone(t.Phone)
	cp.Actor = ""
	return &cp
}

func publicResult(r *paymentdto.PaymentResult, trusted bool) *paymentdto.PaymentResult {
	if r == nil || trusted {
		return r
	}
	cp := *r
	cp.Raw = nil
	cp.Phone = paymentservice.MaskPhone(r.Phone)
	return &cp
}

// chargeRateLimit bounds charge-initiating requests (wallet prompts) per
// project and per destination phone. In-process (single API instance).
func chargeRateLimit(projectID uuid.UUID, phone string, m paymentservice.CallMeta) error {
	now := time.Now()
	if !m.Trusted && !chargeLimiter.allow("p:"+projectID.String(), 120, time.Minute, now) {
		return paymenterrors.ErrRateLimited
	}
	if m.UserID != "" && !chargeLimiter.allow("u:"+projectID.String()+":"+m.UserID, 10, 10*time.Minute, now) {
		return paymenterrors.ErrRateLimited
	}
	if digits := phoneDigits(phone); digits != "" && !chargeLimiter.allow("n:"+projectID.String()+":"+digits, 5, 10*time.Minute, now) {
		return paymenterrors.ErrRateLimited
	}
	return nil
}

// phoneDigits keeps the last 9 digits so "+252 61 1234567", "252611234567"
// and "0611234567" share one counter.
func phoneDigits(p string) string {
	var b []byte
	for i := 0; i < len(p); i++ {
		if p[i] >= '0' && p[i] <= '9' {
			b = append(b, p[i])
		}
	}
	if len(b) > 9 {
		b = b[len(b)-9:]
	}
	return string(b)
}

// CallerMeta exposes the caller context to the Stripe SDK handler.
func CallerMeta(c *fiber.Ctx) paymentservice.CallMeta { return callMeta(c) }

// CanRead is canRead for the Stripe SDK handler.
func CanRead(c *fiber.Ctx, m paymentservice.CallMeta, owner string) bool { return canRead(c, m, owner) }

// canRead applies the read rule for payment records (ARCH-07, transition
// ended by owner decision 2026-12-08): trusted server keys and payments:server
// keys read everything; a payment made without a user token (owner "") stays
// readable with the project key; a user's payment is readable only by that
// user or by a signed-in user allowed by the payments.merchant policy. A
// public key without a user token can no longer read a user's payment.
func canRead(c *fiber.Ctx, m paymentservice.CallMeta, owner string) bool {
	if m.Trusted || owner == "" || owner == m.UserID {
		return true
	}
	if m.UserID == "" {
		slog.Info("payment: key-only read of a user's payment refused", "path", c.Route().Path)
		return false
	}
	if k := extMiddleware.GetAPIKey(c); k != nil {
		if chk := authz.Default(); chk != nil {
			if d, err := chk.Check(c.UserContext(), k.ProjectID, authz.PolicyPaymentsMerchant, authz.Subject{UserID: m.UserID}); err == nil && d.Allowed {
				return true
			}
		}
	}
	return false
}

type windowLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

var chargeLimiter = &windowLimiter{hits: map[string][]time.Time{}}

func (l *windowLimiter) allow(key string, limit int, window time.Duration, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.hits) > 50000 {
		// Evict expired windows only; live counters survive a flood.
		for k, ts := range l.hits {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) >= 10*time.Minute {
				delete(l.hits, k)
			}
		}
	}
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

// OrderAmount is a trusted amount read from a protected order document.
type OrderAmount struct {
	Amount      float64 // major units (WaafiPay)
	AmountMinor int64   // minor units (Stripe)
	Currency    string
}

// OrderResolver reads a trusted amount from a database document (T1).
// Wired in cmd/api; nil disables order references (422).
type OrderResolver func(ctx context.Context, projectID uuid.UUID, collection, docID, userID string) (*OrderAmount, error)

var orderResolver OrderResolver

// SetOrderResolver installs the T1 order resolver.
func SetOrderResolver(r OrderResolver) { orderResolver = r }

// ResolveOrder resolves an order reference for the calling user.
func ResolveOrder(c *fiber.Ctx, projectID uuid.UUID, collection, docID string) (*OrderAmount, error) {
	if orderResolver == nil || collection == "" || docID == "" {
		return nil, paymenterrors.ErrOrderNotPayable
	}
	uid, _ := c.Locals(extMiddleware.LocalUserID).(string)
	return orderResolver(c.UserContext(), projectID, collection, docID, uid)
}

// OptionalPayer identifies the end user of an optional access token on
// payment routes (ARCH-07). Unlike the generic optional middleware, an
// invalid or expired token is ignored instead of rejected: 0.5.x SDKs attach
// the stored token automatically, and before ARCH-07 payment routes ignored
// it. Ignoring it only removes the caller's identity (fewer rights).
func OptionalPayer(masterSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return c.Next()
		}
		pid := extMiddleware.GetProjectID(c)
		claims, err := extSvc.NewJWTService(masterSecret, pid).ValidateAccessTokenContext(c.UserContext(), strings.TrimPrefix(auth, "Bearer "))
		if err != nil || claims.ProjectID != pid.String() {
			// Closure review L2 (accepted risk): an invalid/expired token is
			// still ignored, because 0.5.x SDKs attach the stored token
			// automatically and refusing would block their payments. The
			// purchase is then unowned (masked fields for key-only reads).
			slog.Debug("payment: ignoring an invalid access token", "path", c.Route().Path)
			return c.Next()
		}
		c.Locals(extMiddleware.LocalUserID, claims.UserID)
		return c.Next()
	}
}
