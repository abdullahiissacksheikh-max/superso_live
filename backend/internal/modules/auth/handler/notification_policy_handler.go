package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// NotificationPolicyHandler handles /auth/settings/notifications routes.
type NotificationPolicyHandler struct {
	svc service.NotificationPolicyService
}

// NewNotificationPolicyHandler constructs a NotificationPolicyHandler.
func NewNotificationPolicyHandler(svc service.NotificationPolicyService) *NotificationPolicyHandler {
	return &NotificationPolicyHandler{svc: svc}
}

// ListNotificationPolicies handles GET /api/v1/projects/:projectId/auth/settings/notifications
// Returns all event notification policies for the project, including defaults.
func (h *NotificationPolicyHandler) ListNotificationPolicies(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	policies, err := h.svc.ListAll(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification policies retrieved", policies)
}

// GetNotificationPolicy handles GET /api/v1/projects/:projectId/auth/settings/notifications/:event
func (h *NotificationPolicyHandler) GetNotificationPolicy(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	eventType := c.Params("event")
	if eventType == "" {
		return response.Error(c, fiber.StatusBadRequest, "event type is required")
	}

	p, err := h.svc.GetByEvent(c.UserContext(), projectID, developerID, eventType)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification policy retrieved", p)
}

// UpdateNotificationPolicy handles PUT /api/v1/projects/:projectId/auth/settings/notifications/:event
func (h *NotificationPolicyHandler) UpdateNotificationPolicy(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	eventType := c.Params("event")
	if eventType == "" {
		return response.Error(c, fiber.StatusBadRequest, "event type is required")
	}

	var req model.NotificationPolicy
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.EventType = eventType // enforce from URL param

	updated, err := h.svc.Update(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification policy updated", updated)
}
