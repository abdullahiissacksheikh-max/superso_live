// Package response provides the standard JSON envelope for every API endpoint.
// Error responses include a machine-readable Code so every SDK can switch on it.
package response

import "github.com/gofiber/fiber/v2"

// Response is the standard JSON envelope returned by every endpoint.
type Response struct {
	Success bool         `json:"success"`
	Message string       `json:"message,omitempty"`
	Data    interface{}  `json:"data,omitempty"`
	Error   *ErrorDetail `json:"error,omitempty"`
}

// ErrorDetail carries a machine-readable code alongside the human message.
// SDKs must switch on Code, not on Message (which may be localized).
type ErrorDetail struct {
	Code       string         `json:"code"`
	Message    string         `json:"message"`
	RetryAfter int            `json:"retry_after,omitempty"` // seconds; 0 = not applicable
	Policy     map[string]any `json:"policy,omitempty"`
	// Details carries additional machine-readable debugging context for a
	// single error — e.g. { "collection": "...", "doc_id": "...",
	// "project_id": "...", "user_id": "...", "operation": "...",
	// "request_id": "...", "timestamp": "..." }. Optional, and currently
	// populated by Database error context and opt-in request correlation.
	// Requests without either retain their previous omitted-details envelope.
	Details map[string]interface{} `json:"details,omitempty"`
}

// Success writes a 2xx response with an optional payload.
func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error writes a structured error response.
func Error(c *fiber.Ctx, statusCode int, errMsg string) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error: &ErrorDetail{
			Code:    "ERROR",
			Message: errMsg,
			Details: withRequestID(c, nil),
		},
	})
}

// CodedError writes a structured error response with a specific machine-readable code.
// Use for domain errors (e.g. DOCUMENT_NOT_FOUND, ACCESS_DENIED) so SDK clients can
// switch on Code instead of parsing Message text.
func CodedError(c *fiber.Ctx, statusCode int, code, message string) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error: &ErrorDetail{
			Code:    code,
			Message: message,
			Details: withRequestID(c, nil),
		},
	})
}

// CodedErrorWithDetails is CodedError plus an additional Details payload.
// Use when the caller has extra structured debugging context (collection,
// document ID, project ID, user ID, operation, request ID, timestamp,
// etc.) worth surfacing alongside the machine-readable code and human
// message. See ErrorDetail.Details.
func CodedErrorWithDetails(c *fiber.Ctx, statusCode int, code, message string, details map[string]interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error: &ErrorDetail{
			Code:    code,
			Message: message,
			Details: withRequestID(c, details),
		},
	})
}

// AuthError writes a structured error response using an AuthError-compatible struct.
// The code, message, retryAfter, and policy fields are all forwarded to the client.
func AuthError(c *fiber.Ctx, statusCode int, code, message string, retryAfter int, policy map[string]any) error {
	return AuthErrorWithDetails(c, statusCode, code, message, retryAfter, policy, nil)
}

// AuthErrorWithDetails is AuthError plus an additional Details payload — use
// when the caller has extra structured debugging context worth surfacing
// alongside the machine-readable auth error code (e.g. which permission was
// required vs. which permissions the presented API key actually carries).
// AuthError delegates here with details=nil. Requests that have not opted into
// correlation retain their prior envelope.
func AuthErrorWithDetails(c *fiber.Ctx, statusCode int, code, message string, retryAfter int, policy map[string]any, details map[string]interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error: &ErrorDetail{
			Code:       code,
			Message:    message,
			RetryAfter: retryAfter,
			Policy:     policy,
			Details:    withRequestID(c, details),
		},
	})
}
