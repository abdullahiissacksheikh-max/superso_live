package sdknotificationhandler

// ARCH-08 (ARCH-F04): the inbox belongs to the signed-in user. InboxGuard
// runs after the API key and optional user-token middlewares on every
// /v1/notifications/inbox route and decides whose inbox the request may
// touch; the handlers then read the effective user through inboxUser.

import (
	"encoding/json"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	notificationerrors "superso.io/core/internal/modules/notification/errors"
	"superso.io/core/pkg/response"
)

// localInboxUser holds the user id bound by a valid access token.
const localInboxUser = "notification_inbox_user"

// inboxPolicyName labels report-only would-deny decisions of the inbox.
const inboxPolicyName = "notifications.inbox"

// InboxGuard binds the inbox to the caller:
//
//   - valid user token: the token's user; a different supplied user_id
//     (path :userId, query or JSON body) → 403 FORBIDDEN_USER
//   - trusted server key without a token: unchanged key + user_id behaviour
//   - otherwise, by the project's notifications enforcement mode:
//     report_only → logged, request continues with the supplied user_id and
//     "X-Superso-Policy: would-deny notifications.inbox"; enforced → 401
//     MISSING_ACCESS_TOKEN. Mode lookup failure → 503 POLICY_UNAVAILABLE.
func (h *SDKNotificationHandler) InboxGuard(c *fiber.Ctx) error {
	supplied := suppliedUserID(c)
	if uid, _ := c.Locals(extMiddleware.LocalUserID).(string); uid != "" {
		if supplied != "" && supplied != uid {
			return response.CodedError(c, fiber.StatusForbidden, "FORBIDDEN_USER",
				"user_id does not match the signed-in user")
		}
		c.Locals(localInboxUser, uid)
		return c.Next()
	}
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
		slog.Error("notification inbox: enforcement mode lookup failed", "project_id", pid, "error", err)
		return response.CodedError(c, fiber.StatusServiceUnavailable, "POLICY_UNAVAILABLE", "policy evaluation is not available")
	}
	if mode == authz.ModeReportOnly {
		slog.Warn("authz: report-only would-deny", "policy", inboxPolicyName, "project_id", pid,
			"reason", "inbox read without a user access token", "path", c.Path())
		authz.RecordWouldDeny(c.UserContext(), pid, inboxPolicyName)
		c.Set("X-Superso-Policy", "would-deny "+inboxPolicyName)
		return c.Next()
	}
	return response.CodedError(c, fiber.StatusUnauthorized, "MISSING_ACCESS_TOKEN",
		"a signed-in user's access token is required for the notification inbox")
}

// suppliedUserID returns the caller-chosen user id: path :userId, query
// user_id, or a JSON body's user_id.
func suppliedUserID(c *fiber.Ctx) string {
	if v := c.Params("userId"); v != "" {
		return v
	}
	if v := c.Query("user_id"); v != "" {
		return v
	}
	if b := c.Body(); len(b) > 0 && b[0] == '{' {
		var body struct {
			UserID string `json:"user_id"`
		}
		if json.Unmarshal(b, &body) == nil {
			return body.UserID
		}
	}
	return ""
}

// inboxUser returns the token-bound user, or the supplied id when the
// request carries no user token.
func inboxUser(c *fiber.Ctx, supplied string) string {
	if uid, _ := c.Locals(localInboxUser).(string); uid != "" {
		return uid
	}
	return supplied
}

// tokenBound reports whether the inbox is bound to a user token.
func tokenBound(c *fiber.Ctx) bool {
	uid, _ := c.Locals(localInboxUser).(string)
	return uid != ""
}

// requireInboxUser answers 400 when no user is known; project-wide access
// is only for trusted server keys.
func requireInboxUser(c *fiber.Ctx, userID string) (bool, error) {
	if userID != "" {
		return true, nil
	}
	return false, response.CodedError(c, fiber.StatusBadRequest, "USER_ID_REQUIRED", "user_id is required")
}

// ownsItem checks a token-bound caller's ownership of one inbox item; a
// foreign item is reported as not found. Without a token it passes.
func (h *SDKNotificationHandler) ownsItem(c *fiber.Ctx, pid, nid uuid.UUID) (bool, error) {
	uid, _ := c.Locals(localInboxUser).(string)
	if uid == "" {
		return true, nil
	}
	item, err := h.svc.GetInAppByID(c.UserContext(), pid, nid)
	if err != nil {
		return false, sdkMapErr(c, err)
	}
	if item == nil || item.UserID != uid {
		return false, sdkMapErr(c, notificationerrors.ErrInAppNotFound)
	}
	return true, nil
}
