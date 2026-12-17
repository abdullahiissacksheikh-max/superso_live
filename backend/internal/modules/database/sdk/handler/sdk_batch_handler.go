package handler

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

const maxBatchOperations = 500

// SDKBatchHandler executes multi-operation batch writes for external SDK clients.
type SDKBatchHandler struct {
	svcs *dbSvc.DatabaseServices
}

// NewSDKBatchHandler constructs the handler.
func NewSDKBatchHandler(svcs *dbSvc.DatabaseServices) *SDKBatchHandler {
	return &SDKBatchHandler{svcs: svcs}
}

// Batch executes a sequence of write operations (create / update / patch / delete).
// POST /v1/database/batch
//
// Rules are checked per operation. A rule denial counts as a failure but does not
// abort the remaining operations. HTTP 200 is always returned with per-op outcomes.
func (h *SDKBatchHandler) Batch(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID := getUserID(c)

	var req dto.BulkWriteRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if len(req.Operations) == 0 {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "operations array must not be empty")
	}
	if len(req.Operations) > maxBatchOperations {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_LIMIT_EXCEEDED",
			fmt.Sprintf("batch cannot exceed %d operations", maxBatchOperations))
	}

	result := dto.BulkWriteResult{}

	for i, op := range req.Operations {
		if err := executeBatchOp(c, h.svcs, projectID, userID, i, op, &result); err != nil {
			// executeBatchOp records failures in result; non-nil return is a hard abort error.
			return err
		}
	}

	return response.Success(c, fiber.StatusOK, "batch complete", result)
}

// Bulk performs a mass upsert of documents into a single collection.
// POST /v1/database/bulk
//
// Request body:
//
//	{
//	  "collection": "users",
//	  "documents": [
//	    { "doc_id": "alice", "data": { ... } },
//	    { "data": { ... } }   // auto-generated ID
//	  ]
//	}
//
// Each document is created or replaced. Rules are checked once for the collection.
// This endpoint is optimised for bulk imports — up to 500 documents per request.
func (h *SDKBatchHandler) Bulk(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID := getUserID(c)

	var req dto.BulkUpsertRequest
	if err := c.BodyParser(&req); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "invalid request body")
	}
	if req.Collection == "" {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "collection is required")
	}
	if len(req.Documents) == 0 {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_INVALID", "documents array must not be empty")
	}
	if len(req.Documents) > maxBatchOperations {
		return response.CodedError(c, fiber.StatusBadRequest, "QUERY_LIMIT_EXCEEDED",
			fmt.Sprintf("bulk cannot exceed %d documents", maxBatchOperations))
	}

	if err := sdkCollectionGuard(c, h.svcs, req.Collection); err != nil {
		return sdkDBError(c, err)
	}
	// One rule check for the collection; with an ownership rule (owner_field)
	// every document is also checked with its own data (ARCH-08).
	_ = h.svcs.Rules.EnsureDefault(c.UserContext(), projectID, req.Collection, "system:write-init")
	if e, eerr := h.svcs.Rules.Expr(c.UserContext(), projectID, req.Collection, "create"); eerr != nil || !e.UsesOwnership() {
		if ok, err := checkRule(c, h.svcs, req.Collection, "create"); !ok {
			return err
		}
	}

	result := dto.BulkWriteResult{}

	// Evaluate every document before writing any: when none is allowed the
	// request is denied as a whole (403), like a single create.
	allowed := make([]bool, len(req.Documents))
	anyAllowed := false
	for i := range req.Documents {
		if req.Documents[i].Data == nil {
			req.Documents[i].Data = map[string]interface{}{}
		}
		allowed[i] = allowCreate(c, h.svcs, req.Collection, req.Documents[i].DocID, req.Documents[i].Data)
		anyAllowed = anyAllowed || allowed[i]
	}
	if !anyAllowed {
		return denyRule(c, "create")
	}

	for i, item := range req.Documents {
		if !allowed[i] {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("doc[%d] %s: denied by security rules", i, item.DocID))
			continue
		}
		_, err := dbSvc.CreateExternalDocument(c.UserContext(), h.svcs.Document, projectID, req.Collection, item.DocID, item.Data, userID)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("doc[%d] %s: %s", i, item.DocID, err.Error()))
		} else {
			result.Succeeded++
		}
	}

	return response.Success(c, fiber.StatusOK, "bulk upsert complete", result)
}

