package control

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"io"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/middleware"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/triggers"
	pkgauth "superso.io/core/pkg/auth"
	"testing"
)

func TestReviewTriggerHTTPNativeIdentityAndNoClientQualification(t *testing.T) {
	s, p, fid := retentionFixture(t)
	s.Cursors, _ = fncursor.New(bytes.Repeat([]byte{13}, 32))
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var state middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&state.Email, &state.Role, &state.Status)
		return state, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	const secret = "triggers-review-synthetic-jwt-secret-only"
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	var foreign uuid.UUID
	if e = s.DB.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('trigger-review-foreign@example.invalid','fixture','Foreign','trigger-review-foreign') RETURNING id`).Scan(&foreign); e != nil {
		t.Fatal(e)
	}
	foreignToken, e := pkgauth.GenerateToken(foreign, "trigger-review-foreign@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB, Cursors: s.Cursors}}, secret)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/triggers"
	call := func(method, path, body, key, auth, origin string, want int) map[string]json.RawMessage {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		r.Header.Set("Content-Type", "application/json")
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s status%d want%d: %s", method, resp.StatusCode, want, raw)
		}
		var envelope struct {
			Data map[string]json.RawMessage `json:"data"`
		}
		_ = json.Unmarshal(raw, &envelope)
		return envelope.Data
	}
	body := `{"name":"review-event","type":"event","event_type":"database.document.updated","enabled":false,"input_template":null}`
	call("GET", base, "", "", "", "", 401)
	call("GET", base, "", "", foreignToken, "", 404)
	call("POST", base, body, uuid.NewString(), token, "https://foreign.invalid", 403)
	call("POST", base, body, "", token, "", 400)
	injected := strings.TrimSuffix(body, "}") + `,"qualified":true}`
	call("POST", base, injected, uuid.NewString(), token, "", 400)
	key := uuid.NewString()
	created := call("POST", base, body, key, token, "", 201)
	var tid uuid.UUID
	if json.Unmarshal(created["id"], &tid) != nil || tid == uuid.Nil || !bytes.Equal(created["input_template"], []byte("null")) {
		t.Fatal("JSONValue null lost", created)
	}
	var isSQLNull, disabled bool
	var jsonType string
	if e = s.DB.QueryRow(`SELECT input_template IS NULL,jsonb_typeof(input_template),NOT enabled FROM functions_triggers WHERE id=$1`, tid).Scan(&isSQLNull, &jsonType, &disabled); e != nil || isSQLNull || jsonType != "null" || !disabled {
		t.Fatal("null was collapsed or trigger enabled", isSQLNull, jsonType, disabled, e)
	}
	call("POST", base, strings.Replace(body, `"enabled":false`, `"enabled":true`, 1), key, token, "", 409)
	path := base + "/" + tid.String()
	call("PATCH", path, `{"expected_revision":1,"enabled":true}`, uuid.NewString(), token, "", 503)
	var enabled bool
	var revision int64
	if e = s.DB.QueryRow(`SELECT enabled,revision FROM functions_triggers WHERE id=$1`, tid).Scan(&enabled, &revision); e != nil || enabled || revision != 1 {
		t.Fatal("unavailable activation mutated metadata", enabled, revision, e)
	}
	call("GET", path+"?x=1", "", "", token, "", 400)
	call("GET", base+"?limit=1&limit=2", "", "", token, "", 400)
	call("GET", path+"/deliveries?status=pending", "", "", token, "", 200)
}
func TestReviewScheduleHTTPZeroCASReplayAndDeleteContract(t *testing.T) {
	s, p, fid := retentionFixture(t)
	s.Cursors, _ = fncursor.New(bytes.Repeat([]byte{14}, 32))
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", p.DeveloperID); return c.Next() })
	registerTriggers(app, &triggers.Store{DB: s.DB, Cursors: s.Cursors})
	base := "/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/triggers"
	call := func(method, path, body, key string, want int) json.RawMessage {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %d want%d: %s", method, resp.StatusCode, want, raw)
		}
		var env struct {
			Data json.RawMessage `json:"data"`
		}
		_ = json.Unmarshal(raw, &env)
		return env.Data
	}
	raw := call("POST", base, `{"name":"review-schedule","type":"schedule","enabled":false}`, uuid.NewString(), 201)
	var tgr triggers.Trigger
	if json.Unmarshal(raw, &tgr) != nil {
		t.Fatal("trigger")
	}
	path := base + "/" + tgr.ID.String() + "/schedule"
	schedule := `{"cron":"0 12 * * *","timezone":"UTC","overlap":"skip","misfire":"coalesce_latest","expected_revision":0}`
	key := uuid.NewString()
	created := call("PUT", path, schedule, key, 200)
	replayed := call("PUT", path, schedule, key, 200)
	if !bytes.Equal(created, replayed) {
		t.Fatal("zero-CAS replay changed outcome")
	}
	call("PUT", path, schedule, uuid.NewString(), 409)
	call("DELETE", path+"?expected_revision=1", "", uuid.NewString(), 400)
	call("DELETE", path, `{}`, uuid.NewString(), 400)
	var rows int
	s.DB.QueryRow(`SELECT count(*) FROM functions_schedules WHERE trigger_id=$1`, tgr.ID).Scan(&rows)
	if rows != 1 {
		t.Fatal("rejected deletes mutated schedule", rows)
	}
	ack := call("DELETE", path, "", uuid.NewString(), 200)
	if !bytes.Equal(ack, []byte(`{"accepted":true}`)) {
		t.Fatal("noncanonical Ack", string(ack))
	}
	call("GET", path, "", "", 404)
}
func TestReviewTriggerOptionalNullBoundary(t *testing.T) {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.New()); return c.Next() })
	registerTriggers(app, &triggers.Store{})
	base := "/projects/" + uuid.NewString() + "/functions/" + uuid.NewString() + "/triggers"
	for _, field := range []string{"event_type", "resource_filter", "http_secret_version_id"} {
		r := httptest.NewRequest("POST", base, strings.NewReader(`{"name":"x","type":"schedule","enabled":false,"`+field+`":null}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", uuid.NewString())
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != 400 {
			t.Fatal("non-JSONValue null reached service", field, resp.StatusCode)
		}
	}
}
