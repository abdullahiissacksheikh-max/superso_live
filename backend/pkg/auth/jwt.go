package auth

import (
	"fmt"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"superso.io/core/pkg/tokenkeys"
)

// Claims defines the JWT payload structure.
type Claims struct {
	SessionVersion int64     `json:"session_version"`
	AdminID        uuid.UUID `json:"admin_id"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	// TokenType is the `typ` claim ("access"). Empty only on legacy tokens
	// issued before ARCH-14.
	TokenType string `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

const tokenTTL = 24 * time.Hour

// GenerateToken creates and signs a JWT for the given admin.
func GenerateToken(adminID uuid.UUID, email, role, secret string) (string, error) {
	return GenerateVersionedToken(adminID, email, role, 0, secret)
}

func GenerateVersionedToken(adminID uuid.UUID, email, role string, version int64, secret string) (string, error) {
	now := time.Now().UTC()

	claims := Claims{
		SessionVersion: version,
		AdminID:        adminID,
		Email:          email,
		Role:           role,
		TokenType:      tokenkeys.TypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{tokenkeys.AudienceDashboard},
			Subject:   adminID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(tokenkeys.DashboardAccessKey(secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signed, nil
}

// isLegacy reports whether claims have the pre-ARCH-14 form (no aud, no typ).
func (c *Claims) isLegacy() bool { return c.TokenType == "" && len(c.Audience) == 0 }

// ValidateToken parses and validates a dashboard JWT string, returning its
// claims. New tokens must carry typ "access" and aud "superso:dashboard" and
// be signed with the HKDF-derived dashboard key. Legacy tokens (no aud/typ,
// signed with the raw platform secret) are accepted only under
// tokenkeys.AcceptLegacy.
func ValidateToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		if c, ok := t.Claims.(*Claims); ok && c.isLegacy() {
			return []byte(secret), nil
		}
		return tokenkeys.DashboardAccessKey(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	if claims.isLegacy() {
		var iat time.Time
		if claims.IssuedAt != nil {
			iat = claims.IssuedAt.Time
		}
		if err := tokenkeys.AcceptLegacy(iat); err != nil {
			return nil, fmt.Errorf("invalid token: %w", err)
		}
		return claims, nil
	}
	if claims.TokenType != tokenkeys.TypeAccess || !slices.Contains(claims.Audience, tokenkeys.AudienceDashboard) {
		return nil, fmt.Errorf("invalid token: wrong audience or type")
	}

	return claims, nil
}
