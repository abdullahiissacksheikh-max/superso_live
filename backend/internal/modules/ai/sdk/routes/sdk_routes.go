// Package sdkairoutes registers all SDK-facing AI Gateway endpoints.
//
// Authentication: X-API-Key ONLY — no Admin JWT anywhere in this file.
// The API key identifies the project; downstream handlers call extMiddleware.GetProjectID(c).
//
// Route table (all at /v1/ai/*):
//
//	POST   /chat    — send a chat request through the AI Gateway
package sdkairoutes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	aihandler "superso.io/core/internal/modules/ai/handler"
	aiservice "superso.io/core/internal/modules/ai/service"
)

// RegisterAISDKRoutes mounts all external SDK AI routes under /v1/ai/.
func RegisterAISDKRoutes(app *fiber.App, svc aiservice.AIService, akRepo apiKeyRepo.APIKeyRepository) {
	h := aihandler.NewSDKAIHandler(svc)

	g := app.Group("/v1/ai")
	g.Use(extMiddleware.APIKeyMiddleware(akRepo, "write"))

	// Core AI Gateway endpoint
	g.Post("/chat", h.Chat)
}
