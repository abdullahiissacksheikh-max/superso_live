package main

import (
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	mediaAPI "superso.io/core/internal/modules/media/api"
)

// The API serves two kinds of browser clients with different CORS needs:
//
//   - Dashboard and platform administration (/api/v1, everything that is not
//     an SDK route): authenticated by the HttpOnly dashboard session cookie,
//     so CORS is credentialed and restricted to the fixed dashboard origins
//     below. Arbitrary origins must never get credentialed access here.
//
//   - Project SDK routes (/v1/...): authenticated by the x-api-key header and
//     end-user bearer tokens, never by cookies. Customer applications run on
//     arbitrary origins, so CORS negotiation accepts any well-formed origin
//     WITHOUT credentials. Which origins a key may actually be used from is
//     decided per request by the key's own Allowed Domains (apikey/policy,
//     enforced in APIKeyMiddleware and the WebSocket upgrades), not by a
//     server-wide list. A preflight never reaches a handler, so it cannot
//     execute a protected operation.

// dashboardOrigins are the browser origins allowed to use dashboard session
// cookies. Also used by middleware.BrowserOriginAllowed for cookie-authenticated
// writes.
const dashboardOrigins = "https://superso.live,https://www.superso.live,http://localhost:5173,http://localhost:3000,http://localhost:5175,http://localhost:5174,http://localhost:5176"

const allowMethods = "GET,POST,PUT,PATCH,DELETE,OPTIONS"

// allowHeaders must list every custom request header an official browser SDK
// sends; a header missing here makes the browser fail the preflight, and
// fetch() rejects with a bare network error ("Load failed" / "Failed to
// fetch") before the request ever reaches the server.
func allowHeaders() string {
	return strings.Join([]string{
		"Origin", "Content-Type", "Accept", "Authorization", "x-api-key",
		"X-App-Version", "X-SDK-Version", "X-Device-Model", "X-Platform",
		// ARCH-07: payment idempotency.
		"Idempotency-Key",
		// Media participant proof sent by supersosdk on self-service calls
		// (media-state, leave, permission requests, speaker queue).
		mediaAPI.ParticipantTokenHeader,
	}, ",")
}

// corsConfig is the credentialed dashboard policy.
func corsConfig() cors.Config {
	return cors.Config{
		AllowOrigins:     dashboardOrigins,
		AllowMethods:     allowMethods,
		AllowHeaders:     allowHeaders() + ",If-Match", // Dashboard resource CAS; not management browser access.
		ExposeHeaders:    "X-Request-ID",
		AllowCredentials: true,
	}
}

// sdkCORSConfig is the non-credentialed policy for project SDK routes: the
// request's own origin is reflected when it is a well-formed http(s) origin.
// Access-Control-Allow-Credentials is never sent, so browsers do not attach
// or expose cookies; the reflected origin varies by request (Vary: Origin).
func sdkCORSConfig() cors.Config {
	return cors.Config{
		AllowOriginsFunc: validBrowserOrigin,
		AllowMethods:     allowMethods,
		AllowHeaders:     allowHeaders(),
		ExposeHeaders:    "X-Request-ID",
		AllowCredentials: false,
		MaxAge:           600,
	}
}

// isSDKPath reports whether the path belongs to the project SDK surface
// (/v1 and /v1/...). Dashboard routes live under /api/v1 and do not match.
func isSDKPath(path string) bool {
	return path == "/v1" || strings.HasPrefix(path, "/v1/")
}

// validBrowserOrigin accepts a serialized browser origin: http or https
// scheme, a host, nothing else (no user info, path, query or fragment).
// "null" (sandboxed frames, file:) and malformed values are refused; such
// requests then get no CORS headers and the browser blocks the response.
func validBrowserOrigin(origin string) bool {
	if origin == "" || origin == "null" || len(origin) > 2048 {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Hostname() == "" {
		return false
	}
	if u.User != nil || u.Opaque != "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(origin, "?") || strings.HasSuffix(origin, "#") {
		return false
	}
	return u.Scheme+"://"+u.Host == strings.TrimSuffix(origin, "/")
}

// corsMiddleware routes each request to the SDK or dashboard CORS policy.
func corsMiddleware() fiber.Handler {
	dashboard := cors.New(corsConfig())
	sdk := cors.New(sdkCORSConfig())
	return func(c *fiber.Ctx) error {
		if (c.Path() == "/v1/management" || strings.HasPrefix(c.Path(), "/v1/management/")) && c.Get("Origin") != "" {
			return c.Status(403).JSON(fiber.Map{"success": false, "error": fiber.Map{"code": "ORIGIN_DENIED", "message": "management resource access requires trusted tooling"}})
		}
		if isSDKPath(c.Path()) {
			return sdk(c)
		}
		return dashboard(c)
	}
}
