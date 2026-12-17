package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/service"
	authValidator "superso.io/core/internal/modules/auth/validator"
	"superso.io/core/pkg/response"
)

// TemplateHandler handles HTTP requests for template management.
type TemplateHandler struct {
	svc service.TemplateService
}

// NewTemplateHandler constructs a TemplateHandler.
func NewTemplateHandler(svc service.TemplateService) *TemplateHandler {
	return &TemplateHandler{svc: svc}
}

// ListTemplates handles GET /api/v1/projects/:projectId/auth/templates
func (h *TemplateHandler) ListTemplates(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	templates, err := h.svc.ListTemplates(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "templates retrieved", templates)
}

// GetTemplate handles GET /api/v1/projects/:projectId/auth/templates/:type
func (h *TemplateHandler) GetTemplate(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	tType := c.Params("type")
	if !authValidator.ValidateTemplateType(tType) {
		return response.Error(c, fiber.StatusBadRequest, "invalid template type")
	}

	t, err := h.svc.GetTemplate(c.UserContext(), projectID, developerID, model.TemplateType(tType))
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template retrieved", t)
}

// UpsertTemplate handles PUT /api/v1/projects/:projectId/auth/templates/:type
func (h *TemplateHandler) UpsertTemplate(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	tType := c.Params("type")
	if !authValidator.ValidateTemplateType(tType) {
		return response.Error(c, fiber.StatusBadRequest, "invalid template type")
	}

	var req dto.UpsertTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if errs := authValidator.ValidateUpsertTemplate(&req, model.TemplateType(tType)); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	t, err := h.svc.UpsertTemplate(c.UserContext(), projectID, developerID, model.TemplateType(tType), &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template saved", t)
}
