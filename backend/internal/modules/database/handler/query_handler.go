package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// QueryHandler executes structured database queries.
type QueryHandler struct {
	svc        dbSvc.QueryService
	historySvc dbSvc.QueryHistoryService
}

func NewQueryHandler(svc dbSvc.QueryService, historySvc dbSvc.QueryHistoryService) *QueryHandler {
	return &QueryHandler{svc: svc, historySvc: historySvc}
}

// ExecuteQuery runs a structured query and returns matching documents.
// Every successful execution through THIS (admin dashboard) handler is
// auto-recorded to Query History — see model.QueryHistoryEntry's doc
// comment for why the SDK-facing sdk_query_handler.go deliberately does not
// do the same.
// POST /api/v1/projects/:projectId/database/query
func (h *QueryHandler) ExecuteQuery(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var req dto.QueryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid query body")
	}

	result, err := h.svc.Execute(c.UserContext(), projectID, &req)
	if err != nil {
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		return response.Error(c, fiber.StatusInternalServerError, "query execution failed")
	}

	// Convert model results to DTOs
	docs := make([]dto.DocumentResponse, 0, len(result.Documents))
	for _, d := range result.Documents {
		docs = append(docs, docToResponse(d))
	}

	// Non-blocking history recording. Values are extracted here (not `c`
	// itself, which fiber may recycle once the handler returns) before
	// entering the goroutine — the same pattern query_service.go's Execute
	// already uses for its own background audit/usage tracking.
	if h.historySvc != nil {
		adminID := currentAdminID(c)
		resultCount := len(docs)
		if result.Count != nil {
			resultCount = int(*result.Count)
		}
		body := toSavedQueryBody(&req)
		go func() {
			_ = h.historySvc.Record(context.Background(), projectID, req.Collection, body, resultCount, result.ExecutionMs, adminID)
		}()
	}

	return response.Success(c, fiber.StatusOK, "query executed", dto.QueryResponse{
		Documents:   docs,
		Total:       result.Total,
		Count:       result.Count,
		HasMore:     result.HasMore,
		NextCursor:  result.NextCursor,
		ExecutionMs: result.ExecutionMs,
		IndexUsed:   result.IndexUsed,
		Explain:     explainToResponse(result.Explain),
	})
}

// toSavedQueryBody converts an already-executed dto.QueryRequest into the
// same model.SavedQueryBody shape used by Saved Queries, for recording into
// Query History. No re-validation is performed here — the request already
// executed successfully through h.svc.Execute above.
func toSavedQueryBody(req *dto.QueryRequest) model.SavedQueryBody {
	where := make([]model.QueryFilter, 0, len(req.Where))
	for _, w := range req.Where {
		where = append(where, model.QueryFilter{
			Field:    w.Field,
			Operator: model.QueryOperator(w.Operator),
			Value:    w.Value,
			Value2:   w.Value2,
		})
	}
	orderBy := make([]model.QueryOrderBy, 0, len(req.OrderBy))
	for _, o := range req.OrderBy {
		orderBy = append(orderBy, model.QueryOrderBy{Field: o.Field, Direction: o.Direction})
	}
	return model.SavedQueryBody{
		Where:    where,
		OrderBy:  orderBy,
		Limit:    req.Limit,
		Select:   req.Select,
		Distinct: req.Distinct,
	}
}

// explainToResponse converts model.QueryExplain to its API DTO. Returns nil
// (omitted from the JSON response via omitempty) when the request did not
// set explain: true.
func explainToResponse(e *model.QueryExplain) *dto.QueryExplainResponse {
	if e == nil {
		return nil
	}
	return &dto.QueryExplainResponse{
		ScanType:          e.ScanType,
		IndexUsed:         e.IndexUsed,
		EstimatedCost:     e.EstimatedCost,
		DocumentsScanned:  e.DocumentsScanned,
		DocumentsReturned: e.DocumentsReturned,
		PlanningMs:        e.PlanningMs,
		ExecutionMs:       e.ExecutionMs,
		RawPlan:           e.RawPlan,
		RecommendedIndex:  e.RecommendedIndex,
		Warnings:          e.Warnings,
	}
}
