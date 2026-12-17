package management

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

func auditTestCursor(t *testing.T, s *Service, project uuid.UUID, w auditWindow, before, upper string) string {
	t.Helper()
	p := auditPageCursor{Version: 1, Before: before, Upper: upper, From: w.From.Format(time.RFC3339Nano), To: w.To.Format(time.RFC3339Nano), FromProvided: w.FromProvided, ToProvided: w.ToProvided, Actor: w.Actor, Resource: w.Resource, Limit: w.Limit}
	raw, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	return s.cursor(project, "audit-v1", string(raw))
}
func TestAuditWindowAndAuthenticatedCursorBindings(t *testing.T) {
	s := New(nil, nil, nil)
	project := uuid.New()
	now := time.Date(2026, 12, 12, 12, 0, 0, 123456789, time.UTC)
	q := map[string]string{"limit": "2"}
	w, _, e := s.auditWindow(project, q, now)
	if e != nil || !w.To.Equal(now.Truncate(time.Microsecond)) || w.To.Sub(w.From) != auditMaxWindow {
		t.Fatal("default bounded range incorrect")
	}
	cursor := auditTestCursor(t, s, project, w, "9007199254740993", "9223372036854775807")
	next := map[string]string{"limit": "2", "cursor": cursor}
	again, p, e := s.auditWindow(project, next, now.Add(24*time.Hour))
	if e != nil || p.Before != "9007199254740993" || !again.To.Equal(w.To) || !again.From.Equal(w.From) {
		t.Fatal("cursor shifted range or lost signed64 precision")
	}
	for _, item := range []struct{ name, key, value string }{{"added-from", "from", w.From.Format(time.RFC3339Nano)}, {"added-to", "to", w.To.Format(time.RFC3339Nano)}, {"added-actor", "actor", uuid.Nil.String()}, {"added-resource", "resource", "/database/indexes"}, {"changed-limit", "limit", "3"}} {
		t.Run(item.name, func(t *testing.T) {
			changed := map[string]string{"limit": "2", "cursor": cursor}
			changed[item.key] = item.value
			if _, _, e := s.auditWindow(project, changed, now); e == nil {
				t.Fatal("cursor accepted changed filters")
			}
		})
	}
	for _, item := range []struct {
		name, value string
		project     uuid.UUID
	}{{"cross-project", cursor, uuid.New()}, {"history", s.cursor(project, "history", "2"), project}, {"old-audit", s.cursor(project, "audit", "2"), project}, {"tampered", cursor + "x", project}, {"oversized", strings.Repeat("x", auditMaxCursor+1), project}} {
		t.Run(item.name, func(t *testing.T) {
			if _, e := s.decodeAuditCursor(item.project, item.value); e == nil {
				t.Fatal("invalid cursor accepted")
			}
		})
	}
	t.Run("normalized-offset", func(t *testing.T) {
		q := map[string]string{"from": "2026-12-12T13:00:00.123456789+01:00", "to": "2026-12-12T14:00:00.123456789+01:00", "actor": uuid.Nil.String(), "resource": "/database/indexes"}
		w, _, e := s.auditWindow(project, q, now)
		if e != nil || w.From.Nanosecond() != 123456000 {
			t.Fatal("range precision not normalized")
		}
		q["cursor"] = auditTestCursor(t, s, project, w, "2", "3")
		q["from"] = w.From.Format(time.RFC3339Nano)
		q["to"] = w.To.Format(time.RFC3339Nano)
		if _, _, e = s.auditWindow(project, q, now); e != nil {
			t.Fatal("equivalent normalized UTC filters rejected")
		}
	})
	for _, item := range []struct {
		name string
		q    map[string]string
	}{{"inverted", map[string]string{"from": "2026-12-12T00:00:00Z", "to": "2026-12-11T00:00:00Z"}}, {"empty", map[string]string{"from": "2026-12-12T00:00:00Z", "to": "2026-12-12T00:00:00Z"}}, {"over30days", map[string]string{"from": "2026-01-01T00:00:00Z", "to": "2026-02-01T00:00:00Z"}}, {"untyped-date", map[string]string{"from": "2026-12-12"}}, {"comma-fraction", map[string]string{"from": "2026-12-12T00:00:00,5Z"}}, {"single-hour", map[string]string{"from": "2026-12-12T1:00:00Z"}}, {"invalid-offset", map[string]string{"from": "2026-12-12T00:00:00+24:00"}}, {"overflow-window", map[string]string{"from": "9999-12-31T00:00:00Z"}}, {"underflow-window", map[string]string{"to": "0001-01-01T00:00:00Z"}}, {"actor", map[string]string{"actor": "not-a-uuid"}}} {
		t.Run(item.name, func(t *testing.T) {
			if _, _, e := s.auditWindow(project, item.q, now); e == nil {
				t.Fatal("invalid typed filter accepted")
			}
		})
	}
	for _, q := range []map[string]string{{"from": "2026-01-01T00:00:00Z"}, {"to": "2026-01-31T00:00:00Z"}, {"from": "2026-01-01T00:00:00Z", "to": "2026-01-31T00:00:00Z"}} {
		w, _, e := s.auditWindow(project, q, now)
		if e != nil || w.To.Sub(w.From) != auditMaxWindow {
			t.Fatal("valid30day boundary rejected")
		}
	}
}

