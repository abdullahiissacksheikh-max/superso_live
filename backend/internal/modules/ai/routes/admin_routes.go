// Package airoutes registers all admin REST API routes for the AI Gateway module.
//
// All routes are mounted under:
//
//	/api/v1/projects/:projectId/ai/
//
// Route table:
//
//	POST   /providers                                  — create or update a provider
//	GET    /providers                                  — list all providers
//	GET    /providers/:providerName                    — get single provider
//	PATCH  /providers/:providerName/status             — enable / disable
//	DELETE /providers/:providerName                    — remove provider
//	POST   /providers/:providerName/test               — live health check
//	GET    /providers/:providerName/models             — list known models
//
//	POST   /limits                                     — save usage limits
//	GET    /limits                                     — get usage limits
//
//	GET    /analytics?period=24h|7d|30d|90d            — aggregated analytics
//	GET    /usage                                      — daily/weekly/monthly summary
//	GET    /logs?provider=&model=&success=&limit=&offset= — usage logs
package airoutes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	aihandler "superso.io/core/internal/modules/ai/handler"
	aiservice "superso.io/core/internal/modules/ai/service"
)

// RegisterAIAdminRoutes mounts all admin AI routes under /api/v1/projects/:projectId/ai/.
func RegisterAIAdminRoutes(api fiber.Router, svc aiservice.AIService, jwtSecret string) {
	h := aihandler.NewAdminAIHandler(svc)

	g := api.Group("/projects/:projectId/ai")
	g.Use(middleware.JWTProtected(jwtSecret))

	// Provider management
	g.Post("/providers", h.SaveProvider)
	g.Get("/providers", h.ListProviders)
	g.Get("/providers/:providerName", h.GetProvider)
	g.Patch("/providers/:providerName/status", h.UpdateProviderStatus)
	g.Delete("/providers/:providerName", h.DeleteProvider)
	g.Post("/providers/:providerName/test", h.TestProvider)
	g.Get("/providers/:providerName/models", h.GetAvailableModels)

	// Usage limits
	g.Post("/limits", h.SaveLimits)
	g.Get("/limits", h.GetLimits)

	// Analytics & logs
	g.Get("/analytics", h.GetAnalytics)
	g.Get("/usage", h.GetUsageSummary)
	g.Get("/logs", h.ListLogs)
}
