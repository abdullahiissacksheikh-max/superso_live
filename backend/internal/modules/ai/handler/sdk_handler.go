// Package aihandler provides the HTTP handler for the external AI SDK API.
//
// The SDK handler is called by external applications using an API key.
// The project is identified by the API key via APIKeyMiddleware.
// Provider API keys are NEVER returned to external callers.
package aihandler

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	aidto "superso.io/core/internal/modules/ai/dto"
	aierrors "superso.io/core/internal/modules/ai/errors"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/pkg/response"
	"errors"
)

// SDKAIHandler handles all external SDK AI requests.
type SDKAIHandler struct {
	svc aiservice.AIService
}

// NewSDKAIHandler creates an SDKAIHandler.
func NewSDKAIHandler(svc aiservice.AIService) *SDKAIHandler {
	return &SDKAIHandler{svc: svc}
}

// sdkProjectID reads the project UUID set by APIKeyMiddleware.
func sdkProjectID(c *fiber.Ctx) (uuid.UUID, error) {
	pid := extMiddleware.GetProjectID(c)
	if pid == uuid.Nil {
		return uuid.Nil, fiber.ErrUnauthorized
	}
	return pid, nil
}

// mapSDKErr maps AI service errors to HTTP status codes for SDK consumers.
func mapSDKErr(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, aierrors.ErrProviderNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, aierrors.ErrProviderDisabled),
		errors.Is(err, aierrors.ErrProviderAPIKeyNotSet),
		errors.Is(err, aierrors.ErrUnsupportedProvider):
		return response.Error(c, fiber.StatusServiceUnavailable, err.Error())
	case errors.Is(err, aierrors.ErrMissingMessages),
		errors.Is(err, aierrors.ErrInvalidRole),
		errors.Is(err, aierrors.ErrMissingContent):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, aierrors.ErrDailyTokenLimitExceeded),
		errors.Is(err, aierrors.ErrWeeklyTokenLimitExceeded),
		errors.Is(err, aierrors.ErrMonthlyTokenLimitExceeded),
		errors.Is(err, aierrors.ErrDailyRequestLimitExceeded):
		return response.Error(c, fiber.StatusTooManyRequests, err.Error())
	case errors.Is(err, aierrors.ErrProviderAuthFailed):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	case errors.Is(err, aierrors.ErrProviderRateLimited):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	case errors.Is(err, aierrors.ErrProviderTimeout),
		errors.Is(err, aierrors.ErrProviderAPIError):
		return response.Error(c, fiber.StatusBadGateway, err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// Chat is the core AI Gateway endpoint.
//
// POST /v1/ai/chat
//
// Authentication: X-API-Key header (project API key).
// The backend selects the configured AI provider, forwards the request,
// enforces usage limits, logs the result, and returns the response.
// Provider credentials are never exposed.
func (h *SDKAIHandler) Chat(c *fiber.Ctx) error {
	pid, err := sdkProjectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var req aidto.ChatRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	ip := c.IP()
	appVersion := c.Get("X-App-Version")

	slog.Debug("ai sdk: chat request",
		"project_id", pid,
		"provider", req.Provider,
		"model", req.Model,
		"message_count", len(req.Messages),
		"ip", ip,
	)

	resp, err := h.svc.Chat(c.UserContext(), pid, req, ip, appVersion)
	if err != nil {
		slog.Warn("ai sdk: chat failed", "project_id", pid, "error", err)
		return mapSDKErr(c, err)
	}

	return response.Success(c, fiber.StatusOK, "Chat response", resp)
}
