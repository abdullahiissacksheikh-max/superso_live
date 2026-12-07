package tests

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Challenges are seeded locally so these tests exercise HTTP guards and real
// PostgreSQL confirmation semantics without invoking any delivery provider.
func contactChallenge(t *testing.T, e *env, tn *tenant, actor uuid.UUID, target, channel, purpose string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	hash, err := bcrypt.GenerateFromPassword([]byte("001234"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, e, `INSERT INTO auth_otps(id,project_id,user_id,target,channel,purpose,code_hash,expires_at,created_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,NOW()+INTERVAL '5 minutes',NOW())`,
		id, tn.ProjectID, actor, target, channel, purpose, string(hash))
	return id
}

func TestPasswordResetCommitsWithSessionRevocationPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	actor := newUser(t, e, tn)
	tokens := login(t, e, tn, actor)
	id := contactChallenge(t, e, tn, actor.ID, actor.Email, "email", "reset_password")
	request := func(code string) resp {
		return call(t, e, http.MethodPost, "/v1/auth/email/reset-password", map[string]string{"email": actor.Email, "code": code, "new_password": "Changed-Password-92"}, map[string]string{"X-API-Key": tn.Key})
	}
	if r := request("999999"); r.Status < 400 {
		t.Fatal("wrong reset code accepted")
	}
	weak := call(t, e, http.MethodPost, "/v1/auth/email/reset-password", map[string]string{"email": actor.Email, "code": "001234", "new_password": "a"}, map[string]string{"X-API-Key": tn.Key})
	if weak.Status != 422 {
		t.Fatalf("weak reset password accepted: %d %s", weak.Status, weak.Raw)
	}
	if r := me(t, e, tn, tokens.Access); r.Status != 200 {
		t.Fatal("wrong code revoked session")
	}
	if r := request("001234"); r.Status != 200 {
		t.Fatalf("reset failed: %d %s", r.Status, r.Raw)
	}
	var hash string
	var used bool
	if err := e.db.QueryRowContext(context.Background(), `SELECT password_hash FROM auth_users WHERE id=$1`, actor.ID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("Changed-Password-92")); err != nil {
		t.Fatal("new password not committed")
	}
	if err := e.db.QueryRowContext(context.Background(), `SELECT used_at IS NOT NULL FROM auth_otps WHERE id=$1`, id).Scan(&used); err != nil || !used {
		t.Fatalf("reset challenge not consumed: %v", err)
	}
	if r := me(t, e, tn, tokens.Access); r.Status == 200 {
		t.Fatal("reset kept old session")
	}
	if r := request("001234"); r.Status < 400 {
		t.Fatal("reset replay accepted")
	}
}

