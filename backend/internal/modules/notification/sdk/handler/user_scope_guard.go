package sdknotificationhandler

// User-owned notification data (preferences, devices) — same model as the
// inbox (ARCH-08 InboxGuard), closing the remaining "caller-chosen user_id"
// reads/writes found in the 2026-12-08 closure review:
//
//   - signed-in user: the user id comes from the access token; a different
//     user_id in the path, query or JSON body is refused (403 FORBIDDEN_USER);
//     when the request omits user_id the token's id is injected, so a handler
//     can never fall back to a project-wide listing;
//   - trusted server key: unchanged (any user, project-wide lists);
//   - no token: report-only projects continue (logged, X-Superso-Policy
//     header); enforced projects get 401 MISSING_ACCESS_TOKEN.

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/pkg/response"
)

const userDataPolicyName = "notifications.user_data"

// UserScopeGuard guards a user-scoped preferences/devices route.
func (h *SDKNotificationHandler) UserScopeGuard(c *fiber.Ctx) error {
	// Only JSON object bodies are accepted: the handlers' BodyParser would
	// also read form/XML bodies the guard cannot inspect (review H1).
	if b := bytes.TrimSpace(c.Body()); len(b) > 0 {
		if b[0] != '{' || !strings.HasPrefix(strings.ToLower(string(c.Request().Header.ContentType())), fiber.MIMEApplicationJSON) {
			return response.CodedError(c, fiber.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "request body must be a JSON object")
		}
	}
	supplied := suppliedUserID(c)
	if uid, _ := c.Locals(extMiddleware.LocalUserID).(string); uid != "" {
		if supplied != "" && supplied != uid {
			return response.CodedError(c, fiber.StatusForbidden, "FORBIDDEN_USER",
				"user_id does not match the signed-in user")
		}
		injectUserID(c, uid)
		c.Locals(localInboxUser, uid)
		return c.Next()
	}
	return h.keyOnly(c, false)
}

// ProjectWideGuard guards project-wide listings of user data: trusted server
// keys only (report-only projects continue key-only, logged).
func (h *SDKNotificationHandler) ProjectWideGuard(c *fiber.Ctx) error {
	if uid, _ := c.Locals(extMiddleware.LocalUserID).(string); uid != "" && !extMiddleware.IsTrustedServer(c) {
		return response.CodedErrorWithDetails(c, fiber.StatusForbidden, "TRUSTED_KEY_REQUIRED",
			"listing every user's notification data requires a trusted server key",
			map[string]interface{}{"required_permission": "trusted_server"})
	}
	return h.keyOnly(c, true)
}

// keyOnly decides a request without a user token.
func (h *SDKNotificationHandler) keyOnly(c *fiber.Ctx, projectWide bool) error {
	if extMiddleware.IsTrustedServer(c) {
		return c.Next()
	}
	chk := authz.Default()
	if chk == nil || chk.Store == nil {
		return response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	pid := sdkProjectID(c)
	mode, err := chk.Store.Mode(c.UserContext(), pid, authz.ServiceNotifications)
	if err != nil {
		slog.Error("notification user data: enforcement mode lookup failed", "project_id", pid, "error", err)
		return response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	if mode == authz.ModeReportOnly {
		slog.Warn("authz: report-only would-deny", "policy", userDataPolicyName, "project_id", pid,
			"reason", "user notification data without a user access token", "path", c.Path())
		authz.RecordWouldDeny(c.UserContext(), pid, userDataPolicyName)
		c.Set("X-Superso-Policy", "would-deny "+userDataPolicyName)
		return c.Next()
	}
	if projectWide {
		return response.CodedErrorWithDetails(c, fiber.StatusForbidden, "TRUSTED_KEY_REQUIRED",
			"listing every user's notification data requires a trusted server key",
			map[string]interface{}{"required_permission": "trusted_server"})
	}
	return response.CodedError(c, fiber.StatusUnauthorized, "MISSING_ACCESS_TOKEN",
		"a signed-in user's access token is required for this notification data")
}

// injectUserID makes the token's user id the request's user_id (query and
// JSON object body), so handlers that read user_id see the signed-in user.
func injectUserID(c *fiber.Ctx, uid string) {
	c.Request().URI().QueryArgs().Set("user_id", uid)
	b := c.Body()
	if len(b) == 0 || b[0] != '{' {
		return
	}
	var m map[string]interface{}
	if json.Unmarshal(b, &m) != nil {
		return
	}
	m["user_id"] = uid
	if nb, err := json.Marshal(m); err == nil {
		c.Request().SetBody(nb)
	}
}

// OwnDevice refuses a signed-in user's update/deactivation of a device that
// is not theirs (404, indistinguishable from absent).
func (h *SDKNotificationHandler) OwnDevice(c *fiber.Ctx) error {
	uid, _ := c.Locals(localInboxUser).(string)
	if uid == "" {
		return c.Next()
	}
	did, err := uuid.Parse(c.Params("deviceId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid device ID")
	}
	owned, err := h.svc.DeviceBelongsTo(c.UserContext(), sdkProjectID(c), did, uid)
	if err != nil {
		return sdkMapErr(c, err)
	}
	if owned {
		return c.Next()
	}
	return response.CodedError(c, fiber.StatusNotFound, "DEVICE_NOT_FOUND", "device not found")
}
