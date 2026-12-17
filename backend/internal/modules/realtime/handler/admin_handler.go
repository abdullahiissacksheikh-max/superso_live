package handler

import (
	"strings"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	rtDTO "superso.io/core/internal/modules/realtime/dto"
	rtSvc "superso.io/core/internal/modules/realtime/service"
	"superso.io/core/pkg/response"
)

// AdminHandler serves the admin dashboard REST API for the realtime module.
// All routes are protected by the admin JWT middleware (set in routes/realtime_routes.go).
type AdminHandler struct {
	svcs *rtSvc.RealtimeServices
}

// NewAdminHandler constructs the handler.
func NewAdminHandler(svcs *rtSvc.RealtimeServices) *AdminHandler {
	return &AdminHandler{svcs: svcs}
}

// ── Overview ──────────────────────────────────────────────────────────────────

// GetOverview returns realtime connection and usage stats.
// GET /api/v1/projects/:projectId/realtime/overview
func (h *AdminHandler) GetOverview(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	overview, err := h.svcs.GetOverview(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load overview")
	}
	return response.Success(c, fiber.StatusOK, "realtime overview", overview)
}

// ── Connections ───────────────────────────────────────────────────────────────

// ListConnections returns all active WebSocket connections for a project.
// GET /api/v1/projects/:projectId/realtime/connections
func (h *AdminHandler) ListConnections(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	connections := h.svcs.ListConnections(projectID)
	return response.Success(c, fiber.StatusOK, "connections loaded", fiber.Map{
		"connections": connections,
		"total":       len(connections),
	})
}

// DisconnectClient forcibly closes a WebSocket connection.
// DELETE /api/v1/projects/:projectId/realtime/connections/:connId
func (h *AdminHandler) DisconnectClient(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}
	clientID := c.Params("connId")
	if clientID == "" {
		return response.Error(c, fiber.StatusBadRequest, "connection ID is required")
	}

	found := h.svcs.DisconnectClient(projectID, clientID)
	if !found {
		return response.Error(c, fiber.StatusNotFound, "connection not found")
	}
	return response.Success(c, fiber.StatusOK, "connection closed", nil)
}

// ── Channels ──────────────────────────────────────────────────────────────────

// ListChannels returns all active channels for a project (live + dashboard-created).
// GET /api/v1/projects/:projectId/realtime/channels
func (h *AdminHandler) ListChannels(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	channels, err := h.svcs.ListChannels(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load channels")
	}
	return response.Success(c, fiber.StatusOK, "channels loaded", fiber.Map{
		"channels": channels,
		"total":    len(channels),
	})
}

// CreateChannel creates a named channel from the dashboard.
// SDK/WebSocket channels are created automatically; this is a convenience endpoint.
// POST /api/v1/projects/:projectId/realtime/channels
func (h *AdminHandler) CreateChannel(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	var req rtDTO.CreateChannelRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "channel name is required")
	}

	ch, err := h.svcs.CreateChannel(c.UserContext(), projectID, req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Success(c, fiber.StatusCreated, "channel created", ch)
}

// ── Presence ──────────────────────────────────────────────────────────────────

// GetPresence returns presence state for a channel.
// GET /api/v1/projects/:projectId/realtime/presence?channel=presence/room-1
func (h *AdminHandler) GetPresence(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	channel := c.Query("channel", "presence/default")
	entries := h.svcs.GetPresence(projectID, channel)

	return response.Success(c, fiber.StatusOK, "presence loaded", fiber.Map{
		"channel":  channel,
		"presence": entries,
		"total":    len(entries),
	})
}

// ── Broadcast ─────────────────────────────────────────────────────────────────

// Broadcast sends an event to a channel from the admin dashboard.
// POST /api/v1/projects/:projectId/realtime/broadcast
func (h *AdminHandler) Broadcast(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	var req rtDTO.BroadcastRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Channel == "" || req.Event == "" {
		return response.Error(c, fiber.StatusBadRequest, "channel and event are required")
	}

	h.svcs.Broadcast(projectID, &req)
	h.svcs.TrackBroadcast(projectID)

	return response.Success(c, fiber.StatusOK, "broadcast sent", fiber.Map{
		"channel": req.Channel,
		"event":   req.Event,
	})
}

// ── Usage ─────────────────────────────────────────────────────────────────────

