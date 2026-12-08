package tokenkeys_test

// ARCH-14 cross-context rejection matrix: every signed token type presented
// to every validator. A validator accepts only its own context.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	extSvc "superso.io/core/internal/modules/extauth/service"
	mediaSvc "superso.io/core/internal/modules/media/service"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/tokenkeys"
)

const secret = "arch14-matrix-secret-0123456789abcdef0123"

func sign(t *testing.T, key []byte, c jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func legacyMedia(pid, sid, prj uuid.UUID, iat time.Time) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("superso-media-participant-token-v1"))
	key := m.Sum(nil)
	body, _ := json.Marshal(map[string]any{"pid": pid, "sid": sid, "prj": prj, "iat": iat.Unix(), "exp": iat.Add(24 * time.Hour).Unix()})
	payload := base64.RawURLEncoding.EncodeToString(body)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(payload))
	return "mpt1." + payload + "." + base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func TestCrossContextRejectionMatrix(t *testing.T) {
	// Legacy acceptance open (cutoff in the future, no deadline) so legacy
	// tokens are judged only on their context.
	prev := tokenkeys.SetLegacyPolicy(tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(time.Hour)})
	t.Cleanup(func() { tokenkeys.SetLegacyPolicy(prev) })

	pid, other := uuid.New(), uuid.New()
	adminID := uuid.New()
	email := "u@example.test"
	user := &authModel.AuthUser{ID: uuid.New(), ProjectID: pid, Email: &email, Provider: "email", PublicID: "pub"}
	otherUser := *user
	otherUser.ProjectID = other
	past := time.Now().Add(-time.Minute)
	exp := time.Now().Add(time.Hour)

	dash, err := pkgauth.GenerateVersionedToken(adminID, "a@example.test", "developer", 1, secret)
	if err != nil {
		t.Fatal(err)
	}
	endUser, _, err := extSvc.NewJWTService(secret, pid).IssueAccessTokenWithPolicy(user, extSvc.AccessTokenPolicy{TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	endUserOther, _, _ := extSvc.NewJWTService(secret, other).IssueAccessTokenWithPolicy(&otherUser, extSvc.AccessTokenPolicy{TTL: time.Hour})
	media, _ := mediaSvc.NewTokenSigner(secret).Issue(uuid.New(), uuid.New(), pid)
	rb := make([]byte, 32)
	_, _ = rand.Read(rb)
	refresh := hex.EncodeToString(rb) // refresh tokens are opaque, DB-hashed

	legacyClaims := func(p uuid.UUID) extSvc.EndUserClaims {
		return extSvc.EndUserClaims{ProjectID: p.String(), UserID: user.ID.String(), RegisteredClaims: jwt.RegisteredClaims{
			Subject: user.ID.String(), IssuedAt: jwt.NewNumericDate(past), ExpiresAt: jwt.NewNumericDate(exp)}}
	}
	dashLegacy := sign(t, []byte(secret), pkgauth.Claims{AdminID: adminID, SessionVersion: 1, RegisteredClaims: jwt.RegisteredClaims{
		Subject: adminID.String(), IssuedAt: jwt.NewNumericDate(past), ExpiresAt: jwt.NewNumericDate(exp)}})
	endUserLegacy := sign(t, []byte(secret+"|"+pid.String()), legacyClaims(pid))

	// Forged claims: correct aud/typ for the target, signed with another
	// context's derived key. Key separation must reject these on its own.
	ec := legacyClaims(pid)
	ec.TokenType, ec.Audience = tokenkeys.TypeAccess, jwt.ClaimStrings{tokenkeys.ProjectAudience(pid.String())}
	endUserClaimsDashKey := sign(t, tokenkeys.DashboardAccessKey(secret), ec)
	endUserClaimsLegacyKey := sign(t, []byte(secret+"|"+pid.String()), ec)
	dc := pkgauth.Claims{AdminID: adminID, TokenType: tokenkeys.TypeAccess, RegisteredClaims: jwt.RegisteredClaims{
		Audience: jwt.ClaimStrings{tokenkeys.AudienceDashboard}, IssuedAt: jwt.NewNumericDate(past), ExpiresAt: jwt.NewNumericDate(exp)}}
	dashClaimsProjectKey := sign(t, tokenkeys.ProjectAccessKey(secret, pid.String()), dc)
	dashClaimsRawSecret := sign(t, []byte(secret), dc)
	// Right key, wrong claims: an end-user-keyed token with dashboard aud.
	wrongAud := ec
	wrongAud.Audience = jwt.ClaimStrings{tokenkeys.AudienceDashboard}
	endUserKeyDashAud := sign(t, tokenkeys.ProjectAccessKey(secret, pid.String()), wrongAud)
	wrongTyp := ec
	wrongTyp.TokenType = "refresh"
	endUserKeyWrongTyp := sign(t, tokenkeys.ProjectAccessKey(secret, pid.String()), wrongTyp)

	validators := map[string]func(string) bool{
		"dashboard": func(tok string) bool { _, err := pkgauth.ValidateToken(tok, secret); return err == nil },
		"end-user": func(tok string) bool {
			_, err := extSvc.NewJWTService(secret, pid).ValidateAccessTokenContext(context.Background(), tok)
			return err == nil
		},
		"media": func(tok string) bool { _, err := mediaSvc.NewTokenSigner(secret).Verify(tok); return err == nil },
	}
	tokens := map[string]struct {
		tok    string
		accept string // the only validator that may accept it ("" = none)
	}{
		"dashboard access":                 {dash, "dashboard"},
		"dashboard access (legacy)":        {dashLegacy, "dashboard"},
		"end-user access":                  {endUser, "end-user"},
		"end-user access (legacy)":         {endUserLegacy, "end-user"},
		"end-user access, other project":   {endUserOther, ""},
		"media participant":                {media, "media"},
		"media participant (legacy mpt1)":  {legacyMedia(uuid.New(), uuid.New(), pid, past), "media"},
		"end-user refresh (opaque)":        {refresh, ""},
		"end-user claims, dashboard key":   {endUserClaimsDashKey, ""},
		"new end-user claims, legacy key":  {endUserClaimsLegacyKey, ""},
		"dashboard claims, project key":    {dashClaimsProjectKey, ""},
		"new dashboard claims, raw secret": {dashClaimsRawSecret, ""},
		"project key, dashboard audience":  {endUserKeyDashAud, ""},
		"project key, typ refresh":         {endUserKeyWrongTyp, ""},
		"media token, other secret": {func() string {
			s, _ := mediaSvc.NewTokenSigner(secret+"x").Issue(uuid.New(), uuid.New(), pid)
			return s
		}(), ""},
	}
	for tname, tc := range tokens {
		for vname, validate := range validators {
			if got, want := validate(tc.tok), vname == tc.accept; got != want {
				t.Errorf("%s presented to %s validator: accepted=%v, want %v", tname, vname, got, want)
			}
		}
	}

	// New-format tokens carry the expected claims.
	c := &extSvc.EndUserClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(endUser, c); err != nil || c.TokenType != "access" ||
		len(c.Audience) != 1 || c.Audience[0] != "superso:project:"+pid.String() {
		t.Fatalf("end-user claims: typ=%q aud=%v err=%v", c.TokenType, c.Audience, err)
	}
	d := &pkgauth.Claims{}
	if _, _, err := jwt.NewParser().ParseUnverified(dash, d); err != nil || d.TokenType != "access" ||
		len(d.Audience) != 1 || d.Audience[0] != "superso:dashboard" {
		t.Fatalf("dashboard claims: typ=%q aud=%v err=%v", d.TokenType, d.Audience, err)
	}
}

func TestLegacyTokensBoundedByCutoffAndDeadline(t *testing.T) {
	prev := tokenkeys.SetLegacyPolicy(tokenkeys.LegacyPolicy{})
	t.Cleanup(func() { tokenkeys.SetLegacyPolicy(prev); tokenkeys.SetClock(nil) })
	pid, adminID := uuid.New(), uuid.New()
	cutoff := time.Now().Add(-time.Hour)
	before, after := cutoff.Add(-time.Minute), cutoff.Add(time.Minute)
	exp := time.Now().Add(time.Hour)

	dashAt := func(iat time.Time) string {
		return sign(t, []byte(secret), pkgauth.Claims{AdminID: adminID, RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt: jwt.NewNumericDate(iat), ExpiresAt: jwt.NewNumericDate(exp)}})
	}
	userAt := func(iat time.Time) string {
		return sign(t, []byte(secret+"|"+pid.String()), extSvc.EndUserClaims{ProjectID: pid.String(), UserID: uuid.NewString(),
			RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(iat), ExpiresAt: jwt.NewNumericDate(exp)}})
	}
	ok := func(tok string) [3]bool {
		_, e1 := pkgauth.ValidateToken(tok, secret)
		_, e2 := extSvc.NewJWTService(secret, pid).ValidateAccessToken(tok)
		_, e3 := mediaSvc.NewTokenSigner(secret).Verify(tok)
		return [3]bool{e1 == nil, e2 == nil, e3 == nil}
	}
	type row struct {
		name string
		tok  string
		want [3]bool
	}
	check := func(stage string, rows []row) {
		t.Helper()
		for _, r := range rows {
			if got := ok(r.tok); got != r.want {
				t.Errorf("%s / %s: accepted(dashboard,end-user,media)=%v want %v", stage, r.name, got, r.want)
			}
		}
	}

	tokenkeys.SetLegacyPolicy(tokenkeys.LegacyPolicy{Cutoff: cutoff})
	check("no deadline", []row{
		{"dashboard before cutoff", dashAt(before), [3]bool{true, false, false}},
		{"dashboard after cutoff", dashAt(after), [3]bool{}},
		{"dashboard without iat", sign(t, []byte(secret), pkgauth.Claims{AdminID: adminID, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(exp)}}), [3]bool{}},
		{"end-user before cutoff", userAt(before), [3]bool{false, true, false}},
		{"end-user after cutoff", userAt(after), [3]bool{}},
		{"media before cutoff", legacyMedia(uuid.New(), uuid.New(), pid, before), [3]bool{false, false, true}},
		{"media after cutoff", legacyMedia(uuid.New(), uuid.New(), pid, after), [3]bool{}},
	})

	deadline := time.Now().Add(time.Hour)
	tokenkeys.SetLegacyPolicy(tokenkeys.LegacyPolicy{Cutoff: cutoff, Until: deadline})
	check("before deadline", []row{
		{"dashboard", dashAt(before), [3]bool{true, false, false}},
		{"end-user", userAt(before), [3]bool{false, true, false}},
		{"media", legacyMedia(uuid.New(), uuid.New(), pid, before), [3]bool{false, false, true}},
	})
	tokenkeys.SetClock(func() time.Time { return deadline })
	newDash, _ := pkgauth.GenerateToken(adminID, "a@example.test", "developer", secret)
	newMedia, _ := mediaSvc.NewTokenSigner(secret).Issue(uuid.New(), uuid.New(), pid)
	check("after deadline", []row{
		{"dashboard", dashAt(before), [3]bool{}},
		{"end-user", userAt(before), [3]bool{}},
		{"media", legacyMedia(uuid.New(), uuid.New(), pid, before), [3]bool{}},
		{"new dashboard unaffected", newDash, [3]bool{true, false, false}},
		{"new media unaffected", newMedia, [3]bool{false, false, true}},
	})
}
