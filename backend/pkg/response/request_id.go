package response

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const RequestIDHeader = "X-Request-ID"

type requestIDLocal struct{}

// EnsureRequestID opts this request into backend-generated error correlation.
// Incoming headers are not a source of identity. A request ID is diagnostic
// metadata, never authentication, execution authority or audit evidence.
func EnsureRequestID(c *fiber.Ctx) string {
	if c == nil {
		return ""
	}
	id, ok := c.Locals(requestIDLocal{}).(uuid.UUID)
	if !ok || id == uuid.Nil {
		id = uuid.New()
		c.Locals(requestIDLocal{}, id)
	}
	c.Set(RequestIDHeader, id.String())
	return id.String()
}

// RequestID returns only this request's opted-in correlation ID.
func RequestID(c *fiber.Ctx) string {
	if c == nil {
		return ""
	}
	id, ok := c.Locals(requestIDLocal{}).(uuid.UUID)
	if !ok || id == uuid.Nil {
		return ""
	}
	return id.String()
}

func withRequestID(c *fiber.Ctx, details map[string]interface{}) map[string]interface{} {
	id := RequestID(c)
	if id == "" {
		return details
	}
	// Do not mutate caller-owned diagnostic maps or permit a conflicting body ID.
	out := make(map[string]interface{}, len(details)+1)
	for key, value := range details {
		out[key] = value
	}
	out["request_id"] = id
	c.Set(RequestIDHeader, id)
	return out
}
