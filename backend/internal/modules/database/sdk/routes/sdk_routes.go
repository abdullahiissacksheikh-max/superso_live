// Package routes registers all public SDK database API routes under /v1/database/.
//
// ── Static meta endpoints (matched before any parameterised route) ────────────
//   POST   /v1/database/query                                          (read)
//   POST   /v1/database/batch                                          (write)
//   POST   /v1/database/count                                          (read)
//   POST   /v1/database/exists                                         (read)
//   POST   /v1/database/bulk                                           (write)
//
// ── Collections ───────────────────────────────────────────────────────────────
//   GET    /v1/database/collections                                    (read)
//   POST   /v1/database/collections                                    (write)
//   GET    /v1/database/collections/:collection                        (read)
//   PATCH  /v1/database/collections/:collection                        (write)
//   DELETE /v1/database/collections/:collection                        (delete)
//
// ── Documents — long form ────────────────────────────────────────────────────
//   GET    /v1/database/collections/:col/documents                    (read)
//   POST   /v1/database/collections/:col/documents                    (write)
//   GET    /v1/database/collections/:col/documents/:docId             (read)
//   PUT    /v1/database/collections/:col/documents/:docId             (write)
//   PATCH  /v1/database/collections/:col/documents/:docId             (write)
//   DELETE /v1/database/collections/:col/documents/:docId             (delete)
//   POST   /v1/database/collections/:col/documents/:docId/restore     (write)
//
// ── Documents — short form (Firestore-style) ──────────────────────────────────
//   GET    /v1/database/:collection                                    (read)
//   POST   /v1/database/:collection                                    (write)
//   GET    /v1/database/:collection/:docId                             (read)
//   POST   /v1/database/:collection/:docId                             (write — custom ID in URL)
//   PUT    /v1/database/:collection/:docId                             (write)
//   PATCH  /v1/database/:collection/:docId                             (write)
//   DELETE /v1/database/:collection/:docId                             (delete)
//   POST   /v1/database/:collection/:docId/restore                    (write)
//
// Route priority (Fiber v2 radix tree):
//   1. Static segments beat parameterised for the same method.
//   2. Longer paths beat shorter paths.
//   Therefore:
//   - POST /v1/database/query → query handler (static)
//   - POST /v1/database/users → /:collection create (parameterised)
//   - GET  /v1/database/collections/users → /collections/:collection (static "collections")
//   - GET  /v1/database/users → /:collection list (parameterised)
//
// All routes require a valid x-api-key header (APIKeyMiddleware).
// An optional Authorization: Bearer <user_jwt> enables rule-level identity checks.
package routes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/database/errcontext"
	sdkHandler "superso.io/core/internal/modules/database/sdk/handler"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

