// Package paymenthandler provides HTTP handlers for the Payment Gateways admin dashboard API.
package paymenthandler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentservice "superso.io/core/internal/modules/payment/service"
	"superso.io/core/pkg/response"
)

// PaymentHandler handles all admin dashboard payment requests.
type PaymentHandler struct {
	svc paymentservice.PaymentService
}

// NewPaymentHandler creates a PaymentHandler.
func NewPaymentHandler(svc paymentservice.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func projectID(c *fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("projectId"))
}

func pagination(c *fiber.Ctx) (int, int) {
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}
	return limit, offset
}

func mapErr(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, paymenterrors.ErrGatewayNotFound),
		errors.Is(err, paymenterrors.ErrTransactionNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, paymenterrors.ErrGatewayNotActive),
		errors.Is(err, paymenterrors.ErrCredentialsNotSet),
		errors.Is(err, paymenterrors.ErrHPPCredentialsNotSet):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, paymenterrors.ErrMissingPhone),
		errors.Is(err, paymenterrors.ErrMissingAmount),
		errors.Is(err, paymenterrors.ErrInvalidAmount),
		errors.Is(err, paymenterrors.ErrMissingReference),
		errors.Is(err, paymenterrors.ErrMissingTransaction),
		errors.Is(err, paymenterrors.ErrInvalidEnvironment),
		errors.Is(err, paymenterrors.ErrInvalidGateway),
		errors.Is(err, paymenterrors.ErrInvalidCurrency),
		errors.Is(err, paymenterrors.ErrInvalidAPIURL):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, paymenterrors.ErrWaafiDeclined),
		errors.Is(err, paymenterrors.ErrWaafiTimeout),
		errors.Is(err, paymenterrors.ErrWaafiCancelled):
		return response.Error(c, fiber.StatusPaymentRequired, err.Error())
	case errors.Is(err, paymenterrors.ErrWaafiAPIError):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// ── Gateway configuration ─────────────────────────────────────────────────────

// SaveGateway creates or updates the WaafiPay gateway configuration.
//
// POST /api/v1/projects/:projectId/payment/gateway
func (h *PaymentHandler) SaveGateway(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req paymentdto.SaveGatewayRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	gw, err := h.svc.SaveGateway(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Gateway saved successfully", gw)
}

// GetGateway returns the WaafiPay gateway configuration (credentials redacted).
//
// GET /api/v1/projects/:projectId/payment/gateway
func (h *PaymentHandler) GetGateway(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	gw, err := h.svc.GetGateway(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Gateway retrieved", gw)
}

// ListGateways returns all configured gateways for the project.
//
// GET /api/v1/projects/:projectId/payment/gateways
func (h *PaymentHandler) ListGateways(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	gws, err := h.svc.ListGateways(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Gateways retrieved", gws)
}

// UpdateGatewayStatus enables or disables the gateway.
//
// PATCH /api/v1/projects/:projectId/payment/gateway/status
func (h *PaymentHandler) UpdateGatewayStatus(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var req paymentdto.UpdateGatewayStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.UpdateGatewayStatus(c.UserContext(), pid, req); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Gateway status updated", nil)
}

// CheckGatewayHealth runs a connectivity probe and returns updated health status.
//
// GET /api/v1/projects/:projectId/payment/gateway/health
func (h *PaymentHandler) CheckGatewayHealth(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	gw, err := h.svc.CheckGatewayHealth(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Health check complete", gw)
}

// DeleteGateway removes the gateway configuration and all associated data.
//
// DELETE /api/v1/projects/:projectId/payment/gateway
func (h *PaymentHandler) DeleteGateway(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	if err := h.svc.DeleteGateway(c.UserContext(), pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Gateway deleted", nil)
}

// ── Transactions ──────────────────────────────────────────────────────────────

// GetTransaction retrieves a single payment transaction by ID.
//
// GET /api/v1/projects/:projectId/payment/transactions/:transactionId
func (h *PaymentHandler) GetTransaction(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	tid, err := uuid.Parse(c.Params("transactionId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid transaction id")
	}
	t, err := h.svc.GetTransaction(c.UserContext(), pid, tid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Transaction retrieved", t)
}

// ListTransactions returns a paginated list of payment transactions.
//
// GET /api/v1/projects/:projectId/payment/transactions
func (h *PaymentHandler) ListTransactions(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := pagination(c)
	f := paymentdto.TransactionFilter{
		Operation: c.Query("operation"),
		Status:    c.Query("status"),
		Limit:     limit,
		Offset:    offset,
	}
	txs, total, err := h.svc.ListTransactions(c.UserContext(), pid, f)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Transactions retrieved", fiber.Map{
		"transactions": txs,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// ── Logs & Analytics ──────────────────────────────────────────────────────────

// ListLogs returns the outbound payment API audit log.
//
// GET /api/v1/projects/:projectId/payment/logs
func (h *PaymentHandler) ListLogs(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	limit, offset := pagination(c)
	f := paymentdto.LogFilter{
		Operation: c.Query("operation"),
		Status:    c.Query("status"),
		Limit:     limit,
		Offset:    offset,
	}
	logs, total, err := h.svc.ListLogs(c.UserContext(), pid, f)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Logs retrieved", fiber.Map{
		"logs":   logs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetAnalytics returns aggregated payment analytics for the project.
//
// GET /api/v1/projects/:projectId/payment/analytics
func (h *PaymentHandler) GetAnalytics(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	a, err := h.svc.GetAnalytics(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Analytics retrieved", a)
}

// GetCallbackHosts returns the HPP callback host allowlist.
//
// GET /api/v1/projects/:projectId/payment/gateway/callback-hosts
func (h *PaymentHandler) GetCallbackHosts(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	hosts, err := h.svc.GetCallbackHosts(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Callback hosts retrieved", fiber.Map{"hosts": hosts})
}

// SetCallbackHosts replaces the HPP callback host allowlist.
//
// PUT /api/v1/projects/:projectId/payment/gateway/callback-hosts  {"hosts": ["shop.example.com", "*.example.com"]}
func (h *PaymentHandler) SetCallbackHosts(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	var body struct {
		Hosts []string `json:"hosts"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	hosts, err := h.svc.SetCallbackHosts(c.UserContext(), pid, body.Hosts)
	if err != nil {
		if errors.Is(err, paymenterrors.ErrCallbackHostNotAllowed) {
			return response.CodedError(c, fiber.StatusUnprocessableEntity, "INVALID_CALLBACK_HOST", "callback hosts must be host names such as shop.example.com or *.example.com (at most 20)")
		}
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Callback hosts saved", fiber.Map{"hosts": hosts})
}
