package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// MessageLogHandler handles HTTP requests for message delivery logs.
type MessageLogHandler struct {
	svc service.MessageLogService
}

// NewMessageLogHandler constructs a MessageLogHandler.
func NewMessageLogHandler(svc service.MessageLogService) *MessageLogHandler {
	return &MessageLogHandler{svc: svc}
}

// ListLogs handles GET /api/v1/projects/:projectId/auth/message-logs
func (h *MessageLogHandler) ListLogs(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}

	logs, err := h.svc.ListLogs(c.UserContext(), projectID, developerID, limit, offset)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "message logs retrieved", fiber.Map{"logs": logs, "limit": limit, "offset": offset})
}
