// Package handler contains all HTTP handlers for the database module.
package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// OverviewHandler serves the Database Overview page data.
type OverviewHandler struct {
	svc dbSvc.OverviewService
}

func NewOverviewHandler(svc dbSvc.OverviewService) *OverviewHandler {
	return &OverviewHandler{svc: svc}
}

// GetOverview returns aggregated statistics for the project's database.
// GET /api/v1/projects/:projectId/database/overview
func (h *OverviewHandler) GetOverview(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	stats, err := h.svc.Get(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load overview")
	}
	return response.Success(c, fiber.StatusOK, "overview loaded", stats)
}
