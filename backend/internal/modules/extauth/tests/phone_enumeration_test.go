package tests

import (
	"net/http"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// With registration closed, a wrong code must produce the same answer for a
// number that has an account and one that does not.
func TestWrongPhoneCodeDoesNotRevealAccountPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	headers := map[string]string{"X-API-Key": tn.Key}
	mustExec(t, e, `INSERT INTO auth_provider_configs (project_id, provider, is_enabled, config)
		VALUES ($1,'phone',TRUE,'{"allow_registration":false,"allow_login":true}'::jsonb)`, tn.ProjectID)
	const known, unknown = "+252615111111", "+252615222222"
	mustExec(t, e, `INSERT INTO auth_users (public_id, project_id, phone, provider, full_name, phone_verified)
		VALUES ($1,$2,$3,'phone','Known',TRUE)`, "usr_"+tn.ProjectID.String()[:12], tn.ProjectID, known)
	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	var answers []string
	for _, phone := range []string{known, unknown} {
		mustExec(t, e, `INSERT INTO auth_otps (project_id,target,channel,code_hash,purpose,expires_at)
			VALUES ($1,$2,'sms',$3,'phone_login',$4)`, tn.ProjectID, phone, string(hash), time.Now().UTC().Add(time.Minute))
		r := call(t, e, http.MethodPost, "/v1/auth/phone/login", map[string]string{"phone": phone, "code": "000000"}, headers)
		answers = append(answers, http.StatusText(r.Status)+" "+r.errCode())
	}
	if answers[0] != answers[1] {
		t.Fatalf("responses differ: %q vs %q", answers[0], answers[1])
	}
}
