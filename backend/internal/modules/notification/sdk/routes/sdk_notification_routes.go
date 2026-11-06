// Package sdknotificationroutes registers all SDK-facing Notification Engine endpoints.
//
// Authentication: X-API-Key ONLY — no Admin JWT anywhere in this file.
//
// The API key identifies the project; downstream handlers call extMiddleware.GetProjectID(c).
// This mirrors how Resend, OneSignal, Firebase, and Clerk expose their SDKs publicly.
//
// Route table (all at /v1/notifications/*):
//
//	POST   /send                         — send notification            (write)
//	POST   /broadcast                    — broadcast to recipients      (write)
//	POST   /trigger                      — trigger event-based notify   (write)
//
//	GET    /inbox/all                    — list ALL inbox items (project-wide, no user_id) (read)
//	GET    /inbox                        — list inbox (project-wide or ?user_id=) (read)
//	GET    /inbox/users/:userId          — list inbox for specific user  (read)
//	GET    /inbox/count                  — total + unread counts         (read)
//	GET    /inbox/categories             — distinct categories           (read)
//	GET    /inbox/history                — full history incl. deleted    (read)
//	GET    /inbox/search                 — full-text search              (read)
//	GET    /inbox/:id                    — get single inbox item         (read)
//	PATCH  /inbox/read-all               — mark all read                (write)
//	PATCH  /inbox/archive-all            — archive all active items     (write)
//	DELETE /inbox/delete-all             — soft-delete all items        (write)
//	PATCH  /inbox/:id/read               — mark single read             (write)
//	PATCH  /inbox/:id/unread             — mark single unread           (write)
//	PATCH  /inbox/:id/star               — star item                    (write)
//	PATCH  /inbox/:id/unstar             — unstar item                  (write)
//	PATCH  /inbox/:id/archive            — archive item                 (write)
//	PATCH  /inbox/:id/restore            — restore archived item        (write)
//	POST   /inbox/:id/click              — track CTA click              (write)
//	DELETE /inbox/:id/permanent          — permanent delete             (write)
//	DELETE /inbox/:id                    — soft-delete item             (write)
//
//	GET    /templates                    — list templates               (read)
//	POST   /templates                    — create template              (write)
//	GET    /templates/:id                — get template                 (read)
//	PUT    /templates/:id                — update template              (write)
//	DELETE /templates/:id                — delete template              (write)
//
//	GET    /schedules                    — list schedules               (read)
//	POST   /schedules                    — create schedule              (write)
//	GET    /schedules/:id                — get schedule                 (read)
//	PATCH  /schedules/:id                — update schedule              (write)
//	DELETE /schedules/:id                — cancel/delete schedule       (write)
//
//	GET    /queue                        — list queue items             (read)
//	POST   /queue/:id/retry              — retry failed item            (write)
//	DELETE /queue/:id                    — cancel queue item            (write)
//
//	POST   /devices                      — register device token        (write)
//	DELETE /devices/:deviceId            — deactivate/unregister device (write)
//	GET    /devices                      — list devices                 (read)
//	PATCH  /devices/:deviceId            — update device token/metadata (write)
//
//	GET    /preferences/all              — list ALL preferences (project-wide, no user_id) (read)
//	GET    /preferences                  — get user preferences         (read)
//	PATCH  /preferences                  — update user preferences      (write)
//
//	GET    /events                       — list events                  (read)
//	POST   /events                       — create event (templates optional) (write)
//	GET    /events/:id                   — get single event             (read)
//	PATCH  /events/:id                   — update event                 (write)
//	PUT    /events/:id                   — update event (alias of PATCH) (write)
//	DELETE /events/:id                   — delete event                 (write)
//	GET    /events/:id/templates         — get template mappings        (read)
//	PUT    /events/:id/templates         — replace template mappings    (write)
//	PATCH  /events/:id/templates         — replace template mappings (alias of PUT) (write)
//	PATCH  /events/:id/status            — activate/deactivate only     (write)
//	GET    /events/:id/history           — trigger/delivery history for this event (read)
//	POST   /events/:id/test              — test-fire an event           (write)
//
//	GET    /providers                    — list available providers     (read)
//
//
//	GET    /analytics                    — get analytics report         (read)
package sdknotificationroutes

