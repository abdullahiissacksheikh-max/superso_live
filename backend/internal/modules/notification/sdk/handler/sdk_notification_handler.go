// Package sdknotificationhandler implements the SDK-facing HTTP handlers for the Notification Engine.
//
// Authentication: X-API-Key only — the API key is validated by APIKeyMiddleware before any
// handler runs. Project context is injected into Fiber locals via extMiddleware.GetProjectID(c).
//
// No Admin JWT is required. No /api/v1/projects/:id path is used. This is the public
// BaaS SDK surface — equivalent to what Resend, OneSignal, and Firebase expose externally.
package sdknotificationhandler

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	notificationdto "superso.io/core/internal/modules/notification/dto"
	notificationerrors "superso.io/core/internal/modules/notification/errors"
	notificationmodel "superso.io/core/internal/modules/notification/model"
	notificationservice "superso.io/core/internal/modules/notification/service"
	"superso.io/core/pkg/response"
)

// SDKNotificationHandler handles all SDK notification endpoints.
type SDKNotificationHandler struct {
	svc *notificationservice.NotificationServices
}

// NewSDKNotificationHandler constructs the handler.
func NewSDKNotificationHandler(svc *notificationservice.NotificationServices) *SDKNotificationHandler {
	return &SDKNotificationHandler{svc: svc}
}

// sdkProjectID extracts the project UUID that APIKeyMiddleware resolved from the X-API-Key.
func sdkProjectID(c *fiber.Ctx) uuid.UUID {
	return extMiddleware.GetProjectID(c)
}

// sdkMapErr translates domain errors to HTTP status codes for SDK responses.
func sdkMapErr(c *fiber.Ctx, err error) error {
	switch err {
	case notificationerrors.ErrTemplateNotFound,
		notificationerrors.ErrDeviceNotFound,
		notificationerrors.ErrPreferencesNotFound,
		notificationerrors.ErrInAppNotFound,
		notificationerrors.ErrScheduleNotFound,
		notificationerrors.ErrEventNotFound,
		notificationerrors.ErrItemNotFound,
		notificationerrors.ErrLogNotFound:
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case notificationerrors.ErrInAppForbidden:
		return response.Error(c, fiber.StatusForbidden, err.Error())
	case notificationerrors.ErrChannelNotEnabled,
		notificationerrors.ErrProviderNotConfigured,
		notificationerrors.ErrInvalidChannel,
		notificationerrors.ErrInvalidRecipient,
		notificationerrors.ErrTemplateInactive,
		notificationerrors.ErrInvalidCron,
		notificationerrors.ErrTemplateDuplicate,
		notificationerrors.ErrEventDuplicate,
		notificationerrors.ErrScheduleCompleted,
		notificationerrors.ErrEventNoTemplates:
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error())
	default:
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
}

// ── Send ──────────────────────────────────────────────────────────────────────

// POST /v1/notifications/send
func (h *SDKNotificationHandler) Send(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.SendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	result, err := h.svc.Send(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "notification sent", result)
}

// POST /v1/notifications/broadcast
func (h *SDKNotificationHandler) Broadcast(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.BroadcastRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	batch, err := h.svc.Broadcast(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "broadcast queued", batch)
}

