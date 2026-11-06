// Package notificationroutes registers all admin dashboard REST API routes for the Notification Engine.
//
// All routes are mounted under:
//
//	/api/v1/projects/:projectId/notifications/
//
// Route table:
//
//	GET    /overview                             — project notification overview
//	POST   /send                                 — send a notification
//	POST   /broadcast                            — broadcast to multiple recipients
//	POST   /trigger                              — trigger an event-based notification
//	GET    /providers                            — list configured providers (from auth integrations)
//	GET    /push/config                          — get push provider config (Notification-owned)
//	POST   /push/config                          — save/update push provider config
//	DELETE /push/config                          — remove push provider config
//	POST   /push/test                            — send direct test push (no queue, no template)
//	GET    /templates                            — list templates
//	POST   /templates                            — create template
//	GET    /templates/:templateId                — get template
//	PATCH  /templates/:templateId                — update template
//	DELETE /templates/:templateId                — delete template
//	GET    /logs                                 — delivery audit logs
//	GET    /queue                                — queue items
//	DELETE /queue/:itemId                        — cancel queue item
//	GET    /analytics                            — analytics summary
//	GET    /settings                             — get settings
//	PATCH  /settings                             — update settings
//	GET    /settings/verify-email-domain         — verify sender email domain in Resend account
//	GET    /devices                              — list registered devices
//	DELETE /devices/:deviceId                    — deactivate device
//	GET    /schedules                            — list schedules
//	POST   /schedules                            — create schedule
//	GET    /schedules/:scheduleId                — get schedule
//	PATCH  /schedules/:scheduleId                — update schedule
//	DELETE /schedules/:scheduleId                — delete schedule
//	GET    /events                               — list events
//	POST   /events                               — create event (templates optional — Workflow A/B)
//	GET    /events/:eventId                      — get single event
//	PATCH  /events/:eventId                      — update event
//	PUT    /events/:eventId                      — update event (alias of PATCH)
//	DELETE /events/:eventId                      — delete event
//	GET    /events/:eventId/templates            — get template mappings
//	PUT    /events/:eventId/templates            — replace template mappings
//	PATCH  /events/:eventId/templates             — replace template mappings (alias of PUT)
//	PATCH  /events/:eventId/status                — activate/deactivate only
//	GET    /events/:eventId/history               — trigger/delivery history for this event
//	POST   /events/:eventId/test                  — test-fire an event
package notificationroutes

import (
	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/middleware"
	notificationhandler "superso.io/core/internal/modules/notification/handler"
	notificationservice "superso.io/core/internal/modules/notification/service"
)