// RegisterSDKDatabaseRoutes mounts all /v1/database/* routes on the given Fiber app.
func RegisterSDKDatabaseRoutes(
	app *fiber.App,
	svcs *dbSvc.DatabaseServices,
	keyRepo apiKeyRepo.APIKeyRepository,
	masterSecret string,
) {
	// ── Handlers ──────────────────────────────────────────────────────────────
	collH  := sdkHandler.NewSDKCollectionHandler(svcs)
	docH   := sdkHandler.NewSDKDocumentHandler(svcs)
	queryH := sdkHandler.NewSDKQueryHandler(svcs)
	batchH := sdkHandler.NewSDKBatchHandler(svcs)

	// ── Middleware factories ───────────────────────────────────────────────────
	readKey   := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(keyRepo, "read") }
	writeKey  := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(keyRepo, "write") }
	deleteKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(keyRepo, "delete") }

	// optUserJWT runs AFTER the API key middleware (which sets project_id in locals).
	// It validates the Bearer token when present and passes through for anonymous callers.
	optUserJWT := extMiddleware.OptionalUserAuthMiddleware(masterSecret)

	// ── Route group ───────────────────────────────────────────────────────────
	db := app.Group("/v1/database")
	// Assigns/propagates a request ID for every database SDK error's
	// `details.request_id` (see errcontext.Build, used by sdkDBError).
	// Scoped to this group only — no other module's routes get this.
	db.Use(errcontext.WithRequestID())
	// Emits one structured log line per request (collection, doc_id,
	// project_id, user_id, operation, duration, success/failure) — see
	// errcontext.WithLogging. Must run after WithRequestID so the request
	// ID is already in locals when this logs.
	db.Use(errcontext.WithLogging())

	// ──────────────────────────────────────────────────────────────────────────
	// STATIC META ENDPOINTS
	// Must be registered before any parameterised route so Fiber resolves them
	// without considering /:collection as a candidate.
	// ──────────────────────────────────────────────────────────────────────────

	// Query — POST body drives all filtering, sorting, pagination, count, distinct
	db.Post("/query",        readKey(),  optUserJWT, queryH.ExecuteQuery)
	// Count — identical to query but forces count:true; returns { count, total }
	db.Post("/count",        readKey(),  optUserJWT, queryH.Count)
	// Exists — check if a document or query has any results
	db.Post("/exists",       readKey(),  optUserJWT, queryH.Exists)
	// Batch — up to 500 ops, each rule-checked, fail-fast per op
	db.Post("/batch",        writeKey(), optUserJWT, batchH.Batch)
	// Bulk — mass upsert into a single collection (up to 500 docs)
	db.Post("/bulk",         writeKey(), optUserJWT, batchH.Bulk)

	// ──────────────────────────────────────────────────────────────────────────
	// COLLECTIONS
	// "collections" is a static segment; takes priority over /:collection for
	// GET and POST.
	// ──────────────────────────────────────────────────────────────────────────

	db.Get("/collections",  readKey(),  optUserJWT, collH.ListCollections)
	db.Post("/collections", writeKey(), optUserJWT, collH.CreateCollection)

	// ──────────────────────────────────────────────────────────────────────────
	// DOCUMENTS — long form
	// Registered before /collections/:collection so the router resolves the
	// deeper /documents sub-group first.
	// ──────────────────────────────────────────────────────────────────────────

	docs := db.Group("/collections/:collection/documents")
	docs.Get("/",                readKey(),   optUserJWT, docH.ListDocuments)
	docs.Post("/",               writeKey(),  optUserJWT, docH.CreateDocument)
	docs.Get("/:docId",          readKey(),   optUserJWT, docH.GetDocument)
	docs.Put("/:docId",          writeKey(),  optUserJWT, docH.UpdateDocument)
	docs.Patch("/:docId",        writeKey(),  optUserJWT, docH.PatchDocument)
	docs.Delete("/:docId",       deleteKey(), optUserJWT, docH.DeleteDocument)
	docs.Post("/:docId/restore", writeKey(),  optUserJWT, docH.RestoreDocument)

	// ── Collection detail / update / delete ───────────────────────────────────
	// Registered AFTER the documents group (longer path wins in Fiber's radix tree).
	db.Get("/collections/:collection",    readKey(),   optUserJWT, collH.GetCollection)
	db.Patch("/collections/:collection",  writeKey(),  optUserJWT, collH.UpdateCollection)
	db.Delete("/collections/:collection", deleteKey(), optUserJWT, collH.DeleteCollection)

	// ──────────────────────────────────────────────────────────────────────────
	// DOCUMENTS — short form (Firestore-style aliases)
	// /v1/database/:collection        → list / create documents
	// /v1/database/:collection/:docId → single document operations
	//
	// These are parameterised routes; Fiber only reaches them when no static
	// route matches the same method. "collections", "query", "batch", etc. are
	// all static and are already resolved before this point.
	// ──────────────────────────────────────────────────────────────────────────

	// List / create
	db.Get("/:collection",  readKey(),  optUserJWT, docH.ListDocuments)
	db.Post("/:collection", writeKey(), optUserJWT, docH.CreateDocument)

	// Single-document operations (doc_id in URL)
	db.Get("/:collection/:docId",    readKey(),   optUserJWT, docH.GetDocument)
	db.Post("/:collection/:docId",   writeKey(),  optUserJWT, docH.CreateDocument) // create with ID in URL
	db.Put("/:collection/:docId",    writeKey(),  optUserJWT, docH.UpdateDocument)
	db.Patch("/:collection/:docId",  writeKey(),  optUserJWT, docH.PatchDocument)
	db.Delete("/:collection/:docId", deleteKey(), optUserJWT, docH.DeleteDocument)

	// Restore (three-segment path — not shadowed by two-segment /:collection/:docId)
	db.Post("/:collection/:docId/restore", writeKey(), optUserJWT, docH.RestoreDocument)
}
