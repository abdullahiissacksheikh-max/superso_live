// Package sdknotificationroutes registers all SDK-facing Notification Engine endpoints.
//
// Authentication: X-API-Key ONLY — no Admin JWT anywhere in this file.
//
// The API key identifies the project; downstream handlers call extMiddleware.GetProjectID(c).
// This mirrors how Resend, OneSignal, Firebase, and Clerk expose their SDKs publicly.
//
// ARCH-08 (workstream C, ARCH-F04/F05):
//   - send, broadcast, trigger, schedule create/update/delete, event
//     test-fire and queue retry need the project's "notifications.send"
//     policy (default false) or a trusted server key. A valid end-user
//     access token, when present, is the policy subject (e.g. an app admin
//     role).
//   - every /inbox route takes the user from the access token; a supplied
//     user_id that differs is rejected (403 FORBIDDEN_USER). Without a token
//     a trusted server key keeps the key + user_id behaviour; otherwise the
//     project's notifications enforcement mode decides: report_only logs
//     and continues (X-Superso-Policy: would-deny notifications.inbox),
//     enforced answers 401 MISSING_ACCESS_TOKEN. Non-trusted callers never
//     get a project-wide listing.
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
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/authz"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	sdkNotificationHandler "superso.io/core/internal/modules/notification/sdk/handler"
	notificationservice "superso.io/core/internal/modules/notification/service"
	"superso.io/core/pkg/response"
)

