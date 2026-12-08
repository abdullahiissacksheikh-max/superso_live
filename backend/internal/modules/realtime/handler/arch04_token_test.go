package handler

// ARCH-04: realtime accepts only genuine end-user tokens of the connecting
// project (previously: bare platform secret, so real user tokens failed and
// dashboard tokens were accepted).

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/tokenkeys"
)

const arch04Secret = "arch04-realtime-test-secret-0123456789abcdef"

func arch04Sign(t *testing.T, key []byte, c jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestARCH04RealtimeTokenValidation(t *testing.T) {
	pid, other := uuid.New(), uuid.New()
	uid := uuid.NewString()
	finite := func(p uuid.UUID, exp time.Time) extSvc.EndUserClaims {
		return extSvc.EndUserClaims{ProjectID: p.String(), UserID: uid, TokenType: tokenkeys.TypeAccess, RegisteredClaims: jwt.RegisteredClaims{
			Audience: jwt.ClaimStrings{tokenkeys.ProjectAudience(p.String())}, Subject: uid, IssuedAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)), ExpiresAt: jwt.NewNumericDate(exp)}}
	}
	key := func(p uuid.UUID) []byte { return tokenkeys.ProjectAccessKey(arch04Secret, p.String()) }
	valid := arch04Sign(t, key(pid), finite(pid, time.Now().Add(10*time.Minute)))
	if got, exp, ok := validateRealtimeToken(arch04Secret, pid, valid); !ok || got == nil || *got != uid || exp == nil {
		t.Fatalf("valid end-user token rejected")
	}
	for name, tok := range map[string]string{
		"dashboard token (bare secret)": arch04Sign(t, []byte(arch04Secret), jwt.MapClaims{"sub": uid, "exp": time.Now().Add(time.Hour).Unix()}),
		"dashboard token (derived key)": arch04Sign(t, tokenkeys.DashboardAccessKey(arch04Secret), jwt.MapClaims{"sub": uid, "typ": "access", "aud": tokenkeys.AudienceDashboard, "exp": time.Now().Add(time.Hour).Unix()}),
		"other project's token":         arch04Sign(t, key(other), finite(other, time.Now().Add(10*time.Minute))),
		"project claim mismatch":        arch04Sign(t, key(pid), finite(other, time.Now().Add(10*time.Minute))),
		"expired":                       arch04Sign(t, key(pid), finite(pid, time.Now().Add(-time.Minute))),
		"garbage":                       "not-a-jwt",
	} {
		if _, _, ok := validateRealtimeToken(arch04Secret, pid, tok); ok {
			t.Errorf("%s accepted", name)
		}
	}
}
