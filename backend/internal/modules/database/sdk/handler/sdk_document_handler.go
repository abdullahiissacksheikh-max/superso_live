package handler

import (
	"strings"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

// SDKDocumentHandler handles document CRUD for external SDK clients.
// Every mutating operation checks collection-level security rules before proceeding.
type SDKDocumentHandler struct {
	svcs *dbSvc.DatabaseServices
}

// NewSDKDocumentHandler constructs the handler.
func NewSDKDocumentHandler(svcs *dbSvc.DatabaseServices) *SDKDocumentHandler {
	return &SDKDocumentHandler{svcs: svcs}
}

// ListDocuments returns a paginated list of documents in a collection.
// GET /v1/database/collections/:collection/documents
func (h *SDKDocumentHandler) ListDocuments(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))

	owner, ok, err := listScope(c, h.svcs, collection)
	if !ok {
		return err
	}

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 || limit > 1000 {
		limit = 50
	}

	var docs []*model.Document
	var total int64
	if len(owner) > 0 {
		// ARCH-08: ownership rule → server-side filter (same order as List).
		res, qerr := h.svcs.Query.Execute(c.UserContext(), projectID, &dto.QueryRequest{Collection: collection, Limit: limit, Offset: offset, Owner: owner})
		if qerr != nil {
			return sdkDBError(c, qerr)
		}
		docs, total = res.Documents, res.Total
	} else {
		docs, total, err = h.svcs.Document.List(c.UserContext(), projectID, collection, limit, offset)
		if err != nil {
			return sdkDBError(c, err)
		}
	}

	items := make([]dto.DocumentResponse, 0, len(docs))
	for _, d := range docs {
		items = append(items, sdkDocToResponse(d))
	}
	return response.Success(c, fiber.StatusOK, "documents loaded", dto.DocumentListResponse{
		Documents: items,
		Total:     total,
		HasMore:   int64(offset+len(docs)) < total,
	})
}

// GetDocument returns a single document by its doc_id.
// GET /v1/database/collections/:collection/documents/:docId
func (h *SDKDocumentHandler) GetDocument(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	if ok, err := checkDocRule(c, h.svcs, docAccess{collection: collection, docID: docID, operation: "read"}); !ok {
		return err
	}

	doc, err := h.svcs.Document.Get(c.UserContext(), projectID, collection, docID)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "document loaded", sdkDocToResponse(doc))
}

// CreateDocument creates a new document.
// POST /v1/database/collections/:collection/documents
func (h *SDKDocumentHandler) CreateDocument(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))
	userID := getUserID(c)

	var req dto.CreateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.Data == nil {
		req.Data = map[string]interface{}{}
	}
	// If doc_id is provided in the URL (short-form: POST /v1/database/:collection/:docId),
	// use it — URL param takes precedence over body field.
	if urlDocID := strings.Clone(c.Params("docId")); urlDocID != "" {
		req.DocID = urlDocID
	}
	if err := sdkCollectionGuard(c, h.svcs, collection); err != nil {
		return sdkDBError(c, err)
	}
	// A create provisions default rules for a new collection (ARCH-03
	// self-heal), then the create rule is evaluated with the new data.
	_ = h.svcs.Rules.EnsureDefault(c.UserContext(), projectID, collection, "system:write-init")
	if ok, err := checkCreateRule(c, h.svcs, collection, req.DocID, req.Data); !ok {
		return err
	}

	doc, err := dbSvc.CreateExternalDocument(c.UserContext(), h.svcs.Document, projectID, collection, req.DocID, req.Data, userID)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "document created", sdkDocToResponse(doc))
}

// UpdateDocument performs a full data replacement.
// PUT /v1/database/collections/:collection/documents/:docId
func (h *SDKDocumentHandler) UpdateDocument(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))
	userID := getUserID(c)

	var req dto.UpdateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.Data == nil {
		req.Data = map[string]interface{}{}
	}
	if ok, err := checkDocRule(c, h.svcs, docAccess{collection: collection, docID: docID, operation: "update", newData: req.Data}); !ok {
		return err
	}

	doc, err := h.svcs.Document.Update(c.UserContext(), projectID, collection, docID, req.Data, userID)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "document updated", sdkDocToResponse(doc))
}

// PatchDocument performs a partial merge update.
// PATCH /v1/database/collections/:collection/documents/:docId
func (h *SDKDocumentHandler) PatchDocument(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))
	userID := getUserID(c)

	var req dto.PatchDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.Data == nil {
		req.Data = map[string]interface{}{}
	}
	if ok, err := checkDocRule(c, h.svcs, docAccess{collection: collection, docID: docID, operation: "update", patch: req.Data}); !ok {
		return err
	}

	doc, err := h.svcs.Document.Patch(c.UserContext(), projectID, collection, docID, req.Data, userID)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "document patched", sdkDocToResponse(doc))
}

// DeleteDocument soft-deletes a document.
// DELETE /v1/database/collections/:collection/documents/:docId
func (h *SDKDocumentHandler) DeleteDocument(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))
	userID := getUserID(c)

	if ok, err := checkDocRule(c, h.svcs, docAccess{collection: collection, docID: docID, operation: "delete"}); !ok {
		return err
	}

	if err := h.svcs.Document.Delete(c.UserContext(), projectID, collection, docID, userID); err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "document deleted", nil)
}

// RestoreDocument un-deletes a soft-deleted document.
// POST /v1/database/collections/:collection/documents/:docId/restore
// POST /v1/database/:collection/:docId/restore  (short form)
func (h *SDKDocumentHandler) RestoreDocument(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	collection := strings.Clone(c.Params("collection"))
	docID := strings.Clone(c.Params("docId"))

	// Restoring requires write permission.
	if ok, err := checkDocRule(c, h.svcs, docAccess{collection: collection, docID: docID, operation: "restore"}); !ok {
		return err
	}

	doc, err := h.svcs.Document.Restore(c.UserContext(), projectID, collection, docID)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "document restored", sdkDocToResponse(doc))
}

// Note: max-document-size enforcement previously lived here as
// checkDocumentSize(), called from Create/Update/Patch only. It has moved to
// validator.ValidateDocumentSize(), called from DocumentService.Create/
// Update/Patch — the same check now also covers the Admin dashboard's
// document handlers and the SDK's Bulk endpoint, neither of which this
// handler-level check ever reached.
