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

// IntegrationHandler handles HTTP requests for third-party integrations.
type IntegrationHandler struct {
	svc service.IntegrationService
}

// NewIntegrationHandler constructs an IntegrationHandler.
func NewIntegrationHandler(svc service.IntegrationService) *IntegrationHandler {
	return &IntegrationHandler{svc: svc}
}

// ListIntegrations handles GET /api/v1/projects/:projectId/auth/integrations
func (h *IntegrationHandler) ListIntegrations(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	integrations, err := h.svc.ListIntegrations(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "integrations retrieved", fiber.Map{"integrations": integrations})
}

// GetIntegration handles GET /api/v1/projects/:projectId/auth/integrations/:provider
func (h *IntegrationHandler) GetIntegration(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	provider := model.IntegrationProvider(c.Params("provider"))
	if !isValidIntegrationProvider(provider) {
		return response.Error(c, fiber.StatusBadRequest, "invalid integration provider")
	}

	i, err := h.svc.GetIntegration(c.UserContext(), projectID, developerID, provider)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "integration retrieved", i)
}

// UpsertResend handles PUT /api/v1/projects/:projectId/auth/integrations/resend
func (h *IntegrationHandler) UpsertResend(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertResendRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if errs := authValidator.ValidateResend(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	i, err := h.svc.UpsertResend(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "resend integration updated", i)
}

// UpsertAfricasTalking handles PUT /api/v1/projects/:projectId/auth/integrations/africastalking
func (h *IntegrationHandler) UpsertAfricasTalking(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertAfricasTalkingRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if errs := authValidator.ValidateAfricasTalking(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	i, err := h.svc.UpsertAfricasTalking(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "africa's talking integration updated", i)
}

// VerifyHormuud handles POST /api/v1/projects/:projectId/auth/integrations/hormuud/verify.
// It contacts only the Hormuud token endpoint; no SMS is sent.
func (h *IntegrationHandler) VerifyHormuud(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	i, err := h.svc.VerifyHormuud(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "hormuud credentials checked", i)
}

// UpsertHormuud handles PUT /api/v1/projects/:projectId/auth/integrations/hormuud
func (h *IntegrationHandler) UpsertHormuud(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertHormuudRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if errs := authValidator.ValidateHormuud(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	i, err := h.svc.UpsertHormuud(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "hormuud integration updated", i)
}

// UpsertGoogleIntegration handles PUT /api/v1/projects/:projectId/auth/integrations/google
func (h *IntegrationHandler) UpsertGoogleIntegration(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertGoogleIntegrationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if errs := authValidator.ValidateGoogleIntegration(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	i, err := h.svc.UpsertGoogleIntegration(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "google integration updated", i)
}

// UpsertFacebookIntegration handles PUT /api/v1/projects/:projectId/auth/integrations/facebook
func (h *IntegrationHandler) UpsertFacebookIntegration(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertFacebookIntegrationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if errs := authValidator.ValidateFacebookIntegration(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	i, err := h.svc.UpsertFacebookIntegration(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "facebook integration updated", i)
}

// DeleteIntegration handles DELETE /api/v1/projects/:projectId/auth/integrations/:id
func (h *IntegrationHandler) DeleteIntegration(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	integrationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid integration id")
	}

	if err := h.svc.DeleteIntegration(c.UserContext(), projectID, developerID, integrationID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "integration deleted", nil)
}

// isValidIntegrationProvider checks if a provider string is a known integration provider.
func isValidIntegrationProvider(p model.IntegrationProvider) bool {
	for _, ip := range model.AllIntegrationProviders() {
		if p == ip {
			return true
		}
	}
	return false
}
