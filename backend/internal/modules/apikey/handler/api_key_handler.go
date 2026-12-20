package handler

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/apikey/dto"
	apiKeyErrors "superso.io/core/internal/modules/apikey/errors"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/apikey/service"
	apiKeyValidator "superso.io/core/internal/modules/apikey/validator"
	"superso.io/core/pkg/response"
)

// APIKeyHandler handles HTTP requests for the apikey domain.
type APIKeyHandler struct {
	service service.APIKeyService
}

// NewAPIKeyHandler constructs an APIKeyHandler.
func NewAPIKeyHandler(svc service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{service: svc}
}

// ── Handlers ──────────────────────────────────────────────────────────────────

// Create handles POST /api/v1/projects/:projectId/api-keys
func (h *APIKeyHandler) Create(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.CreateAPIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := apiKeyValidator.ValidateCreate(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	result, err := h.service.Create(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	// Plaintext must not be persisted in HTTP caches.
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.Success(c, fiber.StatusCreated, "api key created", result)
}

// List handles GET /api/v1/projects/:projectId/api-keys
func (h *APIKeyHandler) List(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	params := apiKeyRepo.ListParams{
		Search: c.Query("q", ""),
		Env:    c.Query("env", ""),
		Status: c.Query("status", ""),
		Sort:   c.Query("sort", "newest"),
	}

	keys, err := h.service.List(c.UserContext(), projectID, developerID, params)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	if keys == nil {
		keys = []*dto.APIKeyResponse{}
	}

	return response.Success(c, fiber.StatusOK, "api keys retrieved", keys)
}

// GetByID handles GET /api/v1/projects/:projectId/api-keys/:id
func (h *APIKeyHandler) GetByID(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	keyID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid api key id")
	}

	k, err := h.service.GetByID(c.UserContext(), keyID, projectID, developerID)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "api key retrieved", k)
}

// Update handles PUT /api/v1/projects/:projectId/api-keys/:id
func (h *APIKeyHandler) Update(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	keyID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid api key id")
	}

	var req dto.UpdateAPIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := apiKeyValidator.ValidateUpdate(&req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	k, err := h.service.Update(c.UserContext(), keyID, projectID, developerID, &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "api key updated", k)
}

// Rotate handles PUT /api/v1/projects/:projectId/api-keys/:id/rotate
func (h *APIKeyHandler) Rotate(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	keyID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid api key id")
	}

	result, err := h.service.Rotate(c.UserContext(), keyID, projectID, developerID)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	// Plaintext must not be persisted in HTTP caches.
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.Success(c, fiber.StatusOK, "api key rotated", result)
}

// SetStatus handles PUT /api/v1/projects/:projectId/api-keys/:id/status
func (h *APIKeyHandler) SetStatus(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	keyID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid api key id")
	}

	var req dto.UpdateAPIKeyStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	k, err := h.service.SetActive(c.UserContext(), keyID, projectID, developerID, req.IsActive)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	msg := "api key disabled"
	if req.IsActive {
		msg = "api key enabled"
	}
	return response.Success(c, fiber.StatusOK, msg, k)
}

// Delete handles DELETE /api/v1/projects/:projectId/api-keys/:id
func (h *APIKeyHandler) Delete(c *fiber.Ctx) error {
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	keyID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid api key id")
	}

	if err := h.service.Delete(c.UserContext(), keyID, projectID, developerID); err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "api key permanently deleted", nil)
}

// Copy handles POST /api/v1/projects/:projectId/api-keys/:id/copy.
func (h *APIKeyHandler) Copy(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("Pragma", "no-cache")
	developerID := h.mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid api key id")
	}
	plain, err := h.service.Copy(c.UserContext(), id, projectID, developerID)
	if err != nil {
		return h.mapServiceError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "api key ready to copy", fiber.Map{"plain_key": plain})
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func (h *APIKeyHandler) mustDeveloperID(c *fiber.Ctx) uuid.UUID {
	id, _ := c.Locals("admin_id").(uuid.UUID)
	return id
}

func (h *APIKeyHandler) mapServiceError(c *fiber.Ctx, err error) error {
	var trustedErr *apiKeyValidator.TrustedKeyError
	switch {
	case errors.As(err, &trustedErr):
		return response.CodedErrorWithDetails(c, fiber.StatusUnprocessableEntity, trustedErr.Code, trustedErr.Message,
			map[string]interface{}{"field": trustedErr.Field})
	case errors.Is(err, apiKeyErrors.ErrLegacySecret):
		return response.Error(c, fiber.StatusConflict, apiKeyErrors.ErrLegacySecret.Error())
	case errors.Is(err, apiKeyErrors.ErrSecretUnavailable):
		return response.Error(c, fiber.StatusServiceUnavailable, apiKeyErrors.ErrSecretUnavailable.Error())
	case errors.Is(err, apiKeyErrors.ErrAPIKeyNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, apiKeyErrors.ErrProjectNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, apiKeyErrors.ErrNotProjectOwner):
		// Hide ownership details — return 404, not 403.
		return response.Error(c, fiber.StatusNotFound, apiKeyErrors.ErrProjectNotFound.Error())
	case errors.Is(err, apiKeyErrors.ErrKeyHashConflict), errors.Is(err, apiKeyErrors.ErrKeyEditConflict):
		return response.Error(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, apiKeyErrors.ErrInvalidExpiration):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, apiKeyErrors.ErrInvalidExpiresIn):
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	default:
		slog.Error("unhandled apikey service error", "error", err)
		return response.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