import (
	"github.com/gofiber/fiber/v2"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	sdkNotificationHandler "superso.io/core/internal/modules/notification/sdk/handler"
	notificationservice "superso.io/core/internal/modules/notification/service"
)

// RegisterSDKNotificationRoutes mounts all SDK notification endpoints at /v1/notifications/*.
// Every route is protected by APIKeyMiddleware — Admin JWT is never required here.
func RegisterSDKNotificationRoutes(
	app *fiber.App,
	svc *notificationservice.NotificationServices,
	akRepo apiKeyRepo.APIKeyRepository,
) {
	h := sdkNotificationHandler.NewSDKNotificationHandler(svc)

	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "write") }

	n := app.Group("/v1/notifications")

	// ── Send ─────────────────────────────────────────────────────────────────
	n.Post("/send", writeKey(), h.Send)
	n.Post("/broadcast", writeKey(), h.Broadcast)
	n.Post("/trigger", writeKey(), h.TriggerEvent)

	// ── In-App inbox — literal paths MUST be before param paths ────────────
	// Dedicated project-wide listing (no user_id ever required)
	n.Get("/inbox/all", readKey(), h.ListAllInbox)
	// Bulk / collection operations (no :id)
	n.Get("/inbox/count", readKey(), h.GetInboxCount)
	n.Get("/inbox/categories", readKey(), h.GetInboxCategories)
	n.Get("/inbox/history", readKey(), h.GetInboxHistory)
	n.Get("/inbox/search", readKey(), h.SearchInbox)
	n.Patch("/inbox/read-all", writeKey(), h.MarkAllRead)
	n.Patch("/inbox/archive-all", writeKey(), h.ArchiveAll)
	n.Delete("/inbox/delete-all", writeKey(), h.DeleteAllInbox)
	// User-scoped alias via URL param (must be before /:id to avoid conflict)
	n.Get("/inbox/users/:userId", readKey(), h.ListInboxByUser)
	// List (project-wide or user-scoped via ?user_id=) + single item
	n.Get("/inbox", readKey(), h.ListInbox)
	n.Get("/inbox/:id", readKey(), h.GetInboxItem)
	// Per-item state mutations
	n.Patch("/inbox/:id/read", writeKey(), h.MarkRead)
	n.Patch("/inbox/:id/unread", writeKey(), h.MarkUnread)
	n.Patch("/inbox/:id/star", writeKey(), h.Star)
	n.Patch("/inbox/:id/unstar", writeKey(), h.Unstar)
	n.Patch("/inbox/:id/archive", writeKey(), h.Archive)
	n.Patch("/inbox/:id/restore", writeKey(), h.Restore)
	n.Post("/inbox/:id/click", writeKey(), h.TrackClick)
	// Delete variants
	n.Delete("/inbox/:id/permanent", writeKey(), h.PermanentDeleteInboxItem)
	n.Delete("/inbox/:id", writeKey(), h.DeleteInboxItem)

	// ── Templates ────────────────────────────────────────────────────────────
	n.Get("/templates", readKey(), h.ListTemplates)
	n.Post("/templates", writeKey(), h.CreateTemplate)
	n.Get("/templates/:id", readKey(), h.GetTemplate)
	n.Put("/templates/:id", writeKey(), h.UpdateTemplate)
	n.Delete("/templates/:id", writeKey(), h.DeleteTemplate)

	// ── Schedules ────────────────────────────────────────────────────────────
	n.Get("/schedules", readKey(), h.ListSchedules)
	n.Post("/schedules", writeKey(), h.CreateSchedule)
	n.Get("/schedules/:id", readKey(), h.GetSchedule)
	n.Patch("/schedules/:id", writeKey(), h.UpdateSchedule)
	n.Delete("/schedules/:id", writeKey(), h.DeleteSchedule)

	// ── Queue ─────────────────────────────────────────────────────────────────
	n.Get("/queue", readKey(), h.ListQueue)
	n.Post("/queue/:id/retry", writeKey(), h.RetryQueueItem)
	n.Delete("/queue/:id", writeKey(), h.CancelQueueItem)

	// ── Devices ───────────────────────────────────────────────────────────────
	n.Post("/devices", writeKey(), h.RegisterDevice)
	n.Get("/devices", readKey(), h.ListDevices)
	n.Patch("/devices/:deviceId", writeKey(), h.UpdateDevice)
	n.Delete("/devices/:deviceId", writeKey(), h.DeactivateDevice)

	// ── Preferences — literal sub-paths MUST be before parameterised paths ────
	// Dedicated project-wide listing (no user_id ever required)
	n.Get("/preferences/all",         readKey(),  h.ListAllPreferences)
	n.Get("/preferences/defaults",    readKey(),  h.GetPreferenceDefaults)
	n.Get("/preferences/categories",  readKey(),  h.GetPreferenceCategories)
	n.Get("/preferences/timezones",   readKey(),  h.GetPreferenceTimezones)
	n.Get("/preferences/languages",   readKey(),  h.GetPreferenceLanguages)
	n.Get("/preferences/frequencies", readKey(),  h.GetPreferenceFrequencies)
	n.Post("/preferences/reset",      writeKey(), h.ResetPreferences)
	n.Post("/preferences/preview",    writeKey(), h.PreviewPreferences)
	// User-scoped alias via URL param
	n.Get("/preferences/users/:userId", readKey(), h.GetPreferencesByUser)
	// Project-wide listing when no user_id; single-user when ?user_id= is supplied
	n.Get("/preferences",             readKey(),  h.GetPreferences)
	n.Patch("/preferences",           writeKey(), h.UpdatePreferences)

	// ── Events — full CRUD + template mappings + status + history + testing ───
	// Literal sub-paths before param paths to avoid Fiber routing conflicts.
	// PATCH and PUT on /events/:id both update (PUT added for v0.3.1); same for
	// PUT/PATCH on /templates — neither verb is deprecated, both are supported.
	n.Get("/events", readKey(), h.ListEvents)
	n.Post("/events", writeKey(), h.CreateEvent)
	n.Get("/events/:id", readKey(), h.GetEvent)
	n.Patch("/events/:id", writeKey(), h.UpdateEvent)
	n.Put("/events/:id", writeKey(), h.UpdateEvent)
	n.Delete("/events/:id", writeKey(), h.DeleteEvent)
	n.Get("/events/:id/templates", readKey(), h.GetEventTemplates)
	n.Put("/events/:id/templates", writeKey(), h.UpdateEventTemplates)
	n.Patch("/events/:id/templates", writeKey(), h.UpdateEventTemplates)
	n.Patch("/events/:id/status", writeKey(), h.UpdateEventStatus)
	n.Get("/events/:id/history", readKey(), h.GetEventHistory)
	n.Post("/events/:id/test", writeKey(), h.TestEvent)

	// ── Channels ──────────────────────────────────────────────────────────────
	n.Get("/channels",          readKey(), h.GetChannels)
	n.Get("/channels/:channel", readKey(), h.GetChannelDetail)

	// ── Providers — /status must be before the bare /providers route ──────────
	n.Get("/providers/status", readKey(), h.GetProviderStatus)
	n.Get("/providers",        readKey(), h.GetProviders)

	// ── Analytics ─────────────────────────────────────────────────────────────
	n.Get("/analytics", readKey(), h.GetAnalytics)
}
