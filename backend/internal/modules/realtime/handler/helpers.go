package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// hashAPIKey returns the hex-encoded SHA-256 hash of a plaintext API key.
// Must match the hashing logic in the apikey middleware.
func hashAPIKey(plain string) string {
	h := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(h[:])
}

// getProjectID reads project_id from WebSocket Locals (set by CheckUpgrade middleware).
func getProjectID(c *websocket.Conn) uuid.UUID {
	v := c.Locals("project_id")
	if v == nil {
		return uuid.Nil
	}
	if id, ok := v.(uuid.UUID); ok {
		return id
	}
	slog.Warn("realtime: unexpected project_id type in locals")
	return uuid.Nil
}

// extractUserID reads an optional end-user access token from the "token"
// query parameter (or an Authorization: Bearer header) and validates it the
// same way every other /v1 route does: the project-scoped signing key,
// expiry, project binding and live session (extauth JWT service). It returns
// the user id and the token's expiry. No token, or an invalid one, yields an
// anonymous connection (nil, nil).
//
// ARCH-04: this previously verified tokens with the bare platform secret, so
// genuine end-user tokens (signed with "<secret>|<projectId>") never
// authenticated, while a dashboard owner token was accepted as an end user.
func extractUserID(c *websocket.Conn, jwtSecret string, projectID uuid.UUID) (*string, *time.Time, string) {
	token := c.Query("token")
	if token == "" {
		auth := c.Headers("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			token = auth[7:]
		}
	}
	if token == "" {
		return nil, nil, ""
	}
	uidPtr, exp, valid := validateRealtimeToken(jwtSecret, projectID, token)
	if !valid {
		slog.Info("realtime: access token rejected; connection is anonymous", "project", projectID)
		return nil, nil, ""
	}
	return uidPtr, exp, token
}

// validateRealtimeToken applies the standard end-user token validation
// (project-scoped key, expiry, project binding, live session).
func validateRealtimeToken(jwtSecret string, projectID uuid.UUID, token string) (*string, *time.Time, bool) {
	claims, err := extSvc.NewJWTService(jwtSecret, projectID).ValidateAccessToken(token)
	if err != nil || claims.ProjectID != projectID.String() || claims.UserID == "" {
		return nil, nil, false
	}
	uid := claims.UserID
	var exp *time.Time
	if claims.ExpiresAt != nil {
		t := claims.ExpiresAt.Time
		exp = &t
	}
	return &uid, exp, true
}

// realtimeSessionRecheck is how often an open authenticated socket
// re-validates its token's session (logout, revocation, disabled user).
const realtimeSessionRecheck = 60 * time.Second
