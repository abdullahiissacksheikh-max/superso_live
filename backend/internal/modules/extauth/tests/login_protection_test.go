package tests

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	extRepo "superso.io/core/internal/modules/extauth/repository"
)

func apiKeyOnly(tn *tenant) map[string]string { return map[string]string{"X-API-Key": tn.Key} }

func attempt(t *testing.T, e *env, tn *tenant, path, email, password string) resp {
	t.Helper()
	return call(t, e, http.MethodPost, path, map[string]string{"email": email, "password": password}, apiKeyOnly(tn))
}

func TestLoginThrottleIsUniformAndTemporaryPostgres(t *testing.T) {
	e := getEnv(t)
	for _, known := range []bool{true, false} {
		t.Run(fmt.Sprint("known=", known), func(t *testing.T) {
			tn := newTenant(t, e)
			u := newUser(t, e, tn)
			email := u.Email
			if !known {
				email = "nobody@example.test"
			}
			for i := 0; i < 5; i++ {
				if r := attempt(t, e, tn, "/v1/auth/login", email, "wrong"); r.Status != 401 {
					t.Fatalf("attempt %d: %d %s", i, r.Status, r.Raw)
				}
			}
			// Both paths and any letter case share the counter.
			for _, path := range []string{"/v1/auth/login", "/v1/auth/email/login"} {
				r := attempt(t, e, tn, path, email, u.Password)
				retry, _ := r.Body["retry_after"].(float64)
				if r.Status != 429 || r.Body["error"] != "LOGIN_RATE_LIMIT" || retry <= 0 || retry > 900 {
					t.Fatalf("%s: %d %s", path, r.Status, r.Raw)
				}
			}
			mustExec(t, e, `UPDATE auth_login_throttle SET window_started_at=NOW()-INTERVAL '16 minutes' WHERE project_id=$1`, tn.ProjectID)
			want := 401
			if known {
				want = 200
			}
			if r := attempt(t, e, tn, "/v1/auth/login", email, u.Password); r.Status != want {
				t.Fatalf("after window: %d %s", r.Status, r.Raw)
			}
		})
	}
}

func TestLoginThrottleSharedAtomicAndPerAddressPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	// Two repository instances stand for two API instances.
	a := extRepo.NewSessionRepository(e.db).(extRepo.LoginThrottle)
	b := extRepo.NewSessionRepository(e.db).(extRepo.LoginThrottle)
	limits := extRepo.LoginLimits{Pair: 3, IP: 100, Identity: 6, Window: time.Minute}
	ctx := context.Background()
	allowed := func(r extRepo.LoginThrottle, email, ip string, l extRepo.LoginLimits) bool {
		wait, err := r.ReserveLoginAttempt(ctx, tn.ProjectID, email, ip, l)
		if err != nil {
			t.Error(err)
		}
		return wait == 0
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := a
			if i%2 == 0 {
				r = b
			}
			if allowed(r, "v@example.test", "192.0.2.1", limits) {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if count != 3 {
		t.Fatalf("concurrent guesses allowed: %d", count)
	}
	// Refused attempts did not consume the identity budget.
	for i := 0; i < 3; i++ {
		if !allowed(a, "V@example.test", "192.0.2.2", limits) {
			t.Fatal("second address refused early")
		}
	}
	if allowed(a, "v@example.test", "192.0.2.3", limits) {
		t.Fatal("identity-wide limit not applied")
	}
	// The owner's last sign-in address is not locked out by strangers.
	owner := limits
	owner.KnownIP = "192.0.2.9"
	if !allowed(a, "v@example.test", "192.0.2.9", owner) {
		t.Fatal("known address locked out")
	}
	perIP := extRepo.LoginLimits{Pair: 9, IP: 2, Identity: 9, Window: time.Minute}
	if !allowed(a, "1@example.test", "198.51.100.1", perIP) || !allowed(a, "2@example.test", "198.51.100.1", perIP) || allowed(a, "3@example.test", "198.51.100.1", perIP) {
		t.Fatal("per-address limit wrong")
	}
	if err := a.ClearLoginFailures(ctx, tn.ProjectID, "v@example.test"); err != nil {
		t.Fatal(err)
	}
	if !allowed(a, "v@example.test", "192.0.2.1", limits) {
		t.Fatal("clear did not lift the limit")
	}
}

func TestPasswordlessReauthIsBoundToSessionPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	oldSession := login(t, e, tn, u)
	mustExec(t, e, `UPDATE auth_sessions SET authenticated_at=NOW()-INTERVAL '1 hour' WHERE user_id=$1`, u.ID)
	freshSession := login(t, e, tn, u) // also updates the account's last_login_at
	mustExec(t, e, `UPDATE auth_users SET password_hash='' WHERE id=$1`, u.ID) // as Create stores passwordless users
	change := func(access string) resp {
		return call(t, e, http.MethodPost, "/v1/auth/email/change", map[string]string{"new_email": "new-" + u.Email},
			map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + access})
	}
	if r := change(oldSession.Access); r.Status != 403 || r.Body["error"] != "REAUTHENTICATION_REQUIRED" {
		t.Fatalf("stale session: %d %s", r.Status, r.Raw)
	}
	// Refreshing is not authenticating.
	rotated := refresh(t, e, tn, oldSession.Refresh)
	if rotated.Status != 200 {
		t.Fatalf("refresh: %d %s", rotated.Status, rotated.Raw)
	}
	if r := change(tokensFrom(t, rotated).Access); r.Status != 403 {
		t.Fatalf("refreshed stale session: %d %s", r.Status, r.Raw)
	}
	// The fresh session passes reauthentication (delivery then fails: none configured).
	again := refresh(t, e, tn, freshSession.Refresh)
	if again.Status != 200 { t.Fatalf("fresh session refresh: %d %s", again.Status, again.Raw) }
	if r := change(tokensFrom(t, again).Access); r.Status == 403 || r.Status == 401 {
		t.Fatalf("recent session refused: %d %s", r.Status, r.Raw)
	}
}