func TestAuditCursorRejectsMalformedSignedPayload(t *testing.T) {
	s := New(nil, nil, nil)
	project := uuid.New()
	w, _, e := s.auditWindow(project, map[string]string{}, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	valid := auditTestCursor(t, s, project, w, "2", "3")
	encoded, _, _ := strings.Cut(valid, ".")
	raw, e := base64.RawURLEncoding.DecodeString(encoded)
	if e != nil {
		t.Fatal(e)
	}
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		t.Fatal("fixture cursor invalid")
	}
	for _, item := range []struct {
		name, key string
		value     any
	}{{"version", "v", 2}, {"limit", "limit", 101}, {"fractional-limit", "limit", 1.5}, {"string-limit", "limit", "50"}, {"leading-zero", "before", "02"}, {"overflow", "upper", "9223372036854775808"}, {"inverted-sequence", "before", "4"}, {"zero-sequence", "before", "0"}, {"number-sequence", "before", 2}, {"bad-time", "from", "invalid"}, {"nonnull-presence", "from_provided", nil}, {"unknown", "extra", true}, {"actor-case", "actor", "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA"}, {"resource", "resource", "/not/a/resource"}} {
		t.Run(item.name, func(t *testing.T) {
			changed := map[string]any{}
			for k, v := range body {
				changed[k] = v
			}
			changed[item.key] = item.value
			b, _ := json.Marshal(changed)
			if _, e := s.decodeAuditCursor(project, s.cursor(project, "audit-v1", string(b))); e == nil {
				t.Fatal("malformed authenticated payload accepted")
			}
		})
	}
	t.Run("missing-presence", func(t *testing.T) {
		delete(body, "from_provided")
		b, _ := json.Marshal(body)
		if _, e := s.decodeAuditCursor(project, s.cursor(project, "audit-v1", string(b))); e == nil {
			t.Fatal("missing payload field accepted")
		}
	})
	t.Run("decoded-size", func(t *testing.T) {
		if _, e := s.decodeAuditCursor(project, s.cursor(project, "audit-v1", strings.Repeat(" ", auditMaxPayload+1))); e == nil {
			t.Fatal("oversized decoded payload accepted")
		}
	})
}

func TestAuditCanonicalRecordedRouteValidation(t *testing.T) {
	id := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	for _, route := range []string{"/database/indexes", "/database/indexes/" + id, "/database/indexes/" + id + "/rebuild", "/database/indexes/" + id + "/ttl", "/database/collections", "/database/collections/" + id + "/restore", "/database/rules/default/draft", "/policies/notifications", "/security/enforcement"} {
		if !auditResource(route) {
			t.Fatalf("canonical route rejected: %s", route)
		}
	}
	for _, route := range []string{id, "https://example.invalid/database/indexes", "/database/indexes/", "/database/indexes?project=other", "/database//indexes", "/database/indexes/%2e%2e", "/database/indexes/" + strings.ToUpper(id), "/database/indexes/" + uuid.Nil.String(), "/operations/" + id, "/policies/space name", "/policies/名"} {
		if auditResource(route) {
			t.Fatalf("noncanonical resource accepted: %s", route)
		}
	}
}

// Keep query parsing tests independent of DB availability and authority fixtures.
func TestAuditBoundedRawQueryValidation(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true, ReadBufferSize: 8192})
	app.Get("/audit", func(c *fiber.Ctx) error {
		q, e := historyQuery(c, true)
		if e == nil {
			_, e = historyLimit(q)
		}
		if e != nil {
			return writeFailure(c, e)
		}
		return c.SendStatus(200)
	})
	for _, raw := range []string{"limit=1&limit=2", "%6cimit=1&limit=2", "limit=01", "limit=0", "limit=101", "limit=", "unknown=x", "actor[]=x", "cursor=" + strings.Repeat("a", auditMaxCursor+1), "resource=" + strings.Repeat("a", 257), "from=" + strings.Repeat("a", 65), "actor=" + strings.Repeat("a", 37), "x=" + strings.Repeat("a", auditMaxQuery)} {
		t.Run(raw[:min(25, len(raw))], func(t *testing.T) {
			res, e := app.Test(httptest.NewRequest("GET", "/audit?"+raw, nil))
			if e != nil {
				t.Fatal(e)
			}
			defer res.Body.Close()
			if res.StatusCode != 400 {
				t.Fatalf("raw query status%d", res.StatusCode)
			}
		})
	}
}

