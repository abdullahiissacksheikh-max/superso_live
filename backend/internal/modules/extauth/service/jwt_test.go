package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	"superso.io/core/pkg/tokenkeys"
)

const unitSecret = "jwt-unit-test-secret-0123456789abcdef"

func unitUser(projectID uuid.UUID) *authModel.AuthUser {
	email := "u@example.test"
	return &authModel.AuthUser{ID: uuid.New(), ProjectID: projectID, Email: &email, Provider: "email", PublicID: "pub"}
}

// fakeVerifier records calls and returns a fixed result.
type fakeVerifier struct {
	err   error
	calls int
	last  [3]uuid.UUID
}

func (f *fakeVerifier) VerifyUnlimitedAccess(_ context.Context, sid, uid, pid uuid.UUID) error {
	f.calls++
	f.last = [3]uuid.UUID{sid, uid, pid}
	return f.err
}

func withVerifier(t *testing.T, v UnlimitedSessionVerifier) {
	t.Helper()
	SetUnlimitedSessionVerifier(v)
	t.Cleanup(func() { SetUnlimitedSessionVerifier(nil) })
}

// signRaw signs claims in the current (ARCH-14) form: EndUserClaims get
// typ/aud for projectID when unset, and the HKDF-derived project key is used.
func signRaw(t *testing.T, projectID uuid.UUID, claims jwt.Claims, method jwt.SigningMethod) string {
	t.Helper()
	if c, ok := claims.(EndUserClaims); ok {
		if c.TokenType == "" {
			c.TokenType = tokenkeys.TypeAccess
		}
		if len(c.Audience) == 0 {
			c.Audience = jwt.ClaimStrings{tokenkeys.ProjectAudience(projectID.String())}
		}
		claims = c
	}
	tok, err := jwt.NewWithClaims(method, claims).SignedString(tokenkeys.ProjectAccessKey(unitSecret, projectID.String()))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return tok
}

func TestFiniteTokenExpMatchesPolicy(t *testing.T) {
	pid := uuid.New()
	svc := NewJWTService(unitSecret, pid)
	for _, ttl := range []time.Duration{5 * time.Minute, 60 * time.Minute, 43200 * time.Minute} {
		before := time.Now().UTC().Truncate(time.Second)
		tok, expiresIn, err := svc.IssueAccessTokenWithPolicy(unitUser(pid), AccessTokenPolicy{TTL: ttl})
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		if expiresIn != int(ttl.Seconds()) {
			t.Fatalf("expires_in=%d want %d", expiresIn, int(ttl.Seconds()))
		}
		claims, err := svc.ValidateAccessToken(tok)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		if claims.ExpiresAt == nil || claims.IssuedAt == nil {
			t.Fatal("finite token must carry exp and iat")
		}
		if got := claims.ExpiresAt.Sub(claims.IssuedAt.Time); got != ttl {
			t.Fatalf("exp-iat=%v want %v", got, ttl)
		}
		if claims.IssuedAt.Before(before) || claims.AccessMode != "" || claims.SessionID != "" {
			t.Fatalf("unexpected claims: %+v", claims)
		}
	}
}

func TestLegacyIssueKeeps15Minutes(t *testing.T) {
	pid := uuid.New()
	_, expiresIn, err := NewJWTService(unitSecret, pid).IssueAccessToken(unitUser(pid))
	if err != nil || expiresIn != 900 {
		t.Fatalf("expiresIn=%d err=%v", expiresIn, err)
	}
}

func TestFinitePolicyRequiresPositiveTTL(t *testing.T) {
	pid := uuid.New()
	if _, _, err := NewJWTService(unitSecret, pid).IssueAccessTokenWithPolicy(unitUser(pid), AccessTokenPolicy{}); err == nil {
		t.Fatal("zero ttl must be refused")
	}
}

func TestExpiredTokenRejectedAsExpired(t *testing.T) {
	pid := uuid.New()
	u := unitUser(pid)
	past := time.Now().Add(-time.Minute)
	tok := signRaw(t, pid, EndUserClaims{ProjectID: pid.String(), UserID: u.ID.String(), RegisteredClaims: jwt.RegisteredClaims{
		IssuedAt: jwt.NewNumericDate(past.Add(-5 * time.Minute)), ExpiresAt: jwt.NewNumericDate(past),
	}}, jwt.SigningMethodHS256)
	_, err := NewJWTService(unitSecret, pid).ValidateAccessToken(tok)
	if !errors.Is(err, ErrAccessTokenExpired) || AccessTokenFailureReason(err) != "expired" {
		t.Fatalf("want expired, got %v", err)
	}
}