// POST /v1/notifications/trigger
func (h *SDKNotificationHandler) TriggerEvent(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.TriggerEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.EventKey == "" || req.RecipientID == "" {
		return response.Error(c, fiber.StatusBadRequest, "event_key and recipient_id are required")
	}
	result, err := h.svc.TriggerEvent(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event triggered", result)
}

// ── In-App inbox ──────────────────────────────────────────────────────────────

// GET /v1/notifications/inbox
// GET /v1/notifications/inbox
// user_id is optional — omitting it returns inbox items for ALL users in the project.
func (h *SDKNotificationHandler) ListInbox(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	// ARCH-F04: never project-wide for non-trusted callers.
	userID := inboxUser(c, c.Query("user_id"))
	if userID == "" && !extMiddleware.IsTrustedServer(c) {
		_, err := requireInboxUser(c, userID)
		return err
	}

	var createdAfter, createdBefore *time.Time
	if v := c.Query("created_after"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			createdAfter = &t
		}
	}
	if v := c.Query("created_before"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			createdBefore = &t
		}
	}

	filter := notificationdto.InboxFilter{
		UserID:        userID, // empty = project-wide (trusted server keys only)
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
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox retrieved", fiber.Map{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// GET /v1/notifications/inbox/users/:userId
// Alias that scopes the inbox list to a specific user via a URL parameter.
func (h *SDKNotificationHandler) ListInboxByUser(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Params("userId"))
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "userId is required")
	}

	var createdAfter, createdBefore *time.Time
	if v := c.Query("created_after"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			createdAfter = &t
		}
	}
	if v := c.Query("created_before"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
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
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox retrieved", fiber.Map{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// GET /v1/notifications/inbox/all
// Dedicated project-wide endpoint — always returns all users' inbox items, no user_id accepted.
// Supports: limit, offset, unread, archived, starred, category, search, sort, created_after, created_before.
func (h *SDKNotificationHandler) ListAllInbox(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	// ARCH-F04: project-wide only for trusted server keys; a signed-in user
	// gets their own inbox.
	scoped := inboxUser(c, "")
	if scoped == "" && !extMiddleware.IsTrustedServer(c) {
		return response.CodedError(c, fiber.StatusForbidden, "TRUSTED_KEY_REQUIRED",
			"listing every user's inbox requires a trusted server key")
	}

	var createdAfter, createdBefore *time.Time
	if v := c.Query("created_after"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			createdAfter = &t
		}
	}
	if v := c.Query("created_before"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			createdBefore = &t
		}
	}

	filter := notificationdto.InboxFilter{
		UserID:        scoped, // empty = project-wide (trusted server keys only)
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
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox retrieved", fiber.Map{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// GET /v1/notifications/inbox/count
func (h *SDKNotificationHandler) GetInboxCount(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	total, unread, err := h.svc.GetInboxCount(c.UserContext(), pid, userID)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox count retrieved", fiber.Map{
		"total":  total,
		"unread": unread,
	})
}

// GET /v1/notifications/inbox/categories
func (h *SDKNotificationHandler) GetInboxCategories(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	cats, err := h.svc.GetInboxCategories(c.UserContext(), pid, userID)
	if err != nil {
		return sdkMapErr(c, err)
	}
	if cats == nil {
		cats = []string{}
	}
	return response.Success(c, fiber.StatusOK, "categories retrieved", fiber.Map{"categories": cats})
}

// GET /v1/notifications/inbox/history
func (h *SDKNotificationHandler) GetInboxHistory(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	items, total, err := h.svc.GetInboxHistory(c.UserContext(), pid, userID, limit, offset)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "inbox history retrieved", fiber.Map{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GET /v1/notifications/inbox/search
func (h *SDKNotificationHandler) SearchInbox(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))
	q := c.Query("q")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if q == "" {
		return response.Error(c, fiber.StatusBadRequest, "q is required")
	}
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	items, total, err := h.svc.SearchInbox(c.UserContext(), pid, userID, q, limit, offset)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "search results", fiber.Map{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GET /v1/notifications/inbox/:id
func (h *SDKNotificationHandler) GetInboxItem(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	item, err := h.svc.GetInAppByID(c.UserContext(), pid, nid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification retrieved", item)
}

// PATCH /v1/notifications/inbox/read-all
func (h *SDKNotificationHandler) MarkAllRead(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var body struct {
		UserID string `json:"user_id"`
	}
	_ = c.BodyParser(&body)
	body.UserID = inboxUser(c, body.UserID)
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if err := h.svc.MarkAllInAppRead(c.UserContext(), pid, body.UserID); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "all notifications marked as read", nil)
}

// PATCH /v1/notifications/inbox/archive-all
func (h *SDKNotificationHandler) ArchiveAll(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var body struct {
		UserID string `json:"user_id"`
	}
	_ = c.BodyParser(&body)
	body.UserID = inboxUser(c, body.UserID)
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if err := h.svc.ArchiveAllInApp(c.UserContext(), pid, body.UserID); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "all notifications archived", nil)
}

// DELETE /v1/notifications/inbox/delete-all
func (h *SDKNotificationHandler) DeleteAllInbox(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var body struct {
		UserID string `json:"user_id"`
	}
	_ = c.BodyParser(&body)
	body.UserID = inboxUser(c, body.UserID)
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	if err := h.svc.DeleteAllInApp(c.UserContext(), pid, body.UserID); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "all notifications deleted", nil)
}

