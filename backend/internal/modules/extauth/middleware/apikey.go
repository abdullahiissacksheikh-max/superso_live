// Package middleware provides Fiber middleware for the external authentication API.
package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apiKeyModel "superso.io/core/internal/modules/apikey/model"
	"superso.io/core/internal/modules/apikey/policy"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/response"
)

// Context keys for values stored in Fiber locals.
const (
	LocalAPIKey    = "api_key"    // *apiKeyModel.APIKey
	LocalProjectID = "project_id" // uuid.UUID
)

// APIKeyMiddleware validates the x-api-key header (or ?api_key= query param
// for WebSocket upgrade requests, which cannot set custom headers), looks up
// the key by SHA-256 hash, checks it is active and not expired, enforces the
// required permission, and stores the resolved APIKey in locals.
//
// The Authorization header is never read here — it is reserved exclusively
// for end-user JWT access tokens (see extractRawKey below). This is the
// single enterprise-wide X-API-Key authentication mechanism shared by every
// SDK module (database, storage, notification, payment, realtime, media, ai,
// stripe) — there is no per-module variant.
//
// Query-param name history: this fallback was briefly named ?key= (a Media
// module audit). That name was reverted in favor of ?api_key= specifically
// so Media's /v1/media/signal WebSocket uses the exact same query parameter
// name the Realtime module's own (separately implemented) /v1/realtime
// WebSocket already used — one canonical name platform-wide, not two.
func APIKeyMiddleware(repo apiKeyRepo.APIKeyRepository, requiredPermission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := extractRawKey(c)
		if raw == "" {
			slog.Warn("api key auth: rejected — no key supplied",
				"path", c.Path(), "method", c.Method(), "reason", "missing_key")
			return respondUnauthorized(c, extErrors.ErrMissingAPIKey)
		}

		hash := hashKey(raw)
		// SQL can keep an awaitDone goroutine briefly after Scan returns. The
		// reusable fasthttp RequestCtx is therefore unsafe even for this
		// synchronous lookup. Use an independent, bounded standard context.
		lookupCtx, cancelLookup := context.WithTimeout(c.UserContext(), 3*time.Second)
		key, err := repo.FindByKeyHash(lookupCtx, hash)
		cancelLookup()
		if err != nil {
			slog.Warn("api key auth: rejected — key not found",
				"path", c.Path(), "method", c.Method(), "reason", "invalid_key")
			return respondUnauthorized(c, extErrors.ErrInvalidAPIKey)
		}

		// Expiry, project status, permission, allowed IPs and allowed
		// domains — the single shared rule set (apikey/policy), also used by
		// the realtime WebSocket upgrade. The repository already filters
		// is_active.
		if reason := EvaluateKey(c, key, requiredPermission); reason != "" {
			slog.Warn("api key auth: rejected",
				"path", c.Path(), "method", c.Method(), "reason", reason,
				"key_id", key.ID, "project_id", key.ProjectID, "required", requiredPermission)
			return respondKeyRejection(c, reason, requiredPermission, key.Permissions)
		}

		slog.Debug("api key auth: validated",
			"path", c.Path(), "method", c.Method(),
			"key_id", key.ID, "project_id", key.ProjectID, "permission", requiredPermission)

		// Stamp last_used_at in the background (non-blocking).
		// IMPORTANT: c.UserContext() MUST NOT be used inside the goroutine — Fiber
		// releases the request context as soon as the handler returns, causing a
		// nil-pointer dereference. We use context.Background() with a short
		// timeout instead. A failure to update last_used_at is not fatal.
		go func(id uuid.UUID) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := repo.UpdateLastUsed(ctx, id); err != nil {
				slog.Warn("failed to update api key last_used_at", "error", err, "key_id", id)
			}
		}(key.ID)

		// Store resolved key and project ID for downstream handlers.
		c.Locals(LocalAPIKey, key)
		c.Locals(LocalProjectID, key.ProjectID)

		return c.Next()
	}
}

// GetAPIKey retrieves the resolved APIKey from Fiber locals.
func GetAPIKey(c *fiber.Ctx) *apiKeyModel.APIKey {
	v, _ := c.Locals(LocalAPIKey).(*apiKeyModel.APIKey)
	return v
}

// GetProjectID retrieves the project UUID from Fiber locals.
func GetProjectID(c *fiber.Ctx) uuid.UUID {
	v, _ := c.Locals(LocalProjectID).(uuid.UUID)
	return v
}