type auditHTTPFixture struct {
	db                                       *database.DB
	s                                        *Service
	app                                      *fiber.App
	project, owner, otherProject, otherOwner uuid.UUID
	subject                                  Actor
}

func newAuditHTTPFixture(t *testing.T) *auditHTTPFixture {
	t.Helper()
	raw := os.Getenv("MGMT_COORDINATOR_TEST_DSN")
	if raw != "" {
		u, e := url.Parse(raw)
		if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_coordinator" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
			t.Fatal("refusing nonfixture audit database")
		}
		for k, v := range u.Query() {
			if len(v) != 1 || (k != "host" && k != "port" && k != "user" && k != "sslmode") {
				t.Fatal("invalid audit fixture options")
			}
		}
	}
	db, p, o := coordinatorFixture(t)
	f := &auditHTTPFixture{db: db, project: p, owner: o, otherProject: uuid.New(), otherOwner: uuid.New(), app: fiber.New(fiber.Config{DisableStartupMessage: true})}
	if _, e := db.Exec(`INSERT INTO projects(id,developer_id)VALUES($1,$2)`, f.otherProject, f.otherOwner); e != nil {
		t.Fatal("foreign fixture unavailable")
	}
	f.s = New(db, &probeAdapter{}, func(context.Context, Actor) error { return nil })
	if e := f.s.SetCommitFence(func(context.Context, *sql.Tx, Actor) error { return nil }); e != nil {
		t.Fatal(e)
	}
	f.subject = testActor(p, o)
	f.subject.Scopes = append(f.subject.Scopes, "audit.read")
	Register(f.app, f.app.Group("/dashboard"), f.s, HTTPAuth{Require: func(...string) fiber.Handler { return func(c *fiber.Ctx) error { return c.Next() } }, Subject: func(*fiber.Ctx) (Actor, bool) { return f.subject, true }, Owner: func(bool) fiber.Handler { return func(c *fiber.Ctx) error { return c.Next() } }})
	return f
}
func (f *auditHTTPFixture) plan(t *testing.T, project uuid.UUID, route string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	p := Plan{ID: id, ProjectID: project, Commands: []Command{{ID: "target", Method: "POST", Route: route, Spec: json.RawMessage(`{"synthetic_private_spec":"never-include-in-audit"}`)}}}
	raw, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`INSERT INTO management_plans(id,project_id,grant_id,actor_id,base_revision,digest,document,actor,expires_at)VALUES($1,$2,$3,$4,0,'synthetic-digest',$5,'{}',NOW()+INTERVAL '1 hour')`, id, project, uuid.New(), f.owner, raw); e != nil {
		t.Fatal("fixture plan unavailable")
	}
	return id
}
func (f *auditHTTPFixture) event(t *testing.T, project, actor uuid.UUID, plan *uuid.UUID, event string, at time.Time) {
	t.Helper()
	if _, e := f.db.Exec(`INSERT INTO management_audit(id,project_id,actor_id,plan_id,event,result,created_at)VALUES($1,$2,$3,$4,$5,'success',$6)`, uuid.New(), project, actor, plan, event, at); e != nil {
		t.Fatal("fixture audit unavailable")
	}
}

type auditHTTPPage struct {
	Items []struct {
		ID    uuid.UUID `json:"id"`
		Actor uuid.UUID `json:"actor_id"`
		Event string    `json:"event"`
	} `json:"items"`
	Next     *string `json:"next_cursor"`
	Revision string  `json:"project_revision"`
}

