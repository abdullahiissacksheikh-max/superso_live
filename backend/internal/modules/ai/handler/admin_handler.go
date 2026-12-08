// Package aihandler provides HTTP handlers for the AI Gateway admin API.
// Admin routes require a valid admin JWT (enforced by middleware).
package aihandler

import (
	"errors"
	"log/slog"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	aidto "superso.io/core/internal/modules/ai/dto"
	aierrors "superso.io/core/internal/modules/ai/errors"
	aimodel "superso.io/core/internal/modules/ai/model"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/pkg/response"
)

// AdminAIHandler handles all admin AI Gateway requests.
type AdminAIHandler struct {
	svc aiservice.AIService
}

// NewAdminAIHandler creates an AdminAIHandler.
func NewAdminAIHandler(svc aiservice.AIService) *AdminAIHandler {
	return &AdminAIHandler{svc: svc}
}

// projectID reads and parses the :projectId route param.
func adminProjectID(c *fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "invalid project id")
	}
	return id, nil
}

// mapAdminErr maps AI service errors to HTTP status codes.
func mapAdminErr(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, aierrors.ErrProviderNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, aierrors.ErrUnsupportedProvider):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, aierrors.ErrProviderDisabled):
		return response.Error(c, fiber.StatusServiceUnavailable, err.Error())
	case errors.Is(err, aierrors.ErrProviderAPIKeyNotSet):
		return response.Error(c, fiber.StatusServiceUnavailable, err.Error())
	case errors.Is(err, aierrors.ErrProviderAPIError),
		errors.Is(err, aierrors.ErrProviderAuthFailed),
		errors.Is(err, aierrors.ErrProviderRateLimited),
		errors.Is(err, aierrors.ErrProviderTimeout):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// ── Providers ─────────────────────────────────────────────────────────────────

// SaveProvider creates or updates a provider configuration.
// POST /api/v1/projects/:projectId/ai/providers
func (h *AdminAIHandler) SaveProvider(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	var req aidto.SaveProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	slog.Debug("ai admin: save provider", "project_id", pid, "provider", req.ProviderName)
	p, err := h.svc.SaveProvider(c.UserContext(), pid, req)
	if err != nil {
		slog.Warn("ai admin: save provider failed", "error", err)
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Provider saved", p)
}

// ListProviders returns all provider configs for a project.
// GET /api/v1/projects/:projectId/ai/providers
func (h *AdminAIHandler) ListProviders(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	providers, err := h.svc.ListProviders(c.UserContext(), pid)
	if err != nil {
		return mapAdminErr(c, err)
	}
	if providers == nil {
		providers = []*aimodel.AIProvider{}
	}
	return response.Success(c, fiber.StatusOK, "Providers retrieved", providers)
}

// GetProvider retrieves a single provider config.
// GET /api/v1/projects/:projectId/ai/providers/:providerName
func (h *AdminAIHandler) GetProvider(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	name := c.Params("providerName")
	p, err := h.svc.GetProvider(c.UserContext(), pid, name)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Provider retrieved", p)
}

// UpdateProviderStatus enables or disables a provider.
// PATCH /api/v1/projects/:projectId/ai/providers/:providerName/status
func (h *AdminAIHandler) UpdateProviderStatus(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	name := c.Params("providerName")
	var req aidto.UpdateProviderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.UpdateProviderStatus(c.UserContext(), pid, name, req.Enabled); err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Provider status updated", nil)
}

// DeleteProvider removes a provider configuration.
// DELETE /api/v1/projects/:projectId/ai/providers/:providerName
func (h *AdminAIHandler) DeleteProvider(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	name := c.Params("providerName")
	if err := h.svc.DeleteProvider(c.UserContext(), pid, name); err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Provider deleted", nil)
}

// TestProvider runs a health check against the live provider API.
// POST /api/v1/projects/:projectId/ai/providers/:providerName/test
func (h *AdminAIHandler) TestProvider(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	name := c.Params("providerName")
	slog.Info("ai admin: testing provider connection", "project_id", pid, "provider", name)
	result, err := h.svc.TestProviderConnection(c.UserContext(), pid, name)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Provider test complete", result)
}

// ── Usage Limits ──────────────────────────────────────────────────────────────

// SaveLimits sets or updates the usage limits for a project.
// POST /api/v1/projects/:projectId/ai/limits
func (h *AdminAIHandler) SaveLimits(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	var req aidto.SaveLimitsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	lim, err := h.svc.SaveLimits(c.UserContext(), pid, req)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Limits saved", lim)
}

// GetLimits retrieves the usage limits for a project.
// GET /api/v1/projects/:projectId/ai/limits
func (h *AdminAIHandler) GetLimits(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	lim, err := h.svc.GetLimits(c.UserContext(), pid)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Limits retrieved", lim)
}

// ── Analytics & Usage ─────────────────────────────────────────────────────────

// GetAnalytics returns aggregated usage statistics.
// GET /api/v1/projects/:projectId/ai/analytics?period=24h|7d|30d|90d
func (h *AdminAIHandler) GetAnalytics(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	period := c.Query("period", "30d")
	analytics, err := h.svc.GetAnalytics(c.UserContext(), pid, period)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Analytics retrieved", analytics)
}

// GetUsageSummary returns today's/this-week's/this-month's token and request counts.
// GET /api/v1/projects/:projectId/ai/usage
func (h *AdminAIHandler) GetUsageSummary(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	summary, err := h.svc.GetUsageSummary(c.UserContext(), pid)
	if err != nil {
		return mapAdminErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Usage summary retrieved", summary)
}

// ListLogs returns paginated usage logs.
// GET /api/v1/projects/:projectId/ai/logs?provider=&model=&success=&limit=&offset=
func (h *AdminAIHandler) ListLogs(c *fiber.Ctx) error {
	pid, err := adminProjectID(c)
	if err != nil {
		return err
	}
	f := aidto.UsageLogFilter{
		Provider: c.Query("provider"),
		Model:    c.Query("model"),
		Limit:    parseIntQuery(c, "limit", 50),
		Offset:   parseIntQuery(c, "offset", 0),
	}
	if s := c.Query("success"); s != "" {
		b := s == "true"
		f.Success = &b
	}
	logs, total, err := h.svc.ListUsageLogs(c.UserContext(), pid, f)
	if err != nil {
		return mapAdminErr(c, err)
	}
	if logs == nil {
		logs = []*aimodel.AIUsageLog{}
	}
	return response.Success(c, fiber.StatusOK, "Logs retrieved", fiber.Map{
		"logs":   logs,
		"total":  total,
		"limit":  f.Limit,
		"offset": f.Offset,
	})
}

// GetAvailableModels returns the list of known models for a provider.
// GET /api/v1/projects/:projectId/ai/providers/:providerName/models
func (h *AdminAIHandler) GetAvailableModels(c *fiber.Ctx) error {
	name := c.Params("providerName")
	models := h.svc.GetAvailableModels(name)
	return response.Success(c, fiber.StatusOK, "Models retrieved", models)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func parseIntQuery(c *fiber.Ctx, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
}

// keep errors imported
var _ = errors.New
