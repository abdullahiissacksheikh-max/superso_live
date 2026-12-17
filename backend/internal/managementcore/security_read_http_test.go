package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/management"
)

func TestPGSecurityReadHTTPValidatorsAndEnforcementTimes(t *testing.T) {
	db, p, owner, _, _, adapter := coreFixture(t)
	app := fiber.New()
	s := management.New(db, adapter, nil)
	if err := s.SetCommitFence(func(context.Context, *sql.Tx, management.Actor) error { return nil }); err != nil {
		t.Fatal(err)
	}
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: []string{"security.read"}}
	next := func(c *fiber.Ctx) error { return c.Next() }
	management.Register(app, app.Group("/dashboard"), s, management.HTTPAuth{
		Require: func(...string) fiber.Handler { return next }, Owner: func(bool) fiber.Handler { return next },
		Subject: func(*fiber.Ctx) (management.Actor, bool) { return actor, true },
	})
	get := func(route, previous string, want int) (string, map[string]any) {
		t.Helper()
		req := httptest.NewRequest("GET", "/v1/management/projects/"+p.String()+"/security/"+route, nil)
		if previous != "" {
			req.Header.Set("If-None-Match", previous)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		tag := resp.Header.Get("ETag")
		if resp.StatusCode != want || tag == "" || (want == 304 && tag != previous) || (want == 200 && tag == previous) {
			t.Fatalf("%s: status %d, ETag %q, previous %q", route, resp.StatusCode, tag, previous)
		}
		if want == 304 {
			return tag, nil
		}
		var envelope struct {
			Data map[string]any `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
			t.Fatal(err)
		}
		return tag, envelope.Data
	}
	// Migrations seeded stored report-only modes for p. A removed setting is
	// the same implicit enforced default a newly created project would see.
	if _, err := db.Exec("DELETE FROM project_security_settings WHERE project_id=$1 AND service='ai'", p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DELETE FROM project_security_revisions WHERE project_id=$1 AND kind='mode' AND name='ai'", p); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 678000000, time.UTC)
	if _, err := db.Exec("UPDATE project_security_settings SET updated_at=$2 WHERE project_id=$1 AND service='storage'", p, stamp); err != nil {
		t.Fatal(err)
	}
	tag, view := get("enforcement", "", 200)
	stamps := view["service_updated_at"].(map[string]any)
	if len(stamps) != 3 || stamps["storage"] != stamp.Format(time.RFC3339Nano) || stamps["ai"] != nil || view["services"].(map[string]any)["ai"] != "enforced" || view["service_revisions"].(map[string]any)["ai"] != "0" {
		t.Fatalf("unexpected mode view %+v", view)
	}
	get("enforcement", tag, 304)
	if err := adapter.Policies.SetMode(context.Background(), p, "ai", "report_only"); err != nil {
		t.Fatal(err)
	}
	var aiChanged time.Time
	if err := db.QueryRow("SELECT updated_at FROM project_security_settings WHERE project_id=$1 AND service='ai'", p).Scan(&aiChanged); err != nil {
		t.Fatal(err)
	}
	_, view = get("enforcement", tag, 200)
	if view["service_updated_at"].(map[string]any)["ai"] != aiChanged.UTC().Format(time.RFC3339Nano) ||
		view["services"].(map[string]any)["ai"] != "report_only" || view["service_revisions"].(map[string]any)["ai"] != "1" {
		t.Fatalf("mode change missing from response %+v", view)
	}
	for _, policy := range []string{"ai.chat", "storage.write"} {
		if _, err := db.Exec("INSERT INTO project_policy_would_deny(project_id,policy,day,count) VALUES($1,$2,(NOW() AT TIME ZONE 'UTC')::date,2)", p, policy); err != nil {
			t.Fatal(err)
		}
	}
	first, page := get("would-deny?limit=1", "", 200)
	get("would-deny?limit=1", first, 304)
	nextPage := "would-deny?limit=1&cursor=" + url.QueryEscape(page["next_cursor"].(string))
	second, _ := get(nextPage, first, 200)
	get(nextPage, second, 304)
	get("would-deny?limit=2", first, 200)
	empty, _ := get("would-deny?service=notifications", "", 200)
	get("would-deny?policy=notifications.send", empty, 200)
	summary, _ := get("would-deny/summary?service=notifications", empty, 200)
	get("would-deny/summary?service=notifications", summary, 304)
	if _, err := db.Exec("INSERT INTO management_project_heads(project_id,revision) VALUES($1,1) ON CONFLICT(project_id) DO UPDATE SET revision=management_project_heads.revision+1", p); err != nil {
		t.Fatal(err)
	}
	_, fresh := get(nextPage, second, 200)
	if fresh["project_revision"] != "1" {
		t.Fatalf("stale response %+v", fresh)
	}
	get("would-deny/summary?service=notifications", summary, 200)
}
