package handler

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// AuditHandler serves the immutable audit log.
type AuditHandler struct {
	svc dbSvc.AuditService
}

func NewAuditHandler(svc dbSvc.AuditService) *AuditHandler {
	return &AuditHandler{svc: svc}
}

// ListLogs returns paginated audit log entries, optionally narrowed by
// collection, operation, document_id, actor_id, and a created_at date range
// (from/to). from/to accept either RFC3339 timestamps or a bare "YYYY-MM-DD"
// date — a bare "from" date anchors to UTC midnight at the start of that
// day, a bare "to" date anchors to the last instant of that day, so a
// same-day from=to filter still matches entries throughout the day.
// GET /api/v1/projects/:projectId/database/logs
func (h *AuditHandler) ListLogs(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	filter := model.AuditLogFilter{
		Collection: c.Query("collection"),
		Operation:  c.Query("operation"),
		DocumentID: c.Query("document_id"),
		ActorID:    c.Query("actor_id"),
	}
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	if raw := c.Query("from"); raw != "" {
		t, perr := parseAuditLogTime(raw, false)
		if perr != nil {
			return adminDBError(c, dbErrors.ErrAuditFilterInvalid, "ListAuditLogs", projectID)
		}
		filter.From = &t
	}
	if raw := c.Query("to"); raw != "" {
		t, perr := parseAuditLogTime(raw, true)
		if perr != nil {
			return adminDBError(c, dbErrors.ErrAuditFilterInvalid, "ListAuditLogs", projectID)
		}
		filter.To = &t
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return adminDBError(c, dbErrors.ErrAuditFilterInvalid, "ListAuditLogs", projectID)
	}

	logs, total, err := h.svc.List(c.UserContext(), projectID, filter, limit, offset)
	if err != nil {
		return adminDBError(c, err, "ListAuditLogs", projectID)
	}

	items := make([]dto.AuditLogResponse, 0, len(logs))
	for _, l := range logs {
		items = append(items, auditToResponse(l))
	}

	return response.Success(c, fiber.StatusOK, "logs loaded", fiber.Map{
		"logs":    items,
		"total":   total,
		"has_more": int64(offset+len(logs)) < total,
	})
}

// ── helpers ───────────────────────────────────────────────────────────────────

// parseAuditLogTime accepts either a full RFC3339 timestamp or a bare
// "YYYY-MM-DD" date, matching what a plain HTML <input type="date"> or a
// client passing new Date().toISOString() would send. A bare date has no
// time component, so it's ambiguous which instant it names — endOfDay
// resolves that: false anchors it to UTC midnight at the start of that day
// (appropriate for "from"), true anchors it to the last instant of that day
// (appropriate for "to", so a same-day filter isn't accidentally empty).
// RFC3339 timestamps are used exactly as given regardless of endOfDay.
func parseAuditLogTime(raw string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		t = t.UTC()
		if endOfDay {
			t = t.Add(24*time.Hour - time.Nanosecond)
		}
		return t, nil
	}
	return time.Time{}, dbErrors.ErrAuditFilterInvalid
}

func auditToResponse(l *model.AuditLog) dto.AuditLogResponse {
	return dto.AuditLogResponse{
		ID:           l.ID.String(),
		Collection:   l.Collection,
		DocumentID:   l.DocumentID,
		Operation:    string(l.Operation),
		ActorID:      l.ActorID,
		ActorType:    string(l.ActorType),
		SDKName:      l.SDKName,
		IP:           l.IP,
		ExecutionMs:  l.ExecutionMs,
		DocsAffected: l.DocsAffected,
		BytesRead:    l.BytesRead,
		WriteBytes:   l.WriteBytes,
		Result:       string(l.Result),
		ErrorCode:    l.ErrorCode,
		Metadata:     l.Metadata,
		CreatedAt:    model.FormatTimestamp(l.CreatedAt),
	}
}