// RegisterSDKNotificationRoutes mounts all SDK notification endpoints at /v1/notifications/*.
// Every route is protected by APIKeyMiddleware — Admin JWT is never required here.
// jwtSecret is the end-user token master secret (cfg.JWTSecret); when omitted
// the JWT_SECRET environment variable (the same source) is used.
func RegisterSDKNotificationRoutes(
	app *fiber.App,
	svc *notificationservice.NotificationServices,
	akRepo apiKeyRepo.APIKeyRepository,
	jwtSecret ...string,
) {
	h := sdkNotificationHandler.NewSDKNotificationHandler(svc)

	user := optionalUser(jwtSecret)
	sendPolicy := extMiddleware.RequirePolicy(authz.PolicyNotificationsSend)
	readKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "read") }
	writeKey := func() fiber.Handler { return extMiddleware.APIKeyMiddleware(akRepo, "write") }
	// send: write key → optional user token → notifications.send policy.
	send := func(hd fiber.Handler) []fiber.Handler { return []fiber.Handler{writeKey(), user, sendPolicy, hd} }
	// inbox: key → optional user token → inbox user binding.
	inboxRead := func(hd fiber.Handler) []fiber.Handler { return []fiber.Handler{readKey(), user, h.InboxGuard, hd} }
	inboxWrite := func(hd fiber.Handler) []fiber.Handler { return []fiber.Handler{writeKey(), user, h.InboxGuard, hd} }
	// User-owned preferences/devices: user from the token (closure review
	// 2026-12-08); project-wide listings need a trusted server key.
	userRead := func(hd fiber.Handler) []fiber.Handler { return []fiber.Handler{readKey(), user, h.UserScopeGuard, hd} }
	userWrite := func(hd fiber.Handler) []fiber.Handler { return []fiber.Handler{writeKey(), user, h.UserScopeGuard, hd} }
	projectWide := func(hd fiber.Handler) []fiber.Handler {
		return []fiber.Handler{readKey(), user, h.ProjectWideGuard, hd}
	}

	n := app.Group("/v1/notifications")

	// ── Send ─────────────────────────────────────────────────────────────────
	n.Post("/send", send(h.Send)...)
	n.Post("/broadcast", send(h.Broadcast)...)
	n.Post("/trigger", send(h.TriggerEvent)...)

	// ── In-App inbox — literal paths MUST be before param paths ────────────
	// Dedicated project-wide listing (no user_id ever required)
	n.Get("/inbox/all", inboxRead(h.ListAllInbox)...)
	// Bulk / collection operations (no :id)
	n.Get("/inbox/count", inboxRead(h.GetInboxCount)...)
	n.Get("/inbox/categories", inboxRead(h.GetInboxCategories)...)
	n.Get("/inbox/history", inboxRead(h.GetInboxHistory)...)
	n.Get("/inbox/search", inboxRead(h.SearchInbox)...)
	n.Patch("/inbox/read-all", inboxWrite(h.MarkAllRead)...)
	n.Patch("/inbox/archive-all", inboxWrite(h.ArchiveAll)...)
	n.Delete("/inbox/delete-all", inboxWrite(h.DeleteAllInbox)...)
	// User-scoped alias via URL param (must be before /:id to avoid conflict)
	n.Get("/inbox/users/:userId", inboxRead(h.ListInboxByUser)...)
	// List (project-wide or user-scoped via ?user_id=) + single item
	n.Get("/inbox", inboxRead(h.ListInbox)...)
	n.Get("/inbox/:id", inboxRead(h.GetInboxItem)...)
	// Per-item state mutations
	n.Patch("/inbox/:id/read", inboxWrite(h.MarkRead)...)
	n.Patch("/inbox/:id/unread", inboxWrite(h.MarkUnread)...)
	n.Patch("/inbox/:id/star", inboxWrite(h.Star)...)
	n.Patch("/inbox/:id/unstar", inboxWrite(h.Unstar)...)
	n.Patch("/inbox/:id/archive", inboxWrite(h.Archive)...)
	n.Patch("/inbox/:id/restore", inboxWrite(h.Restore)...)
	n.Post("/inbox/:id/click", inboxWrite(h.TrackClick)...)
	// Delete variants
	n.Delete("/inbox/:id/permanent", inboxWrite(h.PermanentDeleteInboxItem)...)
	n.Delete("/inbox/:id", inboxWrite(h.DeleteInboxItem)...)

	// ── Templates ────────────────────────────────────────────────────────────
	n.Get("/templates", readKey(), h.ListTemplates)
	n.Post("/templates", writeKey(), h.CreateTemplate)
	n.Get("/templates/:id", readKey(), h.GetTemplate)
	n.Put("/templates/:id", writeKey(), h.UpdateTemplate)
	n.Delete("/templates/:id", writeKey(), h.DeleteTemplate)

	// ── Schedules ────────────────────────────────────────────────────────────
	n.Get("/schedules", readKey(), h.ListSchedules)
	n.Post("/schedules", send(h.CreateSchedule)...)
	n.Get("/schedules/:id", readKey(), h.GetSchedule)
	n.Patch("/schedules/:id", send(h.UpdateSchedule)...)
	n.Delete("/schedules/:id", send(h.DeleteSchedule)...)

	// ── Queue ─────────────────────────────────────────────────────────────────
	n.Get("/queue", readKey(), h.ListQueue)
	n.Post("/queue/:id/retry", send(h.RetryQueueItem)...)
	n.Delete("/queue/:id", writeKey(), h.CancelQueueItem)

	// ── Devices ───────────────────────────────────────────────────────────────
	n.Post("/devices", userWrite(h.RegisterDevice)...)
	n.Get("/devices", userRead(h.ListDevices)...)
	n.Patch("/devices/:deviceId", writeKey(), user, h.UserScopeGuard, h.OwnDevice, h.UpdateDevice)
	n.Delete("/devices/:deviceId", writeKey(), user, h.UserScopeGuard, h.OwnDevice, h.DeactivateDevice)

	// ── Preferences — literal sub-paths MUST be before parameterised paths ────
	// Dedicated project-wide listing (no user_id ever required)
	n.Get("/preferences/all", projectWide(h.ListAllPreferences)...)
	n.Get("/preferences/defaults", readKey(), h.GetPreferenceDefaults)
	n.Get("/preferences/categories", userRead(h.GetPreferenceCategories)...)
	n.Get("/preferences/timezones", readKey(), h.GetPreferenceTimezones)
	n.Get("/preferences/languages", readKey(), h.GetPreferenceLanguages)
	n.Get("/preferences/frequencies", readKey(), h.GetPreferenceFrequencies)
	n.Post("/preferences/reset", userWrite(h.ResetPreferences)...)
	n.Post("/preferences/preview", userWrite(h.PreviewPreferences)...)
	// User-scoped alias via URL param
	n.Get("/preferences/users/:userId", userRead(h.GetPreferencesByUser)...)
	// Project-wide listing when no user_id; single-user when ?user_id= is supplied
	n.Get("/preferences", userRead(h.GetPreferences)...)
	n.Patch("/preferences", userWrite(h.UpdatePreferences)...)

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
	n.Post("/events/:id/test", send(h.TestEvent)...)

	// ── Channels ──────────────────────────────────────────────────────────────
	n.Get("/channels", readKey(), h.GetChannels)
	n.Get("/channels/:channel", readKey(), h.GetChannelDetail)

	// ── Providers — /status must be before the bare /providers route ──────────
	n.Get("/providers/status", readKey(), h.GetProviderStatus)
	n.Get("/providers", readKey(), h.GetProviders)

	// ── Analytics ─────────────────────────────────────────────────────────────
	n.Get("/analytics", readKey(), h.GetAnalytics)
}

// optionalUser validates an end-user access token when one is sent (401 on
// an invalid token). Without a usable master secret every bearer token is
// refused rather than validated against an empty key.
func optionalUser(secret []string) fiber.Handler {
	s := ""
	if len(secret) > 0 {
		s = secret[0]
	}
	if s == "" {
		s = os.Getenv("JWT_SECRET")
	}
	if s == "" {
		slog.Error("notification sdk routes: no JWT secret; end-user tokens are refused")
		return func(c *fiber.Ctx) error {
			if c.Get("Authorization") != "" {
				return response.CodedError(c, fiber.StatusUnauthorized, "INVALID_ACCESS_TOKEN", "invalid or expired access token")
			}
			return c.Next()
		}
	}
	return extMiddleware.OptionalUserAuthMiddleware(s)
}
