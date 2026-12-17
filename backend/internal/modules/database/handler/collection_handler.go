package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/errcontext"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// CollectionHandler handles collection management requests.
type CollectionHandler struct {
	svc dbSvc.CollectionService
}

func NewCollectionHandler(svc dbSvc.CollectionService) *CollectionHandler {
	return &CollectionHandler{svc: svc}
}

// ListCollections returns all top-level collections for a project.
// GET /api/v1/projects/:projectId/database/collections
func (h *CollectionHandler) ListCollections(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var parentPath *string
	if p := c.Query("parent_path"); p != "" {
		parentPath = &p
	}

	cols, err := h.svc.List(c.UserContext(), projectID, parentPath)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list collections")
	}

	result := make([]dto.CollectionResponse, 0, len(cols))
	for _, col := range cols {
		result = append(result, collectionToResponse(col))
	}
	return response.Success(c, fiber.StatusOK, "collections loaded", result)
}

// GetCollection returns metadata for a single collection.
// GET /api/v1/projects/:projectId/database/collections/*
func (h *CollectionHandler) GetCollection(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	path := strings.Clone(c.Params("*"))

	col, err := h.svc.Get(c.UserContext(), projectID, path)
	if err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "collection not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to get collection")
	}
	return response.Success(c, fiber.StatusOK, "collection loaded", collectionToResponse(col))
}

// CreateCollection creates a new collection.
// POST /api/v1/projects/:projectId/database/collections
func (h *CollectionHandler) CreateCollection(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	actor, ok := c.Locals("admin_id").(uuid.UUID)
	if !ok || actor == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}

	var req dto.CreateCollectionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Path == "" {
		req.Path = req.Name
	}

	ctx := authz.WithMutationDetails(c.UserContext(), actor.String(), "collections.upsert", req.Path)
	col, err := h.svc.Create(ctx, projectID, req.Path, req.Name, req.ParentPath)
	if err != nil {
		var coded interface {
			HTTPStatus() int
			ErrorCode() string
		}
		if errors.As(err, &coded) {
			return response.CodedError(c, coded.HTTPStatus(), coded.ErrorCode(), "configuration mutation rejected")
		}
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to create collection")
	}
	return response.Success(c, fiber.StatusCreated, "collection created", collectionToResponse(col))
}

// DeleteCollection permanently deletes the owned collection tree and history.
// DELETE /api/v1/projects/:projectId/database/collections/*
func (h *CollectionHandler) DeleteCollection(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	path := strings.Clone(c.Params("*"))

	developerID, ok := c.Locals("admin_id").(uuid.UUID)
	if !ok || developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
	var req struct {
		ConfirmationName string `json:"confirmation_name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "confirmation_name is required")
	}
	ctx := authz.WithMutationDetails(c.UserContext(), developerID.String(), "collections.purge", path)
	if err := h.svc.PurgeOwned(ctx, projectID, developerID, path, req.ConfirmationName); err != nil {
		return adminDBError(c, err, "DeleteCollection", projectID)
	}
	return response.Success(c, fiber.StatusOK, "collection deleted", nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func collectionToResponse(col *model.Collection) dto.CollectionResponse {
	return dto.CollectionResponse{
		ID:            col.ID.String(),
		Path:          col.Path,
		Name:          col.Name,
		ParentPath:    col.ParentPath,
		DocumentCount: col.DocumentCount,
		SizeBytes:     col.SizeBytes,
		CreatedAt:     model.FormatTimestamp(col.CreatedAt),
		UpdatedAt:     model.FormatTimestamp(col.UpdatedAt),
	}
}

// isDBNotFound returns true for domain NotFound errors.
func isDBNotFound(err error) bool {
	var de *dbErrors.DatabaseError
	if dbErrors.As(err, &de) {
		return de.StatusCode == 404
	}
	return false
}

// adminDBError maps a service-layer error to a structured, coded response
// for the admin dashboard — the same shape sdk/handler's sdkDBError builds
// for external SDK clients, so both surfaces are consistent. Falls back to
// a generic 500 INTERNAL_ERROR (still with the structured details attached)
// for errors that aren't a *dbErrors.DatabaseError.
//
// operation is a short label like "GetDocument" or "PatchDocument" — unlike
// the SDK side, Admin handlers don't have a single shared entry point per
// resource, so each call site passes its own label rather than deriving one
// from the route pattern.
func adminDBError(c *fiber.Ctx, err error, operation string, projectID uuid.UUID) error {
	var coded interface {
		HTTPStatus() int
		ErrorCode() string
	}
	if errors.As(err, &coded) {
		return response.CodedError(c, coded.HTTPStatus(), coded.ErrorCode(), "configuration mutation rejected")
	}
	details := errcontext.Build(c, operation, projectID.String(), "")
	var de *dbErrors.DatabaseError
	if dbErrors.As(err, &de) {
		return response.CodedErrorWithDetails(c, de.StatusCode, de.Code, de.Message, details)
	}
	return response.CodedErrorWithDetails(c, fiber.StatusInternalServerError, dbErrors.ErrInternalError.Code, dbErrors.ErrInternalError.Message, details)
}

// colLastSegment extracts the display name from a collection path.
func colLastSegment(path string) string {
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}

// supress unused warning
var _ = colLastSegment
