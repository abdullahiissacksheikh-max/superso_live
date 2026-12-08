package tests

// ARCH-14: token context separation and the legacy-token transition, through
// the real HTTP routes (dashboard JWTProtected, /v1/auth/*, Database SDK).

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/tokenkeys"
)

func arch14Policy(t *testing.T, p tokenkeys.LegacyPolicy) {
	t.Helper()
	prev := tokenkeys.SetLegacyPolicy(p)
	t.Cleanup(func() { tokenkeys.SetLegacyPolicy(prev) })
}

// legacyFrom re-signs a real access token in the pre-ARCH-14 form: no aud/typ,
// key secret|projectID, iat one minute ago.
func legacyFrom(t *testing.T, tn *tenant, access string) string {
	t.Helper()
	c := *unverifiedClaims(t, access)
	c.TokenType, c.Audience = "", nil
	c.IssuedAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(testSecret + "|" + tn.ProjectID.String()))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func isNewFormat(t *testing.T, tn *tenant, access string) bool {
	t.Helper()
	c := unverifiedClaims(t, access)
	return c.TokenType == tokenkeys.TypeAccess && slices.Contains(c.Audience, tokenkeys.ProjectAudience(tn.ProjectID.String()))
}

func TestARCH14CrossContextOverHTTP(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	tk := login(t, e, tn, u)
	if !isNewFormat(t, tn, tk.Access) {
		t.Fatal("login must issue an access token with typ/aud")
	}
	if r := admin(t, e, tn, http.MethodGet, nil); r.Status != 200 {
		t.Fatalf("dashboard token on dashboard route: %d %s", r.Status, r.Raw)
	}
	if r := me(t, e, tn, tn.AdminJWT); r.Status != 401 {
		t.Fatalf("dashboard token on /v1/auth/me: %d", r.Status)
	}
	if r := dbQuery(t, e, tn, tn.AdminJWT); r.Status != 401 {
		t.Fatalf("dashboard token on Database SDK: %d", r.Status)
	}
	if r := adminFor(t, e, tk.Access, tn.ProjectID, http.MethodGet, nil); r.Status != 401 {
		t.Fatalf("end-user token on dashboard route: %d", r.Status)
	}
	if r := me(t, e, tn, tk.Refresh); r.Status != 401 {
		t.Fatalf("refresh token used as access token: %d", r.Status)
	}
	if r := refresh(t, e, tn, tk.Access); r.Status != 401 {
		t.Fatalf("access token used as refresh token: %d", r.Status)
	}
	if r := refresh(t, e, tn, tn.AdminJWT); r.Status != 401 {
		t.Fatalf("dashboard token used as refresh token: %d", r.Status)
	}
	other := newTenant(t, e)
	if r := me(t, e, other, tk.Access); r.Status != 401 {
		t.Fatalf("end-user token on another project: %d", r.Status)
	}
}

func TestARCH14LegacyEndUserTokensMigrateAndStayRevocable(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	arch14Policy(t, tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(time.Hour)})

	tk := login(t, e, tn, u)
	legacy := legacyFrom(t, tn, tk.Access)
	if r := me(t, e, tn, legacy); r.Status != 200 {
		t.Fatalf("legacy token within cutoff on /me: %d %s", r.Status, r.Raw)
	}
	if r := dbQuery(t, e, tn, legacy); r.Status == 401 {
		t.Fatalf("legacy token within cutoff on Database SDK: %s", r.Raw)
	}
	if r := adminFor(t, e, legacy, tn.ProjectID, http.MethodGet, nil); r.Status != 401 {
		t.Fatalf("legacy end-user token on dashboard route: %d", r.Status)
	}

	// Refresh migrates the client to the new format.
	r := refresh(t, e, tn, tk.Refresh)
	if r.Status != 200 {
		t.Fatalf("refresh: %d %s", r.Status, r.Raw)
	}
	next := tokensFrom(t, r)
	if !isNewFormat(t, tn, next.Access) {
		t.Fatal("refresh must issue a new-format access token")
	}
	if r := me(t, e, tn, next.Access); r.Status != 200 {
		t.Fatalf("migrated token: %d %s", r.Status, r.Raw)
	}

	// Logout still ends a legacy session-bound token.
	tk2 := login(t, e, tn, u)
	legacy2 := legacyFrom(t, tn, tk2.Access)
	if r := me(t, e, tn, legacy2); r.Status != 200 {
		t.Fatalf("legacy token before logout: %d", r.Status)
	}
	call(t, e, http.MethodPost, "/v1/auth/logout", map[string]string{"refresh_token": tk2.Refresh}, map[string]string{"X-API-Key": tn.Key})
	expectRejected(t, me(t, e, tn, legacy2), "session_ended", "legacy token after logout")

	// Issued after the cutoff: rejected.
	arch14Policy(t, tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(-time.Hour)})
	tk3 := login(t, e, tn, u)
	expectRejected(t, me(t, e, tn, legacyFrom(t, tn, tk3.Access)), "invalid", "legacy token issued after cutoff")

	// Deadline passed: every legacy token rejected, new tokens unaffected,
	// and the refresh token still yields a working new-format token.
	arch14Policy(t, tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(time.Hour), Until: time.Now().Add(-time.Second)})
	expectRejected(t, me(t, e, tn, legacyFrom(t, tn, tk3.Access)), "invalid", "legacy token after deadline")
	if r := me(t, e, tn, tk3.Access); r.Status != 200 {
		t.Fatalf("new token after deadline: %d", r.Status)
	}
	if r := refresh(t, e, tn, tk3.Refresh); r.Status != 200 || !isNewFormat(t, tn, tokensFrom(t, r).Access) {
		t.Fatalf("refresh after deadline: %d %s", r.Status, r.Raw)
	}
}

func TestARCH14LegacyDashboardToken(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	c := &pkgauth.Claims{}
	if _, _, err := jwt.NewParser().ParseUnverified(tn.AdminJWT, c); err != nil {
		t.Fatal(err)
	}
	c.TokenType, c.Audience = "", nil
	c.IssuedAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	legacy, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	arch14Policy(t, tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(time.Hour)})
	if r := adminFor(t, e, legacy, tn.ProjectID, http.MethodGet, nil); r.Status != 200 {
		t.Fatalf("legacy dashboard token within cutoff: %d %s", r.Status, r.Raw)
	}
	if r := me(t, e, tn, legacy); r.Status != 401 {
		t.Fatalf("legacy dashboard token on /v1/auth/me: %d", r.Status)
	}
	arch14Policy(t, tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(-time.Hour)})
	if r := adminFor(t, e, legacy, tn.ProjectID, http.MethodGet, nil); r.Status != 401 {
		t.Fatalf("legacy dashboard token issued after cutoff: %d", r.Status)
	}
	arch14Policy(t, tokenkeys.LegacyPolicy{Cutoff: time.Now().Add(time.Hour), Until: time.Now().Add(-time.Second)})
	if r := adminFor(t, e, legacy, tn.ProjectID, http.MethodGet, nil); r.Status != 401 {
		t.Fatalf("legacy dashboard token after deadline: %d", r.Status)
	}
	if r := admin(t, e, tn, http.MethodGet, nil); r.Status != 200 {
		t.Fatalf("new dashboard token after deadline: %d", r.Status)
	}
}
