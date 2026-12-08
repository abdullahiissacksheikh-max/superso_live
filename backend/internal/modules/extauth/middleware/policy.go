package middleware

// ARCH-08 (workstream C): shared helpers for project policies and trusted
// server keys. Every SDK module uses these, so authorization decisions look
// the same everywhere.

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/pkg/response"
)

// IsTrustedServer reports whether the request's API key is an opt-in
// trusted server key (bypasses project policies inside its project; still
// bound by read/write/delete, expiry and allowed IPs).
func IsTrustedServer(c *fiber.Ctx) bool {
	k := GetAPIKey(c)
	return k != nil && k.TrustedServer
}

// PolicySubject is the caller as the policy evaluator sees it: the user id
// of a valid access token (set by the user-auth middlewares), or anonymous.
func PolicySubject(c *fiber.Ctx) authz.Subject {
	uid, _ := c.Locals(LocalUserID).(string)
	return authz.Subject{UserID: uid}
}

// CheckPolicy evaluates a named project policy for the request. A trusted
// server key always passes. It writes the error response itself and returns
// ok=false when the request must stop:
//
//	403 POLICY_DENIED        details.policy = name (no data)
//	503 POLICY_UNAVAILABLE   the policy could not be evaluated (fail closed)
//
// In report-only mode a denial is logged, the request proceeds and the
// response carries "X-Superso-Policy: would-deny <name>".
func CheckPolicy(c *fiber.Ctx, name string) (bool, error) {
	if IsTrustedServer(c) {
		return true, nil
	}
	chk := authz.Default()
	if chk == nil {
		return false, response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	d, err := chk.Check(c.UserContext(), GetProjectID(c), name, PolicySubject(c))
	if err != nil {
		slog.Error("authz: policy check failed", "policy", name, "error", err)
		return false, response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	if !d.Allowed {
		return false, response.CodedErrorWithDetails(c, fiber.StatusForbidden, "POLICY_DENIED",
			"this operation is not allowed by the project's policy",
			map[string]interface{}{"policy": name})
	}
	if d.ReportOnly {
		c.Set("X-Superso-Policy", "would-deny "+name)
	}
	return true, nil
}

// RequirePolicy is CheckPolicy as route middleware.
func RequirePolicy(name string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if ok, err := CheckPolicy(c, name); !ok {
			return err
		}
		return c.Next()
	}
}

// adminPolicies are the user-administration policies; a user who satisfies
// any of them is a protected target (F8).
var adminPolicies = []string{authz.PolicyUsersUpdate, authz.PolicyUsersDisable, authz.PolicyUsersDelete}

// ProtectedAdminTarget reports whether a policy-authorised user admin (actor
// kind "user") is about to act on another user administrator. Peers are
// protected: only a trusted server key or a users:admin key may update,
// disable, enable or delete a user who satisfies a user-administration
// policy (admin privilege boundary, F8). Key actors are never limited here.
func ProtectedAdminTarget(c *fiber.Ctx, target uuid.UUID) (bool, error) {
	if kind, _ := UserAdminActor(c); kind != "user" {
		return false, nil
	}
	chk := authz.Default()
	if chk == nil {
		return true, response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	for _, name := range adminPolicies {
		d, err := chk.Check(c.UserContext(), GetProjectID(c), name, authz.Subject{UserID: target.String()})
		if err != nil {
			slog.Error("authz: protected target check failed", "policy", name, "error", err)
			return true, response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
		}
		if d.Allowed && !d.PolicyDeny {
			return true, response.CodedErrorWithDetails(c, fiber.StatusForbidden, "PROTECTED_TARGET",
				"another user administrator can only be changed with a trusted server key",
				map[string]interface{}{"required_permission": "trusted_server"})
		}
	}
	return false, nil
}
