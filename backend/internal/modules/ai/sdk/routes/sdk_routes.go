// Package sdkairoutes registers all SDK-facing AI Gateway endpoints.
//
// Authentication: X-API-Key ONLY — no Admin JWT anywhere in this file.
// The API key identifies the project; downstream handlers call extMiddleware.GetProjectID(c).
//
// Route table (all at /v1/ai/*):
//
//	POST   /chat    — send a chat request through the AI Gateway
//
// ARCH-08 (workstream C): /chat needs the project's "ai.chat" policy
// (default "auth": a signed-in end user) or a trusted server key. The
// optional end-user access token is validated for the key's project (401
// when invalid). jwtSecret is cfg.JWTSecret; when omitted the JWT_SECRET
// environment variable (the same source) is used.
package sdkairoutes

import (
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/authz"
	aihandler "superso.io/core/internal/modules/ai/handler"
	aiservice "superso.io/core/internal/modules/ai/service"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

// RegisterAISDKRoutes mounts all external SDK AI routes under /v1/ai/.
func RegisterAISDKRoutes(app *fiber.App, svc aiservice.AIService, akRepo apiKeyRepo.APIKeyRepository, jwtSecret ...string) {
	h := aihandler.NewSDKAIHandler(svc)

	g := app.Group("/v1/ai")
	g.Use(extMiddleware.APIKeyMiddleware(akRepo, "write"))

	// Core AI Gateway endpoint
	g.Post("/chat", optionalUser(jwtSecret), extMiddleware.RequirePolicy(authz.PolicyAIChat), h.Chat)
}

// optionalUser validates an end-user access token when one is sent. Without
// a usable master secret every bearer token is refused rather than
// validated against an empty key.
func optionalUser(secret []string) fiber.Handler {
	s := ""
	if len(secret) > 0 {
		s = secret[0]
	}
	if s == "" {
		s = os.Getenv("JWT_SECRET")
	}
	if s == "" {
		slog.Error("ai sdk routes: no JWT secret; end-user tokens are refused")
		return func(c *fiber.Ctx) error {
			if c.Get("Authorization") != "" {
				return response.CodedError(c, fiber.StatusUnauthorized, "INVALID_ACCESS_TOKEN", "invalid or expired access token")
			}
			return c.Next()
		}
	}
	return extMiddleware.OptionalUserAuthMiddleware(s)
}
