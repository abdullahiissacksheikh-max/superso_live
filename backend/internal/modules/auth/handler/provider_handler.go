package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/service"
	authValidator "superso.io/core/internal/modules/auth/validator"
	"superso.io/core/pkg/response"
)

// ProviderHandler handles HTTP requests for provider configuration.
type ProviderHandler struct {
	svc service.ProviderService
}

// NewProviderHandler constructs a ProviderHandler.
func NewProviderHandler(svc service.ProviderService) *ProviderHandler {
	return &ProviderHandler{svc: svc}
}

// ListProviders handles GET /api/v1/projects/:projectId/auth/providers
func (h *ProviderHandler) ListProviders(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	providers, err := h.svc.ListProviders(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "providers retrieved", providers)
}

// GetProvider handles GET /api/v1/projects/:projectId/auth/providers/:provider
func (h *ProviderHandler) GetProvider(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	provider := model.ProviderType(c.Params("provider"))
	if !isValidProvider(provider) {
		return response.Error(c, fiber.StatusBadRequest, "invalid provider")
	}

	p, err := h.svc.GetProvider(c.UserContext(), projectID, developerID, provider)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "provider retrieved", p)
}

// UpsertEmailProvider handles PUT /api/v1/projects/:projectId/auth/providers/email
func (h *ProviderHandler) UpsertEmailProvider(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertEmailProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.MinPasswordLength == 0 {
		req.MinPasswordLength = 8
	}
	if req.PasswordPolicy == "" {
		req.PasswordPolicy = "standard"
	}
	if errs := authValidator.ValidateEmailProvider(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
	}

	p, err := h.svc.UpsertEmailProvider(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "email provider updated", p)
}

// UpsertGoogleProvider handles PUT /api/v1/projects/:projectId/auth/providers/google
func (h *ProviderHandler) UpsertGoogleProvider(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertGoogleProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	p, err := h.svc.UpsertGoogleProvider(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "google provider updated", p)
}

// UpsertFacebookProvider handles PUT /api/v1/projects/:projectId/auth/providers/facebook
func (h *ProviderHandler) UpsertFacebookProvider(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertFacebookProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	p, err := h.svc.UpsertFacebookProvider(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "facebook provider updated", p)
}

// UpsertPhoneProvider handles PUT /api/v1/projects/:projectId/auth/providers/phone
func (h *ProviderHandler) UpsertPhoneProvider(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpsertPhoneProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.OTPLength == 0 {
		req.OTPLength = 6
	}
	if req.OTPExpiry == 0 {
		req.OTPExpiry = 300
	}

	p, err := h.svc.UpsertPhoneProvider(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "phone provider updated", p)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func isValidProvider(p model.ProviderType) bool {
	for _, pt := range model.AllProviderTypes() {
		if p == pt {
			return true
		}
	}
	return false
}

func mustDeveloperID(c *fiber.Ctx) uuid.UUID {
	id, _ := c.Locals("admin_id").(uuid.UUID)
	return id
}

func mapAuthError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, authErrors.ErrProjectNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, authErrors.ErrNotProjectOwner):
		return response.Error(c, fiber.StatusNotFound, authErrors.ErrProjectNotFound.Error())
	case errors.Is(err, authErrors.ErrPasswordRequired):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, authErrors.ErrProviderVerificationFailed):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, authErrors.ErrInvalidRedirectURL):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, authErrors.ErrProviderNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, authErrors.ErrLastLoginMethod):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"success": false, "message": err.Error(), "error": "LAST_LOGIN_METHOD_CONFIRMATION_REQUIRED"})
	case errors.Is(err, authErrors.ErrInvalidProfileEdit), errors.Is(err, authErrors.ErrSignInIdentityRequired):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, authErrors.ErrTemplateIntegration):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, authErrors.ErrIntegrationNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, authErrors.ErrUserNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, authErrors.ErrUserAlreadyExists):
		return response.Error(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, authErrors.ErrInvalidPhoneFormat):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, authErrors.ErrUserAlreadyDisabled):
		return response.Error(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, authErrors.ErrUserAlreadyEnabled):
		return response.Error(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, authErrors.ErrTemplateNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, authErrors.ErrSettingsNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, authErrors.ErrEncryptionFailed):
		return response.Error(c, fiber.StatusInternalServerError, "failed to secure credentials")
	default:
		return response.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
