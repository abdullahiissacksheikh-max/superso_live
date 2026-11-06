// Package routes registers all admin dashboard REST API routes for the realtime module.
//
// All routes are mounted under:
//
//	/api/v1/projects/:projectId/realtime/
//
// Route table:
//
//	GET    /overview                 — connection + usage stats
//	GET    /connections              — list active WebSocket connections
//	DELETE /connections/:connId      — forcibly close a connection
//	GET    /channels                 — list all channels (live + dashboard-created)
//	POST   /channels                 — create a named channel from the dashboard
//	GET    /presence                 — presence state for a channel (?channel=...)
//	POST   /broadcast                — send event to a channel (dashboard-initiated)
//	GET    /usage                    — daily usage metrics (?days=30)
//	GET    /audit                    — paginated audit log
//	GET    /settings                 — per-project realtime settings
//	PUT    /settings                 — update settings
package routes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	rtHandler "superso.io/core/internal/modules/realtime/handler"
	rtSvc "superso.io/core/internal/modules/realtime/service"
)

// RegisterRealtimeRoutes mounts the admin realtime routes on the given router group.
// The group is expected to be /api/v1.
func RegisterRealtimeRoutes(api fiber.Router, svcs *rtSvc.RealtimeServices, jwtSecret string) {
	h := rtHandler.NewAdminHandler(svcs)

	rt := api.Group("/projects/:projectId/realtime")
	rt.Use(middleware.JWTProtected(jwtSecret))

	rt.Get("/overview",                h.GetOverview)
	rt.Get("/connections",             h.ListConnections)
	rt.Delete("/connections/:connId",  h.DisconnectClient)
	rt.Get("/channels",                h.ListChannels)
	rt.Post("/channels",               h.CreateChannel)
	rt.Get("/presence",                h.GetPresence)
	rt.Post("/broadcast",              h.Broadcast)
	rt.Get("/usage",                   h.GetUsage)
	rt.Get("/audit",                   h.GetAudit)
	rt.Get("/settings",                h.GetSettings)
	rt.Put("/settings",                h.UpdateSettings)
}
