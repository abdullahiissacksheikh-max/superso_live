package handler

// ARCH-08 (workstream C): document-level policy checks (owner, owner_field,
// role) and server-side list filters for the SDK database routes.

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/modules/database/errcontext"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

// denyRule writes the structured 403 ACCESS_DENIED (operation and
// collection only, never document data).
func denyRule(c *fiber.Ctx, operation string) error {
	projectID := extMiddleware.GetProjectID(c)
	uid := ""
	if u := getUserID(c); u != nil {
		uid = *u
	}
	details := errcontext.Build(c, c.Method()+" "+c.Route().Path, projectID.String(), uid)
	details["rule_operation"] = operation
	return response.CodedErrorWithDetails(c, fiber.StatusForbidden, dbErrors.ErrAccessDenied.Code, dbErrors.ErrAccessDenied.Message, details)
}

func uidOf(c *fiber.Ctx) string {
	if u := getUserID(c); u != nil {
		return *u
	}
	return ""
}

func createdBy(d *model.Document) string {
	if d == nil || d.CreatedBy == nil {
		return ""
	}
	return *d.CreatedBy
}

// mergeShallow is the data after a PATCH (top-level merge).
func mergeShallow(base, patch map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(base)+len(patch))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range patch {
		out[k] = v
	}
	return out
}

// docAccess describes the document an operation targets.
type docAccess struct {
	collection string
	docID      string
	operation  string                 // read | update | delete | restore
	newData    map[string]interface{} // update: replacement data
	patch      map[string]interface{} // patch: merged into the stored data
	trusted    bool                   // a trusted server key bypasses rules
}

// checkDocRule authorizes an operation on one existing document. When the
// rule depends on the document (owner/owner_field) the document is loaded;
// a missing document is denied like a foreign one (no existence oracle).
// ok=false means the response has been written.
func checkDocRule(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, a docAccess) (bool, error) {
	if allowDoc(c, svcs, a) {
		return true, nil
	}
	op := a.operation
	if op == "restore" {
		op = "update"
	}
	return false, denyRule(c, op)
}

// selfRoleWrite reports a non-trusted write to the caller's own document in
// a role-source collection: never allowed, whatever the rules say (review C
// F1 — prevents self-promotion through any role-only write rule).
func selfRoleWrite(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection, docID string) bool {
	uid := uidOf(c)
	if uid == "" || docID != uid {
		return false
	}
	src, err := svcs.Rules.IsRoleSource(c.UserContext(), extMiddleware.GetProjectID(c), collection)
	return err != nil || src
}

// allowDoc is checkDocRule without writing a response (batch operations).
func allowDoc(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, a docAccess) bool {
	if sdkCollectionGuard(c, svcs, a.collection) != nil {
		return false
	}
	if a.trusted || extMiddleware.IsTrustedServer(c) {
		return true
	}
	if (a.operation == "update" || a.operation == "restore") && selfRoleWrite(c, svcs, a.collection, a.docID) {
		return false
	}
	projectID := extMiddleware.GetProjectID(c)
	op := a.operation
	if op == "restore" {
		op = "update"
	}
	e, err := svcs.Rules.Expr(c.UserContext(), projectID, a.collection, op)
	if err != nil {
		return false
	}
	var res *authz.Resource
	if e.UsesOwnership() {
		var doc *model.Document
		var gerr error
		if a.operation == "restore" {
			doc, gerr = svcs.Document.GetAny(c.UserContext(), projectID, a.collection, a.docID)
		} else {
			doc, gerr = svcs.Document.Get(c.UserContext(), projectID, a.collection, a.docID)
		}
		if gerr == nil && doc != nil {
			res = &authz.Resource{CreatedBy: createdBy(doc), Data: doc.Data}
			switch {
			case a.newData != nil:
				res.NewData = a.newData
			case a.patch != nil:
				res.NewData = mergeShallow(doc.Data, a.patch)
			}
		}
	}
	ok, err := svcs.Rules.Allow(c.UserContext(), projectID, a.collection, op, uidOf(c), res)
	return err == nil && ok
}

// checkCreateRule authorizes a create with the new data (owner: a signed-in
// creator; owner_field: the field must equal the caller).
func checkCreateRule(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection, docID string, data map[string]interface{}) (bool, error) {
	if allowCreate(c, svcs, collection, docID, data) {
		return true, nil
	}
	return false, denyRule(c, "create")
}

// allowCreate is checkCreateRule without writing a response.
func allowCreate(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection, docID string, data map[string]interface{}) bool {
	if sdkCollectionGuard(c, svcs, collection) != nil {
		return false
	}
	if extMiddleware.IsTrustedServer(c) {
		return true
	}
	if selfRoleWrite(c, svcs, collection, docID) {
		return false
	}
	uid := uidOf(c)
	ok, err := svcs.Rules.Allow(c.UserContext(), extMiddleware.GetProjectID(c), collection, "create", uid, &authz.Resource{Creating: true, CreatedBy: uid, Data: data})
	return err == nil && ok
}

// checkManage authorizes collection management (rename/delete; ARCH-08,
// ARCH-F11): a trusted server key or the project's database.manage policy.
// A collection used as a role source cannot be renamed or deleted.
func checkManage(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection string) (bool, error) {
	if err := sdkCollectionGuard(c, svcs, collection); err != nil {
		return false, sdkDBError(c, err)
	}
	src, err := svcs.Rules.IsRoleSource(c.UserContext(), extMiddleware.GetProjectID(c), collection)
	if err != nil {
		return false, response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	if src {
		return false, response.CodedError(c, fiber.StatusConflict, "ROLE_SOURCE_IN_USE",
			"this collection is used as a role source by the project's rules or policies")
	}
	return extMiddleware.CheckPolicy(c, authz.PolicyDatabaseManage)
}

// listScope evaluates the list rule: everything, a server-side ownership
// filter, or a 403. A trusted server key sees everything.
func listScope(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection string) ([]model.OwnerPred, bool, error) {
	if err := sdkCollectionGuard(c, svcs, collection); err != nil {
		return nil, false, sdkDBError(c, err)
	}
	if extMiddleware.IsTrustedServer(c) {
		return nil, true, nil
	}
	sc, err := svcs.Rules.Scope(c.UserContext(), extMiddleware.GetProjectID(c), collection, uidOf(c))
	if err != nil || sc.Deny() {
		return nil, false, denyRule(c, "list")
	}
	if sc.All {
		return nil, true, nil
	}
	preds := make([]model.OwnerPred, 0, len(sc.Preds))
	for _, p := range sc.Preds {
		preds = append(preds, model.OwnerPred{Field: p.Field, Value: p.Value})
	}
	return preds, true, nil
}

func sdkCollectionGuard(c *fiber.Ctx, svcs *dbSvc.DatabaseServices, collection string) error {
	if guard, ok := svcs.Collection.(dbSvc.ManagedCollectionService); ok {
		return guard.Guard(c.UserContext(), extMiddleware.GetProjectID(c), collection)
	}
	return nil
}