func RegisterNotificationRoutes(api fiber.Router, svc *notificationservice.NotificationServices, jwtSecret string) {
	h := notificationhandler.NewNotificationHandler(svc)

	n := api.Group("/projects/:projectId/notifications")
	n.Use(middleware.JWTProtected(jwtSecret))

	// Overview
	n.Get("/overview", h.GetOverview)

	// Send
	n.Post("/send", h.Send)
	n.Post("/broadcast", h.Broadcast)
	n.Post("/trigger", h.TriggerEvent)

	// Providers (read from auth integrations)
	n.Get("/providers", h.GetAvailableProviders)

	// Push provider config (Notification-owned — not Authentication)
	n.Get("/push/config", h.GetPushConfig)
	n.Post("/push/config", h.ConfigurePush)
	n.Delete("/push/config", h.DeletePushConfig)

	// Direct test push — bypasses queue, templates, channel-enabled checks
	n.Post("/push/test", h.TestPush)

	// Templates
	n.Get("/templates", h.ListTemplates)
	n.Post("/templates", h.CreateTemplate)
	n.Get("/templates/:templateId", h.GetTemplate)
	n.Patch("/templates/:templateId", h.UpdateTemplate)
	n.Delete("/templates/:templateId", h.DeleteTemplate)

	// Logs
	n.Get("/logs", h.ListLogs)

	// Queue — specific routes MUST be registered before parameterised /:itemId
	n.Get("/queue", h.ListQueue)
	n.Get("/queue/statistics", h.GetQueueStatistics)
	n.Get("/queue/worker", h.GetWorkerStatus)
	n.Get("/queue/history", h.GetQueueHistory)
	n.Get("/queue/:itemId", h.GetQueueItem)
	n.Delete("/queue/:itemId", h.CancelQueueItem)

	// Analytics
	n.Get("/analytics", h.GetAnalytics)

	// Settings
	n.Get("/settings", h.GetSettings)
	n.Patch("/settings", h.UpdateSettings)
	n.Get("/settings/verify-email-domain", h.VerifyEmailDomain)

	// Devices
	n.Get("/devices", h.ListDevices)
	n.Delete("/devices/:deviceId", h.DeactivateDevice)

	// Preferences (admin — JWT protected) — literal paths before param paths
	// Dedicated project-wide endpoint (no user_id ever required)
	n.Get("/preferences/all",              h.ListAllPreferences)
	n.Get("/preferences/categories",       h.GetPreferenceCategories)
	n.Get("/preferences/timezones",        h.GetPreferenceTimezones)
	n.Post("/preferences/reset",           h.ResetUserPreferences)
	n.Post("/preferences/preview",         h.PreviewUserPreferences)
	// User-scoped alias via URL param (must be before bare /preferences GET)
	n.Get("/preferences/users/:userId",    h.GetPreferencesByUser)
	// Project-wide listing when no user_id; single-user when ?user_id= is supplied
	n.Get("/preferences",                  h.GetUserPreferences)
	n.Patch("/preferences",                h.UpdateUserPreferences)

	// Schedules
	n.Get("/schedules", h.ListSchedules)
	n.Post("/schedules", h.CreateSchedule)
	n.Get("/schedules/:scheduleId", h.GetSchedule)
	n.Patch("/schedules/:scheduleId", h.UpdateSchedule)
	n.Delete("/schedules/:scheduleId", h.DeleteSchedule)

	// Events — full CRUD + template mappings + status + history + testing
	// PATCH /events/:eventId and PUT /events/:eventId both route to UpdateEvent
	// (identical handler — PUT added for v0.3.1 REST-convention compliance,
	// PATCH kept so existing integrations built against it keep working).
	// Same for /templates: PUT was the original verb, PATCH is the v0.3.1
	// addition. Neither is "the legacy one" going forward — both are supported.
	n.Get("/events", h.ListEvents)
	n.Post("/events", h.CreateEvent)
	n.Get("/events/:eventId", h.GetEvent)
	n.Patch("/events/:eventId", h.UpdateEvent)
	n.Put("/events/:eventId", h.UpdateEvent)
	n.Delete("/events/:eventId", h.DeleteEvent)
	n.Get("/events/:eventId/templates", h.GetEventTemplates)
	n.Put("/events/:eventId/templates", h.UpdateEventTemplates)
	n.Patch("/events/:eventId/templates", h.UpdateEventTemplates)
	n.Patch("/events/:eventId/status", h.UpdateEventStatus)
	n.Get("/events/:eventId/history", h.GetEventHistory)
	n.Post("/events/:eventId/test", h.TestEvent)

	// Inbox — literal sub-paths MUST come before :id param paths
	// Dedicated project-wide endpoint (no user_id ever required)
	n.Get("/inbox/all", h.ListAllInbox)
	n.Get("/inbox/count", h.GetInboxCount)
	n.Get("/inbox/categories", h.GetInboxCategories)
	n.Get("/inbox/history", h.GetInboxHistory)
	n.Get("/inbox/search", h.SearchInbox)
	n.Patch("/inbox/read-all", h.MarkAllInboxRead)
	n.Patch("/inbox/archive-all", h.ArchiveAllInbox)
	n.Delete("/inbox/delete-all", h.DeleteAllInbox)
	// User-scoped alias via URL param (before /:id to avoid collision)
	n.Get("/inbox/users/:userId", h.ListInboxByUser)
	// Project-wide listing when no user_id; single-user when ?user_id= is supplied
	n.Get("/inbox", h.ListInbox)
	n.Get("/inbox/:id", h.GetInboxItem)
	n.Patch("/inbox/:id/read", h.MarkInboxRead)
	n.Patch("/inbox/:id/unread", h.MarkInboxUnread)
	n.Patch("/inbox/:id/star", h.StarInboxItem)
	n.Patch("/inbox/:id/unstar", h.UnstarInboxItem)
	n.Patch("/inbox/:id/archive", h.ArchiveInboxItem)
	n.Patch("/inbox/:id/restore", h.RestoreInboxItem)
	n.Post("/inbox/:id/click", h.TrackInboxClick)
	n.Delete("/inbox/:id/permanent", h.PermanentDeleteInboxItem)
	n.Delete("/inbox/:id", h.DeleteInboxItem)
}