func TestVerifiedContactLinkingPostgres(t *testing.T) {
	e := getEnv(t)
	for _, channel := range []string{"email", "phone"} {
		t.Run(channel, func(t *testing.T) {
			tn := newTenant(t, e)
			actor, other := newUser(t, e, tn), newUser(t, e, tn)
			actorToken, otherToken := login(t, e, tn, actor), login(t, e, tn, other)
			target, destination, otpChannel, purpose := "+252611234567", "new_phone", "sms", "change_phone"
			if channel == "email" {
				target, destination, otpChannel, purpose = "linked@example.test", "new_email", "email", "change_email"
				// A phone-first identity adds its first email using its existing
				// authenticated session. No new identity or password is created.
				mustExec(t, e, `UPDATE auth_users SET email=NULL,password_hash=NULL,phone='+252611111111',phone_verified=TRUE,provider='phone',last_login_at=NOW() WHERE id=$1`, actor.ID)
			}
			challenge := contactChallenge(t, e, tn, actor.ID, target, otpChannel, purpose)
			headers := func(key, access string) map[string]string {
				return map[string]string{"X-API-Key": key, "Authorization": "Bearer " + access}
			}
			confirm := func(key, access, code string) resp {
				return call(t, e, http.MethodPost, "/v1/auth/"+channel+"/confirm-change",
					map[string]string{destination: target, "code": code}, headers(key, access))
			}
			assertPending := func() {
				t.Helper()
				var used bool
				if err := e.db.QueryRowContext(context.Background(), `SELECT used_at IS NOT NULL FROM auth_otps WHERE id=$1`, challenge).Scan(&used); err != nil || used {
					t.Fatalf("another actor consumed challenge: used=%v err=%v", used, err)
				}
			}
			if r := confirm(tn.Key, otherToken.Access, "001234"); r.Status < 400 {
				t.Fatalf("cross-user confirmation accepted: %d", r.Status)
			}
			assertPending()
			otherTenant := newTenant(t, e)
			if r := confirm(otherTenant.Key, actorToken.Access, "001234"); r.Status != 401 {
				t.Fatalf("cross-project JWT accepted: %d", r.Status)
			}
			assertPending()
			if r := confirm(tn.Key, actorToken.Access, "999999"); r.Status < 400 {
				t.Fatalf("incorrect code accepted: %d", r.Status)
			}
			assertPending()
			if r := confirm(tn.Key, actorToken.Access, "001234"); r.Status != 200 {
				t.Fatalf("valid contact confirmation: %d %s", r.Status, r.Raw)
			}
			if r := confirm(tn.Key, actorToken.Access, "001234"); r.Status < 400 {
				t.Fatalf("challenge replay accepted: %d", r.Status)
			}
			var id uuid.UUID
			var email, phone, password string
			var verified, phoneVerified bool
			err := e.db.QueryRowContext(context.Background(), `SELECT id,COALESCE(email,''),COALESCE(phone,''),COALESCE(password_hash,''),verified,phone_verified FROM auth_users WHERE id=$1 AND project_id=$2`, actor.ID, tn.ProjectID).Scan(&id, &email, &phone, &password, &verified, &phoneVerified)
			if err != nil || id != actor.ID {
				t.Fatalf("stable identity lost: %v", err)
			}
			if channel == "email" && (email != target || phone != "+252611111111" || !verified || !phoneVerified || password != "") {
				t.Fatalf("phone-first contact flags or password changed")
			}
			if channel == "phone" && (phone != target || email != actor.Email || !verified || !phoneVerified || password == "") {
				t.Fatalf("email-first contact flags or password changed")
			}
			if r := me(t, e, tn, actorToken.Access); r.Status != 200 || r.data()["id"] != actor.ID.String() {
				t.Fatalf("existing session no longer resolves stable identity: %d", r.Status)
			}
		})
	}
}

func TestContactLinkConflictAndReauthenticationPostgres(t *testing.T) {
	e := getEnv(t)
	for _, channel := range []string{"email", "phone"} {
		t.Run(channel, func(t *testing.T) {
			tn := newTenant(t, e)
			actor, other := newUser(t, e, tn), newUser(t, e, tn)
			token := login(t, e, tn, actor)
			headers := map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + token.Access}
			target, destination, otpChannel, purpose := "+252612222222", "new_phone", "sms", "change_phone"
			if channel == "email" {
				target, destination, otpChannel, purpose = other.Email, "new_email", "email", "change_email"
			} else {
				mustExec(t, e, `UPDATE auth_users SET phone=$1,phone_verified=TRUE WHERE id=$2`, target, other.ID)
			}
			r := call(t, e, http.MethodPost, "/v1/auth/"+channel+"/change", map[string]string{destination: target, "password": "incorrect"}, headers)
			if r.Status != 401 {
				t.Fatalf("wrong-password reauthentication accepted: %d %s", r.Status, r.Raw)
			}
			var count int
			if err := e.db.QueryRowContext(context.Background(), `SELECT count(*) FROM auth_otps WHERE project_id=$1`, tn.ProjectID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("failed reauthentication created OTP: %d %v", count, err)
			}
			challenge := contactChallenge(t, e, tn, actor.ID, target, otpChannel, purpose)
			r = call(t, e, http.MethodPost, "/v1/auth/"+channel+"/confirm-change", map[string]string{destination: target, "code": "001234"}, headers)
			if r.Status != 409 {
				t.Fatalf("duplicate identity should be 409: %d %s (challenge %s)", r.Status, r.Raw, challenge)
			}
			var consumed bool
			if err := e.db.QueryRowContext(context.Background(), `SELECT used_at IS NOT NULL FROM auth_otps WHERE id=$1`, challenge).Scan(&consumed); err != nil || consumed {
				t.Fatalf("conflict consumed challenge outside contact transaction: used=%v err=%v", consumed, err)
			}
			var storedEmail, storedPhone string
			if err := e.db.QueryRowContext(context.Background(), `SELECT COALESCE(email,''),COALESCE(phone,'') FROM auth_users WHERE id=$1`, actor.ID).Scan(&storedEmail, &storedPhone); err != nil || storedEmail != actor.Email || storedPhone != "" {
				t.Fatalf("conflict changed original identity: %v", err)
			}
		})
	}
}
