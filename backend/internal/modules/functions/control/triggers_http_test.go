package control

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/triggers"
	pkgauth "superso.io/core/pkg/auth"
)

func TestNativeTriggerHTTPMetadataLifecycleAndUnavailableActivation(t *testing.T) {
	s, p, fid := retentionFixture(t)
	signer, e := fncursor.New(bytes.Repeat([]byte{9}, 32))
	if e != nil {
		t.Fatal(e)
	}
	s.Cursors = signer
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("trigger-synthetic-key-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB, Cursors: signer}}, secret)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/triggers"
	call := func(method, path, body, key string, want int) json.RawMessage {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s %d want%d %s", method, path, resp.StatusCode, want, b)
		}
		var env struct {
			Data json.RawMessage `json:"data"`
		}
		if e = json.Unmarshal(b, &env); e != nil {
			t.Fatal(e)
		}
		return env.Data
	}
	body := `{"name":"nightly","type":"schedule","enabled":false,"input_template":null}`
	key := uuid.NewString()
	raw := call("POST", base, body, key, 201)
	var trig triggers.Trigger
	if e = json.Unmarshal(raw, &trig); e != nil || trig.ID == uuid.Nil || trig.Enabled || trig.Revision != 1 {
		t.Fatal("persisted trigger", string(raw), e)
	}
	if replay := call("POST", base, body, key, 201); !bytes.Equal(raw, replay) {
		t.Fatal("create replay changed")
	}
	path := base + "/" + trig.ID.String()
	call("GET", path, "", "", 200)
	call("GET", base+"?status=disabled&limit=1", "", "", 200)
	call("PUT", path+"/schedule", `{"cron":"0 12 * * *","timezone":"UTC","overlap":"skip","misfire":"coalesce_latest","expected_revision":0}`, uuid.NewString(), 200)
	call("GET", path+"/schedule", "", "", 200)
	call("PATCH", path, `{"enabled":true,"expected_revision":1}`, uuid.NewString(), 503)
	call("PATCH", path, `{"resource_filter":"fixture-filter","expected_revision":1}`, uuid.NewString(), 200)
	call("PATCH", path, `{"enabled":false,"expected_revision":1}`, uuid.NewString(), 409)
	call("GET", path+"/deliveries", "", "", 200)
	call("DELETE", path+"/schedule", "", uuid.NewString(), 200)
	call("GET", path+"/schedule", "", "", 404)
	deleteKey := uuid.NewString()
	call("DELETE", path, "", deleteKey, 200)
	call("DELETE", path, "", deleteKey, 200)
	call("GET", path, "", "", 404)
	call("GET", path+"/deliveries", "", "", 200)
	foreign := strings.Replace(base, p.ProjectID.String(), uuid.NewString(), 1)
	call("GET", foreign, "", "", 404)
	call("POST", base, `{"name":"unqualified","type":"event","event_type":"database.created","enabled":true}`, uuid.NewString(), 503)
	var n int
	if e = s.DB.QueryRow(`SELECT count(*) FROM functions_triggers WHERE deleted_at IS NULL`).Scan(&n); e != nil || n != 0 {
		t.Fatal("failed enable mutated rows", n, e)
	}
}

func TestTriggerHTTPRejectsNoncanonicalRequestsBeforeStore(t *testing.T) {
	app := fiber.New()
	pid, fid, tid := uuid.New(), uuid.New(), uuid.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.New()); return c.Next() })
	// A disconnected store demonstrates boundary rejection, never fake success.
	registerTriggers(app, &triggers.Store{})
	base := "/projects/" + pid.String() + "/functions/" + fid.String() + "/triggers"
	for _, tt := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"missing-enabled", "POST", base, `{"name":"x","type":"schedule"}`, 400},
		{"null-enabled", "POST", base, `{"name":"x","type":"schedule","enabled":null}`, 400},
		{"case-alias", "POST", base, `{"Name":"x","type":"schedule","enabled":false}`, 400},
		{"duplicate", "POST", base, `{"name":"x","name":"y","type":"schedule","enabled":false}`, 400},
		{"unknown", "POST", base, `{"name":"x","type":"schedule","enabled":false,"revision":1}`, 400},
		{"valid-null-input", "POST", base, `{"name":"x","type":"schedule","enabled":false,"input_template":null}`, 503},
		{"missing-CAS", "PATCH", base + "/" + tid.String(), `{"enabled":false}`, 400},
		{"schedule-missing-CAS", "PUT", base + "/" + tid.String() + "/schedule", `{"cron":"* * * * *","timezone":"UTC","overlap":"skip","misfire":"coalesce_latest"}`, 400},
		{"delete-body", "DELETE", base + "/" + tid.String(), `{}`, 400},
		{"delete-query", "DELETE", base + "/" + tid.String() + "?expected_revision=1", "", 400},
		{"get-body", "GET", base + "/" + tid.String(), `{}`, 400},
		{"get-query", "GET", base + "/" + tid.String() + "?x=1", "", 400},
		{"list-unknown-query", "GET", base + "?x=1", "", 400},
		{"list-duplicate-query", "GET", base + "?limit=1&limit=2", "", 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Idempotency-Key", uuid.NewString())
			resp, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.want {
				b, _ := io.ReadAll(resp.Body)
				t.Fatalf("%d want%d %s", resp.StatusCode, tt.want, b)
			}
		})
	}
}