// PATCH /v1/notifications/inbox/:id/read
func (h *SDKNotificationHandler) MarkRead(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	n, err := h.svc.MarkInAppRead(c.UserContext(), pid, nid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification marked as read", n)
}

// PATCH /v1/notifications/inbox/:id/unread
func (h *SDKNotificationHandler) MarkUnread(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.MarkInAppUnread(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification marked as unread", nil)
}

// PATCH /v1/notifications/inbox/:id/star
func (h *SDKNotificationHandler) Star(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.StarInApp(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification starred", nil)
}

// PATCH /v1/notifications/inbox/:id/unstar
func (h *SDKNotificationHandler) Unstar(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.UnstarInApp(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification unstarred", nil)
}

// PATCH /v1/notifications/inbox/:id/archive
func (h *SDKNotificationHandler) Archive(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.ArchiveInApp(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification archived", nil)
}

// PATCH /v1/notifications/inbox/:id/restore
func (h *SDKNotificationHandler) Restore(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.RestoreInApp(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification restored", nil)
}

// DELETE /v1/notifications/inbox/:id
// Soft-deletes the item (hidden from all views, preserved in history).
func (h *SDKNotificationHandler) DeleteInboxItem(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.SoftDeleteInApp(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification deleted", nil)
}

// DELETE /v1/notifications/inbox/:id/permanent
// Permanently deletes the item (irreversible).
func (h *SDKNotificationHandler) PermanentDeleteInboxItem(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.PermanentDeleteInApp(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "notification permanently deleted", nil)
}

// POST /v1/notifications/inbox/:id/click
func (h *SDKNotificationHandler) TrackClick(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	nid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid notification ID")
	}
	if ok, err := h.ownsItem(c, pid, nid); !ok {
		return err
	}
	if err := h.svc.TrackInAppClick(c.UserContext(), pid, nid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "click tracked", nil)
}

// ── Templates ─────────────────────────────────────────────────────────────────

// GET /v1/notifications/templates?channel=&limit=&offset=
func (h *SDKNotificationHandler) ListTemplates(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	channel := c.Query("channel")
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}
	templates, total, err := h.svc.ListTemplates(c.UserContext(), pid, channel, limit, offset)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "templates retrieved", fiber.Map{
		"items":  templates,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// POST /v1/notifications/templates
func (h *SDKNotificationHandler) CreateTemplate(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.CreateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	tmpl, err := h.svc.CreateTemplate(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "template created", tmpl)
}

// GET /v1/notifications/templates/:id
func (h *SDKNotificationHandler) GetTemplate(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	tid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid template ID")
	}
	tmpl, err := h.svc.GetTemplate(c.UserContext(), tid, pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	if tmpl == nil {
		return response.Error(c, fiber.StatusNotFound, notificationerrors.ErrTemplateNotFound.Error())
	}
	return response.Success(c, fiber.StatusOK, "template retrieved", tmpl)
}

// PUT /v1/notifications/templates/:id
func (h *SDKNotificationHandler) UpdateTemplate(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	tid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid template ID")
	}
	var req notificationdto.UpdateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	tmpl, err := h.svc.UpdateTemplate(c.UserContext(), tid, pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template updated", tmpl)
}

// DELETE /v1/notifications/templates/:id
func (h *SDKNotificationHandler) DeleteTemplate(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	tid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid template ID")
	}
	if err := h.svc.DeleteTemplate(c.UserContext(), tid, pid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "template deleted", nil)
}

// ── Schedules ─────────────────────────────────────────────────────────────────

// GET /v1/notifications/schedules?status=&limit=&offset=
func (h *SDKNotificationHandler) ListSchedules(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	status := c.Query("status")
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}
	schedules, total, err := h.svc.ListSchedules(c.UserContext(), pid, status, limit, offset)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedules retrieved", fiber.Map{
		"items":  schedules,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// POST /v1/notifications/schedules
func (h *SDKNotificationHandler) CreateSchedule(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.CreateScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		slog.Error("notification: schedule create body parse failed",
			"project_id", pid,
			"error", err,
			"content_type", string(c.Request().Header.ContentType()),
		)
		return response.Error(c, fiber.StatusBadRequest,
			fmt.Sprintf("invalid request body: %s", err.Error()))
	}
	sched, err := h.svc.CreateSchedule(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "schedule created", sched)
}

// GET /v1/notifications/schedules/:id
func (h *SDKNotificationHandler) GetSchedule(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	sid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid schedule ID")
	}
	sched, err := h.svc.GetSchedule(c.UserContext(), sid, pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedule retrieved", sched)
}

// PATCH /v1/notifications/schedules/:id
func (h *SDKNotificationHandler) UpdateSchedule(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	sid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid schedule ID")
	}
	var req notificationdto.UpdateScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	sched, err := h.svc.UpdateSchedule(c.UserContext(), sid, pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedule updated", sched)
}

// DELETE /v1/notifications/schedules/:id
func (h *SDKNotificationHandler) DeleteSchedule(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	sid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid schedule ID")
	}
	if err := h.svc.DeleteSchedule(c.UserContext(), sid, pid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "schedule deleted", nil)
}

// ── Queue ─────────────────────────────────────────────────────────────────────

// GET /v1/notifications/queue?status=&channel=&source=&limit=&offset=
func (h *SDKNotificationHandler) ListQueue(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}
	filter := notificationdto.QueueFilter{
		Status:  c.Query("status"),
		Channel: c.Query("channel"),
		Source:  c.Query("source"),
		Limit:   limit,
		Offset:  offset,
	}
	items, total, err := h.svc.ListQueue(c.UserContext(), pid, filter)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue retrieved", fiber.Map{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// POST /v1/notifications/queue/:id/retry
func (h *SDKNotificationHandler) RetryQueueItem(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	qid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid queue item ID")
	}
	if err := h.svc.RetryQueueItem(c.UserContext(), qid, pid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue item queued for retry", nil)
}

// DELETE /v1/notifications/queue/:id
func (h *SDKNotificationHandler) CancelQueueItem(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	qid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid queue item ID")
	}
	if err := h.svc.CancelQueueItem(c.UserContext(), qid, pid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "queue item cancelled", nil)
}

// ── Devices ───────────────────────────────────────────────────────────────────

// POST /v1/notifications/devices
func (h *SDKNotificationHandler) RegisterDevice(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.RegisterDeviceRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.UserID = inboxUser(c, req.UserID) // signed-in user: always the token's user
	device, err := h.svc.RegisterDevice(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "device registered", device)
}

// DELETE /v1/notifications/devices/:deviceId
func (h *SDKNotificationHandler) DeactivateDevice(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	did, err := uuid.Parse(c.Params("deviceId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid device ID")
	}
	if err := h.svc.DeactivateDevice(c.UserContext(), did, pid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "device deactivated", nil)
}

// GET /v1/notifications/devices?user_id=&limit=&offset=
func (h *SDKNotificationHandler) ListDevices(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 200 {
		limit = 200
	}
	devices, total, err := h.svc.ListDevices(c.UserContext(), pid, userID, limit, offset)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "devices retrieved", fiber.Map{
		"items":  devices,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// PATCH /v1/notifications/devices/:deviceId
func (h *SDKNotificationHandler) UpdateDevice(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	did, err := uuid.Parse(c.Params("deviceId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid device ID")
	}
	var body struct {
		DeviceToken string `json:"device_token"`
		AppVersion  string `json:"app_version"`
		DeviceModel string `json:"device_model"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	device, err := h.svc.UpdateDevice(c.UserContext(), did, pid, body.DeviceToken, body.AppVersion, body.DeviceModel)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "device updated", device)
}

// ── Preferences ───────────────────────────────────────────────────────────────

// GET /v1/notifications/preferences/all
// Dedicated project-wide endpoint — always returns all users' preferences, no user_id accepted.
// Supports: search, channel, enabled, limit, offset.
func (h *SDKNotificationHandler) ListAllPreferences(c *fiber.Ctx) error {
	pid := sdkProjectID(c)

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
		return sdkMapErr(c, err)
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

// GET /v1/notifications/preferences?user_id=
// GET /v1/notifications/preferences
// When user_id is omitted, returns all users' preferences for the project (project-wide).
// When user_id is supplied, returns that specific user's preferences.
func (h *SDKNotificationHandler) GetPreferences(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))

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
			return sdkMapErr(c, err)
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
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences retrieved", prefs)
}

// GET /v1/notifications/preferences/users/:userId
// Returns preferences for a specific user via URL parameter.
func (h *SDKNotificationHandler) GetPreferencesByUser(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Params("userId"))
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "userId is required")
	}
	prefs, err := h.svc.GetPreferences(c.UserContext(), pid, userID)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences retrieved", prefs)
}

// PATCH /v1/notifications/preferences
func (h *SDKNotificationHandler) UpdatePreferences(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var body struct {
		UserID string `json:"user_id"`
		notificationdto.UpdatePreferencesRequest
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	body.UserID = inboxUser(c, body.UserID)
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	prefs, err := h.svc.UpdatePreferences(c.UserContext(), pid, body.UserID, body.UpdatePreferencesRequest)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences updated", prefs)
}

// ── Preferences — enterprise extensions ──────────────────────────────────────

// POST /v1/notifications/preferences/reset
func (h *SDKNotificationHandler) ResetPreferences(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var body struct {
		UserID    string `json:"user_id"`
		UpdatedBy string `json:"updated_by"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	body.UserID = inboxUser(c, body.UserID)
	if body.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	prefs, err := h.svc.ResetPreferences(c.UserContext(), pid, body.UserID, body.UpdatedBy)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preferences reset to defaults", prefs)
}

// GET /v1/notifications/preferences/defaults
func (h *SDKNotificationHandler) GetPreferenceDefaults(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := c.Query("user_id", "")
	defaults := h.svc.GetPreferenceDefaults(pid, userID)
	return response.Success(c, fiber.StatusOK, "preference defaults retrieved", defaults)
}

// GET /v1/notifications/preferences/categories?user_id=
func (h *SDKNotificationHandler) GetPreferenceCategories(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	userID := inboxUser(c, c.Query("user_id"))
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	cats, err := h.svc.GetPreferenceCategories(c.UserContext(), pid, userID)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "categories retrieved", cats)
}

// GET /v1/notifications/preferences/timezones
func (h *SDKNotificationHandler) GetPreferenceTimezones(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "timezones retrieved", h.svc.GetPreferenceTimezones())
}

// GET /v1/notifications/preferences/languages
func (h *SDKNotificationHandler) GetPreferenceLanguages(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "languages retrieved", h.svc.GetPreferenceLanguages())
}

// GET /v1/notifications/preferences/frequencies
func (h *SDKNotificationHandler) GetPreferenceFrequencies(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "frequencies retrieved", h.svc.GetPreferenceFrequencies())
}

// POST /v1/notifications/preferences/preview
func (h *SDKNotificationHandler) PreviewPreferences(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.PreviewPreferencesRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.UserID = inboxUser(c, req.UserID)
	if req.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id is required")
	}
	result, err := h.svc.PreviewPreferences(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "preview computed", result)
}

// ── Channels ──────────────────────────────────────────────────────────────────

// GET /v1/notifications/channels
func (h *SDKNotificationHandler) GetChannels(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	channels, err := h.svc.GetChannels(c.UserContext(), pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "channels retrieved", channels)
}

// GET /v1/notifications/channels/:channel
func (h *SDKNotificationHandler) GetChannelDetail(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	channel := c.Params("channel")
	if channel == "" {
		return response.Error(c, fiber.StatusBadRequest, "channel is required")
	}
	detail, err := h.svc.GetChannelDetail(c.UserContext(), pid, channel)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "channel retrieved", detail)
}

