package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	"superso.io/core/pkg/tokenkeys"
)

const (
	// legacyAccessTokenTTL is used only by IssueAccessToken, the policy-less
	// entry point kept for direct callers (tests and fixtures). Every
	// end-user login and refresh goes through SessionService, which issues
	// with the project's persisted auth_settings policy instead.
	legacyAccessTokenTTL = 15 * time.Minute

	// AccessModeUnlimited is the value of the `access_mode` claim on an
	// access token issued under the project's "unlimited" expiry mode. Such a
	// token has no `exp` claim and must carry `sid`.
	AccessModeUnlimited = "unlimited"

	// unlimitedVerifyTimeout bounds the session lookup performed for every
	// unlimited access token.
	unlimitedVerifyTimeout = 5 * time.Second
)

// Access-token validation failures. Every one of them is reported to clients
// as INVALID_ACCESS_TOKEN (401); AccessTokenFailureReason gives the
// machine-readable reason carried in the error details.
var (
	// ErrAccessTokenExpired: the token's exp claim has passed.
	ErrAccessTokenExpired = errors.New("access token expired")
	// ErrAccessTokenInvalid: bad signature, malformed, wrong algorithm,
	// missing exp on a finite token, or an unlimited token without a valid sid.
	ErrAccessTokenInvalid = errors.New("access token invalid")
	// ErrAccessTokenSessionEnded: an unlimited token whose session was logged
	// out, revoked, expired, or whose user was disabled.
	ErrAccessTokenSessionEnded = errors.New("access token session ended")
	// ErrAccessTokenPolicyChanged: an unlimited token presented after the
	// project switched back to finite expiry.
	ErrAccessTokenPolicyChanged = errors.New("access token no longer permitted by project policy")
)

// AccessTokenFailureReason maps a ValidateAccessToken error to the reason
// string returned to clients: "expired", "session_ended", "policy_changed"
// or "invalid".
func AccessTokenFailureReason(err error) string {
	switch {
	case errors.Is(err, ErrAccessTokenExpired):
		return "expired"
	case errors.Is(err, ErrAccessTokenSessionEnded):
		return "session_ended"
	case errors.Is(err, ErrAccessTokenPolicyChanged):
		return "policy_changed"
	default:
		return "invalid"
	}
}