func (f *auditHTTPFixture) read(t *testing.T, path string, q url.Values, status int) (auditHTTPPage, []byte) {
	t.Helper()
	target := "/v1/management/projects/" + f.subject.ProjectID.String() + path
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	res, e := f.app.Test(httptest.NewRequest("GET", target, nil))
	if e != nil {
		t.Fatal("fixture HTTP failed")
	}
	defer res.Body.Close()
	raw, e := io.ReadAll(res.Body)
	if e != nil {
		t.Fatal(e)
	}
	if res.StatusCode != status {
		t.Fatalf("status%d want%d response%s", res.StatusCode, status, raw)
	}
	if status == 200 && res.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("read lost no-store")
	}
	var envelope struct {
		Data auditHTTPPage `json:"data"`
	}
	if status == 200 && json.Unmarshal(raw, &envelope) != nil {
		t.Fatal("page decode failed")
	}
	return envelope.Data, raw
}
func auditEvents(page auditHTTPPage) []string {
	out := []string{}
	for _, item := range page.Items {
		out = append(out, item.Event)
	}
	sort.Strings(out)
	return out
}
func auditAssertEvents(t *testing.T, page auditHTTPPage, want ...string) {
	t.Helper()
	sort.Strings(want)
	if !reflect.DeepEqual(auditEvents(page), want) {
		t.Fatalf("events got%v want%v", auditEvents(page), want)
	}
}
func copyAuditQuery(q url.Values) url.Values {
	out := url.Values{}
	for k, v := range q {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func TestPGAuditFiltersAndRecordedResourceAttribution(t *testing.T) {
	f := newAuditHTTPFixture(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	from, to := now.Add(-time.Hour), now.Add(time.Hour)
	create := f.plan(t, f.project, "/database/indexes")
	resource := uuid.NewString()
	route := "/database/indexes/" + resource + "/rebuild"
	rebuild := f.plan(t, f.project, route)
	foreign := f.plan(t, f.otherProject, "/database/indexes")
	f.event(t, f.project, f.owner, &create, "at-from", from)
	f.event(t, f.project, f.owner, &rebuild, "rebuild", now)
	f.event(t, f.project, f.otherOwner, &create, "other-actor", to.Add(-time.Microsecond))
	f.event(t, f.project, f.owner, &create, "at-to", to)
	f.event(t, f.project, f.owner, &create, "before-from", from.Add(-time.Microsecond))
	f.event(t, f.project, uuid.Nil, nil, "system-unlinked", now)
	f.event(t, f.project, f.owner, &foreign, "foreign-plan-link", now)
	f.event(t, f.project, f.owner, &create, "normal", now)
	f.event(t, f.otherProject, f.owner, &foreign, "other-project", now)
	f.event(t, f.project, f.owner, &create, "over30days", now.Add(-31*24*time.Hour))
	q := url.Values{"from": {from.Format(time.RFC3339Nano)}, "to": {to.Format(time.RFC3339Nano)}}
	page, raw := f.read(t, "/audit", q, 200)
	auditAssertEvents(t, page, "at-from", "rebuild", "other-actor", "system-unlinked", "foreign-plan-link", "normal")
	if bytes.Contains(raw, []byte("synthetic_private_spec")) || bytes.Contains(raw, []byte("never-include-in-audit")) {
		t.Fatal("resource spec leaked")
	}
	actor := copyAuditQuery(q)
	actor.Set("actor", f.owner.String())
	page, _ = f.read(t, "/audit", actor, 200)
	auditAssertEvents(t, page, "at-from", "rebuild", "foreign-plan-link", "normal")
	exact := copyAuditQuery(actor)
	exact.Set("resource", "/database/indexes")
	page, _ = f.read(t, "/audit", exact, 200)
	auditAssertEvents(t, page, "at-from", "normal")
	system := copyAuditQuery(q)
	system.Set("actor", uuid.Nil.String())
	page, _ = f.read(t, "/audit", system, 200)
	auditAssertEvents(t, page, "system-unlinked")
	system.Set("resource", "/database/indexes")
	page, _ = f.read(t, "/audit", system, 200)
	if len(page.Items) != 0 {
		t.Fatal("no-plan system row fabricated resource")
	}
	targets := copyAuditQuery(q)
	targets.Set("resource", route)
	page, _ = f.read(t, "/audit", targets, 200)
	auditAssertEvents(t, page, "rebuild")
	targets.Set("resource", "/database/indexes/"+resource)
	page, _ = f.read(t, "/audit", targets, 200)
	if len(page.Items) != 0 {
		t.Fatal("exact route widened into prefix match")
	}
	targets.Set("resource", "/database/indexes/"+uuid.NewString())
	page, _ = f.read(t, "/audit", targets, 200)
	if len(page.Items) != 0 {
		t.Fatal("generated resource UUID inferred for create")
	}
	page, _ = f.read(t, "/audit", url.Values{}, 200)
	for _, e := range page.Items {
		if e.Event == "over30days" {
			t.Fatal("default range exceeded30days")
		}
	}
}

func TestPGAuditFilterCursorKeysetsAndIsolation(t *testing.T) {
	f := newAuditHTTPFixture(t)
	plan := f.plan(t, f.project, "/database/indexes")
	now := time.Now().UTC().Truncate(time.Microsecond)
	if _, e := f.db.Exec(`SELECT setval(pg_get_serial_sequence('management_audit','sequence'),9007199254740991,true)`); e != nil {
		t.Fatal("signed64 fixture unavailable")
	}
	for _, label := range []string{"old1", "old2", "old3", "old4", "old5"} {
		f.event(t, f.project, f.owner, &plan, label, now)
	}
	q := url.Values{"limit": {"2"}, "from": {now.Add(-time.Hour).Format(time.RFC3339Nano)}, "to": {now.Add(time.Hour).Format(time.RFC3339Nano)}, "actor": {f.owner.String()}, "resource": {"/database/indexes"}}
	first, _ := f.read(t, "/audit", q, 200)
	auditAssertEvents(t, first, "old4", "old5")
	if first.Next == nil {
		t.Fatal("missing nextcursor")
	}
	parsed, e := f.s.decodeAuditCursor(f.project, *first.Next)
	if e != nil || parsed.Before != "9007199254740995" || parsed.Upper != "9007199254740996" {
		t.Fatal("sequence precision lost")
	}
	f.event(t, f.project, f.owner, &plan, "later-append", now)
	secondQ := copyAuditQuery(q)
	secondQ.Set("cursor", *first.Next)
	second, _ := f.read(t, "/audit", secondQ, 200)
	auditAssertEvents(t, second, "old2", "old3")
	if second.Next == nil {
		t.Fatal("missing third page")
	}
	thirdQ := copyAuditQuery(q)
	thirdQ.Set("cursor", *second.Next)
	third, _ := f.read(t, "/audit", thirdQ, 200)
	auditAssertEvents(t, third, "old1")
	if third.Next != nil {
		t.Fatal("terminal cursor notnull")
	}
	for _, item := range []struct{ key, value string }{{"actor", f.otherOwner.String()}, {"resource", "/database/collections"}, {"from", now.Add(-2 * time.Hour).Format(time.RFC3339Nano)}, {"to", now.Add(2 * time.Hour).Format(time.RFC3339Nano)}, {"limit", "1"}} {
		t.Run(item.key, func(t *testing.T) {
			changed := copyAuditQuery(secondQ)
			changed.Set(item.key, item.value)
			f.read(t, "/audit", changed, 400)
		})
	}
	tampered := copyAuditQuery(secondQ)
	tampered.Set("cursor", *first.Next+"x")
	f.read(t, "/audit", tampered, 400)
	f.subject.ProjectID = f.otherProject
	f.read(t, "/audit", secondQ, 400)
	f.subject.ProjectID = f.project
	omitted, _ := f.read(t, "/audit", url.Values{"limit": {"2"}}, 200)
	if omitted.Next == nil {
		t.Fatal("default-window cursor missing")
	}
	nextQ := url.Values{"limit": {"2"}, "cursor": {*omitted.Next}}
	f.read(t, "/audit", nextQ, 200)
	nextQ.Set("from", parsed.From)
	f.read(t, "/audit", nextQ, 400)
}

func TestPGAuditKeepsHistoryAndAuthorizationBoundaries(t *testing.T) {
	f := newAuditHTTPFixture(t)
	for _, revision := range []int{0, 1} {
		if _, e := f.db.Exec(`INSERT INTO management_snapshots(project_id,revision,configuration,digest)VALUES($1,$2,'{}','fixture')`, f.project, revision); e != nil {
			t.Fatal(e)
		}
	}
	history, raw := f.read(t, "/configuration/history", url.Values{"limit": {"1"}}, 200)
	if history.Next == nil || !bytes.Contains(raw, []byte(`"revision":"1"`)) {
		t.Fatal("existing history cursor changed")
	}
	f.read(t, "/configuration/history", url.Values{"limit": {"1"}, "cursor": {*history.Next}}, 200)
	f.read(t, "/audit", url.Values{"limit": {"1"}, "cursor": {*history.Next}}, 400)
	f.read(t, "/configuration/history", url.Values{"from": {"2026-01-01T00:00:00Z"}}, 400)
	f.subject.Scopes = []string{"configuration.read"}
	f.read(t, "/audit", url.Values{}, 403)
	f.subject.Scopes = []string{"audit.read"}
	marker := uuid.New()
	f.subject.DashboardIntentID = &marker
	f.read(t, "/audit", url.Values{}, 403)
}
