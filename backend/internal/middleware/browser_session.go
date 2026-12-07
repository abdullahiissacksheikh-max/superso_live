package middleware

import (
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

const DashboardSessionCookie = "superso_session"

var browserOrigins struct {
	sync.RWMutex
	allowed map[string]bool
}

// ConfigureBrowserOrigins reuses the server's existing CORS allowlist.
func ConfigureBrowserOrigins(origins string) {
	allowed := make(map[string]bool)
	for _, origin := range strings.Split(origins, ",") {
		allowed[strings.TrimSpace(origin)] = true
	}
	browserOrigins.Lock()
	browserOrigins.allowed = allowed
	browserOrigins.Unlock()
}

// CheckBrowserOrigin protects browser-authenticated writes and login/logout.
// Explicit bearer clients remain supported without browser Origin headers.
func BrowserOriginAllowed(c *fiber.Ctx, requireOrigin bool) bool {
	if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead || c.Method() == fiber.MethodOptions {
		return true
	}
	origin := c.Get("Origin")
	if origin == "" {
		if requireOrigin || c.Get("Sec-Fetch-Site") == "cross-site" {
			return false
		}
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	sameOrigin := origin == c.Protocol()+"://"+string(c.Request().Host())
	browserOrigins.RLock()
	allowed := browserOrigins.allowed[origin]
	browserOrigins.RUnlock()
	if !sameOrigin && !allowed {
		return false
	}
	return true
}

// DashboardCookieName separates local Staging from local Development: cookies
// are scoped by host, not port, so both would otherwise share one on localhost.
func DashboardCookieName() string {
	if os.Getenv("APP_ENV") == "staging" {
		return DashboardSessionCookie + "_staging"
	}
	return DashboardSessionCookie
}

func SetDashboardSession(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name: DashboardCookieName(), Value: token, Path: "/api/v1", HTTPOnly: true,
		Secure: c.Secure() || os.Getenv("APP_ENV") == "production", SameSite: "Strict",
		MaxAge: 24 * 60 * 60, Expires: time.Now().Add(24 * time.Hour),
	})
	c.Set(fiber.HeaderCacheControl, "no-store")
}

func ClearDashboardSession(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name: DashboardCookieName(), Value: "", Path: "/api/v1", HTTPOnly: true,
		Secure: c.Secure() || os.Getenv("APP_ENV") == "production", SameSite: "Strict",
		MaxAge: -1, Expires: time.Unix(1, 0),
	})
	c.Set(fiber.HeaderCacheControl, "no-store")
}
