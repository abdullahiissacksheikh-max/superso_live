package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"

	"github.com/gofiber/websocket/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

// extractUserID reads an optional JWT token from the "token" query parameter and
// returns the user's subject ("sub") claim. Returns nil if no token is present or
// the token is invalid — anonymous connections are allowed.
func extractUserID(c *websocket.Conn, jwtSecret string) *string {
	token := c.Query("token")
	if token == "" {
		// Also accept Bearer header.
		auth := c.Headers("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			token = auth[7:]
		}
	}
	if token == "" {
		return nil
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(jwtSecret), nil
	})
	if err != nil || !parsed.Valid {
		return nil
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return nil
	}
	return &sub
}
