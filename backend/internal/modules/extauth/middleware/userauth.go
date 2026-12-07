package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/response"
)

const LocalUserID = "user_id" // string — parsed from JWT sub claim

// LocalSessionID is the access token's session id ("" on tokens without one).
const LocalSessionID = "session_id"

// UserAuthMiddleware validates the end-user JWT access token from
// the Authorization: Bearer header.
//
// Must run AFTER APIKeyMiddleware, which sets LocalProjectID in locals.
// On success, sets LocalUserID in locals for downstream handlers.
func UserAuthMiddleware(masterSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := extractBearerToken(c)
		if raw == "" {
			return respondUnauthorized(c, extErrors.ErrMissingAccessToken)
		}

		projectID := GetProjectID(c)

		jwtSvc := extSvc.NewJWTService(masterSecret, projectID)
		claims, err := jwtSvc.ValidateAccessTokenContext(c.UserContext(), raw)
		if err != nil {
			return respondInvalidAccessToken(c, err)
		}

		// Ensure token is scoped to the same project.
		if claims.ProjectID != projectID.String() {
			return respondUnauthorized(c, extErrors.ErrTokenProjectMismatch)
		}

		c.Locals(LocalUserID, claims.UserID)
		c.Locals(LocalSessionID, claims.SessionID)
		return c.Next()
	}
}

// OptionalUserAuthMiddleware validates the end-user JWT access token when present,
// but does NOT reject requests that omit the Authorization header entirely.
// This supports both anonymous (API key only) and authenticated (API key + user JWT)
// SDK requests — the rule engine decides what each actor is allowed to do.
//
// Behaviour:
//   - No Authorization header  → pass through; LocalUserID is NOT set
//   - Valid Bearer token       → set LocalUserID in locals and pass through
//   - Invalid/expired token    → reject with 401
//
// Must run AFTER APIKeyMiddleware (which sets LocalProjectID).
func OptionalUserAuthMiddleware(masterSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := extractBearerToken(c)
		if raw == "" {
			return c.Next() // anonymous access — rules engine evaluates with authUID = nil
		}

		projectID := GetProjectID(c)
		jwtSvc := extSvc.NewJWTService(masterSecret, projectID)
		claims, err := jwtSvc.ValidateAccessTokenContext(c.UserContext(), raw)
		if err != nil {
			return respondInvalidAccessToken(c, err)
		}
		if claims.ProjectID != projectID.String() {
			return respondUnauthorized(c, extErrors.ErrTokenProjectMismatch)
		}

		c.Locals(LocalUserID, claims.UserID)
		return c.Next()
	}
}

func extractBearerToken(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}

// respondInvalidAccessToken writes the 401 INVALID_ACCESS_TOKEN response with
// a machine-readable reason in error.details.reason:
//
//	"expired"        — the access token's exp has passed; refresh it
//	"session_ended"  — unlimited token whose session was logged out, revoked,
//	                   expired, or whose user was disabled; sign in again
//	"policy_changed" — unlimited token after the project switched to finite
//	                   expiry; refresh it
//	"invalid"        — bad signature, malformed, or otherwise not acceptable
//
// The code and message are unchanged, so existing clients are unaffected. The
// token itself and the underlying error text are never echoed or logged.
func respondInvalidAccessToken(c *fiber.Ctx, err error) error {
	e := extErrors.ErrInvalidAccessToken
	return response.AuthErrorWithDetails(c, fiber.StatusUnauthorized, e.Code, e.Message, 0, nil,
		map[string]interface{}{"reason": extSvc.AccessTokenFailureReason(err)})
}
