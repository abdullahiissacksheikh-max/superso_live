// Package notificationhandler provides HTTP handlers for the Notification Engine admin API.
package notificationhandler

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	notificationdto "superso.io/core/internal/modules/notification/dto"
	notificationerrors "superso.io/core/internal/modules/notification/errors"
	notificationmodel "superso.io/core/internal/modules/notification/model"
	notificationservice "superso.io/core/internal/modules/notification/service"
	"superso.io/core/pkg/response"
)

type NotificationHandler struct {
	svc *notificationservice.NotificationServices
}

func NewNotificationHandler(svc *notificationservice.NotificationServices) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func projectID(c *fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("projectId"))
}

func pagination(c *fiber.Ctx) (int, int) {
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}
	return limit, offset
}

func mapErr(c *fiber.Ctx, err error) error {
	switch err {
	case notificationerrors.ErrTemplateNotFound,
		notificationerrors.ErrSettingsNotFound,
		notificationerrors.ErrDeviceNotFound,
		notificationerrors.ErrScheduleNotFound,
		notificationerrors.ErrPreferencesNotFound,
		notificationerrors.ErrLogNotFound,
		notificationerrors.ErrEventNotFound,
		notificationerrors.ErrBatchNotFound,
		notificationerrors.ErrInAppNotFound,
		notificationerrors.ErrItemNotFound,
		notificationerrors.ErrPushConfigNotFound:
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case notificationerrors.ErrTemplateDuplicate,
		notificationerrors.ErrDeviceDuplicate,
		notificationerrors.ErrEventDuplicate,
		notificationerrors.ErrBatchStarted:
		return response.Error(c, fiber.StatusConflict, err.Error())
	case notificationerrors.ErrChannelNotEnabled,
		notificationerrors.ErrProviderNotConfigured,
		notificationerrors.ErrInvalidChannel,
		notificationerrors.ErrInvalidRecipient,
		notificationerrors.ErrTemplateInactive,
		notificationerrors.ErrInvalidCron,
		notificationerrors.ErrScheduleCompleted,
		notificationerrors.ErrInvalidPushConfig,
		notificationerrors.ErrEventNoTemplates:
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	default:
		slog.Error("notification: internal error", "error", err)
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// ── Overview ──────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/overview
func (h *NotificationHandler) GetOverview(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	overview, err := h.svc.GetOverview(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "overview retrieved", overview)
}

// ── Send ──────────────────────────────────────────────────────────────────────

// POST /api/v1/projects/:projectId/notifications/send
func (h *NotificationHandler) Send(c *fiber.Ctx) error {
	// [DEBUG] Confirm the handler was reached — if this never appears in logs,
	// the 401 is fired by a middleware before this point.
	slog.Debug("[notification] Send handler reached",
		"path",       c.Path(),
		"project_id", c.Params("projectId"),
		"admin_id",   c.Locals("admin_id"),
		"admin_email",c.Locals("admin_email"),
		"admin_role", c.Locals("admin_role"),
	)

	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.SendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	result, err := h.svc.Send(c.UserContext(), pid, req)
	if err != nil {
		return mapSendErr(c, req, err)
	}
	return response.Success(c, fiber.StatusCreated, "notification sent", result)
}

// mapSendErr converts a Send() error into a structured JSON response.
// If the error is a *DeliveryError, it returns a rich diagnostic body
// (stage, provider, details, execution_time_ms) so the admin UI can surface
// the exact failure without ever showing a generic "Failed to send notification".
// All other errors fall through to the standard mapErr.
func mapSendErr(c *fiber.Ctx, req notificationdto.SendNotificationRequest, err error) error {
	var de *notificationerrors.DeliveryError
	if notificationerrors.AsDeliveryError(err, &de) {
		slog.Error("notification: send failed",
			"stage", de.Stage,
			"channel", de.Channel,
			"provider", de.ProviderName,
			"message", de.Message,
			"execution_time_ms", de.ExecutionTimeMs,
		)
		status := fiber.StatusUnprocessableEntity
		if de.Stage == "provider" {
			status = fiber.StatusBadGateway
		}
		return c.Status(status).JSON(fiber.Map{
			"success":          false,
			"stage":            de.Stage,
			"channel":          de.Channel,
			"provider":         de.ProviderName,
			"message":          de.Message,
			"details":          de.Details,
			"execution_time_ms": de.ExecutionTimeMs,
		})
	}
	return mapErr(c, err)
}

// POST /api/v1/projects/:projectId/notifications/broadcast
func (h *NotificationHandler) Broadcast(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.BroadcastRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	batch, err := h.svc.Broadcast(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "broadcast queued", batch)
}

// POST /api/v1/projects/:projectId/notifications/trigger
func (h *NotificationHandler) TriggerEvent(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.TriggerEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	result, err := h.svc.TriggerEvent(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event triggered", result)
}

// ── Templates ─────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/templates
func (h *NotificationHandler) ListTemplates(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	channel := c.Query("channel")
	limit, offset := pagination(c)
	templates, total, err := h.svc.ListTemplates(c.UserContext(), pid, channel, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "templates retrieved", fiber.Map{
		"items":  templates,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// POST /api/v1/projects/:projectId/notifications/templates
func (h *NotificationHandler) CreateTemplate(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.CreateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	tmpl, err := h.svc.CreateTemplate(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "template created", tmpl)
}

// GET /api/v1/projects/:projectId/notifications/templates/:templateId
func (h *NotificationHandler) GetTemplate(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	tid, err := uuid.Parse(c.Params("templateId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid template ID")
	}
	tmpl, err := h.svc.GetTemplate(c.UserContext(), tid, pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template retrieved", tmpl)
}

// PATCH /api/v1/projects/:projectId/notifications/templates/:templateId
func (h *NotificationHandler) UpdateTemplate(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	tid, err := uuid.Parse(c.Params("templateId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid template ID")
	}
	var req notificationdto.UpdateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	tmpl, err := h.svc.UpdateTemplate(c.UserContext(), tid, pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template updated", tmpl)
}

// DELETE /api/v1/projects/:projectId/notifications/templates/:templateId
func (h *NotificationHandler) DeleteTemplate(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	tid, err := uuid.Parse(c.Params("templateId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid template ID")
	}
	if err := h.svc.DeleteTemplate(c.UserContext(), tid, pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template deleted", nil)
}

// ── Logs ──────────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/logs
func (h *NotificationHandler) ListLogs(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	channel := c.Query("channel")
	status := c.Query("status")
	limit, offset := pagination(c)
	logs, total, err := h.svc.ListLogs(c.UserContext(), pid, channel, status, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "logs retrieved", fiber.Map{
		"items":  logs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// ── Queue ─────────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/queue
func (h *NotificationHandler) ListQueue(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	limit, offset := pagination(c)

	var dateFrom, dateTo *time.Time
	if v := c.Query("date_from"); v != "" {
		// Accept both full RFC3339 ("2025-01-14T00:00:00Z") and date-only ("2025-01-14")
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			dateFrom = &t
		} else if t, err := time.Parse("2006-01-02", v); err == nil {
			dateFrom = &t
		}
	}
	if v := c.Query("date_to"); v != "" {
		// For date-only end-of-day: advance to end of that day (23:59:59)
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			dateTo = &t
		} else if t, err := time.Parse("2006-01-02", v); err == nil {
			eod := t.Add(24*time.Hour - time.Second)
			dateTo = &eod
		}
	}

	filter := notificationdto.QueueFilter{
		Status:     c.Query("status"),
		Channel:    c.Query("channel"),
		Source:     c.Query("source"),
		Provider:   c.Query("provider"),
		TemplateID: c.Query("template_id"),
		Search:     c.Query("search"),
		DateFrom:   dateFrom,
		DateTo:     dateTo,
		SortBy:     c.Query("sort_by"),
		SortDir:    c.Query("sort_dir"),
		Limit:      limit,
		Offset:     offset,
	}

	items, total, err := h.svc.ListQueue(c.UserContext(), pid, filter)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue retrieved", fiber.Map{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/queue/statistics
func (h *NotificationHandler) GetQueueStatistics(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	stats, err := h.svc.GetQueueStatistics(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue statistics retrieved", stats)
}

// GET /api/v1/projects/:projectId/notifications/queue/worker
func (h *NotificationHandler) GetWorkerStatus(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "worker status retrieved", h.svc.GetWorkerStatus())
}

// GET /api/v1/projects/:projectId/notifications/queue/history
func (h *NotificationHandler) GetQueueHistory(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	limit, offset := pagination(c)
	items, total, err := h.svc.GetQueueHistory(c.UserContext(), pid, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue history retrieved", fiber.Map{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/queue/:itemId
func (h *NotificationHandler) GetQueueItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	itemID, err := uuid.Parse(c.Params("itemId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid item ID")
	}
	item, err := h.svc.GetQueueItem(c.UserContext(), itemID, pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue item retrieved", item)
}

// DELETE /api/v1/projects/:projectId/notifications/queue/:itemId
func (h *NotificationHandler) CancelQueueItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	itemID, err := uuid.Parse(c.Params("itemId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid item ID")
	}
	if err := h.svc.CancelQueueItem(c.UserContext(), itemID, pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue item cancelled", nil)
}

// ── Analytics ─────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/analytics
func (h *NotificationHandler) GetAnalytics(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	channel := c.Query("channel")
	days := c.QueryInt("days", 30)
	analytics, err := h.svc.GetAnalytics(c.UserContext(), pid, channel, days)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "analytics retrieved", analytics)
}

// ── Settings ──────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/settings
func (h *NotificationHandler) GetSettings(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	settings, err := h.svc.GetSettings(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "settings retrieved", settings)
}

// PATCH /api/v1/projects/:projectId/notifications/settings
func (h *NotificationHandler) UpdateSettings(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.UpdateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	settings, err := h.svc.UpdateSettings(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "settings updated", settings)
}

// GET /api/v1/projects/:projectId/notifications/settings/verify-email-domain?email=...
// Checks whether the domain of the given sender email is verified in the project's Resend account.
// Always returns HTTP 200 with a JSON payload — this is a non-blocking informational check.
func (h *NotificationHandler) VerifyEmailDomain(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	email := c.Query("email")
	if email == "" {
		return response.Error(c, fiber.StatusBadRequest, "email query parameter is required")
	}
	verified, domain, message := h.svc.VerifyEmailDomain(c.UserContext(), pid, email)
	return response.Success(c, fiber.StatusOK, "domain verification complete", fiber.Map{
		"verified": verified,
		"domain":   domain,
		"message":  message,
	})
}

// ── Providers ─────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/providers
func (h *NotificationHandler) GetAvailableProviders(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	providers, err := h.svc.GetAvailableProviders(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "providers retrieved", providers)
}

// ── Devices ───────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/devices
func (h *NotificationHandler) ListDevices(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")
	limit, offset := pagination(c)
	devices, total, err := h.svc.ListDevices(c.UserContext(), pid, userID, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "devices retrieved", fiber.Map{
		"items":  devices,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// DELETE /api/v1/projects/:projectId/notifications/devices/:deviceId
func (h *NotificationHandler) DeactivateDevice(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	did, err := uuid.Parse(c.Params("deviceId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid device ID")
	}
	if err := h.svc.DeactivateDevice(c.UserContext(), did, pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "device deactivated", nil)
}

// ── Preferences (admin) ───────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/preferences?user_id=
// GET /api/v1/projects/:projectId/notifications/preferences
// GET /api/v1/projects/:projectId/notifications/preferences/all
// Dedicated project-wide endpoint — always returns all users' preferences, no user_id accepted.
// Supports: search, channel, enabled, limit, offset.
func (h *NotificationHandler) ListAllPreferences(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	enabled := c.Query("enabled")
	var enabledPtr *bool
	if enabled == "true" {
		v := true
		enabledPtr = &v
	} else if enabled == "false" {
		v := false
		enabledPtr = &v
	}

	filter := notificationdto.PreferencesFilter{
		Search:  c.Query("search"),
		Channel: c.Query("channel"),
		Enabled: enabledPtr,
		Limit:   c.QueryInt("limit", 50),
		Offset:  c.QueryInt("offset", 0),
	}
	list, total, err := h.svc.ListAllPreferences(c.UserContext(), pid, filter)
	if err != nil {
		return mapErr(c, err)
	}
	if list == nil {
		list = []*notificationmodel.NotificationPreferences{}
	}
	return response.Success(c, fiber.StatusOK, "preferences retrieved", fiber.Map{
		"items":  list,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

// When user_id is omitted, returns all users' preferences (project-wide).
// When user_id is provided, returns that specific user's preferences.
func (h *NotificationHandler) GetUserPreferences(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")

	if userID == "" {
		// Project-wide listing.
		enabled := c.Query("enabled")
		var enabledPtr *bool
		if enabled == "true" {
			v := true
			enabledPtr = &v
		} else if enabled == "false" {
			v := false
			enabledPtr = &v
		}
		filter := notificationdto.PreferencesFilter{
			Search:  c.Query("search"),
			Channel: c.Query("channel"),
			Enabled: enabledPtr,
			Limit:   c.QueryInt("limit", 50),
			Offset:  c.QueryInt("offset", 0),
		}
		list, total, err := h.svc.ListAllPreferences(c.UserContext(), pid, filter)
		if err != nil {
			return mapErr(c, err)
		}
		if list == nil {
			list = []*notificationmodel.NotificationPreferences{}
		}
		return response.Success(c, fiber.StatusOK, "preferences retrieved", fiber.Map{
			"items":  list,
			"total":  total,
			"limit":  filter.Limit,
			"offset": filter.Offset,
		})
	}

	prefs, err := h.svc.GetPreferences(c.UserContext(), pid, userID)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences retrieved", prefs)
}

// GET /api/v1/projects/:projectId/notifications/preferences/users/:userId
func (h *NotificationHandler) GetPreferencesByUser(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Params("userId")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "userId is required")
	}
	prefs, err := h.svc.GetPreferences(c.UserContext(), pid, userID)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences retrieved", prefs)
}

// PATCH /api/v1/projects/:projectId/notifications/preferences
func (h *NotificationHandler) UpdateUserPreferences(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var body struct {
		UserID string `json:"user_id"`
		notificationdto.UpdatePreferencesRequest
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	prefs, err := h.svc.UpdatePreferences(c.UserContext(), pid, body.UserID, body.UpdatePreferencesRequest)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences updated", prefs)
}

// POST /api/v1/projects/:projectId/notifications/preferences/reset
func (h *NotificationHandler) ResetUserPreferences(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var body struct {
		UserID    string `json:"user_id"`
		UpdatedBy string `json:"updated_by"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	prefs, err := h.svc.ResetPreferences(c.UserContext(), pid, body.UserID, body.UpdatedBy)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences reset to defaults", prefs)
}

// GET /api/v1/projects/:projectId/notifications/preferences/categories?user_id=
func (h *NotificationHandler) GetPreferenceCategories(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	cats, err := h.svc.GetPreferenceCategories(c.UserContext(), pid, userID)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "categories retrieved", cats)
}

// GET /api/v1/projects/:projectId/notifications/preferences/timezones
func (h *NotificationHandler) GetPreferenceTimezones(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "timezones retrieved", h.svc.GetPreferenceTimezones())
}

// POST /api/v1/projects/:projectId/notifications/preferences/preview
func (h *NotificationHandler) PreviewUserPreferences(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.PreviewPreferencesRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	result, err := h.svc.PreviewPreferences(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preview computed", result)
}

// ── Schedules ─────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/schedules
func (h *NotificationHandler) ListSchedules(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	status := c.Query("status")
	limit, offset := pagination(c)
	schedules, total, err := h.svc.ListSchedules(c.UserContext(), pid, status, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedules retrieved", fiber.Map{
		"items":  schedules,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// POST /api/v1/projects/:projectId/notifications/schedules
func (h *NotificationHandler) CreateSchedule(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.CreateScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	schedule, err := h.svc.CreateSchedule(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "schedule created", schedule)
}

// GET /api/v1/projects/:projectId/notifications/schedules/:scheduleId
func (h *NotificationHandler) GetSchedule(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	sid, err := uuid.Parse(c.Params("scheduleId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid schedule ID")
	}
	schedule, err := h.svc.GetSchedule(c.UserContext(), sid, pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedule retrieved", schedule)
}

// PATCH /api/v1/projects/:projectId/notifications/schedules/:scheduleId
func (h *NotificationHandler) UpdateSchedule(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	sid, err := uuid.Parse(c.Params("scheduleId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid schedule ID")
	}
	var req notificationdto.UpdateScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	schedule, err := h.svc.UpdateSchedule(c.UserContext(), sid, pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedule updated", schedule)
}

// DELETE /api/v1/projects/:projectId/notifications/schedules/:scheduleId
func (h *NotificationHandler) DeleteSchedule(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	sid, err := uuid.Parse(c.Params("scheduleId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid schedule ID")
	}
	if err := h.svc.DeleteSchedule(c.UserContext(), sid, pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedule deleted", nil)
}

// ── Events ────────────────────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/events?is_active=&category=&limit=&offset=
func (h *NotificationHandler) ListEvents(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	limit, offset := pagination(c)
	filter := notificationdto.EventListFilter{
		Category: c.Query("category"),
		Limit:    limit,
		Offset:   offset,
	}
	if raw := c.Query("is_active"); raw != "" {
		v := raw == "true"
		filter.IsActive = &v
	}
	events, total, err := h.svc.ListEvents(c.UserContext(), pid, filter)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "events retrieved", fiber.Map{
		"items":  events,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/events/:eventId
func (h *NotificationHandler) GetEvent(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	ev, err := h.svc.GetEventByID(c.UserContext(), eid, pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event retrieved", ev)
}

// POST /api/v1/projects/:projectId/notifications/events
func (h *NotificationHandler) CreateEvent(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.EventKey == "" || req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "event_key and name are required")
	}
	created, err := h.svc.CreateEventV2(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "event created", created)
}

// PATCH /api/v1/projects/:projectId/notifications/events/:eventId
func (h *NotificationHandler) UpdateEvent(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	var req notificationdto.UpdateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	updated, err := h.svc.UpdateEventV2(c.UserContext(), pid, eid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event updated", updated)
}

// DELETE /api/v1/projects/:projectId/notifications/events/:eventId
func (h *NotificationHandler) DeleteEvent(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	if err := h.svc.DeleteEvent(c.UserContext(), eid, pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event deleted", nil)
}

// GET /api/v1/projects/:projectId/notifications/events/:eventId/templates
func (h *NotificationHandler) GetEventTemplates(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	mappings, err := h.svc.GetEventTemplates(c.UserContext(), eid, pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event templates retrieved", fiber.Map{
		"items": mappings,
		"total": len(mappings),
	})
}

// PUT /api/v1/projects/:projectId/notifications/events/:eventId/templates
func (h *NotificationHandler) UpdateEventTemplates(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	var body struct {
		Templates []notificationdto.EventTemplateMappingInput `json:"templates"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	mappings, err := h.svc.UpdateEventTemplates(c.UserContext(), eid, pid, body.Templates)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event templates updated", fiber.Map{
		"items": mappings,
		"total": len(mappings),
	})
}

// PATCH /api/v1/projects/:projectId/notifications/events/:eventId/status
func (h *NotificationHandler) UpdateEventStatus(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	var req notificationdto.UpdateEventStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	updated, err := h.svc.UpdateEventStatus(c.UserContext(), pid, eid, req.Active)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event status updated", updated)
}

// GET /api/v1/projects/:projectId/notifications/events/:eventId/history
func (h *NotificationHandler) GetEventHistory(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	limit, offset := pagination(c)
	history, err := h.svc.GetEventHistory(c.UserContext(), eid, pid, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event history retrieved", history)
}

// POST /api/v1/projects/:projectId/notifications/events/:eventId/test
func (h *NotificationHandler) TestEvent(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	eid, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	var req notificationdto.TestEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.RecipientID == "" {
		return response.Error(c, fiber.StatusBadRequest, "recipient_id is required")
	}
	result, err := h.svc.TestEvent(c.UserContext(), pid, eid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "test event triggered", result)
}

// ── Push provider config ──────────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/push/config
func (h *NotificationHandler) GetPushConfig(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	cfg, err := h.svc.GetPushConfig(c.UserContext(), pid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "push config retrieved", cfg)
}

// POST /api/v1/projects/:projectId/notifications/push/config
func (h *NotificationHandler) ConfigurePush(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.ConfigurePushRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	cfg, err := h.svc.ConfigurePush(c.UserContext(), pid, req)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "push provider configured", cfg)
}

// DELETE /api/v1/projects/:projectId/notifications/push/config
func (h *NotificationHandler) DeletePushConfig(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	if err := h.svc.DeletePushConfig(c.UserContext(), pid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "push config removed", nil)
}

// ── Test Push ─────────────────────────────────────────────────────────────────

// POST /api/v1/projects/:projectId/notifications/push/test
// Sends a push notification directly to the supplied FCM device token.
// Bypasses queue, templates, and channel-enabled checks.
// Use this to verify FCM connectivity end-to-end.
func (h *NotificationHandler) TestPush(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var req notificationdto.TestPushRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.DeviceToken == "" {
		return response.Error(c, fiber.StatusBadRequest, "device_token is required")
	}
	result, err := h.svc.TestPush(c.UserContext(), pid, req.DeviceToken, req.Title, req.Body)
	if err != nil {
		// Return 200 with success=false so the caller gets full Google error details
		return response.Success(c, fiber.StatusOK, "push test failed", result)
	}
	return response.Success(c, fiber.StatusOK, "push test succeeded", result)
}

// ── Inbox (admin dashboard) ───────────────────────────────────────────────────

// GET /api/v1/projects/:projectId/notifications/inbox
// GET /api/v1/projects/:projectId/notifications/inbox
// user_id is optional — omitting it returns all users' items (project-wide).
func (h *NotificationHandler) ListInbox(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var createdAfter, createdBefore *time.Time
	if v := c.Query("created_after"); v != "" {
		if t, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			createdAfter = &t
		}
	}
	if v := c.Query("created_before"); v != "" {
		if t, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			createdBefore = &t
		}
	}

	filter := notificationdto.InboxFilter{
		UserID:        c.Query("user_id"), // empty = project-wide
		UnreadOnly:    c.QueryBool("unread", false),
		Archived:      c.QueryBool("archived", false),
		Starred:       c.QueryBool("starred", false),
		Category:      c.Query("category"),
		Search:        c.Query("search"),
		Sort:          c.Query("sort"),
		CreatedAfter:  createdAfter,
		CreatedBefore: createdBefore,
		Limit:         c.QueryInt("limit", 50),
		Offset:        c.QueryInt("offset", 0),
	}
	items, total, unread, err := h.svc.ListInApp(c.UserContext(), pid, filter)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox retrieved", fiber.Map{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/inbox/users/:userId
func (h *NotificationHandler) ListInboxByUser(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Params("userId")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "userId is required")
	}

	var createdAfter, createdBefore *time.Time
	if v := c.Query("created_after"); v != "" {
		if t, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			createdAfter = &t
		}
	}
	if v := c.Query("created_before"); v != "" {
		if t, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			createdBefore = &t
		}
	}

	filter := notificationdto.InboxFilter{
		UserID:        userID,
		UnreadOnly:    c.QueryBool("unread", false),
		Archived:      c.QueryBool("archived", false),
		Starred:       c.QueryBool("starred", false),
		Category:      c.Query("category"),
		Search:        c.Query("search"),
		Sort:          c.Query("sort"),
		CreatedAfter:  createdAfter,
		CreatedBefore: createdBefore,
		Limit:         c.QueryInt("limit", 50),
		Offset:        c.QueryInt("offset", 0),
	}
	items, total, unread, err := h.svc.ListInApp(c.UserContext(), pid, filter)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox retrieved", fiber.Map{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/inbox/all
// Dedicated project-wide endpoint — always returns all users' inbox items, no user_id accepted.
// Supports: limit, offset, unread, archived, starred, category, search, sort, created_after, created_before.
func (h *NotificationHandler) ListAllInbox(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var createdAfter, createdBefore *time.Time
	if v := c.Query("created_after"); v != "" {
		if t, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			createdAfter = &t
		}
	}
	if v := c.Query("created_before"); v != "" {
		if t, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			createdBefore = &t
		}
	}

	filter := notificationdto.InboxFilter{
		// UserID intentionally empty — always project-wide
		UnreadOnly:    c.QueryBool("unread", false),
		Archived:      c.QueryBool("archived", false),
		Starred:       c.QueryBool("starred", false),
		Category:      c.Query("category"),
		Search:        c.Query("search"),
		Sort:          c.Query("sort"),
		CreatedAfter:  createdAfter,
		CreatedBefore: createdBefore,
		Limit:         c.QueryInt("limit", 50),
		Offset:        c.QueryInt("offset", 0),
	}
	items, total, unread, err := h.svc.ListInApp(c.UserContext(), pid, filter)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox retrieved", fiber.Map{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/inbox/count
func (h *NotificationHandler) GetInboxCount(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")
	total, unread, err := h.svc.GetInboxCount(c.UserContext(), pid, userID)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox count retrieved", fiber.Map{"total": total, "unread": unread})
}

// GET /api/v1/projects/:projectId/notifications/inbox/categories
func (h *NotificationHandler) GetInboxCategories(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")
	cats, err := h.svc.GetInboxCategories(c.UserContext(), pid, userID)
	if err != nil {
		return mapErr(c, err)
	}
	if cats == nil {
		cats = []string{}
	}
	return response.Success(c, fiber.StatusOK, "categories retrieved", fiber.Map{"categories": cats})
}

// GET /api/v1/projects/:projectId/notifications/inbox/history
func (h *NotificationHandler) GetInboxHistory(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	items, total, err := h.svc.GetInboxHistory(c.UserContext(), pid, userID, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox history retrieved", fiber.Map{
		"items": items, "total": total, "limit": limit, "offset": offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/inbox/search
func (h *NotificationHandler) SearchInbox(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	userID := c.Query("user_id")
	q := c.Query("q")
	if q == "" {
		return response.Error(c, fiber.StatusBadRequest, "q is required")
	}
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	items, total, err := h.svc.SearchInbox(c.UserContext(), pid, userID, q, limit, offset)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "search results", fiber.Map{
		"items": items, "total": total, "limit": limit, "offset": offset,
	})
}

// GET /api/v1/projects/:projectId/notifications/inbox/:id
func (h *NotificationHandler) GetInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	item, err := h.svc.GetInAppByID(c.UserContext(), pid, nid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification retrieved", item)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/read-all
func (h *NotificationHandler) MarkAllInboxRead(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var body struct {
		UserID string `json:"user_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if err := h.svc.MarkAllInAppRead(c.UserContext(), pid, body.UserID); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "all notifications marked as read", nil)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/archive-all
func (h *NotificationHandler) ArchiveAllInbox(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var body struct {
		UserID string `json:"user_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if err := h.svc.ArchiveAllInApp(c.UserContext(), pid, body.UserID); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "all notifications archived", nil)
}

// DELETE /api/v1/projects/:projectId/notifications/inbox/delete-all
func (h *NotificationHandler) DeleteAllInbox(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	var body struct {
		UserID string `json:"user_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if err := h.svc.DeleteAllInApp(c.UserContext(), pid, body.UserID); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "all notifications deleted", nil)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/:id/read
func (h *NotificationHandler) MarkInboxRead(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	n, err := h.svc.MarkInAppRead(c.UserContext(), pid, nid)
	if err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification marked as read", n)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/:id/unread
func (h *NotificationHandler) MarkInboxUnread(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.MarkInAppUnread(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification marked as unread", nil)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/:id/star
func (h *NotificationHandler) StarInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.StarInApp(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification starred", nil)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/:id/unstar
func (h *NotificationHandler) UnstarInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.UnstarInApp(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification unstarred", nil)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/:id/archive
func (h *NotificationHandler) ArchiveInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.ArchiveInApp(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification archived", nil)
}

// PATCH /api/v1/projects/:projectId/notifications/inbox/:id/restore
func (h *NotificationHandler) RestoreInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.RestoreInApp(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification restored", nil)
}

// DELETE /api/v1/projects/:projectId/notifications/inbox/:id
func (h *NotificationHandler) DeleteInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.SoftDeleteInApp(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification deleted", nil)
}

// DELETE /api/v1/projects/:projectId/notifications/inbox/:id/permanent
func (h *NotificationHandler) PermanentDeleteInboxItem(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if err := h.svc.PermanentDeleteInApp(c.UserContext(), pid, nid); err != nil {
		return mapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification permanently deleted", nil)
}

// POST /api/v1/projects/:projectId/notifications/inbox/:id/click
func (h *NotificationHandler) TrackInboxClick(c *fiber.Ctx) error {
	pid, err := projectID(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	_ = h.svc.TrackInAppClick(c.UserContext(), pid, nid)
	return response.Success(c, fiber.StatusOK, "click tracked", nil)
}