// EndUserClaims are the JWT claims embedded in access tokens issued to end users.
type EndUserClaims struct {
	ProjectID string `json:"project_id"`
	UserID    string `json:"user_id"`
	PublicID  string `json:"public_id"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Provider  string `json:"provider"`
	// AccessMode is "unlimited" on tokens issued without an expiry; empty on
	// finite tokens. New finite tokens also carry sid for session checks.
	AccessMode string `json:"access_mode,omitempty"`
	// SessionID binds production access tokens to their refresh-token session.
	SessionID string `json:"sid,omitempty"`
	// TokenType is the `typ` claim ("access"); empty only on legacy tokens
	// issued before ARCH-14. The audience is "superso:project:<projectID>".
	TokenType string `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

// isLegacy reports whether claims have the pre-ARCH-14 form (no aud, no typ).
func (c *EndUserClaims) isLegacy() bool { return c.TokenType == "" && len(c.Audience) == 0 }

// AccessTokenPolicy is the expiry policy applied when issuing one token.
type AccessTokenPolicy struct {
	// Unlimited issues a token without exp, bound to SessionID.
	Unlimited bool
	// TTL is the finite lifetime (ignored when Unlimited). Must be > 0.
	TTL time.Duration
	// SessionID is required when Unlimited; production finite tokens also bind to their session.
	SessionID uuid.UUID
}

// UnlimitedSessionVerifier decides whether the session an unlimited access
// token is bound to still permits access. It returns nil to accept,
// ErrAccessTokenSessionEnded or ErrAccessTokenPolicyChanged to reject, or any
// other error on lookup failure (which also rejects — fail closed).
type UnlimitedSessionVerifier interface {
	VerifyUnlimitedAccess(ctx context.Context, sessionID, userID, projectID uuid.UUID) error
}

type verifierHolder struct{ v UnlimitedSessionVerifier }

var unlimitedVerifier atomic.Pointer[verifierHolder]

// SetUnlimitedSessionVerifier installs the process-wide verifier used for
// unlimited access tokens. It is called once by NewExtAuthServices (the
// extauth composition root). Every validator of end-user tokens — extauth,
// Database SDK, Realtime REST and Media middleware — goes through
// ValidateAccessToken, so registering here enforces revocation for all of
// them without changing their signatures. Until a verifier is installed,
// every session-bound token is rejected.
func SetUnlimitedSessionVerifier(v UnlimitedSessionVerifier) {
	if v == nil {
		unlimitedVerifier.Store(nil)
		return
	}
	unlimitedVerifier.Store(&verifierHolder{v: v})
}

// JWTService issues and validates end-user JWTs for a given project.
// Each project's tokens are signed with a project-specific key derived with
// HKDF from the platform secret (tokenkeys.ProjectAccessKey) and carry
// aud "superso:project:<projectID>" and typ "access" (ARCH-14). Legacy tokens
// signed with masterSecret + "|" + projectID and without aud/typ are accepted
// only under tokenkeys.AcceptLegacy.
//
// This ensures tokens from one project cannot be used on another, nor as a
// dashboard or Media token.
type JWTService interface {
	// IssueAccessToken creates a finite JWT with the legacy 15-minute
	// lifetime. Production issuance uses IssueAccessTokenWithPolicy.
	IssueAccessToken(user *authModel.AuthUser) (string, int, error)
	// IssueAccessTokenWithPolicy creates a JWT under the given expiry policy.
	// The returned int is the token's lifetime in seconds for finite tokens,
	// or 0 for unlimited tokens (the caller reports the session lifetime).
	IssueAccessTokenWithPolicy(user *authModel.AuthUser, policy AccessTokenPolicy) (string, int, error)
	// ValidateAccessToken parses and validates an access token.
	ValidateAccessToken(tokenStr string) (*EndUserClaims, error)
	// ValidateAccessTokenContext is ValidateAccessToken with a caller context
	// for the session lookup.
	ValidateAccessTokenContext(ctx context.Context, tokenStr string) (*EndUserClaims, error)
}

type jwtService struct {
	masterSecret string
	projectID    uuid.UUID
}

// NewJWTService constructs a JWTService bound to a specific project.
func NewJWTService(masterSecret string, projectID uuid.UUID) JWTService {
	return &jwtService{masterSecret: masterSecret, projectID: projectID}
}

// signingKey is the HKDF-derived HMAC key for this project's access tokens.
func (s *jwtService) signingKey() []byte {
	return tokenkeys.ProjectAccessKey(s.masterSecret, s.projectID.String())
}

// legacySigningKey is the pre-ARCH-14 key, used only to verify legacy tokens.
func (s *jwtService) legacySigningKey() []byte {
	return []byte(s.masterSecret + "|" + s.projectID.String())
}

func (s *jwtService) IssueAccessToken(user *authModel.AuthUser) (string, int, error) {
	return s.IssueAccessTokenWithPolicy(user, AccessTokenPolicy{TTL: legacyAccessTokenTTL})
}

func (s *jwtService) IssueAccessTokenWithPolicy(user *authModel.AuthUser, policy AccessTokenPolicy) (string, int, error) {
	now := time.Now().UTC()

	claims := EndUserClaims{
		ProjectID: user.ProjectID.String(),
		UserID:    user.ID.String(),
		PublicID:  user.PublicID,
		Provider:  user.Provider,
		TokenType: tokenkeys.TypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience: jwt.ClaimStrings{tokenkeys.ProjectAudience(user.ProjectID.String())},
			Subject:  user.ID.String(),
			IssuedAt: jwt.NewNumericDate(now),
		},
	}
	if user.Email != nil {
		claims.Email = *user.Email
	}
	if user.Phone != nil {
		claims.Phone = *user.Phone
	}

	expiresIn := 0
	if policy.Unlimited {
		if policy.SessionID == uuid.Nil {
			return "", 0, fmt.Errorf("jwtService.IssueAccessToken: unlimited token requires a session id")
		}
		claims.AccessMode = AccessModeUnlimited
		claims.SessionID = policy.SessionID.String()
	} else {
		if policy.TTL <= 0 {
			return "", 0, fmt.Errorf("jwtService.IssueAccessToken: finite token requires a positive ttl")
		}
		if policy.SessionID != uuid.Nil {
			claims.SessionID = policy.SessionID.String()
		}
		claims.ExpiresAt = jwt.NewNumericDate(now.Add(policy.TTL))
		expiresIn = int(policy.TTL.Seconds())
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.signingKey())
	if err != nil {
		return "", 0, fmt.Errorf("jwtService.IssueAccessToken: %w", err)
	}
	return signed, expiresIn, nil
}

