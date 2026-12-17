package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// SecurityPolicyHandler handles HTTP requests for the project security policy.
type SecurityPolicyHandler struct {
	svc service.SecurityPolicyService
}

// NewSecurityPolicyHandler constructs a SecurityPolicyHandler.
func NewSecurityPolicyHandler(svc service.SecurityPolicyService) *SecurityPolicyHandler {
	return &SecurityPolicyHandler{svc: svc}
}

// GetSecurityPolicy handles GET /api/v1/projects/:projectId/auth/settings/security
func (h *SecurityPolicyHandler) GetSecurityPolicy(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	policy, err := h.svc.GetPolicy(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "security policy retrieved", policy)
}

// UpdateSecurityPolicy handles PUT /api/v1/projects/:projectId/auth/settings/security
func (h *SecurityPolicyHandler) UpdateSecurityPolicy(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.UpdateSecurityPolicyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	policy, err := h.svc.UpdatePolicy(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "security policy updated", policy)
}
