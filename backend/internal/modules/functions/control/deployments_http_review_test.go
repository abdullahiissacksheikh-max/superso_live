package control

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/management"
	pkgauth "superso.io/core/pkg/auth"
)

type reviewDeploymentValidator func(context.Context, *sql.Tx, deployments.Candidate) (deployments.Signed, error)

func (v reviewDeploymentValidator) Validate(c context.Context, t *sql.Tx, a deployments.Candidate) (deployments.Signed, error) {
	return v(c, t, a)
}
func reviewDeploymentApp(t *testing.T, s *Store, p Principal) (*fiber.App, string) {
	t.Helper()
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	t.Cleanup(func() { middleware.ConfigureAccountLookup(nil) })
	secret := strings.Repeat("deployment-review-synthetic-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "fixture@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	return app, token
}
func reviewDeploymentPOST(t *testing.T, app *fiber.App, token, path, body, key string, want int) []byte {
	t.Helper()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Idempotency-Key", key)
	response, e := app.Test(r)
	if e != nil {
		t.Fatal(e)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode != want || response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("HTTP%d wanted%d %s", response.StatusCode, want, raw)
	}
	if want == 429 && response.Header.Get("Retry-After") != "60" {
		t.Fatal("missing capacity backoff")
	}
	return raw
}
func TestReviewDeploymentHTTPQualifiedMetadataRoundTripAndCapacity(t *testing.T) {
	s, p, fid, _, active := activationFixture(t, true)
	if _, e := s.DB.Exec(`UPDATE functions_configurations SET limits='{"memory_mib":384,"cpu_millis":700,"deadline_seconds":30,"tmp_mib":9}' WHERE function_id=$1`, fid); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_deployments SET state='active',activation_generation=1 WHERE id=$1`, active); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_functions SET active_deployment_id=$2,generation=1,state='enabled',enabled=true WHERE id=$1`, fid, active); e != nil {
		t.Fatal(e)
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	policy, _ := deployments.AdmissionPolicySHA256(2, 4)
	plane := &deployments.Store{DB: s.DB, ProfileKeys: map[string]ed25519.PublicKey{"review": pub}, AdmissionPolicySHA256: policy}
	plane.Validator = reviewDeploymentValidator(func(ctx context.Context, tx *sql.Tx, c deployments.Candidate) (deployments.Signed, error) {
		var now time.Time
		if e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return deployments.Signed{}, e
		}
		profile := deployments.Profile{Schema: deployments.ProfilePurpose, Candidate: c, AdmissionPolicySHA256: policy, MaxProjectPending: 2, MaxGlobalPending: 4, Protocol: "superso.functions/1", SyntheticOnly: true, Network: "none", EvidenceSHA256: strings.Repeat("7", 64), IssuedAt: now, ExpiresAt: now.Add(time.Minute)}
		b, _ := json.Marshal(profile)
		return deployments.Signed{KeyID: "review", Payload: b, Signature: ed25519.Sign(key, append([]byte(deployments.ProfilePurpose+"\x00"), b...))}, nil
	})
	s.DeploymentPlane = plane
	app, token := reviewDeploymentApp(t, s, p)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/deployments"
	var version, config uuid.UUID
	if e = s.DB.QueryRow(`SELECT version_id,configuration_id FROM functions_deployments WHERE id=$1`, active).Scan(&version, &config); e != nil {
		t.Fatal(e)
	}
	body := `{"version_id":"` + version.String() + `","configuration_id":"` + config.String() + `"}`
	idem := uuid.NewString()
	raw := reviewDeploymentPOST(t, app, token, base, body, idem, 202)
	var prepared struct {
		Data deployments.Deployment `json:"data"`
	}
	if json.Unmarshal(raw, &prepared) != nil || prepared.Data.ID == uuid.Nil || prepared.Data.State != "preparing" {
		t.Fatal("missing actual prepared projection")
	}
	again := reviewDeploymentPOST(t, app, token, base, body, idem, 202)
	if string(raw) != string(again) {
		t.Fatal("metadata replay projection changed")
	}
	reviewDeploymentPOST(t, app, token, base+"/rollback", `{"target_deployment_id":"`+active.String()+`","expected_generation":1}`, uuid.NewString(), 202)
	reviewDeploymentPOST(t, app, token, base, body, uuid.NewString(), 429)
	cancelPath := base + "/" + prepared.Data.ID.String() + "/cancel"
	cancelKey := uuid.NewString()
	reviewDeploymentPOST(t, app, token, cancelPath, `{"reason":"review pristine cancellation"}`, cancelKey, 202)
	reviewDeploymentPOST(t, app, token, cancelPath, `{"reason":"review pristine cancellation"}`, cancelKey, 202)
	var okay bool
	if e = s.DB.QueryRow(`SELECT active_deployment_id=$2 AND generation=1 AND (SELECT count(*) FROM functions_jobs WHERE kind='readiness')=2 AND (SELECT count(*) FROM functions_audit WHERE action='M24')=1 AND (SELECT count(*) FROM functions_job_leases)=0 FROM functions_functions WHERE id=$1`, fid, active).Scan(&okay); e != nil || !okay {
		t.Fatal("route metadata/oldactive/physical boundary", e)
	}
}
func TestReviewDeploymentDifferentDBInjectionFailsClosed(t *testing.T) {
	s, p, fid, d, _ := activationFixture(t)
	foreign, _, _, _, _ := activationFixture(t)
	s.DeploymentPlane = &deployments.Store{DB: foreign.DB}
	if _, e := s.DB.Exec(`UPDATE functions_deployments SET state='preparing' WHERE id=$1`, d); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,deployment_id,state,available_at,deadline_at) VALUES($1,'development','readiness',$2,$3,'queued',clock_timestamp(),clock_timestamp()+interval '30 seconds')`, p.ProjectID, fid, d); e != nil {
		t.Fatal(e)
	}
	app, token := reviewDeploymentApp(t, s, p)
	path := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/deployments/" + d.String() + "/cancel"
	reviewDeploymentPOST(t, app, token, path, `{"reason":"cross pool denied"}`, uuid.NewString(), 503)
	var untouched bool
	if e := s.DB.QueryRow(`SELECT state='preparing' AND cancel_requested_at IS NULL FROM functions_deployments WHERE id=$1`, d).Scan(&untouched); e != nil || !untouched {
		t.Fatal("mismatched DB used default liveplane", e)
	}
	var n int
	foreign.DB.QueryRow(`SELECT count(*) FROM functions_audit WHERE action='M29'`).Scan(&n)
	if n != 0 {
		t.Fatal("foreign pool mutated")
	}
}
func TestReviewTypedNilDeploymentHandlerDoesNotPanic(t *testing.T) {
	s, _, _, _, _ := activationFixture(t)
	var native *Store
	defer func() {
		if p := recover(); p != nil {
			t.Errorf("typednil native deployment dependency panicked: %v", p)
		}
	}()
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{native}, ManagementHandler{&management.Store{DB: s.DB}}, strings.Repeat("fixture-key-", 4))
}
