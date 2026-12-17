package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// UsageHandler handles HTTP requests for usage metrics.
type UsageHandler struct {
	svc service.UsageService
}

// NewUsageHandler constructs a UsageHandler.
func NewUsageHandler(svc service.UsageService) *UsageHandler {
	return &UsageHandler{svc: svc}
}

// GetUsage handles GET /api/v1/projects/:projectId/auth/usage
func (h *UsageHandler) GetUsage(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	usage, err := h.svc.GetUsage(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "usage retrieved", usage)
}

// GetCreditUsage handles GET /api/v1/projects/:projectId/auth/usage/credits.
func (h *UsageHandler) GetCreditUsage(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	usage, err := h.svc.GetCreditUsage(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "credit usage retrieved", usage)
}
