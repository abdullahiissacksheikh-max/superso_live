// Package routes registers all public SDK realtime routes.
//
// WebSocket endpoint (real-time subscriptions):
//
//	GET  /v1/realtime
//	     Query params: api_key=<key> (required), token=<jwt> (optional)
//
// REST endpoints (for SDK clients that cannot maintain a WebSocket):
//
//	POST /v1/realtime/publish         — broadcast an event to a channel (write key)
//	POST /v1/realtime/broadcast       — alias for publish (write key)
//	GET  /v1/realtime/presence/:channel — get current presence (read key)
//
// Route architecture note:
//
//	The WebSocket upgrade check (CheckUpgrade) is registered as a route-level
//	middleware directly on GET /v1/realtime. It is NOT applied via router.Use()
//	because that would intercept the REST sub-paths (/publish, /broadcast, etc.).
//	The REST routes carry their own API key middleware.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	rtHandler "superso.io/core/internal/modules/realtime/handler"
	rtSvc "superso.io/core/internal/modules/realtime/service"
)

// RegisterSDKRealtimeRoutes mounts all /v1/realtime/* routes on app.
func RegisterSDKRealtimeRoutes(
	app *fiber.App,
	svcs *rtSvc.RealtimeServices,
	keyRepo apiKeyRepo.APIKeyRepository,
	jwtSecret string,
) {
	wsH    := rtHandler.NewWebSocketHandler(svcs, keyRepo, jwtSecret)
	adminH := rtHandler.NewAdminHandler(svcs)

	readKey  := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(keyRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(keyRepo, "write") }
	optJWT   := extMiddleware.OptionalUserAuthMiddleware(jwtSecret)

	// ── WebSocket ─────────────────────────────────────────────────────────
	// CheckUpgrade validates the API key and stores project_id in Locals.
	// websocket.New performs the actual HTTP → WS protocol upgrade.
	// Route-level middleware means CheckUpgrade runs only for this one route —
	// the REST routes below are unaffected.
	app.Get("/v1/realtime", wsH.CheckUpgrade, websocket.New(wsH.Handle))

	// ── REST ──────────────────────────────────────────────────────────────
	rt := app.Group("/v1/realtime")
	rt.Post("/publish",          writeKey(), optJWT, adminH.SDKPublish)
	rt.Post("/broadcast",        writeKey(), optJWT, adminH.SDKBroadcast)
	rt.Get("/presence/:channel", readKey(),  optJWT, adminH.SDKGetPresence)
}
