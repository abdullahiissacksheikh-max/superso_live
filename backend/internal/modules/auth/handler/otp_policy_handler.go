package handler

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// OTPPolicyHandler handles GET/PUT /auth/settings/otp.
type OTPPolicyHandler struct {
	svc service.OTPPolicyService
}

// NewOTPPolicyHandler constructs an OTPPolicyHandler.
func NewOTPPolicyHandler(svc service.OTPPolicyService) *OTPPolicyHandler {
	return &OTPPolicyHandler{svc: svc}
}

// GetOTPPolicy handles GET /api/v1/projects/:projectId/auth/settings/otp
func (h *OTPPolicyHandler) GetOTPPolicy(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	p, err := h.svc.Get(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "otp policy retrieved", p)
}

// UpdateOTPPolicy handles PUT /api/v1/projects/:projectId/auth/settings/otp
func (h *OTPPolicyHandler) UpdateOTPPolicy(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req model.OTPPolicy
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	updated, err := h.svc.Update(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidOTPPolicy) {
			return response.Error(c, fiber.StatusUnprocessableEntity, "OTP policy values are outside the supported ranges")
		}
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "otp policy updated", updated)
}