// ── shared helpers ─────────────────────────────────────────────────────────────

// executeBatchOp runs a single batch operation and records the outcome in result.
// Returns a non-nil error only for hard abort conditions (should not happen in practice).
func executeBatchOp(
	c *fiber.Ctx,
	svcs *dbSvc.DatabaseServices,
	projectID uuid.UUID,
	userID *string,
	i int,
	op dto.BulkWriteOperation,
	result *dto.BulkWriteResult,
) error {
	if op.Collection == "" {
		result.Failed++
		result.Errors = append(result.Errors, fmt.Sprintf("op[%d]: collection is required", i))
		return nil
	}
	if op.Operation == "" {
		result.Failed++
		result.Errors = append(result.Errors, fmt.Sprintf("op[%d]: operation is required", i))
		return nil
	}

	ruleOp := batchOpToRuleOp(op.Operation)
	if ruleOp == "" {
		result.Failed++
		result.Errors = append(result.Errors,
			fmt.Sprintf("op[%d]: unknown operation %q (valid: create, update, patch, delete)", i, op.Operation))
		return nil
	}

	if err := sdkCollectionGuard(c, svcs, op.Collection); err != nil {
		result.Failed++
		result.Errors = append(result.Errors, fmt.Sprintf("op[%d]: collection unavailable", i))
		return nil
	}
	// Self-heals a collection that was registered without ever receiving its
	// own db_rules row. No-op once a collection has any rule row of its own.
	// ARCH-03 (review R4): only a create provisions, as in checkRule.
	if ruleOp == "create" {
		_ = svcs.Rules.EnsureDefault(c.UserContext(), projectID, op.Collection, "system:write-init")
	}

	var allowed bool
	switch ruleOp {
	case "create":
		data := op.Data
		if data == nil {
			data = map[string]interface{}{}
		}
		allowed = allowCreate(c, svcs, op.Collection, op.DocID, data)
	case "update":
		a := docAccess{collection: op.Collection, docID: op.DocID, operation: "update"}
		if op.Operation == "patch" {
			a.patch = op.Data
		} else {
			a.newData = op.Data
		}
		allowed = allowDoc(c, svcs, a)
	default:
		allowed = allowDoc(c, svcs, docAccess{collection: op.Collection, docID: op.DocID, operation: ruleOp})
	}
	if !allowed {
		result.Failed++
		result.Errors = append(result.Errors,
			fmt.Sprintf("op[%d]: %s on %q denied by security rules", i, op.Operation, op.Collection))
		return nil
	}

	var opErr error
	switch op.Operation {
	case "create":
		if op.Data == nil {
			op.Data = map[string]interface{}{}
		}
		_, opErr = dbSvc.CreateExternalDocument(c.UserContext(), svcs.Document, projectID, op.Collection, op.DocID, op.Data, userID)
	case "update":
		_, opErr = svcs.Document.Update(c.UserContext(), projectID, op.Collection, op.DocID, op.Data, userID)
	case "patch":
		_, opErr = svcs.Document.Patch(c.UserContext(), projectID, op.Collection, op.DocID, op.Data, userID)
	case "delete":
		opErr = svcs.Document.Delete(c.UserContext(), projectID, op.Collection, op.DocID, userID)
	}

	if opErr != nil {
		result.Failed++
		result.Errors = append(result.Errors,
			fmt.Sprintf("op[%d]: %s %s/%s — %s", i, op.Operation, op.Collection, op.DocID, opErr.Error()))
	} else {
		result.Succeeded++
	}
	return nil
}

// batchOpToRuleOp maps a batch operation name to the corresponding rule operation.
func batchOpToRuleOp(op string) string {
	switch op {
	case "create":
		return "create"
	case "update", "patch":
		return "update"
	case "delete":
		return "delete"
	}
	return ""
}
