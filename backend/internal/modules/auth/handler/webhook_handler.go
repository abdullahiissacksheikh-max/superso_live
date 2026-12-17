package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// WebhookHandler handles /auth/webhooks routes.
type WebhookHandler struct {
	svc service.WebhookAdminService
}

// NewWebhookHandler constructs a WebhookHandler.
func NewWebhookHandler(svc service.WebhookAdminService) *WebhookHandler {
	return &WebhookHandler{svc: svc}
}

// ListWebhooks handles GET /api/v1/projects/:projectId/auth/webhooks
func (h *WebhookHandler) ListWebhooks(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	webhooks, err := h.svc.List(c.UserContext(), projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "webhooks retrieved", webhooks)
}

// GetWebhook handles GET /api/v1/projects/:projectId/auth/webhooks/:webhookId
func (h *WebhookHandler) GetWebhook(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	webhookID, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}

	w, err := h.svc.Get(c.UserContext(), webhookID, projectID, developerID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "webhook retrieved", w)
}

// CreateWebhook handles POST /api/v1/projects/:projectId/auth/webhooks
func (h *WebhookHandler) CreateWebhook(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req struct {
		URL         string   `json:"url"`
		Secret      string   `json:"secret"`
		Description string   `json:"description"`
		Events      []string `json:"events"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.URL == "" {
		return response.Error(c, fiber.StatusBadRequest, "url is required")
	}
	if req.Secret == "" {
		return response.Error(c, fiber.StatusBadRequest, "secret is required")
	}
	if len(req.Events) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "at least one event type is required")
	}

	created, err := h.svc.Create(c.UserContext(), projectID, developerID, req.URL, req.Secret, req.Description, req.Events)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "webhook created", created)
}

// UpdateWebhook handles PUT /api/v1/projects/:projectId/auth/webhooks/:webhookId
func (h *WebhookHandler) UpdateWebhook(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	webhookID, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}

	var req struct {
		URL         string   `json:"url"`
		Secret      string   `json:"secret"` // optional — only replaces if non-empty
		Description string   `json:"description"`
		Events      []string `json:"events"`
		Enabled     bool     `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.URL == "" {
		return response.Error(c, fiber.StatusBadRequest, "url is required")
	}

	updated, err := h.svc.Update(c.UserContext(), webhookID, projectID, developerID, req.URL, req.Secret, req.Description, req.Events, req.Enabled)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "webhook updated", updated)
}

// DeleteWebhook handles DELETE /api/v1/projects/:projectId/auth/webhooks/:webhookId
func (h *WebhookHandler) DeleteWebhook(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	webhookID, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}

	if err := h.svc.Delete(c.UserContext(), webhookID, projectID, developerID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "webhook deleted", nil)
}

// ListWebhookDeliveries handles GET /api/v1/projects/:projectId/auth/webhooks/:webhookId/deliveries
func (h *WebhookHandler) ListWebhookDeliveries(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	webhookID, err := uuid.Parse(c.Params("webhookId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid webhook id")
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	deliveries, err := h.svc.ListDeliveries(c.UserContext(), webhookID, limit)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "deliveries retrieved", deliveries)
}
