package control

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/management"
	pkgauth "superso.io/core/pkg/auth"
)

func TestNativeDeploymentHTTPFailClosedAndPristineCancellation(t *testing.T) {
	s, p, fid, a, b := activationFixture(t)
	// Explicit simulated readiness metadata, no physical worker or function ran.
	if _, e := s.DB.Exec(`UPDATE functions_deployments SET state='preparing' WHERE id=$1`, a); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,deployment_id,state,available_at,deadline_at) VALUES($1,'development','readiness',$2,$3,'queued',clock_timestamp(),clock_timestamp()+interval '7 seconds')`, p.ProjectID, fid, a); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_deployments SET state='active',activation_generation=1 WHERE id=$1`, b); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2,generation=1 WHERE id=$1`, fid, b); e != nil {
		t.Fatal(e)
	}
	var version, config uuid.UUID
	if e := s.DB.QueryRow(`SELECT version_id,configuration_id FROM functions_deployments WHERE id=$1`, a).Scan(&version, &config); e != nil {
		t.Fatal(e)
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("deployment-synthetic-key-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/deployments"
	prepare := `{"version_id":"` + version.String() + `","configuration_id":"` + config.String() + `"}`
	rollback := `{"target_deployment_id":"` + b.String() + `","expected_generation":1}`
	for _, tt := range []struct {
		name, path, body, origin, encoding string
		key, auth                          bool
		want                               int
	}{
		{"prepare-unqualified", base, prepare, "", "", true, true, 503},
		{"rollback-unqualified", base + "/rollback", rollback, "", "", true, true, 503},
		{"rollback-stale", base + "/rollback", strings.Replace(rollback, `:1}`, `:0}`, 1), "", "", true, true, 409},
		{"prepare-missing-field", base, `{"version_id":"` + version.String() + `"}`, "", "", true, true, 400},
		{"prepare-duplicate", base, strings.Replace(prepare, `"configuration_id":`, `"version_id":"`+version.String()+`","configuration_id":`, 1), "", "", true, true, 400},
		{"rollback-missing-explicit-zero", base + "/rollback", `{"target_deployment_id":"` + b.String() + `"}`, "", "", true, true, 400},
		{"cancel-null", base + "/" + a.String() + "/cancel", `{"reason":null}`, "", "", true, true, 400},
		{"cancel-case-alias", base + "/" + a.String() + "/cancel", `{"Reason":"stop"}`, "", "", true, true, 400},
		{"cancel-long-unicode", base + "/" + a.String() + "/cancel", `{"reason":"` + strings.Repeat("界", 201) + `"}`, "", "", true, true, 400},
		{"query", base + "?force=true", prepare, "", "", true, true, 400},
		{"origin", base, prepare, "https://foreign.invalid", "", true, true, 403},
		{"missing-idempotency", base, prepare, "", "", false, true, 400},
		{"missing-owner", base, prepare, "", "", true, false, 401},
		{"encoded", base, prepare, "", "gzip", true, true, 415},
		{"foreign-project", strings.Replace(base, p.ProjectID.String(), uuid.NewString(), 1), prepare, "", "", true, true, 404},
		{"cancel-active", base + "/" + b.String() + "/cancel", `{"reason":"stop"}`, "", "", true, true, 409},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", tt.path, strings.NewReader(tt.body))
			r.Header.Set("Content-Type", "application/json")
			if tt.auth {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			if tt.key {
				r.Header.Set("Idempotency-Key", uuid.NewString())
			}
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			if tt.encoding != "" {
				r.Header.Set("Content-Encoding", tt.encoding)
			}
			resp, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.want || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%d want%d %s", resp.StatusCode, tt.want, body)
			}
		})
	}
	key := uuid.NewString()
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest("POST", base+"/"+a.String()+"/cancel", strings.NewReader(`{"reason":"pristine cancellation"}`))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var out struct {
			Data struct {
				ID              uuid.UUID `json:"id"`
				State           string    `json:"state"`
				CancelRequested bool      `json:"cancel_requested"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &out) != nil || resp.StatusCode != 202 || out.Data.ID != a || out.Data.State != "canceled" || !out.Data.CancelRequested {
			t.Fatalf("real cancellation/replay: %d %s", resp.StatusCode, body)
		}
	}
	var preserved bool
	if e = s.DB.QueryRow(`SELECT active_deployment_id=$2 AND generation=1 AND enabled FROM functions_functions WHERE id=$1`, fid, b).Scan(&preserved); e != nil || !preserved {
		t.Fatal("failed preparation/rollback/cancel affected active deployment", e)
	}
	var physical int
	if e = s.DB.QueryRow(`SELECT count(*) FROM functions_job_leases`).Scan(&physical); e != nil || physical != 0 {
		t.Fatal("HTTP tests invented physical execution", e)
	}
}