func TestAccountMailResponsesDoNotRevealAccountsPostgres(t *testing.T) {
	e := getEnv(t)
	for _, path := range []string{"/v1/auth/email/send-verification", "/v1/auth/email/forgot-password"} {
		tn := newTenant(t, e)
		u := newUser(t, e, tn)
		var first, second []string
		for _, email := range []string{u.Email, "nobody@example.test"} {
			one := call(t, e, http.MethodPost, path, map[string]string{"email": email}, apiKeyOnly(tn))
			two := call(t, e, http.MethodPost, path, map[string]string{"email": email}, apiKeyOnly(tn))
			if one.Status != 200 || two.Status != 429 {
				t.Fatalf("%s: %d %s / %d %s", path, one.Status, one.Raw, two.Status, two.Raw)
			}
			first = append(first, one.Raw)
			second = append(second, fmt.Sprint(two.Body["error"]))
		}
		if first[0] != first[1] || second[0] != second[1] {
			t.Fatalf("%s differs: %v %v", path, first, second)
		}
	}
}

func seedOTP(t *testing.T, e *env, tn *tenant, target, channel, purpose string, expires time.Duration, attempts int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, e, `INSERT INTO auth_otps (id,project_id,target,channel,code_hash,purpose,expires_at,attempts)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, id, tn.ProjectID, target, channel, string(hash), purpose, time.Now().UTC().Add(expires), attempts)
	return id
}

func TestDeadPhoneCodeDoesNotRevealAccountStatePostgres(t *testing.T) {
	e := getEnv(t)
	for name, c := range map[string]struct {
		ttl      time.Duration
		attempts int
	}{"expired": {-time.Minute, 0}, "capped": {time.Minute, 100}} {
		tn := newTenant(t, e)
		const known, unknown = "+252615333333", "+252615444444"
		mustExec(t, e, `INSERT INTO auth_users (public_id,project_id,phone,provider,full_name,phone_verified,disabled)
			VALUES ($1,$2,$3,'phone','Off',TRUE,TRUE)`, "usr_"+tn.ProjectID.String()[:12], tn.ProjectID, known)
		var answers []string
		for _, phone := range []string{known, unknown} {
			seedOTP(t, e, tn, phone, "sms", "phone_login", c.ttl, c.attempts)
			r := call(t, e, http.MethodPost, "/v1/auth/phone/login", map[string]string{"phone": phone, "code": "123456"}, apiKeyOnly(tn))
			answers = append(answers, fmt.Sprint(r.Status, r.Raw))
		}
		if answers[0] != answers[1] {
			t.Fatalf("%s: %v", name, answers)
		}
	}
}

func TestPasswordResetRevokesSessionsAndKeepsCodeOnFailurePostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	session := login(t, e, tn, u)
	id := seedOTP(t, e, tn, u.Email, "email", "reset_password", time.Minute, 0)
	reset := func(password string) resp {
		return call(t, e, http.MethodPost, "/v1/auth/email/reset-password",
			map[string]string{"email": u.Email, "code": "123456", "new_password": password}, apiKeyOnly(tn))
	}
	// bcrypt refuses more than 72 bytes: the code must survive.
	long := fmt.Sprintf("%080d", 1)
	if r := reset(long); r.Status < 400 {
		t.Fatalf("oversized password accepted: %d", r.Status)
	}
	var used bool
	if err := e.db.QueryRow(`SELECT used_at IS NOT NULL FROM auth_otps WHERE id=$1`, id).Scan(&used); err != nil || used {
		t.Fatalf("code spent by failed reset: %v %v", used, err)
	}
	if r := reset("N3w-Password!"); r.Status != 200 {
		t.Fatalf("reset: %d %s", r.Status, r.Raw)
	}
	if r := me(t, e, tn, session.Access); r.Status != 401 {
		t.Fatalf("session survived reset: %d", r.Status)
	}
	if r := reset("N3w-Password!"); r.Status < 400 {
		t.Fatal("code reused")
	}

	// Admin reset revokes sessions too.
	u2 := newUser(t, e, tn)
	s2 := login(t, e, tn, u2)
	r := call(t, e, http.MethodPost, "/api/v1/projects/"+tn.ProjectID.String()+"/auth/users/"+u2.ID.String()+"/reset-password",
		map[string]string{"new_password": "Adm1n-Reset!pw", "password": "Adm1n-Reset!pw"}, map[string]string{"Authorization": "Bearer " + tn.AdminJWT})
	if r.Status != 200 {
		t.Fatalf("admin reset: %d %s", r.Status, r.Raw)
	}
	if r := me(t, e, tn, s2.Access); r.Status != 401 {
		t.Fatalf("session survived admin reset: %d", r.Status)
	}
}
