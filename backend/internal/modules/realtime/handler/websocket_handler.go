// Package handler contains HTTP and WebSocket handlers for the realtime module.
package handler

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"superso.io/core/internal/modules/apikey/policy"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/internal/modules/realtime/engine"
	rtSvc "superso.io/core/internal/modules/realtime/service"
	"superso.io/core/pkg/response"
)

// WebSocketHandler handles the WebSocket upgrade for SDK clients.
//
// Connection URL: wss://api.superso.live/v1/realtime
// Query params:
//   - api_key (required) — public SDK API key for the project
//   - token   (optional) — user JWT for authenticated channels and presence
type WebSocketHandler struct {
	svcs      *rtSvc.RealtimeServices
	keyRepo   apiKeyRepo.APIKeyRepository
	jwtSecret string
}

// NewWebSocketHandler constructs the handler.
func NewWebSocketHandler(
	svcs *rtSvc.RealtimeServices,
	keyRepo apiKeyRepo.APIKeyRepository,
	jwtSecret string,
) *WebSocketHandler {
	return &WebSocketHandler{svcs: svcs, keyRepo: keyRepo, jwtSecret: jwtSecret}
}

// CheckUpgrade is a Fiber middleware that validates the API key before the
// WebSocket upgrade handshake. It stores project_id in Locals for the
// WebSocket handler below.
func (h *WebSocketHandler) CheckUpgrade(c *fiber.Ctx) error {
	if !websocket.IsWebSocketUpgrade(c) {
		return fiber.ErrUpgradeRequired
	}

	// Accept api_key from query param or X-Api-Key header.
	apiKey := c.Query("api_key")
	if apiKey == "" {
		apiKey = c.Get("X-Api-Key")
	}
	if apiKey == "" {
		return response.CodedError(c, fiber.StatusUnauthorized, "API_KEY_MISSING",
			"api_key query parameter is required")
	}

	hash := hashAPIKey(apiKey)
	key, err := h.keyRepo.FindByKeyHash(c.UserContext(), hash)
	if err != nil || key == nil {
		return response.CodedError(c, fiber.StatusUnauthorized, "API_KEY_INVALID",
			"invalid or revoked API key")
	}

	// Shared API key policy (expiry, project status, allowed IPs, allowed
	// domains, permission) — the same rules as every REST SDK route
	// (extauth APIKeyMiddleware). Subscribing requires "read". Realtime's
	// existing error codes are kept for expiry; the new restrictions use
	// their own codes.
	switch reason := extMiddleware.EvaluateKey(c, key, "read"); reason {
	case "":
	case policy.ReasonExpired:
		return response.CodedError(c, fiber.StatusUnauthorized, "API_KEY_INVALID", "invalid or revoked API key")
	case policy.ReasonProjectInactive:
		return response.CodedError(c, fiber.StatusForbidden, "PROJECT_INACTIVE", "this project is archived or suspended")
	case policy.ReasonIPNotAllowed:
		return response.CodedError(c, fiber.StatusForbidden, "IP_NOT_ALLOWED", "requests from this IP address are not allowed for this API key")
	case policy.ReasonOriginNotAllow:
		return response.CodedError(c, fiber.StatusForbidden, "ORIGIN_NOT_ALLOWED", "requests from this origin are not allowed for this API key")
	default:
		return response.CodedError(c, fiber.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "API key does not have the required permission")
	}

	if !h.svcs.IsEnabled(c.UserContext(), key.ProjectID) {
		return response.CodedError(c, fiber.StatusForbidden, "REALTIME_DISABLED",
			"realtime is not enabled for this project")
	}

	// Stash project_id as uuid.UUID in Locals — retrieved in Handle() via getProjectID().
	c.Locals("project_id", key.ProjectID)
	// Capture client IP here (fiber.Ctx) since *websocket.Conn has no IP() method.
	c.Locals("client_ip", c.IP())
	return c.Next()
}

// Handle is the websocket.New-compatible handler that runs after CheckUpgrade.
// It creates a Client, blocks until the socket closes, then cleans up.
func (h *WebSocketHandler) Handle(c *websocket.Conn) {
	pid := getProjectID(c)
	if pid.String() == "00000000-0000-0000-0000-000000000000" {
		slog.Error("realtime: ws handler missing project_id")
		return
	}

	userID, tokenExpiry, rawToken := extractUserID(c, h.jwtSecret, pid)

	// Client IP — captured in CheckUpgrade (fiber.Ctx) since *websocket.Conn has no IP().
	// Prefer X-Forwarded-For when behind a proxy.
	ip, _ := c.Locals("client_ip").(string)
	if forwarded := c.Headers("X-Forwarded-For"); forwarded != "" {
		parts := strings.SplitN(forwarded, ",", 2)
		ip = strings.TrimSpace(parts[0])
	}
	ua := c.Headers("User-Agent")

	// Fetched here (one blocking call per new connection, in this
	// connection's own goroutine) rather than inside the Hub's
	// single-threaded event loop, so building the `connected` frame never
	// blocks every other client's register/subscribe/publish processing.
	settings, err := h.svcs.GetSettings(context.Background(), pid)
	if err != nil {
		slog.Warn("realtime: failed to load settings for connected frame", "project", pid, "error", err)
		settings = nil
	}

	client := engine.NewClient(c, h.svcs.Hub(), pid, userID, ip, ua, settings)
	client.TokenExpiresAt = tokenExpiry

	// Track connection in a goroutine so we never block the WebSocket pump.
	go h.svcs.TrackConnection(pid)

	slog.Info("realtime: ws connected", "client", client.ID, "project", pid, "user", userID)
	// connMu/finished make sure the session recheck never closes a socket
	// after this handler returned it to the pool (review R3).
	done := make(chan struct{})
	var connMu sync.Mutex
	finished := false
	if userID != nil {
		go func() {
			t := time.NewTicker(realtimeSessionRecheck)
			defer t.Stop()
			for {
				select {
				case <-done:
					return
				case <-t.C:
					if _, _, ok := validateRealtimeToken(h.jwtSecret, pid, rawToken); !ok {
						client.EndSession("your session has ended; reconnect with a new access token")
						time.Sleep(200 * time.Millisecond) // let the frame flush
						connMu.Lock()
						if !finished {
							client.CloseConn()
						}
						connMu.Unlock()
						return
					}
				}
			}
		}()
	}
	client.Run() // blocks until disconnect
	connMu.Lock()
	finished = true
	connMu.Unlock()
	close(done)
	slog.Info("realtime: ws disconnected", "client", client.ID, "project", pid)
}