// LocalUserAdminActor records who is authorised on a /v1/users/* request:
// "key:<api key id>" (trusted server key or legacy users:admin key) or
// "user:<user id>" (a user token whose project policy allowed the operation).
const LocalUserAdminActor = "users_admin_actor"

// PermissionUsersAdmin is the legacy server-only user administration scope.
const PermissionUsersAdmin = "users:admin"

// UserAdminActor returns the actor of a /v1/users/* request as set by
// PrivilegedUserAccess: kind is "key" or "user", id the key or user id.
func UserAdminActor(c *fiber.Ctx) (kind, id string) {
	v, _ := c.Locals(LocalUserAdminActor).(string)
	if i := strings.IndexByte(v, ':'); i > 0 {
		return v[:i], v[i+1:]
	}
	return "", ""
}

// PrivilegedUserKey requires an explicitly owner-issued, server-only user
// administration credential: a trusted server key or a legacy users:admin
// key. The ordinary read/write/delete hierarchy does not imply this
// capability; otherwise a public registration key could disable or delete
// arbitrary users in its project. It never consults a user token.
func PrivilegedUserKey() fiber.Handler { return PrivilegedUserAccess("", "") }

// PrivilegedUserAccess gates one /v1/users/* operation (ARCH-08). It runs
// after APIKeyMiddleware (which already enforced read/write/delete, expiry,
// allowed IPs and domains) and admits the request when:
//
//  1. the key is a trusted server key, or
//  2. the key holds the legacy users:admin scope (unchanged authority:
//     these routes only), or
//  3. a valid access token for the key's project is present (same checks as
//     UserAuthMiddleware, including session revocation) and the project's
//     policy named policyName evaluates true for that user.
//
// A key-only caller without (1) or (2) gets the existing 403
// INSUFFICIENT_PERMISSIONS (required_permission "users:admin"). With a user
// token, a denial is 403 POLICY_DENIED (details.policy) and an evaluation
// failure 503 POLICY_UNAVAILABLE. An empty policyName or masterSecret
// disables (3). The token is ignored when the key alone is sufficient.
func PrivilegedUserAccess(masterSecret, policyName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := GetAPIKey(c)
		if key == nil {
			return respondUnauthorized(c, extErrors.ErrInvalidAPIKey)
		}
		if key.TrustedServer || hasPermission(key.Permissions, PermissionUsersAdmin) {
			c.Locals(LocalUserAdminActor, "key:"+key.ID.String())
			return c.Next()
		}
		raw := extractBearerToken(c)
		if raw == "" || policyName == "" || masterSecret == "" {
			return respondForbiddenInsufficientPerms(c, PermissionUsersAdmin, key.Permissions)
		}
		projectID := GetProjectID(c)
		claims, err := extSvc.NewJWTService(masterSecret, projectID).ValidateAccessTokenContext(c.UserContext(), raw)
		if err != nil {
			return respondInvalidAccessToken(c, err)
		}
		if claims.ProjectID != projectID.String() {
			return respondUnauthorized(c, extErrors.ErrTokenProjectMismatch)
		}
		c.Locals(LocalUserID, claims.UserID)
		c.Locals(LocalSessionID, claims.SessionID)
		if ok, err := CheckPolicy(c, policyName); !ok {
			slog.Warn("users admin: policy denied",
				"path", c.Path(), "method", c.Method(), "policy", policyName,
				"project_id", projectID, "actor_user_id", claims.UserID)
			return err
		}
		c.Locals(LocalUserAdminActor, "user:"+claims.UserID)
		return c.Next()
	}
}

func hasPermission(granted []string, want string) bool {
	for _, p := range granted {
		if p == want {
			return true
		}
	}
	return false
}

// ── helpers ───────────────────────────────────────────────────────────────────

// extractRawKey reads the API key from the x-api-key header or the
// ?api_key= query parameter.
//
// Header-first: REST clients SHOULD use the x-api-key header.
// Query-param fallback: WebSocket clients CANNOT set custom headers — browsers
// only allow headers on XMLHttpRequest / fetch, not on the WebSocket constructor.
// SDK clients that open a WebSocket therefore pass the key as ?api_key=<value>.
//
// The Authorization header is reserved exclusively for end-user JWT access tokens.
func extractRawKey(c *fiber.Ctx) string {
	if h := c.Get("x-api-key"); h != "" {
		return h
	}
	return c.Query("api_key")
}

// hashKey returns the hex-encoded SHA-256 hash of the plaintext key.
// Must match apikey/service.hashKey exactly.
func hashKey(plain string) string {
	h := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(h[:])
}

