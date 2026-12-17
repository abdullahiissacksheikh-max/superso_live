package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/service"
	authValidator "superso.io/core/internal/modules/auth/validator"
	"superso.io/core/pkg/response"
)

// SettingsHandler handles HTTP requests for auth settings.
type SettingsHandler struct {
	svc service.SettingsService
}

// NewSettingsHandler constructs a SettingsHandler.
func NewSettingsHandler(svc service.SettingsService) *SettingsHandler {
	return &SettingsHandler{svc: svc}
}

// GetSettings handles GET /api/v1/projects/:projectId/auth/settings
func (h *SettingsHandler) GetSettings(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	settings, err := h.svc.GetSettings(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "settings retrieved", settings)
}

// UpdateSettings handles PUT /api/v1/projects/:projectId/auth/settings
func (h *SettingsHandler) UpdateSettings(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpdateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	// No zero-value defaulting happens here. Every numeric field is a
	// pointer, so an omitted field keeps the project's persisted value
	// (resolved in SettingsService.UpdateSettings) and an explicit 0 reaches
	// validation with its real meaning — unlimited, for a duration field.
	// Defaulting zeros here used to make 0 unreachable and silently reset a
	// project's configured durations.
	if req.PasswordPolicy == "" {
		req.PasswordPolicy = "standard"
	}

	if errs := authValidator.ValidateSettings(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	settings, err := h.svc.UpdateSettings(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		// Structured, dev-safe diagnostic for the 500 case: identifies the
		// project/admin/operation and the underlying error without ever
		// logging request body values, tokens, or credentials.
		slog.Error("authSettingsHandler.UpdateSettings: update failed",
			"project_id", projectID,
			"admin_id", developerID,
			"operation", "auth_settings.update",
			"error", err,
		)
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "settings updated", settings)
}
