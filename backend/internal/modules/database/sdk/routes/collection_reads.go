package routes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/database/errcontext"
	sdkHandler "superso.io/core/internal/modules/database/sdk/handler"
	dbSvc "superso.io/core/internal/modules/database/service"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

// RegisterCollectionReads exposes only collection metadata in the closed profile.
// Keep the ordinary SDK read authorization and response contracts.
func RegisterCollectionReads(app *fiber.App, svcs *dbSvc.DatabaseServices, keys apiKeyRepo.APIKeyRepository, secret string) {
	h := sdkHandler.NewSDKCollectionHandler(svcs)
	g := app.Group("/v1/database/collections", errcontext.WithRequestID(), errcontext.WithLogging(), extMiddleware.APIKeyMiddleware(keys, "read"), extMiddleware.OptionalUserAuthMiddleware(secret))
	g.Get("/", h.ListCollections)
	g.Get("/:collection", h.GetCollection)
}