// GetUsage returns daily usage metrics for the past N days.
// GET /api/v1/projects/:projectId/realtime/usage?days=30
func (h *AdminHandler) GetUsage(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	days, _ := strconv.Atoi(c.Query("days", "30"))
	if days <= 0 || days > 90 {
		days = 30
	}

	usage, err := h.svcs.GetUsage(c.UserContext(), projectID, days)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load usage")
	}

	return response.Success(c, fiber.StatusOK, "usage loaded", fiber.Map{
		"usage": usage,
		"days":  days,
	})
}

// ── Audit ─────────────────────────────────────────────────────────────────────

// GetAudit returns paginated realtime audit logs.
// GET /api/v1/projects/:projectId/realtime/audit?limit=50&offset=0
func (h *AdminHandler) GetAudit(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	entries, total, err := h.svcs.GetAudit(c.UserContext(), projectID, limit, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load audit logs")
	}

	return response.Success(c, fiber.StatusOK, "audit logs loaded", fiber.Map{
		"entries": entries,
		"total":   total,
		"has_more": int64(offset+len(entries)) < total,
	})
}

// ── Settings ──────────────────────────────────────────────────────────────────

// GetSettings returns the project's realtime settings.
// GET /api/v1/projects/:projectId/realtime/settings
func (h *AdminHandler) GetSettings(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	settings, err := h.svcs.GetSettings(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load settings")
	}
	return response.Success(c, fiber.StatusOK, "settings loaded", settings)
}

// UpdateSettings applies a partial update to the project's realtime settings.
// PUT /api/v1/projects/:projectId/realtime/settings
func (h *AdminHandler) UpdateSettings(c *fiber.Ctx) error {
	projectID, err := parseProjectID(c)
	if err != nil {
		return err
	}

	var req rtDTO.UpdateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	settings, err := h.svcs.UpdateSettings(c.UserContext(), projectID, &req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to update settings")
	}

	return response.Success(c, fiber.StatusOK, "settings updated", settings)
}

// ── SDK REST handlers ─────────────────────────────────────────────────────────

// SDKPublish broadcasts an event to a channel via a REST call (SDK-initiated).
// Used when the SDK client cannot maintain a WebSocket connection.
// POST /v1/realtime/publish
func (h *AdminHandler) SDKPublish(c *fiber.Ctx) error {
	projectID := getSDKProjectID(c)

	var req rtDTO.PublishRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}
	if req.Channel == "" || req.Event == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_REQUEST", "channel and event are required")
	}
	if strings.HasPrefix(req.Channel, "media.") || strings.HasPrefix(req.Channel, "database:") {
		return response.CodedError(c, fiber.StatusForbidden, "CHANNEL_READONLY", "database:* and media.* channels are server-only")
	}

	h.svcs.Broadcast(projectID, &rtDTO.BroadcastRequest{
		Channel: req.Channel,
		Event:   req.Event,
		Data:    req.Data,
	})
	h.svcs.TrackBroadcast(projectID)

	return response.Success(c, fiber.StatusOK, "published", fiber.Map{
		"channel": req.Channel,
		"event":   req.Event,
	})
}

// SDKBroadcast is an alias for SDKPublish for SDK ergonomics.
// POST /v1/realtime/broadcast
func (h *AdminHandler) SDKBroadcast(c *fiber.Ctx) error {
	return h.SDKPublish(c)
}

// SDKGetPresence returns presence state for a channel (SDK client).
// GET /v1/realtime/presence/:channel
func (h *AdminHandler) SDKGetPresence(c *fiber.Ctx) error {
	projectID := getSDKProjectID(c)
	channel := c.Params("channel")
	if channel == "" {
		channel = "presence/default"
	}

	entries := h.svcs.GetPresence(projectID, channel)
	return response.Success(c, fiber.StatusOK, "presence loaded", fiber.Map{
		"channel":  channel,
		"presence": entries,
		"total":    len(entries),
	})
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// parseProjectID extracts the :projectId URL param as a UUID.
func parseProjectID(c *fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		_ = response.Error(c, fiber.StatusBadRequest, "invalid project ID")
		return uuid.Nil, err
	}
	return id, nil
}

// getSDKProjectID retrieves the project_id set by the API key middleware.
// Returns uuid.Nil if not present (should never happen after middleware runs).
func getSDKProjectID(c *fiber.Ctx) uuid.UUID {
	if v, ok := c.Locals("project_id").(uuid.UUID); ok {
		return v
	}
	return uuid.Nil
}