func (s *jwtService) ValidateAccessToken(tokenStr string) (*EndUserClaims, error) {
	return s.ValidateAccessTokenContext(context.Background(), tokenStr)
}

func (s *jwtService) ValidateAccessTokenContext(ctx context.Context, tokenStr string) (*EndUserClaims, error) {
	// Signature (project-scoped HMAC key) and, when present, exp/nbf/iat are
	// checked by the parser exactly as before.
	token, err := jwt.ParseWithClaims(tokenStr, &EndUserClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		if c, ok := t.Claims.(*EndUserClaims); ok && c.isLegacy() {
			return s.legacySigningKey(), nil
		}
		return s.signingKey(), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w", ErrAccessTokenExpired)
		}
		return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w: %v", ErrAccessTokenInvalid, err)
	}
	claims, ok := token.Claims.(*EndUserClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w", ErrAccessTokenInvalid)
	}
	if claims.isLegacy() {
		var iat time.Time
		if claims.IssuedAt != nil {
			iat = claims.IssuedAt.Time
		}
		if err := tokenkeys.AcceptLegacy(iat); err != nil {
			return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w: %v", ErrAccessTokenInvalid, err)
		}
	} else if claims.TokenType != tokenkeys.TypeAccess ||
		!slices.Contains(claims.Audience, tokenkeys.ProjectAudience(s.projectID.String())) {
		return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w: wrong audience or type", ErrAccessTokenInvalid)
	}
	// Defence in depth: the project claim must name this project for every
	// token form (the key already binds it).
	if claims.ProjectID != s.projectID.String() {
		return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w: project mismatch", ErrAccessTokenInvalid)
	}

	if claims.AccessMode == "" {
		// Finite token: exp is mandatory. A signed token without exp is
		// malformed and is never treated as non-expiring.
		if claims.ExpiresAt == nil {
			return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w: missing exp", ErrAccessTokenInvalid)
		}
		if claims.SessionID != "" {
			if err := s.verifyUnlimited(ctx, claims); err != nil {
				return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w", err)
			}
		}
		return claims, nil
	}

	if claims.AccessMode != AccessModeUnlimited || claims.ExpiresAt != nil {
		return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w: unknown access mode", ErrAccessTokenInvalid)
	}
	if err := s.verifyUnlimited(ctx, claims); err != nil {
		return nil, fmt.Errorf("jwtService.ValidateAccessToken: %w", err)
	}
	return claims, nil
}

// verifyUnlimited checks that a session-bound token refers to a live session of
// the same user in this project. Fails closed when no verifier is installed or
// the lookup fails.
func (s *jwtService) verifyUnlimited(ctx context.Context, claims *EndUserClaims) error {
	sid, err := uuid.Parse(claims.SessionID)
	if err != nil || sid == uuid.Nil {
		return fmt.Errorf("%w: unlimited token without a valid sid", ErrAccessTokenInvalid)
	}
	uid, err := uuid.Parse(claims.UserID)
	if err != nil {
		return fmt.Errorf("%w: invalid user id", ErrAccessTokenInvalid)
	}
	if claims.ProjectID != s.projectID.String() {
		return fmt.Errorf("%w: project mismatch", ErrAccessTokenInvalid)
	}
	h := unlimitedVerifier.Load()
	if h == nil {
		return fmt.Errorf("%w: unlimited tokens cannot be verified in this process", ErrAccessTokenInvalid)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, unlimitedVerifyTimeout)
	defer cancel()
	verify := h.v.VerifyUnlimitedAccess
	if claims.AccessMode == "" {
		v, ok := h.v.(interface {
			VerifySessionAccess(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
		})
		if !ok {
			return fmt.Errorf("%w: session verifier unavailable", ErrAccessTokenInvalid)
		}
		verify = v.VerifySessionAccess
	}
	switch err := verify(ctx, sid, uid, s.projectID); {
	case err == nil:
		return nil
	case errors.Is(err, ErrAccessTokenSessionEnded), errors.Is(err, ErrAccessTokenPolicyChanged):
		return err
	default:
		return fmt.Errorf("%w: session lookup failed: %v", ErrAccessTokenInvalid, err)
	}
}
