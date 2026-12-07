package tests

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
)

// PLAT-03 end-to-end tests: owner account status, owner profile edit and
// backend provider enforcement through the real dashboard and SDK routes.

func ownerUsers(t *testing.T, e *env, jwtTok string, projectID uuid.UUID, method, suffix string, body interface{}) resp {
	t.Helper()
	return call(t, e, method, "/api/v1/projects/"+projectID.String()+"/auth/users"+suffix, body,
		map[string]string{"Authorization": "Bearer " + jwtTok})
}

func insertUser(t *testing.T, e *env, tn *tenant, provider string, email, phone *string, verified, phoneVerified, disabled bool) uuid.UUID {
	t.Helper()
	id := uuid.New()
	mustExec(t, e, `INSERT INTO auth_users (id, public_id, project_id, email, phone, full_name, verified, phone_verified, disabled, provider)
		VALUES ($1,$2,$3,$4,$5,'',$6,$7,$8,$9)`, id, authModel.GeneratePublicID(), tn.ProjectID, email, phone, verified, phoneVerified, disabled, provider)
	return id
}

func strp(s string) *string { return &s }

// digits4 returns four digits unique enough for per-test phone numbers.
func digits4() string { return fmt.Sprintf("%04d", time.Now().UnixNano()%10000) }

func TestPLAT03AccountStatusFollowsSignInIdentity(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	sfx := uuid.NewString()[:8]
	d4 := digits4()
	phoneOK := insertUser(t, e, tn, "phone", nil, strp("+25261"+d4+"001"), false, true, false)
	phoneNo := insertUser(t, e, tn, "phone", nil, strp("+25261"+d4+"002"), false, false, false)
	emailNo := insertUser(t, e, tn, "email", strp("u-"+sfx+"@example.test"), strp("+25261"+d4+"003"), false, true, false)
	disabled := insertUser(t, e, tn, "phone", nil, strp("+25261"+d4+"004"), false, true, true)
	oauthNoEmail := insertUser(t, e, tn, "facebook", nil, nil, false, false, false)
	mustExec(t, e, `UPDATE auth_users SET provider_uid=$1 WHERE id=$2`, "fb-"+sfx, oauthNoEmail)
	// Owner-created phone account ticked "verified": the flag applies to the phone.
	created := ownerUsers(t, e, tn.AdminJWT, tn.ProjectID, http.MethodPost, "/", map[string]interface{}{"full_name": "Owner Created", "provider": "phone", "phone": "+25261" + d4 + "005", "verified": true, "active": true})
	if created.Status != 201 && created.Status != 200 {
		t.Fatalf("create phone user: %d %s", created.Status, created.Raw)
	}
	ownerPhone := uuid.MustParse(created.data()["id"].(string))
	for id, want := range map[uuid.UUID]string{phoneOK: "active", phoneNo: "unverified", emailNo: "unverified", disabled: "disabled", oauthNoEmail: "active", ownerPhone: "active"} {
		r := ownerUsers(t, e, tn.AdminJWT, tn.ProjectID, http.MethodGet, "/"+id.String(), nil)
		if r.Status != 200 || r.data()["account_status"] != want {
			t.Fatalf("user %s: status %d account_status %v want %s (%s)", id, r.Status, r.data()["account_status"], want, r.Raw)
		}
	}
	ids := func(status string) map[string]bool {
		r := ownerUsers(t, e, tn.AdminJWT, tn.ProjectID, http.MethodGet, "/?status="+status+"&limit=100", nil)
		if r.Status != 200 {
			t.Fatalf("list %s: %d %s", status, r.Status, r.Raw)
		}
		out := map[string]bool{}
		users, _ := r.data()["users"].([]interface{})
		for _, u := range users {
			out[u.(map[string]interface{})["id"].(string)] = true
		}
		return out
	}
	active, unverified := ids("active"), ids("unverified")
	if !active[phoneOK.String()] || active[phoneNo.String()] || active[emailNo.String()] || active[disabled.String()] {
		t.Fatalf("active filter wrong: %v", active)
	}
	if !unverified[phoneNo.String()] || !unverified[emailNo.String()] || unverified[phoneOK.String()] || unverified[disabled.String()] {
		t.Fatalf("unverified filter wrong: %v", unverified)
	}
}

