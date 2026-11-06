package errcontext

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

// WithLogging is Fiber middleware that emits exactly one structured slog
// line per database-module request, covering both success and failure —
// previously NEITHER was logged anywhere; the only slog calls in the whole
// database module were "audit log failed" / "usage increment failed"
// warnings for when the audit/usage side-writes themselves errored, not for
// the underlying document/collection/query operation.
//
// Fields emitted match docs/database.md's Part 8 logging requirements:
// Collection, Document ID, Duration, Operation, Success/Failure, User,
// Request (ID), Project.
//
// Registered on both database route groups, immediately after
// WithRequestID (so request_id is already in locals by the time this
// middleware's post-c.Next() log line runs). Resolves project ID and user
// ID generically enough to work on both route groups without a caller
// having to specify which: Admin routes carry :projectId as a route param
// and admin_id in locals; SDK routes carry project_id/user_id in locals
// via the API key and optional-JWT middleware. extMiddleware.GetProjectID
// safely returns uuid.Nil (not a panic) when its local was never set, which
// is exactly what happens on Admin routes.
func WithLogging() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		handlerErr := c.Next()
		duration := time.Since(start)

		status := c.Response().StatusCode()

		projectID := c.Params("projectId")
		if projectID == "" {
			if pid := extMiddleware.GetProjectID(c); pid != uuid.Nil {
				projectID = pid.String()
			}
		}

		var userID string
		if uid, ok := c.Locals(extMiddleware.LocalUserID).(string); ok && uid != "" {
			userID = uid
		} else if aid, ok := c.Locals("admin_id").(string); ok && aid != "" {
			userID = aid
		}

		attrs := []any{
			"operation", c.Method() + " " + c.Route().Path,
			"status", status,
			"success", status < 400,
			"duration_ms", duration.Milliseconds(),
		}
		if reqID, ok := c.Locals(LocalsKey).(string); ok && reqID != "" {
			attrs = append(attrs, "request_id", reqID)
		}
		if collection := c.Params("collection"); collection != "" {
			attrs = append(attrs, "collection", collection)
		}
		if docID := c.Params("docId"); docID != "" {
			attrs = append(attrs, "doc_id", docID)
		}
		if projectID != "" {
			attrs = append(attrs, "project_id", projectID)
		}
		if userID != "" {
			attrs = append(attrs, "user_id", userID)
		}

		switch {
		case status >= 500:
			slog.Error("database request", attrs...)
		case status >= 400:
			slog.Warn("database request", attrs...)
		default:
			slog.Info("database request", attrs...)
		}

		return handlerErr
	}
}