// EvaluateKey applies the shared API key policy (expiry, project status,
// permission hierarchy, allowed IPs, allowed domains) to a resolved key for
// this request. It returns "" when allowed, otherwise a policy.Reason*.
//
// The client IP is Fiber's c.IP(): the TCP peer, or the configured proxy
// header only when the peer is a configured trusted proxy (see
// config.TrustedProxies). Client-supplied forwarding headers are never
// trusted otherwise.
func EvaluateKey(c *fiber.Ctx, key *apiKeyModel.APIKey, requiredPermission string) string {
	return policy.Evaluate(policy.Key{
		Permissions:    key.Permissions,
		AllowedDomains: key.AllowedDomains,
		AllowedIPs:     key.AllowedIPs,
		ExpiresAt:      key.ExpiresAt,
		ProjectActive:  key.ProjectActive,
	}, requiredPermission, policy.Request{
		ClientIP: c.IP(),
		Origin:   c.Get(fiber.HeaderOrigin),
		Referer:  c.Get(fiber.HeaderReferer),
		Now:      time.Now().UTC(),
	})
}

// respondKeyRejection writes the response for a policy rejection.
//
//	expired                 401 INVALID_API_KEY (details.reason = expired; code unchanged)
//	project_inactive        403 PROJECT_INACTIVE
//	insufficient_permission 403 INSUFFICIENT_PERMISSIONS (+ required/granted)
//	ip_not_allowed          403 IP_NOT_ALLOWED
//	origin_not_allowed      403 ORIGIN_NOT_ALLOWED
//
// No key material, project data or allowlist contents are echoed.
func respondKeyRejection(c *fiber.Ctx, reason, required string, granted []string) error {
	switch reason {
	case policy.ReasonExpired:
		e := extErrors.ErrInvalidAPIKey
		return response.AuthErrorWithDetails(c, fiber.StatusUnauthorized, e.Code, e.Message, 0, nil,
			map[string]interface{}{"reason": reason})
	case policy.ReasonPermission:
		return respondForbiddenInsufficientPerms(c, required, granted)
	case policy.ReasonProjectInactive:
		return respondForbidden(c, extErrors.ErrProjectInactive)
	case policy.ReasonIPNotAllowed:
		return respondForbidden(c, extErrors.ErrIPNotAllowed)
	case policy.ReasonOriginNotAllow:
		return respondForbidden(c, extErrors.ErrOriginNotAllowed)
	}
	return respondUnauthorized(c, extErrors.ErrInvalidAPIKey)
}

func respondForbidden(c *fiber.Ctx, err *extErrors.AuthError) error {
	return response.AuthError(c, fiber.StatusForbidden, err.Code, err.Message, 0, nil)
}

// respondUnauthorized and respondForbiddenInsufficientPerms previously wrote
// a bare {"success": false, "message": "..."} body with no machine-readable
// code — inconsistent with every other error path in the platform (see
// pkg/response.ErrorDetail), which SDK clients are documented to switch on
// via error.code, never error.message. Both now use the shared response
// envelope, carrying err's own Code (MISSING_API_KEY / INVALID_API_KEY /
// INSUFFICIENT_PERMISSIONS — see extauth/errors.go) through to the client.
// This is shared middleware used by every SDK module (database, storage,
// notification, payment, realtime, media, ai, stripe, extauth itself), so
// the fix applies everywhere API-key auth fails, not just for one module.
func respondUnauthorized(c *fiber.Ctx, err *extErrors.AuthError) error {
	return response.AuthError(c, fiber.StatusUnauthorized, err.Code, err.Message, err.RetryAfter, err.Policy)
}

// respondForbiddenInsufficientPerms writes the 403 for a permission-scope
// rejection, additionally carrying the required vs. granted permission in
// the response body's Details field. Before this, a client whose API key
// lacked the necessary scope (e.g. a read-only key calling a write-scoped
// route such as any of the v0.3.0 self-service moderation endpoints) saw
// only a generic "API key does not have the required permission" message —
// indistinguishable, from the client side, from any other 403 without
// pulling backend logs. Surfacing the same detail already logged server-side
// (see the caller) directly in the response makes this class of
// misconfiguration self-diagnosing.
func respondForbiddenInsufficientPerms(c *fiber.Ctx, required string, granted []string) error {
	err := extErrors.ErrInsufficientPerms
	return response.AuthErrorWithDetails(c, fiber.StatusForbidden, err.Code, err.Message, err.RetryAfter, err.Policy,
		map[string]interface{}{
			"required_permission": required,
			"granted_permissions": granted,
		})
}
