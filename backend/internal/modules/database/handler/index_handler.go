package handler

import (
	"context"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"strconv"
	"superso.io/core/internal/authz"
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
		indexes, err = h.svc.List(c.UserContext(), projectID, collection)
	} else {
		indexes, err = h.svc.ListAll(c.UserContext(), projectID)
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list indexes")
	}

	result := make([]dto.IndexResponse, 0, len(indexes))
	for _, idx := range indexes {
		current, err := h.freshPhysicalState(c.UserContext(), projectID, idx)
		if err != nil {
			return response.CodedError(c, fiber.StatusServiceUnavailable, "INDEX_STATUS_UNAVAILABLE", "index verification unavailable")
		}
		result = append(result, indexToResponse(current))
	}
	return response.Success(c, fiber.StatusOK, "indexes loaded", result)
}

// CreateIndex creates a new index definition.
// POST /api/v1/projects/:projectId/database/indexes
func (h *IndexHandler) CreateIndex(c *fiber.Ctx) error {
	ctx, ok := indexMutationContext(c)
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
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

	created, err := h.svc.Create(ctx, projectID, idx)
	if err != nil {
		return indexMutationError(c, err, "failed to create index")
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

	idx, err := h.svc.Get(c.UserContext(), projectID, indexID)
	if err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "index not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to get index")
	}
	idx, err = h.freshPhysicalState(c.UserContext(), projectID, idx)
	if err != nil {
		return response.CodedError(c, fiber.StatusServiceUnavailable, "INDEX_STATUS_UNAVAILABLE", "index verification unavailable")
	}
	return response.Success(c, fiber.StatusOK, "index loaded", indexToResponse(idx))
}

// UpdateIndex renames metadata only. Managed index shape and lifecycle changes
// must use the managed index workflow.
// PATCH /api/v1/projects/:projectId/database/indexes/:indexId
func (h *IndexHandler) UpdateIndex(c *fiber.Ctx) error {
	ctx, ok := indexMutationContext(c)
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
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

	updated, err := h.svc.Rename(ctx, projectID, indexID, req.Name)
	if err != nil {
		return indexMutationError(c, err, "failed to update index")
	}
	return response.Success(c, fiber.StatusOK, "index updated", indexToResponse(updated))
}

// EnableIndex enables a disabled index.
// POST /api/v1/projects/:projectId/database/indexes/:indexId/enable
func (h *IndexHandler) EnableIndex(c *fiber.Ctx) error {
	ctx, ok := indexMutationContext(c)
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	if err := h.svc.Enable(ctx, projectID, indexID); err != nil {
		return indexMutationError(c, err, "failed to enable index")
	}
	return response.Success(c, fiber.StatusOK, "index enabled", nil)
}

// DisableIndex disables an active index.
// POST /api/v1/projects/:projectId/database/indexes/:indexId/disable
func (h *IndexHandler) DisableIndex(c *fiber.Ctx) error {
	ctx, ok := indexMutationContext(c)
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	if err := h.svc.Disable(ctx, projectID, indexID); err != nil {
		return indexMutationError(c, err, "failed to disable index")
	}
	return response.Success(c, fiber.StatusOK, "index disabled", nil)
}

// DeleteIndex removes an index definition.
// DELETE /api/v1/projects/:projectId/database/indexes/:indexId
func (h *IndexHandler) DeleteIndex(c *fiber.Ctx) error {
	ctx, ok := indexMutationContext(c)
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	indexID, err := uuid.Parse(c.Params("indexId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid index ID")
	}

	if err := h.svc.Delete(ctx, projectID, indexID); err != nil {
		return indexMutationError(c, err, "failed to delete index")
	}
	return response.Success(c, fiber.StatusOK, "index deleted", nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

// Dashboard reads qualify managed readiness using the same physical service as
// the control plane. Legacy declarations never acquire a verification claim.
func (h *IndexHandler) freshPhysicalState(ctx context.Context, project uuid.UUID, idx *model.Index) (*model.Index, error) {
	if idx.ImplementationState == "legacy_definition" || idx.ImplementationState == "" || idx.State == "deleted" {
		return idx, nil
	}
	managed, ok := h.svc.(dbSvc.ManagedIndexService)
	if !ok {
		return nil, model.ErrIndexPreparationRequired
	}
	return managed.Status(ctx, project, idx.ID)
}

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
		Revision:            strconv.FormatInt(idx.Revision, 10),
		State:               idx.State,
		ImplementationState: idx.ImplementationState,
		Generation:          strconv.Itoa(idx.Generation),
		PhysicalVerified:    idx.PhysicalVerified,
		ConstraintEnforced:  idx.ConstraintEnforced,
		ID:                  idx.ID.String(),
		Collection:          idx.Collection,
		Name:                idx.Name,
		IndexType:           string(idx.IndexType),
		Fields:              fields,
		Status:              string(idx.Status),
		QueryCount:          idx.QueryCount,
		ErrorMessage:        idx.ErrorMessage,
		CreatedAt:           model.FormatTimestamp(idx.CreatedAt),
		UpdatedAt:           model.FormatTimestamp(idx.UpdatedAt),
	}
	r.LastUsedAt = model.FormatTimestampPtr(idx.LastUsedAt)
	return r
}

func indexMutationContext(c *fiber.Ctx) (context.Context, bool) {
	actor, ok := c.Locals("admin_id").(uuid.UUID)
	if !ok || actor == uuid.Nil {
		return nil, false
	}
	return authz.WithMutationDetails(c.UserContext(), actor.String(), "", ""), true
}
func indexMutationError(c *fiber.Ctx, err error, fallback string) error {
	if errors.Is(err, model.ErrIndexVersionConflict) {
		return response.CodedError(c, 409, "VERSION_CONFLICT", "index version conflict")
	}
	var de *dbErrors.DatabaseError
	if dbErrors.As(err, &de) {
		return response.CodedError(c, de.StatusCode, de.Code, de.Message)
	}
	var coded interface {
		HTTPStatus() int
		ErrorCode() string
	}
	if errors.As(err, &coded) {
		return response.CodedError(c, coded.HTTPStatus(), coded.ErrorCode(), "configuration mutation rejected")
	}
	return response.Error(c, fiber.StatusInternalServerError, fallback)
}
