package tests

import (
	"net/http"
	"testing"
)

// Exercises the real user INSERT and its RETURNING projection.
func TestPublicRegistrationPersistsUserPostgres(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	headers := map[string]string{"X-API-Key": tn.Key}
	email := "register-" + tn.ProjectID.String()[:8] + "@example.test"
	r := call(t, e, http.MethodPost, "/v1/auth/register", map[string]string{"email": email, "password": "Reg1ster!passw0rd", "full_name": "Registered User"}, headers)
	if r.Status != http.StatusOK && r.Status != http.StatusCreated {
		t.Fatalf("register: %d %s", r.Status, r.Raw)
	}
	var publicID string
	if err := e.db.QueryRow(`SELECT public_id FROM auth_users WHERE project_id=$1 AND email=$2`, tn.ProjectID, email).Scan(&publicID); err != nil || publicID == "" {
		t.Fatalf("persisted user: %q %v", publicID, err)
	}
}
