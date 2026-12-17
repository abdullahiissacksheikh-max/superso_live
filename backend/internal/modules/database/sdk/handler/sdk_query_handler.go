package handler

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

// SDKQueryHandler executes structured database queries for external SDK clients.
type SDKQueryHandler struct {
	svcs *dbSvc.DatabaseServices
}

// NewSDKQueryHandler constructs the handler.
func NewSDKQueryHandler(svcs *dbSvc.DatabaseServices) *SDKQueryHandler {
	return &SDKQueryHandler{svcs: svcs}
}

// ExecuteQuery runs a structured query against a collection.
// The collection field in the request body determines which rule set is evaluated.
// POST /v1/database/query
func (h *SDKQueryHandler) ExecuteQuery(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req dto.QueryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid query body")
	}
	if req.Collection == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "collection is required")
	}

	// Enforce collection-level read rule.
	owner, ok, err := listScope(c, h.svcs, req.Collection)
	if !ok {
		return err
	}
	req.Owner = owner
	// ARCH-08 (review C F3): query plans expose row counts beyond the
	// caller's scope; only trusted server keys may request them.
	if !extMiddleware.IsTrustedServer(c) {
		req.Explain = false
	}

	result, err := h.svcs.Query.Execute(c.UserContext(), projectID, &req)
	if err != nil {
		return sdkDBError(c, err)
	}

	docs := make([]dto.DocumentResponse, 0, len(result.Documents))
	for _, d := range result.Documents {
		docs = append(docs, sdkDocToResponse(d))
	}

	return response.Success(c, fiber.StatusOK, "query executed", dto.QueryResponse{
		Documents:   docs,
		Total:       result.Total,
		Count:       result.Count,
		HasMore:     result.HasMore,
		NextCursor:  result.NextCursor,
		ExecutionMs: result.ExecutionMs,
		IndexUsed:   result.IndexUsed,
		Explain:     sdkExplainToResponse(result.Explain),
	})
}

// sdkExplainToResponse converts model.QueryExplain to its API DTO for the
// external SDK surface — see handler/query_handler.go's explainToResponse
// for the admin-surface twin (kept separate per this codebase's existing
// per-package DTO-conversion convention, e.g. docToResponse/sdkDocToResponse).
func sdkExplainToResponse(e *model.QueryExplain) *dto.QueryExplainResponse {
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

// Count returns the number of documents matching a query without fetching them.
// POST /v1/database/count
//
// Request body is the same as ExecuteQuery but count is forced to true.
// Equivalent to POST /v1/database/query with { "count": true }.
func (h *SDKQueryHandler) Count(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req dto.QueryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.Collection == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "collection is required")
	}

	owner, ok, err := listScope(c, h.svcs, req.Collection)
	if !ok {
		return err
	}
	req.Owner = owner

	// Force count mode regardless of what the caller sent.
	req.Count = true

	result, err := h.svcs.Query.Execute(c.UserContext(), projectID, &req)
	if err != nil {
		return sdkDBError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "count complete", fiber.Map{
		"count":        result.Count,
		"total":        result.Total,
		"collection":   req.Collection,
		"execution_ms": result.ExecutionMs,
	})
}

// Exists checks whether at least one document matching the request exists.
// POST /v1/database/exists
//
// Request body (two modes):
//   - { "collection": "users", "doc_id": "alice" }        — check specific document
//   - { "collection": "users", "where": [...] }           — check query result
//
// Response: { "exists": true|false, "collection": "...", "execution_ms": ... }
func (h *SDKQueryHandler) Exists(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	// Use a local struct that allows an optional doc_id alongside query fields.
	var body struct {
		dto.QueryRequest
		DocID string `json:"doc_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if body.Collection == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "collection is required")
	}

	// A doc_id lookup is a read; a filtered existence probe is a list query
	// (same rule as query/count, ARCH-03).
	var owner []model.OwnerPred
	if body.DocID != "" {
		if ok, err := checkDocRule(c, h.svcs, docAccess{collection: body.Collection, docID: body.DocID, operation: "read"}); !ok {
			return err
		}
	} else {
		o, ok, err := listScope(c, h.svcs, body.Collection)
		if !ok {
			return err
		}
		owner = o
	}

	// Mode 1: specific document lookup.
	if body.DocID != "" {
		doc, err := h.svcs.Document.Get(c.UserContext(), projectID, body.Collection, body.DocID)
		exists := err == nil && doc != nil
		return response.Success(c, fiber.StatusOK, "exists check complete", fiber.Map{
			"exists":     exists,
			"collection": body.Collection,
			"doc_id":     body.DocID,
		})
	}

	// Mode 2: query — check if any result exists.
	req := body.QueryRequest
	req.Owner = owner
	req.Count = true
	req.Limit = 1

	result, err := h.svcs.Query.Execute(c.UserContext(), projectID, &req)
	if err != nil {
		return sdkDBError(c, err)
	}

	exists := result.Total > 0
	return response.Success(c, fiber.StatusOK, "exists check complete", fiber.Map{
		"exists":       exists,
		"collection":   body.Collection,
		"execution_ms": result.ExecutionMs,
	})
}