// ── Providers status ──────────────────────────────────────────────────────────

// GET /v1/notifications/providers/status
func (h *SDKNotificationHandler) GetProviderStatus(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	status, err := h.svc.GetProviderStatus(c.UserContext(), pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "provider status retrieved", status)
}

// ── Events ────────────────────────────────────────────────────────────────────

// GET /v1/notifications/events?is_active=&category=&limit=&offset=
func (h *SDKNotificationHandler) ListEvents(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	filter := notificationdto.EventListFilter{
		Category: c.Query("category"),
		Limit:    c.QueryInt("limit", 50),
		Offset:   c.QueryInt("offset", 0),
	}
	if raw := c.Query("is_active"); raw != "" {
		v := raw == "true"
		filter.IsActive = &v
	}
	events, total, err := h.svc.ListEvents(c.UserContext(), pid, filter)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "events retrieved", fiber.Map{
		"items":  events,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

// GET /v1/notifications/events/:id
func (h *SDKNotificationHandler) GetEvent(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	event, err := h.svc.GetEventByID(c.UserContext(), eid, pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event retrieved", event)
}

// GET /v1/notifications/events/:id/templates
func (h *SDKNotificationHandler) GetEventTemplates(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	mappings, err := h.svc.GetEventTemplates(c.UserContext(), eid, pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event templates retrieved", fiber.Map{
		"items": mappings,
		"total": len(mappings),
	})
}

// PUT /v1/notifications/events/:id/templates
func (h *SDKNotificationHandler) UpdateEventTemplates(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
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
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event templates updated", fiber.Map{
		"items": mappings,
		"total": len(mappings),
	})
}

