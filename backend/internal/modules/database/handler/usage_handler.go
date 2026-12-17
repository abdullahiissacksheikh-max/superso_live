package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// UsageHandler serves database usage analytics.
type UsageHandler struct {
	usageSvc    dbSvc.UsageService
	settingsSvc dbSvc.SettingsService
}

func NewUsageHandler(usageSvc dbSvc.UsageService, settingsSvc dbSvc.SettingsService) *UsageHandler {
	return &UsageHandler{usageSvc: usageSvc, settingsSvc: settingsSvc}
}

// GetUsage returns daily usage for a date range.
// GET /api/v1/projects/:projectId/database/usage?from=2024-01-01&to=2024-01-31
func (h *UsageHandler) GetUsage(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	fromStr := c.Query("from")
	toStr := c.Query("to")

	var from, to time.Time
	if fromStr != "" {
		from, err = time.Parse("2006-01-02", fromStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "invalid from date (use YYYY-MM-DD)")
		}
	} else {
		from = time.Now().UTC().AddDate(0, 0, -29)
	}
	if toStr != "" {
		to, err = time.Parse("2006-01-02", toStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "invalid to date (use YYYY-MM-DD)")
		}
	} else {
		to = time.Now().UTC()
	}

	rows, err := h.usageSvc.GetRange(c.UserContext(), projectID, from, to)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load usage")
	}
	return response.Success(c, fiber.StatusOK, "usage loaded", rows)
}

// GetSettings returns the database settings for a project.
// GET /api/v1/projects/:projectId/database/settings
func (h *UsageHandler) GetSettings(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	settings, err := h.settingsSvc.Get(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load settings")
	}
	return response.Success(c, fiber.StatusOK, "settings loaded", settings)
}

// UpdateSettings updates the database settings for a project.
// PUT /api/v1/projects/:projectId/database/settings
func (h *UsageHandler) UpdateSettings(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	settings, err := h.settingsSvc.Update(c.UserContext(), projectID, updates)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to update settings")
	}
	return response.Success(c, fiber.StatusOK, "settings updated", settings)
}
