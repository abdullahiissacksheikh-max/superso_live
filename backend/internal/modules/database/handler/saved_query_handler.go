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

// SavedQueryHandler manages developer-saved query definitions. Every route
// here is admin-dashboard-only (mounted under the JWT-protected
// /api/v1/projects/:projectId/database group) — there is no SDK/REST
// surface for external applications.
type SavedQueryHandler struct {
	svc dbSvc.SavedQueryService
}

func NewSavedQueryHandler(svc dbSvc.SavedQueryService) *SavedQueryHandler {
	return &SavedQueryHandler{svc: svc}
}

// currentAdminID reads the acting developer's ID off the JWT claims the
// same way rules_handler.go's DeployRules does — empty string if absent.
func currentAdminID(c *fiber.Ctx) string {
	if id, ok := c.Locals("admin_id").(string); ok {
		return id
	}
	return ""
}

// CreateSavedQuery saves a new named query definition.
// POST /api/v1/projects/:projectId/database/saved-queries
func (h *SavedQueryHandler) CreateSavedQuery(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	var req dto.CreateSavedQueryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	sq, err := h.svc.Create(c.UserContext(), projectID, &req, currentAdminID(c))
	if err != nil {
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to save query")
	}
	return response.Success(c, fiber.StatusCreated, "query saved", savedQueryToResponse(sq))
}

// ListSavedQueries returns every saved query for a project (favorites first).
// GET /api/v1/projects/:projectId/database/saved-queries
func (h *SavedQueryHandler) ListSavedQueries(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}

	saved, err := h.svc.List(c.UserContext(), projectID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to list saved queries")
	}
	result := make([]dto.SavedQueryResponse, 0, len(saved))
	for _, sq := range saved {
		result = append(result, savedQueryToResponse(sq))
	}
	return response.Success(c, fiber.StatusOK, "saved queries loaded", result)
}

// GetSavedQuery returns a single saved query.
// GET /api/v1/projects/:projectId/database/saved-queries/:id
func (h *SavedQueryHandler) GetSavedQuery(c *fiber.Ctx) error {
	projectID, id, ok, err := parseProjectAndID(c)
	if !ok {
		return err
	}
	sq, err := h.svc.Get(c.UserContext(), projectID, id)
	if err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "saved query not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to get saved query")
	}
	return response.Success(c, fiber.StatusOK, "saved query loaded", savedQueryToResponse(sq))
}

// RenameSavedQuery renames an existing saved query.
// PATCH /api/v1/projects/:projectId/database/saved-queries/:id
func (h *SavedQueryHandler) RenameSavedQuery(c *fiber.Ctx) error {
	projectID, id, ok, err := parseProjectAndID(c)
	if !ok {
		return err
	}
	var req dto.RenameSavedQueryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}

	sq, err := h.svc.Rename(c.UserContext(), projectID, id, req.Name)
	if err != nil {
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to rename saved query")
	}
	return response.Success(c, fiber.StatusOK, "saved query renamed", savedQueryToResponse(sq))
}

// SetFavoriteSavedQuery marks/unmarks a saved query as a favorite.
// PATCH /api/v1/projects/:projectId/database/saved-queries/:id/favorite
func (h *SavedQueryHandler) SetFavoriteSavedQuery(c *fiber.Ctx) error {
	projectID, id, ok, err := parseProjectAndID(c)
	if !ok {
		return err
	}
	var req dto.SetFavoriteRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	sq, err := h.svc.SetFavorite(c.UserContext(), projectID, id, req.IsFavorite)
	if err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "saved query not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to update saved query")
	}
	return response.Success(c, fiber.StatusOK, "saved query updated", savedQueryToResponse(sq))
}

// DuplicateSavedQuery clones an existing saved query under a new name.
// POST /api/v1/projects/:projectId/database/saved-queries/:id/duplicate
func (h *SavedQueryHandler) DuplicateSavedQuery(c *fiber.Ctx) error {
	projectID, id, ok, err := parseProjectAndID(c)
	if !ok {
		return err
	}
	var req dto.DuplicateSavedQueryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}

	sq, err := h.svc.Duplicate(c.UserContext(), projectID, id, req.Name, currentAdminID(c))
	if err != nil {
		var de *dbErrors.DatabaseError
		if dbErrors.As(err, &de) {
			return response.Error(c, de.StatusCode, de.Message)
		}
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "saved query not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to duplicate saved query")
	}
	return response.Success(c, fiber.StatusCreated, "saved query duplicated", savedQueryToResponse(sq))
}

// DeleteSavedQuery removes a saved query.
// DELETE /api/v1/projects/:projectId/database/saved-queries/:id
func (h *SavedQueryHandler) DeleteSavedQuery(c *fiber.Ctx) error {
	projectID, id, ok, err := parseProjectAndID(c)
	if !ok {
		return err
	}
	if err := h.svc.Delete(c.UserContext(), projectID, id); err != nil {
		if isDBNotFound(err) {
			return response.Error(c, fiber.StatusNotFound, "saved query not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to delete saved query")
	}
	return response.Success(c, fiber.StatusOK, "saved query deleted", nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

// parseProjectAndID parses the two path params ("projectId" and "id") shared
// by every saved-query and query-history detail route, returning a ready-to-
// return error response on failure so callers can `return err` directly.
// parseProjectAndID parses both path ids. ok=false means the 400 response has
// already been written and the caller must return err immediately (ARCH-03:
// callers previously tested only err, which is nil after a written response,
// and continued with uuid.Nil).
func parseProjectAndID(c *fiber.Ctx) (uuid.UUID, uuid.UUID, bool, error) {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return uuid.Nil, uuid.Nil, false, response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, uuid.Nil, false, response.Error(c, fiber.StatusBadRequest, "invalid ID")
	}
	return projectID, id, true, nil
}

func savedQueryToResponse(sq *model.SavedQuery) dto.SavedQueryResponse {
	where := make([]dto.WhereClause, 0, len(sq.Body.Where))
	for _, f := range sq.Body.Where {
		where = append(where, dto.WhereClause{
			Field:    f.Field,
			Operator: string(f.Operator),
			Value:    f.Value,
			Value2:   f.Value2,
		})
	}
	orderBy := make([]dto.OrderClause, 0, len(sq.Body.OrderBy))
	for _, o := range sq.Body.OrderBy {
		orderBy = append(orderBy, dto.OrderClause{Field: o.Field, Direction: o.Direction})
	}
	return dto.SavedQueryResponse{
		ID:         sq.ID.String(),
		Name:       sq.Name,
		Collection: sq.Collection,
		Where:      where,
		OrderBy:    orderBy,
		Limit:      sq.Body.Limit,
		Select:     sq.Body.Select,
		Distinct:   sq.Body.Distinct,
		IsFavorite: sq.IsFavorite,
		CreatedBy:  sq.CreatedBy,
		CreatedAt:  model.FormatTimestamp(sq.CreatedAt),
		UpdatedAt:  model.FormatTimestamp(sq.UpdatedAt),
	}
}
