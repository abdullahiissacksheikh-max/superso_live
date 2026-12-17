// Package handler contains all public SDK HTTP handlers for the database module.
// These handlers are distinct from the admin dashboard handlers:
//   - Project ID is resolved from the API key (Fiber local "project_id"), not URL params.
//   - Document operations enforce security rules via RulesService.Evaluate().
//   - Errors include machine-readable codes (e.g. COLLECTION_NOT_FOUND) for SDK clients.
package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/database/dto"
	"superso.io/core/internal/modules/database/errcontext"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

// SDKCollectionHandler handles collection management for external SDK clients.
type SDKCollectionHandler struct {
	svcs *dbSvc.DatabaseServices
}

// NewSDKCollectionHandler constructs the handler.
func NewSDKCollectionHandler(svcs *dbSvc.DatabaseServices) *SDKCollectionHandler {
	return &SDKCollectionHandler{svcs: svcs}
}

// ListCollections returns all top-level collections for the project.
// GET /v1/database/collections
func (h *SDKCollectionHandler) ListCollections(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var parentPath *string
	if p := c.Query("parent_path"); p != "" {
		parentPath = &p
	}

	cols, err := h.svcs.Collection.List(c.UserContext(), projectID, parentPath)
	if err != nil {
		return sdkDBError(c, err)
	}

	items := make([]dto.CollectionResponse, 0, len(cols))
	for _, col := range cols {
		items = append(items, sdkCollectionToResponse(col))
	}
	return response.Success(c, fiber.StatusOK, "collections loaded", items)
}

// GetCollection returns a single collection by path.
// GET /v1/database/collections/:collection
func (h *SDKCollectionHandler) GetCollection(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	path := strings.TrimSpace(strings.Clone(c.Params("collection")))
	if path == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "COLLECTION_PATH_INVALID", "collection path is required")
	}

	col, err := h.svcs.Collection.Get(c.UserContext(), projectID, path)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "collection loaded", sdkCollectionToResponse(col))
}

// CreateCollection creates a new collection.
// POST /v1/database/collections
func (h *SDKCollectionHandler) CreateCollection(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req dto.CreateCollectionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.Path == "" {
		req.Path = req.Name
	}
	if req.Path == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "COLLECTION_PATH_INVALID", "path or name is required")
	}

	col, err := h.svcs.Collection.Create(c.UserContext(), projectID, req.Path, req.Name, req.ParentPath)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "collection created", sdkCollectionToResponse(col))
}

// UpdateCollection renames or updates a collection's display name.
// PATCH /v1/database/collections/:collection
func (h *SDKCollectionHandler) UpdateCollection(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	path := strings.TrimSpace(strings.Clone(c.Params("collection")))
	if path == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "COLLECTION_PATH_INVALID", "collection path is required")
	}

	var req dto.RenameCollectionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.NewName == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "new_name is required")
	}
	// ARCH-08: collection management needs a trusted server key or the
	// project's database.manage policy (replaces the A0b rule check).
	if ok, err := checkManage(c, h.svcs, path); !ok {
		return err
	}

	// Upsert with updated name — this updates the existing row.
	col, err := h.svcs.Collection.Create(c.UserContext(), projectID, path, req.NewName, nil)
	if err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "collection updated", sdkCollectionToResponse(col))
}

// DeleteCollection removes a collection and all its documents.
// DELETE /v1/database/collections/:collection
func (h *SDKCollectionHandler) DeleteCollection(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	path := strings.TrimSpace(strings.Clone(c.Params("collection")))
	if path == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "COLLECTION_PATH_INVALID", "collection path is required")
	}

	// ARCH-08: trusted server key or database.manage policy.
	if ok, err := checkManage(c, h.svcs, path); !ok {
		return err
	}

	if err := h.svcs.Collection.Delete(c.UserContext(), projectID, path); err != nil {
		return sdkDBError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "collection deleted", nil)
}

// ── shared helpers (used by all SDK handlers in this package) ─────────────────

