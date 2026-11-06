// Package errcontext holds the database module's per-request observability
// helpers: the structured debugging context attached to error responses
// (Collection, Document ID, Project ID, User ID, Operation, Request ID,
// Timestamp — see Build), the request-ID middleware that supplies one of
// those fields (WithRequestID), and structured operational request logging
// (WithLogging, in logging.go).
//
// This is its own small package — rather than living inside either
// handler package (sdk/handler or handler) or inside the dbErrors package —
// for two reasons:
//   - Both the SDK handler package and the Admin dashboard handler package
//     need it, and neither of those two packages may import the other.
//   - dbErrors defines domain error codes and has no business depending on
//     the web framework (Fiber); keeping that dependency out of it is a
//     Clean Architecture layer boundary, not an accident.
//
// Scope note: this package, and everything it exposes, are wired up ONLY
// on the database module's route groups (SDK /v1/database and Admin
// /api/v1/projects/:projectId/database). No other module's routes,
// responses, or logs are affected by anything in this package.
package errcontext

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// LocalsKey is the fiber.Locals key the request-ID middleware (WithRequestID)
// stores the per-request ID under, for later retrieval by Build.
const LocalsKey = "db_request_id"

// WithRequestID is Fiber middleware that assigns a request ID — reusing an
// inbound X-Request-Id header if the caller already sent one, otherwise
// generating a new UUID — and stores it in c.Locals for Build to pick up,
// echoing it back on the response so a caller can correlate their request
// with a support ticket or log line.
func WithRequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Get("X-Request-Id")
		if id == "" {
			id = uuid.New().String()
		}
		c.Locals(LocalsKey, id)
		c.Set("X-Request-Id", id)
		return c.Next()
	}
}

// Build assembles the structured `details` payload for a database error
// response: operation, timestamp, request_id (when the middleware above
// ran), collection, doc_id (both read from route params when present),
// project_id, and user_id. projectID and userID are passed in explicitly
// rather than re-derived from c.Locals here, since the SDK and Admin
// handler packages populate different locals keys via different auth
// middleware (API key vs JWT) — Build stays agnostic of either.
//
// Any field that can't be determined for the current request (e.g. no
// :docId route param, or an anonymous API-key-only request with no
// end-user JWT) is simply omitted from the map rather than sent as an
// empty string.
func Build(c *fiber.Ctx, operation, projectID, userID string) map[string]interface{} {
	details := map[string]interface{}{
		"operation": operation,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
	if reqID, ok := c.Locals(LocalsKey).(string); ok && reqID != "" {
		details["request_id"] = reqID
	}
	if collection := c.Params("collection"); collection != "" {
		details["collection"] = collection
	}
	if docID := c.Params("docId"); docID != "" {
		details["doc_id"] = docID
	}
	if projectID != "" {
		details["project_id"] = projectID
	}
	if userID != "" {
		details["user_id"] = userID
	}
	return details
}
