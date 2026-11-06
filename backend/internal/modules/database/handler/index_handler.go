package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// IndexHandler manages database index definitions.
type IndexHandler struct {
	svc dbSvc.IndexService
}

func NewIndexHandler(svc dbSvc.IndexService) *IndexHandler {
	return &IndexHandler{svc: svc}
}

// ListIndexes returns all indexes for a project (optionally filtered by collection).
// GET /api/v1/projects/:projectId/database/indexes
func (h *IndexHandler) ListIndexes(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	collection := c.Query("collection")
	var indexes []*model.Index

	if collection != "" {
		indexes, err = h.svc.List(c.Context(), projectID, collection)
	} else {
		indexes, err = h.svc.ListAll(c.Context(), projectID)
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list indexes")
	}

	result := make([]dto.IndexResponse, 0, len(indexes))
	for _, idx := range indexes {
		result = append(result, indexToResponse(idx))
	}
	return response.Success(c, fiber.StatusOK, "indexes loaded", result)
}

// CreateIndex creates a new index definition.
// POST /api/v1/projects/:projectId/database/indexes
func (h *IndexHandler) CreateIndex(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var req dto.CreateIndexRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	// Convert DTO fields to model fields
	fields := make([]model.IndexField, 0, len(req.Fields))
	for _, f := range req.Fields {
		fields = append(fields, model.IndexField{
			Field: f.Field,
			Order: f.Order,
			Type:  f.Type,
		})
	}

	idx := &model.Index{
		ProjectID:  projectID,
		Collection: req.Collection,
		Name:       req.Name,
		IndexType:  model.IndexType(req.IndexType),
		Fields:     fields,
		Status:     model.IndexStatusReady,
	}

	created, err := h.svc.Create(c.Context(), projectID, idx)
	if err != nil {
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to create index")
	}
	return response.Success(c, fiber.StatusCreated, "index created", indexToResponse(created))
}

// GetIndex returns a single index definition.
// GET /api/v1/projects/:projectId/database/indexes/:indexId
func (h *IndexHandler) GetIndex(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	idx, err := h.svc.Get(c.Context(), projectID, indexID)
	if err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "index not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to get index")
	}
	return response.Success(c, fiber.StatusOK, "index loaded", indexToResponse(idx))
}

// UpdateIndex renames an existing index. Only `name` may be changed —
// fields, index_type, and collection are immutable through this endpoint,
// since changing them would require rebuilding the underlying index, which
// this engine does not build/manage yet (see IndexService.Create's comment:
// "we don't build PG indexes here yet"). Use Delete + Create to change an
// index's shape.
// PATCH /api/v1/projects/:projectId/database/indexes/:indexId
func (h *IndexHandler) UpdateIndex(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	var req dto.UpdateIndexRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}

	updated, err := h.svc.Rename(c.Context(), projectID, indexID, req.Name)
	if err != nil {
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to update index")
	}
	return response.Success(c, fiber.StatusOK, "index updated", indexToResponse(updated))
}

// EnableIndex enables a disabled index.
// POST /api/v1/projects/:projectId/database/indexes/:indexId/enable
func (h *IndexHandler) EnableIndex(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	if err := h.svc.Enable(c.Context(), projectID, indexID); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to enable index")
	}
	return response.Success(c, fiber.StatusOK, "index enabled", nil)
}

// DisableIndex disables an active index.
// POST /api/v1/projects/:projectId/database/indexes/:indexId/disable
func (h *IndexHandler) DisableIndex(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	if err := h.svc.Disable(c.Context(), projectID, indexID); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to disable index")
	}
	return response.Success(c, fiber.StatusOK, "index disabled", nil)
}

// DeleteIndex removes an index definition.
// DELETE /api/v1/projects/:projectId/database/indexes/:indexId
func (h *IndexHandler) DeleteIndex(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	if err := h.svc.Delete(c.Context(), projectID, indexID); err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "index not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to delete index")
	}
	return response.Success(c, fiber.StatusOK, "index deleted", nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func indexToResponse(idx *model.Index) dto.IndexResponse {
	fields := make([]dto.IndexFieldDTO, 0, len(idx.Fields))
	for _, f := range idx.Fields {
		fields = append(fields, dto.IndexFieldDTO{
			Field: f.Field,
			Order: f.Order,
			Type:  f.Type,
		})
	}

	r := dto.IndexResponse{
		ID:          idx.ID.String(),
		Collection:  idx.Collection,
		Name:        idx.Name,
		IndexType:   string(idx.IndexType),
		Fields:      fields,
		Status:      string(idx.Status),
		QueryCount:  idx.QueryCount,
		ErrorMessage: idx.ErrorMessage,
		CreatedAt:   model.FormatTimestamp(idx.CreatedAt),
		UpdatedAt:   model.FormatTimestamp(idx.UpdatedAt),
	}
	r.LastUsedAt = model.FormatTimestampPtr(idx.LastUsedAt)
	return r
}