// sdkCollectionToResponse converts a model.Collection to the standard DTO shape.
func sdkCollectionToResponse(col *model.Collection) dto.CollectionResponse {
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

// sdkDocToResponse converts a model.Document to the standard DTO shape.
func sdkDocToResponse(d *model.Document) dto.DocumentResponse {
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

// sdkDBError maps a service-layer error to a structured SDK response.
// Every SDK collection/document/query/batch handler in this package routes
// its downstream errors through this single function, so this is the one
// place that needed to change to attach structured debugging context
// (Collection, Document ID, Project ID, User ID, Operation, Request ID,
// Timestamp — docs/database.md's error handling requirements) to every SDK
// error response, without touching each individual handler.
//
// "Operation" is derived from the HTTP method + the registered route
// pattern (e.g. "PATCH /v1/database/collections/:collection/documents/:docId"),
// not the literal resolved URL, so errors group cleanly by endpoint rather
// than fragmenting by collection/doc_id.
func sdkDBError(c *fiber.Ctx, err error) error {
	projectID := extMiddleware.GetProjectID(c)
	var userIDStr string
	if uid := getUserID(c); uid != nil {
		userIDStr = *uid
	}
	operation := c.Method() + " " + c.Route().Path
	details := errcontext.Build(c, operation, projectID.String(), userIDStr)

	var de *dbErrors.DatabaseError
	if dbErrors.As(err, &de) {
		dbErrors.MergeSafeDetails(details, de.Details)
		return response.CodedErrorWithDetails(c, de.StatusCode, de.Code, de.Message, details)
	}
	return response.CodedErrorWithDetails(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an internal error occurred", details)
}

// getUserID extracts the optional end-user ID set by OptionalUserAuthMiddleware.
// Returns nil for anonymous (API-key-only) requests.
func getUserID(c *fiber.Ctx) *string {
	uid, ok := c.Locals(extMiddleware.LocalUserID).(string)
	if !ok || uid == "" {
		return nil
	}
	return &uid
}

// checkRule evaluates the collection-level security rule for the given operation.
// Returns ACCESS_DENIED (403) if the rule denies or an error occurs. This is
// the single most frequently hit error path in normal SDK usage (every
// mutating and read call goes through it before touching the document
// service), so it gets the same structured details as sdkDBError.
//
// It returns ok=false when the request must stop: the 403 body has already
// been written and the caller must return the returned error (nil after a
// successful write) without doing any further work. Returning a non-nil
// sentinel instead would let the global ErrorHandler rewrite the structured
// ACCESS_DENIED body as a generic error, so callers test ok, never err.
// (ARCH-03: before this, callers tested err, which is nil after a written
// response, so every denial was ignored and the operation ran.)
func checkRule(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection, operation string) (bool, error) {
	if err := sdkCollectionGuard(c, svcs, collection); err != nil {
		return false, sdkDBError(c, err)
	}
	projectID := extMiddleware.GetProjectID(c)
	userID := getUserID(c)

	// Self-heal collections that were registered in db_collections before the
	// collection-initialization fix existed (or before this backend was
	// rebuilt with it) and therefore never received a default rule row.
	// EnsureDefault is a strict no-op for any collection that already has its
	// own rule row — deployed or draft, permissive or a deliberate deny-all —
	// so this can never override an admin's existing configuration; it only
	// closes the gap for collections that were never provisioned at all.
	// Scoped to mutating operations only ("create"/"update"/"delete") — never
	// on "read"/"list" — so a plain GET can never have the side effect of
	// provisioning rules for a collection name nobody has actually written to.
	// ARCH-03: only a create provisions (it materializes the collection), so
	// a denied update/delete never writes a rule row as a side effect.
	if operation == "create" {
		_ = svcs.Rules.EnsureDefault(c.UserContext(), projectID, collection, "system:write-init")
	}

	allowed, err := svcs.Rules.Evaluate(c.UserContext(), projectID, collection, operation, userID)
	if err != nil || !allowed {
		var userIDStr string
		if userID != nil {
			userIDStr = *userID
		}
		details := errcontext.Build(c, c.Method()+" "+c.Route().Path, projectID.String(), userIDStr)
		details["rule_operation"] = operation
		return false, response.CodedErrorWithDetails(c, fiber.StatusForbidden, dbErrors.ErrAccessDenied.Code, dbErrors.ErrAccessDenied.Message, details)
	}
	return true, nil
}
