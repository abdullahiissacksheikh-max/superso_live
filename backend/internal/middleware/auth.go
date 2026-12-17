package middleware

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"strings"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/response"
	"sync"
	"time"
)

// AccountState is read from the existing identity source on every dashboard request.
type AccountState struct {
	Role, Email, Status   string
	SessionVersion        int64
	Deactivated           bool
	DeveloperLoginBlocked bool
	MustChangePassword    bool
}
type AccountLookup func(context.Context, uuid.UUID) (AccountState, error)

var accountState struct {
	sync.RWMutex
	lookup AccountLookup
}

// ConfigureAccountLookup must be called during server startup before routing.
func ConfigureAccountLookup(lookup AccountLookup) {
	accountState.Lock()
	accountState.lookup = lookup
	accountState.Unlock()
}

func JWTProtected(secret string) fiber.Handler { return dashboardIdentity(secret, false) }

// OptionalDashboardSession is only for the anonymous-safe session discovery
// endpoint. Protected endpoints continue to return authentication failures.
func OptionalDashboardSession(secret string) fiber.Handler { return dashboardIdentity(secret, true) }

func dashboardIdentity(secret string, optional bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		anonymous := func() error {
			ClearDashboardSession(c)
			return c.JSON(fiber.Map{"success": true, "data": nil})
		}
		token := c.Cookies(DashboardCookieName())
		if optional && token == "" && c.Get("Authorization") == "" {
			return c.JSON(fiber.Map{"success": true, "data": nil})
		}
		if header := c.Get("Authorization"); header != "" {
			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				if optional {
					return anonymous()
				}
				return response.Error(c, 401, "missing or invalid authorization header")
			}
			token = parts[1]
		} else if token != "" {
			if !BrowserOriginAllowed(c, true) {
				return response.Error(c, 403, "browser origin denied")
			}
		}
		claims, err := pkgauth.ValidateToken(token, secret)
		if err != nil || claims.AdminID == uuid.Nil {
			if optional {
				return anonymous()
			}
			return response.Error(c, 401, "invalid or expired token")
		}
		accountState.RLock()
		lookup := accountState.lookup
		accountState.RUnlock()
		if lookup == nil {
			return response.Error(c, 503, "account verification unavailable")
		}
		state, err := lookup(c.UserContext(), claims.AdminID)
		if err != nil {
			if optional {
				if errors.Is(err, sql.ErrNoRows) {
					return anonymous()
				}
				return response.Error(c, 503, "account verification unavailable")
			}
			return response.Error(c, 401, "account unavailable; sign in again")
		}
		if state.DeveloperLoginBlocked && state.Role != "super_admin" {
			if optional {
				return anonymous()
			}
			return response.CodedError(c, 403, "DEVELOPER_LOGIN_DISABLED", "Developer access is temporarily disabled by the platform administrator.")
		}
		if state.Status != "active" || state.Deactivated {
			if optional {
				return anonymous()
			}
			return response.CodedError(c, 403, "ACCOUNT_DISABLED", "account disabled; contact the platform owner")
		}
		if state.SessionVersion != claims.SessionVersion {
			if optional {
				return anonymous()
			}
			return response.Error(c, 401, "session revoked; sign in again")
		}
		if state.Role != "admin" && state.Role != "developer" && state.Role != "super_admin" {
			if optional {
				return anonymous()
			}
			return response.Error(c, 403, "account access denied")
		}
		path := strings.TrimRight(c.Path(), "/")
		if !optional && state.MustChangePassword && path != "/api/v1/admin/me" && path != "/api/v1/admin/password" {
			return response.CodedError(c, 403, "PASSWORD_CHANGE_REQUIRED", "password change required")
		}
		c.Locals("admin_id", claims.AdminID)
		c.Locals("admin_email", state.Email)
		c.Locals("admin_role", state.Role)
		c.Locals("admin_session_version", state.SessionVersion)
		c.Locals("admin_token_expires_at", claims.ExpiresAt.Time)
		return c.Next()
	}
}

// DashboardSessionActive is used by long-lived dashboard streams. Callers pass
// copied primitives, never a Fiber context after its request has been recycled.
func DashboardSessionActive(ctx context.Context, id uuid.UUID, version int64, expires time.Time) bool {
	if id == uuid.Nil || !time.Now().Before(expires) {
		return false
	}
	accountState.RLock()
	lookup := accountState.lookup
	accountState.RUnlock()
	if lookup == nil {
		return false
	}
	state, err := lookup(ctx, id)
	return err == nil && AccountStateActive(state, version)
}
func SuperAdminOnly(c *fiber.Ctx) error {
	if c.Locals("admin_role") != "super_admin" {
		return response.Error(c, 403, "super admin access required")
	}
	return c.Next()
}

// AccountStateActive is shared by dashboard streams and transactional management
// identity fencing; one predicate governs disable/logout/password/global gates.
func AccountStateActive(state AccountState, version int64) bool {
	return (!state.DeveloperLoginBlocked || state.Role == "super_admin") && state.Status == "active" && !state.Deactivated && !state.MustChangePassword && state.SessionVersion == version && (state.Role == "admin" || state.Role == "developer" || state.Role == "super_admin")
}
