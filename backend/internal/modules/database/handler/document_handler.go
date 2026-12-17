package handler

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	"superso.io/core/pkg/response"
)

// DocumentHandler handles document CRUD requests for the admin dashboard.
type DocumentHandler struct {
	svc dbSvc.DocumentService
}

func NewDocumentHandler(svc dbSvc.DocumentService) *DocumentHandler {
	return &DocumentHandler{svc: svc}
}

// ListDocuments returns paginated documents in a collection.
// GET /api/v1/projects/:projectId/database/collections/:collection/documents
func (h *DocumentHandler) ListDocuments(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.TrimSpace(strings.Clone(c.Params("collection")))
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	docs, total, err := h.svc.List(c.UserContext(), projectID, collection, limit, offset)
	if err != nil {
		return adminDBError(c, err, "ListDocuments", projectID)
	}

	items := make([]dto.DocumentResponse, 0, len(docs))
	for _, d := range docs {
		items = append(items, docToResponse(d))
	}
	return response.Success(c, fiber.StatusOK, "documents loaded", dto.DocumentListResponse{
		Documents:  items,
		Total:      total,
		HasMore:    int64(offset+len(docs)) < total,
	})
}

// GetDocument returns a single document by ID.
// GET /api/v1/projects/:projectId/database/collections/:collection/documents/:docId
func (h *DocumentHandler) GetDocument(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	doc, err := h.svc.Get(c.UserContext(), projectID, collection, docID)
	if err != nil {
		return adminDBError(c, err, "GetDocument", projectID)
	}
	return response.Success(c, fiber.StatusOK, "document loaded", docToResponse(doc))
}

// CreateDocument creates a new document.
// POST /api/v1/projects/:projectId/database/collections/:collection/documents
func (h *DocumentHandler) CreateDocument(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))

	var req dto.CreateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Data == nil {
		req.Data = map[string]interface{}{}
	}

	// Actor: use admin_id from JWT locals
	var createdBy *string
	if id, ok := c.Locals("admin_id").(string); ok && id != "" {
		createdBy = &id
	}

	doc, err := dbSvc.CreateExternalDocument(c.UserContext(), h.svc, projectID, collection, req.DocID, req.Data, createdBy)
	if err != nil {
		return adminDBError(c, err, "CreateDocument", projectID)
	}
	return response.Success(c, fiber.StatusCreated, "document created", docToResponse(doc))
}

// UpdateDocument performs a full data replacement.
// PUT /api/v1/projects/:projectId/database/collections/:collection/documents/:docId
func (h *DocumentHandler) UpdateDocument(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	var req dto.UpdateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	var updatedBy *string
	if id, ok := c.Locals("admin_id").(string); ok && id != "" {
		updatedBy = &id
	}

	doc, err := h.svc.Update(c.UserContext(), projectID, collection, docID, req.Data, updatedBy)
	if err != nil {
		return adminDBError(c, err, "UpdateDocument", projectID)
	}
	return response.Success(c, fiber.StatusOK, "document updated", docToResponse(doc))
}

// PatchDocument performs a partial merge update.
// PATCH /api/v1/projects/:projectId/database/collections/:collection/documents/:docId
func (h *DocumentHandler) PatchDocument(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	var req dto.PatchDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	var updatedBy *string
	if id, ok := c.Locals("admin_id").(string); ok && id != "" {
		updatedBy = &id
	}

	doc, err := h.svc.Patch(c.UserContext(), projectID, collection, docID, req.Data, updatedBy)
	if err != nil {
		return adminDBError(c, err, "PatchDocument", projectID)
	}
	return response.Success(c, fiber.StatusOK, "document patched", docToResponse(doc))
}

// DeleteDocument soft-deletes a document.
// DELETE /api/v1/projects/:projectId/database/collections/:collection/documents/:docId
func (h *DocumentHandler) DeleteDocument(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	hard := c.Query("hard") == "true"

	var deletedBy *string
	if id, ok := c.Locals("admin_id").(string); ok && id != "" {
		deletedBy = &id
	}

	var err2 error
	if hard {
		err2 = h.svc.HardDelete(c.UserContext(), projectID, collection, docID)
	} else {
		err2 = h.svc.Delete(c.UserContext(), projectID, collection, docID, deletedBy)
	}
	if err2 != nil {
		return adminDBError(c, err2, "DeleteDocument", projectID)
	}
	return response.Success(c, fiber.StatusOK, "document deleted", nil)
}

// RestoreDocument un-deletes a soft-deleted document.
// POST /api/v1/projects/:projectId/database/collections/:collection/documents/:docId/restore
func (h *DocumentHandler) RestoreDocument(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	doc, err := h.svc.Restore(c.UserContext(), projectID, collection, docID)
	if err != nil {
		// Previously always a generic 500 regardless of cause — a
		// DOCUMENT_NOT_FOUND (e.g. restoring a doc_id that was never
		// deleted, or never existed) is now reported as a real 404 like
		// every other document error, instead of masquerading as a server
		// failure.
		return adminDBError(c, err, "RestoreDocument", projectID)
	}
	return response.Success(c, fiber.StatusOK, "document restored", docToResponse(doc))
}

// GetHistory returns the revision history of a document.
// GET /api/v1/projects/:projectId/database/collections/:collection/documents/:docId/history
func (h *DocumentHandler) GetHistory(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	history, err := h.svc.History(c.UserContext(), projectID, collection, docID, limit)
	if err != nil {
		return adminDBError(c, err, "GetHistory", projectID)
	}
	return response.Success(c, fiber.StatusOK, "history loaded", history)
}

// RestoreVersion restores a document to a specific historical version.
// POST /api/v1/projects/:projectId/database/collections/:collection/documents/:docId/history/:version/restore
func (h *DocumentHandler) RestoreVersion(c *fiber.Ctx) error {
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))
	version, err := strconv.ParseInt(c.Params("version"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid version number")
	}

	var restoredBy *string
	if id, ok := c.Locals("admin_id").(string); ok && id != "" {
		restoredBy = &id
	}

	doc, err := h.svc.RestoreVersion(c.UserContext(), projectID, collection, docID, version, restoredBy)
	if err != nil {
		return adminDBError(c, err, "RestoreVersion", projectID)
	}
	return response.Success(c, fiber.StatusOK, "version restored", docToResponse(doc))
}

// ── helpers ───────────────────────────────────────────────────────────────────

func docToResponse(d *model.Document) dto.DocumentResponse {
	return dto.DocumentResponse{
		ID:         d.ID.String(),
		DocID:      d.DocID,
		Collection: d.Collection,
		Path:       d.Path,
		Data:       d.Data,
		Version:    d.Version,
		SizeBytes:  d.SizeBytes,
		CreatedBy:  d.CreatedBy,
		UpdatedBy:  d.UpdatedBy,
		CreatedAt:  model.FormatTimestamp(d.CreatedAt),
		UpdatedAt:  model.FormatTimestamp(d.UpdatedAt),
	}
}

var _ = strings.TrimSpace
