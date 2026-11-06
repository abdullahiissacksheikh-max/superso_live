// Package routes registers all HTTP routes for the database module.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/database/errcontext"
	"superso.io/core/internal/modules/database/handler"
	"superso.io/core/internal/modules/database/service"
)

// RegisterDatabaseRoutes mounts the admin dashboard database API under:
//
//	/api/v1/projects/:projectId/database/
//
// All routes require a valid developer JWT.
func RegisterDatabaseRoutes(router fiber.Router, svcs *service.DatabaseServices, jwtSecret string) {
	overviewH    := handler.NewOverviewHandler(svcs.Overview)
	collectionH  := handler.NewCollectionHandler(svcs.Collection)
	documentH    := handler.NewDocumentHandler(svcs.Document)
	queryH       := handler.NewQueryHandler(svcs.Query, svcs.QueryHistory)
	queryHistoryH := handler.NewQueryHistoryHandler(svcs.QueryHistory)
	indexH       := handler.NewIndexHandler(svcs.Index)
	rulesH       := handler.NewRulesHandler(svcs.Rules)
	usageH       := handler.NewUsageHandler(svcs.Usage, svcs.Settings)
	auditH       := handler.NewAuditHandler(svcs.Audit)
	savedQueryH  := handler.NewSavedQueryHandler(svcs.SavedQuery)

	db := router.Group("/projects/:projectId/database")
	db.Use(middleware.JWTProtected(jwtSecret))
	// Assigns/propagates a request ID for every database admin error's
	// `details.request_id` (see errcontext.Build, used by adminDBError).
	// Scoped to this group only — no other admin module route gets this.
	db.Use(errcontext.WithRequestID())
	// Emits one structured log line per request (collection, doc_id,
	// project_id, user_id, operation, duration, success/failure) — see
	// errcontext.WithLogging. Must run after WithRequestID so the request
	// ID is already in locals when this logs.
	db.Use(errcontext.WithLogging())

	// ── Overview ──────────────────────────────────────────────────────────
	db.Get("/overview", overviewH.GetOverview)

	// ── Collections (exact routes) ────────────────────────────────────────
	db.Get("/collections", collectionH.ListCollections)
	db.Post("/collections", collectionH.CreateCollection)

	// ── Documents ─────────────────────────────────────────────────────────
	// IMPORTANT: registered BEFORE the /collections/* wildcard so Fiber's
	// router resolves GET /collections/:collection/documents before the
	// greedy wildcard can intercept it.
	// :collection supports simple names only (no slashes); subcollections
	// are addressed via the query API.
	docs := db.Group("/collections/:collection/documents")
	docs.Get("/", documentH.ListDocuments)
	docs.Post("/", documentH.CreateDocument)
	docs.Get("/:docId", documentH.GetDocument)
	docs.Put("/:docId", documentH.UpdateDocument)
	docs.Patch("/:docId", documentH.PatchDocument)
	docs.Delete("/:docId", documentH.DeleteDocument)
	docs.Post("/:docId/restore", documentH.RestoreDocument)
	docs.Get("/:docId/history", documentH.GetHistory)
	docs.Post("/:docId/history/:version/restore", documentH.RestoreVersion)

	// ── Collection detail / delete (wildcard — must come AFTER documents) ─
	db.Get("/collections/*", collectionH.GetCollection)
	db.Delete("/collections/*", collectionH.DeleteCollection)

	// ── Query Engine ──────────────────────────────────────────────────────
	db.Post("/query", queryH.ExecuteQuery)

	// ── Query History (admin-dashboard-only, read-only; auto-recorded by
	// queryH.ExecuteQuery above) ────────────────────────────────────────────
	db.Get("/query-history", queryHistoryH.ListQueryHistory)
	db.Get("/query-history/:id", queryHistoryH.GetQueryHistoryEntry)

	// ── Indexes ───────────────────────────────────────────────────────────
	db.Get("/indexes", indexH.ListIndexes)
	db.Post("/indexes", indexH.CreateIndex)
	db.Get("/indexes/:indexId", indexH.GetIndex)
	db.Patch("/indexes/:indexId", indexH.UpdateIndex)
	db.Post("/indexes/:indexId/enable", indexH.EnableIndex)
	db.Post("/indexes/:indexId/disable", indexH.DisableIndex)
	db.Delete("/indexes/:indexId", indexH.DeleteIndex)

	// ── Saved Queries (admin-dashboard-only; no SDK/external-app surface) ──
	db.Post("/saved-queries", savedQueryH.CreateSavedQuery)
	db.Get("/saved-queries", savedQueryH.ListSavedQueries)
	db.Get("/saved-queries/:id", savedQueryH.GetSavedQuery)
	db.Patch("/saved-queries/:id", savedQueryH.RenameSavedQuery)
	db.Patch("/saved-queries/:id/favorite", savedQueryH.SetFavoriteSavedQuery)
	db.Post("/saved-queries/:id/duplicate", savedQueryH.DuplicateSavedQuery)
	db.Delete("/saved-queries/:id", savedQueryH.DeleteSavedQuery)

	// ── Rules ─────────────────────────────────────────────────────────────
	db.Get("/rules", rulesH.ListRules)
	db.Get("/rules/default", rulesH.GetRules)
	db.Get("/rules/collection/:collection", rulesH.GetRules)
	db.Put("/rules", rulesH.UpsertRules)
	db.Post("/rules/deploy", rulesH.DeployRules)
	db.Delete("/rules/collection/:collection", rulesH.DeleteRules)

	// ── Usage ─────────────────────────────────────────────────────────────
	db.Get("/usage", usageH.GetUsage)

	// ── Settings ──────────────────────────────────────────────────────────
	db.Get("/settings", usageH.GetSettings)
	db.Put("/settings", usageH.UpdateSettings)

	// ── Audit Logs ────────────────────────────────────────────────────────
	db.Get("/logs", auditH.ListLogs)
}