func TestInvalidSignaturesRejected(t *testing.T) {
	pid := uuid.New()
	tok, _, _ := NewJWTService(unitSecret, pid).IssueAccessTokenWithPolicy(unitUser(pid), AccessTokenPolicy{TTL: time.Hour})

	// Another project's key (project isolation) and another master secret.
	for name, svc := range map[string]JWTService{
		"other project": NewJWTService(unitSecret, uuid.New()),
		"other secret":  NewJWTService("another-secret", pid),
	} {
		if _, err := svc.ValidateAccessToken(tok); !errors.Is(err, ErrAccessTokenInvalid) {
			t.Fatalf("%s: want invalid, got %v", name, err)
		}
	}
	// Tampered payload.
	if _, err := NewJWTService(unitSecret, pid).ValidateAccessToken(tok[:len(tok)-2] + "xx"); !errors.Is(err, ErrAccessTokenInvalid) {
		t.Fatalf("tampered: want invalid, got %v", err)
	}
	// alg=none.
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, EndUserClaims{ProjectID: pid.String(), AccessMode: AccessModeUnlimited, SessionID: uuid.NewString()}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := NewJWTService(unitSecret, pid).ValidateAccessToken(none); !errors.Is(err, ErrAccessTokenInvalid) {
		t.Fatalf("alg none: want invalid, got %v", err)
	}
}

func TestSignedTokenWithoutExpIsNotTreatedAsUnlimited(t *testing.T) {
	pid := uuid.New()
	v := &fakeVerifier{}
	withVerifier(t, v)
	u := unitUser(pid)
	// Correctly signed, but no exp and no access_mode marker → malformed.
	tok := signRaw(t, pid, EndUserClaims{ProjectID: pid.String(), UserID: u.ID.String(), SessionID: uuid.NewString()}, jwt.SigningMethodHS256)
	if _, err := NewJWTService(unitSecret, pid).ValidateAccessToken(tok); !errors.Is(err, ErrAccessTokenInvalid) {
		t.Fatalf("want invalid, got %v", err)
	}
	if v.calls != 0 {
		t.Fatal("a token without the unlimited marker must never reach the session check")
	}
}

func TestUnlimitedTokenShapeAndVerification(t *testing.T) {
	pid := uuid.New()
	u := unitUser(pid)
	sid := uuid.New()
	svc := NewJWTService(unitSecret, pid)
	tok, expiresIn, err := svc.IssueAccessTokenWithPolicy(u, AccessTokenPolicy{Unlimited: true, SessionID: sid})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if expiresIn != 0 {
		t.Fatalf("raw expiresIn for unlimited=%d (SessionService reports session lifetime)", expiresIn)
	}

	// No verifier installed → fail closed.
	SetUnlimitedSessionVerifier(nil)
	if _, err := svc.ValidateAccessToken(tok); !errors.Is(err, ErrAccessTokenInvalid) {
		t.Fatalf("no verifier: want invalid, got %v", err)
	}

	v := &fakeVerifier{}
	withVerifier(t, v)
	claims, err := svc.ValidateAccessToken(tok)
	if err != nil {
		t.Fatalf("live session: %v", err)
	}
	if claims.ExpiresAt != nil || claims.AccessMode != AccessModeUnlimited || claims.SessionID != sid.String() {
		t.Fatalf("unexpected claims %+v", claims)
	}
	if v.last != [3]uuid.UUID{sid, u.ID, pid} {
		t.Fatalf("verifier got %v", v.last)
	}

	for want, verr := range map[string]error{
		"session_ended":  ErrAccessTokenSessionEnded,
		"policy_changed": ErrAccessTokenPolicyChanged,
		"invalid":        errors.New("db down"),
	} {
		v.err = verr
		_, err := svc.ValidateAccessToken(tok)
		if err == nil || AccessTokenFailureReason(err) != want {
			t.Fatalf("verifier %v: want %s, got %v", verr, want, err)
		}
	}
	// Signature is still checked first: another project's key never reaches the verifier.
	v.err, v.calls = nil, 0
	if _, err := NewJWTService(unitSecret, uuid.New()).ValidateAccessToken(tok); !errors.Is(err, ErrAccessTokenInvalid) || v.calls != 0 {
		t.Fatalf("cross-project unlimited token: err=%v calls=%d", err, v.calls)
	}
}

func TestMalformedUnlimitedTokensRejected(t *testing.T) {
	pid := uuid.New()
	u := unitUser(pid)
	withVerifier(t, &fakeVerifier{})
	base := func() EndUserClaims {
		return EndUserClaims{ProjectID: pid.String(), UserID: u.ID.String(), AccessMode: AccessModeUnlimited, SessionID: uuid.NewString()}
	}
	cases := map[string]EndUserClaims{}
	c := base()
	c.SessionID = ""
	cases["missing sid"] = c
	c = base()
	c.SessionID = "not-a-uuid"
	cases["bad sid"] = c
	c = base()
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Hour))
	cases["unlimited with exp"] = c
	c = base()
	c.AccessMode = "forever"
	cases["unknown mode"] = c
	c = base()
	c.ProjectID = uuid.NewString()
	cases["claim project mismatch"] = c
	for name, cl := range cases {
		tok := signRaw(t, pid, cl, jwt.SigningMethodHS256)
		if _, err := NewJWTService(unitSecret, pid).ValidateAccessToken(tok); !errors.Is(err, ErrAccessTokenInvalid) {
			t.Fatalf("%s: want invalid, got %v", name, err)
		}
	}
	if _, _, err := NewJWTService(unitSecret, pid).IssueAccessTokenWithPolicy(u, AccessTokenPolicy{Unlimited: true}); err == nil {
		t.Fatal("unlimited issuance without a session id must be refused")
	}
}
