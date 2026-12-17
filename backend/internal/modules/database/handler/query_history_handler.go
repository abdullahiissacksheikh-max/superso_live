package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// QueryHistoryHandler exposes the admin dashboard's recorded query history.
// Read-only — the only write path is query_handler.go's ExecuteQuery
// auto-recording; there is no POST/create route here.
type QueryHistoryHandler struct {
	svc dbSvc.QueryHistoryService
}

func NewQueryHistoryHandler(svc dbSvc.QueryHistoryService) *QueryHistoryHandler {
	return &QueryHistoryHandler{svc: svc}
}

// ListQueryHistory returns the most recent query executions, newest first.
// GET /api/v1/projects/:projectId/database/query-history?limit=50
func (h *QueryHistoryHandler) ListQueryHistory(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, convErr := strconv.Atoi(v); convErr == nil {
			limit = n
		}
	}

	entries, err := h.svc.List(c.UserContext(), projectID, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load query history")
	}
	result := make([]dto.QueryHistoryResponse, 0, len(entries))
	for _, e := range entries {
		result = append(result, queryHistoryToResponse(e))
	}
	return response.Success(c, fiber.StatusOK, "query history loaded", result)
}

// GetQueryHistoryEntry returns a single recorded query.
// GET /api/v1/projects/:projectId/database/query-history/:id
func (h *QueryHistoryHandler) GetQueryHistoryEntry(c *fiber.Ctx) error {
	projectID, id, ok, err := parseProjectAndID(c)
	if !ok {
		return err
	}
	e, err := h.svc.Get(c.UserContext(), projectID, id)
	if err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "query history entry not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to get query history entry")
	}
	return response.Success(c, fiber.StatusOK, "query history entry loaded", queryHistoryToResponse(e))
}

func queryHistoryToResponse(e *model.QueryHistoryEntry) dto.QueryHistoryResponse {
	where := make([]dto.WhereClause, 0, len(e.Body.Where))
	for _, f := range e.Body.Where {
		where = append(where, dto.WhereClause{
			Field:    f.Field,
			Operator: string(f.Operator),
			Value:    f.Value,
			Value2:   f.Value2,
		})
	}
	orderBy := make([]dto.OrderClause, 0, len(e.Body.OrderBy))
	for _, o := range e.Body.OrderBy {
		orderBy = append(orderBy, dto.OrderClause{Field: o.Field, Direction: o.Direction})
	}
	return dto.QueryHistoryResponse{
		ID:          e.ID.String(),
		Collection:  e.Collection,
		Where:       where,
		OrderBy:     orderBy,
		Limit:       e.Body.Limit,
		Select:      e.Body.Select,
		Distinct:    e.Body.Distinct,
		ResultCount: e.ResultCount,
		ExecutionMs: e.ExecutionMs,
		ExecutedBy:  e.ExecutedBy,
		CreatedAt:   model.FormatTimestamp(e.CreatedAt),
	}
}