func TestPLAT03OwnerProfileEdit(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	other := newTenant(t, e)
	sfx := uuid.NewString()[:8]
	d4 := digits4()
	phoneUser := insertUser(t, e, tn, "phone", nil, strp("+25261"+d4+"101"), false, true, false)
	emailUser := insertUser(t, e, tn, "email", strp("taken-"+sfx+"@example.test"), nil, true, false, false)
	patch := func(jwtTok string, project, id uuid.UUID, body interface{}) resp {
		return ownerUsers(t, e, jwtTok, project, http.MethodPatch, "/"+id.String()+"/profile", body)
	}

	// Profile fields are saved; a new email is stored unverified; the
	// verified phone of a phone account stays verified and the account active.
	r := patch(tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{
		"full_name": "Amina Test", "username": "amina_" + sfx, "country": "SO", "timezone": "Africa/Mogadishu", "email": "Amina-" + sfx + "@Example.test",
	})
	d := r.data()
	if r.Status != 200 || d["full_name"] != "Amina Test" || d["username"] != "amina_"+sfx || d["country"] != "SO" || d["timezone"] != "Africa/Mogadishu" ||
		d["email"] != "amina-"+sfx+"@example.test" || d["verified"] != false || d["phone_verified"] != true || d["account_status"] != "active" {
		t.Fatalf("edit: %d %s", r.Status, r.Raw)
	}
	// Changing the phone clears phone verification (the account becomes unverified).
	r = patch(tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"phone": "+252 61 " + d4 + " 199"})
	if r.Status != 200 || r.data()["phone"] != "+25261"+d4+"199" || r.data()["phone_verified"] != false || r.data()["account_status"] != "unverified" {
		t.Fatalf("phone change: %d %s", r.Status, r.Raw)
	}
	// Re-entering the stored number in another format is not a change.
	r = patch(tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"phone": "+25261" + d4 + "199"})
	mustExec(t, e, `UPDATE auth_users SET phone_verified=TRUE WHERE id=$1`, phoneUser)
	if r = patch(tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"phone": "+252 61 " + d4 + " 199"}); r.Status != 200 || r.data()["phone_verified"] != true {
		t.Fatalf("formatting-only phone edit cleared verification: %d %s", r.Status, r.Raw)
	}
	// The user's Activity view still loads and shows the owner edit.
	if r = ownerUsers(t, e, tn.AdminJWT, tn.ProjectID, http.MethodGet, "/"+phoneUser.String()+"/activity", nil); r.Status != 200 || !strings.Contains(r.Raw, "profile_updated_by_owner") {
		t.Fatalf("activity after edit: %d %s", r.Status, r.Raw)
	}
	// An email account created without an email can still be edited.
	noEmail := insertUser(t, e, tn, "email", nil, nil, false, false, false)
	if r = patch(tn.AdminJWT, tn.ProjectID, noEmail, map[string]interface{}{"full_name": "No Email", "country": "Côte d'Ivoire"}); r.Status != 200 {
		t.Fatalf("edit of email account without email: %d %s", r.Status, r.Raw)
	}
	// The audit row lists field names only, never values.
	var detail string
	if err := e.db.QueryRow(`SELECT metadata::text FROM auth_activity WHERE user_id=$1 AND event_type='profile_updated_by_owner' ORDER BY created_at LIMIT 1`, phoneUser).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, `"email"`) || !strings.Contains(detail, tn.AdminID.String()) || strings.Contains(detail, "amina") || strings.Contains(detail, "Mogadishu") {
		t.Fatalf("audit detail %s", detail)
	}

	refused := []struct {
		name   string
		jwt    string
		proj   uuid.UUID
		id     uuid.UUID
		body   interface{}
		status int
	}{
		{"mass assignment of verification flag", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"phone_verified": true}, 400},
		{"mass assignment of identifiers", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"public_id": "usr_x", "provider_uid": "x"}, 400},
		{"duplicate email in project", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"email": "taken-" + sfx + "@example.test"}, 409},
		{"remove the sign-in identity of a phone account", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"phone": ""}, 422},
		{"remove the sign-in identity of an email account", tn.AdminJWT, tn.ProjectID, emailUser, map[string]interface{}{"email": ""}, 422},
		{"invalid timezone", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"timezone": "Mars/Base"}, 422},
		{"invalid phone", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"phone": "0612345678"}, 422},
		{"invalid username", tn.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"username": "has space"}, 422},
		{"another owner on this project", other.AdminJWT, tn.ProjectID, phoneUser, map[string]interface{}{"full_name": "x"}, 404},
		{"user of another project through own project", other.AdminJWT, other.ProjectID, phoneUser, map[string]interface{}{"full_name": "x"}, 404},
		{"no token", "", tn.ProjectID, phoneUser, map[string]interface{}{"full_name": "x"}, 401},
	}
	for _, c := range refused {
		if r := patch(c.jwt, c.proj, c.id, c.body); r.Status != c.status {
			t.Fatalf("%s: got %d want %d (%s)", c.name, r.Status, c.status, r.Raw)
		}
	}
	var name string
	if err := e.db.QueryRow(`SELECT full_name FROM auth_users WHERE id=$1`, phoneUser).Scan(&name); err != nil || name != "Amina Test" {
		t.Fatalf("refused edits changed the user: %q %v", name, err)
	}
}