// PATCH /v1/notifications/events/:id/status
func (h *SDKNotificationHandler) UpdateEventStatus(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	var req notificationdto.UpdateEventStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	updated, err := h.svc.UpdateEventStatus(c.UserContext(), pid, eid, req.Active)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event status updated", updated)
}

// GET /v1/notifications/events/:id/history
func (h *SDKNotificationHandler) GetEventHistory(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	history, err := h.svc.GetEventHistory(c.UserContext(), eid, pid, limit, offset)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event history retrieved", history)
}

// POST /v1/notifications/events/:id/test
func (h *SDKNotificationHandler) TestEvent(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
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
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "test event triggered", result)
}

// POST /v1/notifications/events — create event via SDK
func (h *SDKNotificationHandler) CreateEvent(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	var req notificationdto.CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.EventKey == "" || req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "event_key and name are required")
	}
	ev, err := h.svc.CreateEventV2(c.UserContext(), pid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "event created", ev)
}

// PATCH /v1/notifications/events/:id — update event via SDK
func (h *SDKNotificationHandler) UpdateEvent(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	var req notificationdto.UpdateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	ev, err := h.svc.UpdateEventV2(c.UserContext(), pid, eid, req)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event updated", ev)
}

// DELETE /v1/notifications/events/:id — delete event via SDK
func (h *SDKNotificationHandler) DeleteEvent(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	eid, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid event ID")
	}
	if err := h.svc.DeleteEvent(c.UserContext(), eid, pid); err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "event deleted", nil)
}

// ── Providers ─────────────────────────────────────────────────────────────────

// GET /v1/notifications/providers
func (h *SDKNotificationHandler) GetProviders(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	providers, err := h.svc.GetAvailableProviders(c.UserContext(), pid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "providers retrieved", providers)
}

// ── Analytics ─────────────────────────────────────────────────────────────────

// GET /v1/notifications/analytics?channel=&days=
func (h *SDKNotificationHandler) GetAnalytics(c *fiber.Ctx) error {
	pid := sdkProjectID(c)
	channel := c.Query("channel")
	days := c.QueryInt("days", 30)
	if days > 365 {
		days = 365
	}
	analytics, err := h.svc.GetAnalytics(c.UserContext(), pid, channel, days)
	if err != nil {
		return sdkMapErr(c, err)
	}
	return response.Success(c, fiber.StatusOK, "analytics retrieved", analytics)
}