// Every SDK route that registers, signs in or sends/verifies an OTP refuses a
// disabled provider before any side effect: no user, no OTP, no SMS.
func TestPLAT03DisabledProvidersRefuseSDKRoutes(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	for _, p := range []string{"email", "phone", "google", "facebook"} {
		mustExec(t, e, `INSERT INTO auth_provider_configs (project_id, provider, is_enabled) VALUES ($1,$2,FALSE)`, tn.ProjectID, p)
	}
	key := map[string]string{"X-API-Key": tn.Key}
	phone := "+252610000777"
	routes := []struct {
		path string
		body interface{}
	}{
		{"/v1/auth/register", map[string]string{"email": "new@example.test", "password": "Correct-Horse-9"}},
		{"/v1/auth/login", map[string]string{"email": "new@example.test", "password": "Correct-Horse-9"}},
		{"/v1/auth/email/register", map[string]string{"email": "new2@example.test", "password": "Correct-Horse-9"}},
		{"/v1/auth/email/login", map[string]string{"email": "new@example.test", "password": "Correct-Horse-9"}},
		{"/v1/auth/email/send-otp", map[string]string{"email": "new@example.test"}},
		{"/v1/auth/email/verify-otp", map[string]string{"email": "new@example.test", "code": "123456"}},
		{"/v1/auth/email/send-verification", map[string]string{"email": "new@example.test"}},
		{"/v1/auth/email/verify", map[string]string{"email": "new@example.test", "code": "123456"}},
		{"/v1/auth/phone/send-otp", map[string]string{"phone": phone, "purpose": "phone_login"}},
		{"/v1/auth/phone/verify-otp", map[string]string{"phone": phone, "code": "123456"}},
		{"/v1/auth/phone/login", map[string]string{"phone": phone, "code": "123456"}},
		{"/v1/auth/google/start", map[string]string{"redirect_uri": "http://127.0.0.1:5180/auth/callback", "code_challenge": strings.Repeat("a", 43)}},
		{"/v1/auth/google/complete", map[string]string{"code": "x", "code_verifier": strings.Repeat("b", 43)}},
		{"/v1/auth/facebook/start", map[string]string{"redirect_uri": "http://127.0.0.1:5180/auth/callback", "code_challenge": strings.Repeat("a", 43)}},
		{"/v1/auth/facebook/complete", map[string]string{"code": "x", "code_verifier": strings.Repeat("b", 43)}},
	}
	for _, rt := range routes {
		r := call(t, e, http.MethodPost, rt.path, rt.body, key)
		if r.Status != 403 || !strings.Contains(r.Raw, "AUTH_PROVIDER_DISABLED") {
			t.Fatalf("%s: got %d %s, want 403 AUTH_PROVIDER_DISABLED", rt.path, r.Status, r.Raw)
		}
	}
	var users, logs, events int
	_ = e.db.QueryRow(`SELECT count(*) FROM auth_users WHERE project_id=$1`, tn.ProjectID).Scan(&users)
	_ = e.db.QueryRow(`SELECT count(*) FROM message_logs WHERE project_id=$1`, tn.ProjectID).Scan(&logs)
	_ = e.db.QueryRow(`SELECT count(*) FROM auth_sms_dispatch_events WHERE project_id=$1`, tn.ProjectID).Scan(&events)
	if users != 0 || logs != 0 || events != 0 {
		t.Fatalf("side effects while disabled: users=%d message_logs=%d sms_dispatch=%d", users, logs, events)
	}
	// Recovery stays available by policy (never creates a session).
	if r := call(t, e, http.MethodPost, "/v1/auth/email/forgot-password", map[string]string{"email": "nobody@example.test"}, key); strings.Contains(r.Raw, "AUTH_PROVIDER_DISABLED") {
		t.Fatalf("recovery refused: %d %s", r.Status, r.Raw)
	}
	// Re-enabling a provider lifts the refusal on the next request.
	mustExec(t, e, `UPDATE auth_provider_configs SET is_enabled=TRUE WHERE project_id=$1 AND provider='email'`, tn.ProjectID)
	if r := call(t, e, http.MethodPost, "/v1/auth/login", map[string]string{"email": "nobody@example.test", "password": "Wrong-Horse-9"}, key); strings.Contains(r.Raw, "AUTH_PROVIDER_DISABLED") {
		t.Fatalf("enabled provider still refused: %d %s", r.Status, r.Raw)
	}
}
