package dashboardmanagement_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	dm "superso.io/core/internal/dashboardmanagement"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/testsupport"
	pkgauth "superso.io/core/pkg/auth"
	"superso.io/core/pkg/response"
	"superso.io/core/pkg/tokenkeys"
)

type httpCall struct {
	action           string
	owner            dm.OwnerSession
	request          dm.CreateRequest
	intent, approval uuid.UUID
	digest, rid      string
}
type httpProbe struct {
	calls []httpCall
	view  *dm.View
	err   error
}

func (p *httpProbe) Context(_ context.Context, o dm.OwnerSession) (*dm.Context, error) {
	p.calls = append(p.calls, httpCall{action: "context", owner: o})
	return &dm.Context{ProjectRevision: "9007199254740993"}, p.err
}
func (p *httpProbe) Create(_ context.Context, o dm.OwnerSession, r dm.CreateRequest, rid string) (*dm.View, error) {
	p.calls = append(p.calls, httpCall{action: "create", owner: o, request: r, rid: rid})
	return p.view, p.err
}
func (p *httpProbe) Get(_ context.Context, o dm.OwnerSession, id uuid.UUID) (*dm.View, error) {
	p.calls = append(p.calls, httpCall{action: "get", owner: o, intent: id})
	return p.view, p.err
}
func (p *httpProbe) Apply(_ context.Context, o dm.OwnerSession, id, approval uuid.UUID, digest, rid string) (*dm.View, error) {
	p.calls = append(p.calls, httpCall{action: "apply", owner: o, intent: id, approval: approval, digest: digest, rid: rid})
	return p.view, p.err
}
func (p *httpProbe) Cancel(_ context.Context, o dm.OwnerSession, id uuid.UUID, rid string) (*dm.View, error) {
	p.calls = append(p.calls, httpCall{action: "cancel", owner: o, intent: id, rid: rid})
	return p.view, p.err
}

type httpFixture struct {
	app                                               *fiber.App
	probe                                             *httpProbe
	project, owner, intent, key, resource, collection uuid.UUID
	recent                                            []bool
}

func newHTTPFixture(t *testing.T, change func(*dm.HTTPAuth, *httpFixture)) *httpFixture {
	t.Helper()
	f := &httpFixture{app: fiber.New(fiber.Config{DisableStartupMessage: true}), probe: &httpProbe{}, project: uuid.New(), owner: uuid.New(), intent: uuid.New(), key: uuid.New(), resource: uuid.New(), collection: uuid.New()}
	f.probe.view = &dm.View{ID: f.intent, Kind: dm.KindIndexCreate, State: dm.StatePlanned, Plan: &dm.PlanView{ID: uuid.New(), ProjectID: f.project, Digest: strings.Repeat("a", 64), BaseRevision: "0", Commands: []management.Command{}, Impact: map[string]any{}, Status: "ready"}}
	auth := dm.HTTPAuth{Limit: func(bool) fiber.Handler { return func(c *fiber.Ctx) error { return c.Next() } }, Session: func(c *fiber.Ctx) error {
		c.Locals("admin_id", f.owner)
		c.Locals("admin_session_version", int64(0))
		return c.Next()
	}, Owner: func(recent bool) fiber.Handler {
		return func(c *fiber.Ctx) error {
			f.recent = append(f.recent, recent)
			c.Locals("management_owner_project", f.project)
			return c.Next()
		}
	}}
	if change != nil {
		change(&auth, f)
	}
	if e := dm.RegisterHTTP(f.app.Group("/api/v1"), f.probe, auth); e != nil {
		t.Fatal("fixture registration failed")
	}
	return f
}
func (f *httpFixture) path() string {
	return "/api/v1/projects/" + f.project.String() + "/management/intents"
}
func (f *httpFixture) createBody(kind string) map[string]any {
	b := map[string]any{"kind": kind, "base_revision": "9007199254740993"}
	switch kind {
	case "index.create":
		b["index"] = map[string]any{"collection_id": f.collection.String(), "name": "fixture_index", "index_type": "btree", "fields": []any{map[string]any{"field": "title", "order": "asc", "type": "string"}}}
	case "index.recover":
		b["prior_operation_id"] = f.resource.String()
	default:
		b["resource_id"] = f.resource.String()
		b["expected_revision"] = "9007199254740994"
		if kind == "index.rebuild" {
			b["expected_generation"] = "0"
		}
		if kind == "index.ttl" {
			b["ttl"] = map[string]any{"state": "paused", "grace_seconds": 86400}
		}
	}
	return b
}
func httpJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal("fixture JSON failed")
	}
	return b
}
func (f *httpFixture) send(t *testing.T, method, path string, body []byte, headers map[string][]string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, values := range headers {
		req.Header.Del(k)
		for _, v := range values {
			req.Header.Add(k, v)
		}
	}
	res, e := f.app.Test(req)
	if e != nil {
		t.Fatal("in-process request failed")
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}
func requireHTTP(t *testing.T, res *http.Response, status int) {
	t.Helper()
	if res.StatusCode != status {
		t.Fatalf("expected status%d got%d", status, res.StatusCode)
	}
	if res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Pragma") != "no-cache" {
		t.Fatal("response cache policy absent")
	}
	if id, e := uuid.Parse(res.Header.Get("X-Request-ID")); e != nil || id == uuid.Nil {
		t.Fatal("request ID absent")
	}
}
func (f *httpFixture) create(t *testing.T, b any) *http.Response {
	return f.send(t, "POST", f.path(), httpJSON(t, b), map[string][]string{"Idempotency-Key": {f.key.String()}})
}

func TestDashboardHTTPConstructsAllowlistedCommands(t *testing.T) {
	for _, kind := range []string{"index.create", "index.rebuild", "index.delete", "index.ttl", "index.recover"} {
		t.Run(kind, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			res := f.create(t, f.createBody(kind))
			requireHTTP(t, res, 201)
			if len(f.probe.calls) != 1 || len(f.recent) != 1 || !f.recent[0] {
				t.Fatal("expected exactly one recent-owner create")
			}
			call := f.probe.calls[0]
			r := call.request
			if call.owner != (dm.OwnerSession{ProjectID: f.project, OwnerID: f.owner, SessionVersion: 0}) || r.IdempotencyKey != f.key || r.BaseRevision != "9007199254740993" || string(r.Kind) != kind || call.rid != res.Header.Get("X-Request-ID") {
				t.Fatal("owner/request binding mismatch")
			}
			if kind == "index.recover" {
				if r.Command != nil || r.PriorRecoveryOperationID == nil || *r.PriorRecoveryOperationID != f.resource {
					t.Fatal("recovery replayed a command")
				}
				return
			}
			c := r.Command
			if c == nil || c.ID != "index-intent" || len(c.Dependencies) != 0 || len(c.RequiredScopes) == 0 || r.PriorRecoveryOperationID != nil {
				t.Fatal("canonical command absent")
			}
			method, route, revision := "POST", "/database/indexes", "0"
			switch kind {
			case "index.rebuild":
				route += "/" + f.resource.String() + "/rebuild"
				revision = "9007199254740994"
			case "index.delete":
				method = "DELETE"
				route += "/" + f.resource.String()
				revision = "9007199254740994"
			case "index.ttl":
				method = "PATCH"
				route += "/" + f.resource.String() + "/ttl"
				revision = "9007199254740994"
			}
			if c.Method != method || c.Route != route || c.ExpectedRevision != revision {
				t.Fatal("server command target changed")
			}
			var spec map[string]any
			if json.Unmarshal(c.Spec, &spec) != nil {
				t.Fatal("command spec invalid")
			}
			if kind == "index.rebuild" && (!reflect.DeepEqual(spec, map[string]any{"expected_generation": "0"})) {
				t.Fatal("generation0 not preserved")
			}
			if kind == "index.delete" && len(spec) != 0 {
				t.Fatal("delete spec not empty")
			}
			if kind == "index.create" && spec["collection_id"] != f.collection.String() {
				t.Fatal("typed index definition lost")
			}
			if kind == "index.ttl" && spec["state"] != "paused" {
				t.Fatal("typed TTL spec lost")
			}
		})
	}
}
func TestDashboardHTTPApplyReadCancelAreExplicitAndSafe(t *testing.T) {
	f := newHTTPFixture(t, nil)
	approval := uuid.New()
	digest := strings.Repeat("b", 64)
	rid := uuid.NewString()
	apply := f.send(t, "POST", f.path()+"/"+f.intent.String()+"/apply", httpJSON(t, map[string]any{"approval_id": approval.String(), "expected_plan_digest": digest}), map[string][]string{"X-Request-ID": {rid}})
	requireHTTP(t, apply, 202)
	if len(f.probe.calls) != 1 || f.probe.calls[0].action != "apply" || f.probe.calls[0].approval != approval || f.probe.calls[0].digest != digest || f.probe.calls[0].intent != f.intent || f.probe.calls[0].rid != rid {
		t.Fatal("explicit receipt/digest not forwarded")
	}
	get := f.send(t, "GET", f.path()+"/"+f.intent.String(), nil, nil)
	requireHTTP(t, get, 200)
	cancel := f.send(t, "POST", f.path()+"/"+f.intent.String()+"/cancel", []byte(`{}`), nil)
	requireHTTP(t, cancel, 200)
	if !reflect.DeepEqual(f.recent, []bool{true, false, true}) || f.probe.calls[1].action != "get" || f.probe.calls[2].action != "cancel" {
		t.Fatal("owner freshness or action dispatch mismatch")
	}
	data, e := io.ReadAll(get.Body)
	if e != nil {
		t.Fatal("response unavailable")
	}
	var envelope response.Response
	if json.Unmarshal(data, &envelope) != nil || !envelope.Success {
		t.Fatal("standard response envelope absent")
	}
	for _, hidden := range []string{"grant_id", "actor_id", "dashboard_intent_id", "token_hash", "access_token", "smg_"} {
		if bytes.Contains(data, []byte(hidden)) {
			t.Fatal("private credential identity in response")
		}
	}
}
func TestDashboardHTTPRejectsIdentityAndUnionInjection(t *testing.T) {
	for _, field := range []string{"command", "commands", "scopes", "required_scopes", "actor_id", "owner_id", "session_version", "grant_id", "dashboard_intent_id", "project_id", "route", "method", "risk", "dependencies", "Kind"} {
		t.Run(field, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			b := f.createBody("index.create")
			b[field] = "injected"
			requireHTTP(t, f.create(t, b), 400)
			if len(f.probe.calls) != 0 {
				t.Fatal("injected field reached service")
			}
		})
	}
	for _, item := range []struct {
		name, kind, field string
		value             any
	}{{"create-resource", "index.create", "resource_id", uuid.NewString()}, {"create-revision", "index.create", "expected_revision", "0"}, {"delete-index", "index.delete", "index", nil}, {"recovery-command", "index.recover", "index", nil}, {"ttl-generation", "index.ttl", "expected_generation", "0"}, {"nested-physical-name", "index.create", "index", map[string]any{"collection_id": uuid.NewString(), "name": "x", "index_type": "btree", "fields": []any{}, "pg_index_name": "forbidden"}}} {
		t.Run(item.name, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			b := f.createBody(item.kind)
			b[item.field] = item.value
			requireHTTP(t, f.create(t, b), 400)
			if len(f.probe.calls) != 0 {
				t.Fatal("union leftovers reached service")
			}
		})
	}
}
func TestDashboardHTTPRejectsNoncanonicalRevisionsAndIDs(t *testing.T) {
	for _, item := range []struct {
		name, kind, field string
		value             any
	}{{"base-leading-zero", "index.create", "base_revision", "00"}, {"base-negative", "index.create", "base_revision", "-1"}, {"base-number", "index.create", "base_revision", 0}, {"base-overflow", "index.create", "base_revision", "9223372036854775808"}, {"zero-revision", "index.delete", "expected_revision", "0"}, {"revision-leading-plus", "index.delete", "expected_revision", "+1"}, {"generation-negative", "index.rebuild", "expected_generation", "-1"}, {"generation-overflow", "index.rebuild", "expected_generation", "9223372036854775808"}, {"generation-leading-zero", "index.rebuild", "expected_generation", "01"}, {"zero-resource", "index.delete", "resource_id", uuid.Nil.String()}, {"zero-prior", "index.recover", "prior_operation_id", uuid.Nil.String()}, {"null-ttl", "index.ttl", "ttl", nil}, {"null-index", "index.create", "index", nil}, {"unknown-kind", "elsewhere", "kind", "rules.deploy"}} {
		t.Run(item.name, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			b := f.createBody(item.kind)
			b[item.field] = item.value
			requireHTTP(t, f.create(t, b), 400)
			if len(f.probe.calls) != 0 {
				t.Fatal("invalid input reached service")
			}
		})
	}
}
func TestDashboardHTTPStrictJSONHeadersAndBodyBoundaries(t *testing.T) {
	for _, item := range []struct {
		name, body string
		headers    map[string][]string
		status     int
	}{{"duplicate-key", `{"kind":"index.recover","kind":"index.delete","base_revision":"0"}`, nil, 400}, {"trailing-JSON", `{} {}`, nil, 400}, {"null-body", `null`, nil, 400}, {"array-body", `[]`, nil, 400}, {"wrong-content", `{}`, map[string][]string{"Content-Type": {"text/plain"}}, 400}, {"duplicate-content", `{}`, map[string][]string{"Content-Type": {"application/json", "application/json"}}, 400}, {"too-big", `{"kind":"` + strings.Repeat("x", 1<<20) + `"}`, nil, 413}, {"too-deep", strings.Repeat("[", 66) + `0` + strings.Repeat("]", 66), nil, 400}} {
		t.Run(item.name, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			h := map[string][]string{"Idempotency-Key": {f.key.String()}}
			for k, v := range item.headers {
				h[k] = v
			}
			body := []byte(item.body)
			if item.name == "duplicate-content" || item.name == "wrong-content" {
				body = httpJSON(t, f.createBody("index.create"))
			}
			if item.name == "duplicate-key" {
				body = bytes.Replace(httpJSON(t, f.createBody("index.create")), []byte(`"kind":"index.create"`), []byte(`"kind":"index.create","kind":"index.create"`), 1)
			}
			requireHTTP(t, f.send(t, "POST", f.path(), body, h), item.status)
			if len(f.probe.calls) != 0 {
				t.Fatal("malformed JSON reached service")
			}
		})
	}
	for _, name := range []string{"missing", "duplicate", "zero", "malformed"} {
		t.Run("idempotency-"+name, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			h := map[string][]string{}
			switch name {
			case "duplicate":
				h["Idempotency-Key"] = []string{f.key.String(), uuid.NewString()}
			case "zero":
				h["Idempotency-Key"] = []string{uuid.Nil.String()}
			case "malformed":
				h["Idempotency-Key"] = []string{"not-an-id"}
			}
			requireHTTP(t, f.send(t, "POST", f.path(), httpJSON(t, f.createBody("index.create")), h), 400)
			if len(f.probe.calls) != 0 {
				t.Fatal("ambiguous key reached service")
			}
		})
	}
}
func TestDashboardHTTPApplyRejectsImplicitOrForgedAuthority(t *testing.T) {
	for _, item := range []struct {
		name string
		body map[string]any
		key  bool
	}{{"missing-receipt", map[string]any{"expected_plan_digest": strings.Repeat("a", 64)}, false}, {"zero-receipt", map[string]any{"approval_id": uuid.Nil.String(), "expected_plan_digest": strings.Repeat("a", 64)}, false}, {"uppercase-digest", map[string]any{"approval_id": uuid.NewString(), "expected_plan_digest": strings.Repeat("A", 64)}, false}, {"missing-digest", map[string]any{"approval_id": uuid.NewString()}, false}, {"auto-confirm", map[string]any{"approval_id": uuid.NewString(), "expected_plan_digest": strings.Repeat("a", 64), "confirm": true}, false}, {"key-override", map[string]any{"approval_id": uuid.NewString(), "expected_plan_digest": strings.Repeat("a", 64)}, true}} {
		t.Run(item.name, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			h := map[string][]string{}
			if item.key {
				h["Idempotency-Key"] = []string{uuid.NewString()}
			}
			requireHTTP(t, f.send(t, "POST", f.path()+"/"+f.intent.String()+"/apply", httpJSON(t, item.body), h), 400)
			if len(f.probe.calls) != 0 {
				t.Fatal("implicit approval reached service")
			}
		})
	}
	f := newHTTPFixture(t, nil)
	requireHTTP(t, f.send(t, "POST", f.path()+"/"+f.intent.String()+"/cancel", []byte(`{"operation_id":"injected"}`), nil), 400)
	requireHTTP(t, f.send(t, "GET", f.path()+"/"+f.intent.String()+"?grant=forged", nil, nil), 400)
	requireHTTP(t, f.send(t, "GET", f.path()+"/"+f.intent.String(), []byte(`{}`), nil), 400)
	if len(f.probe.calls) != 0 {
		t.Fatal("read/cancel injection reached service")
	}
}
func TestDashboardHTTPOwnerAndSessionMiddlewareFailClosed(t *testing.T) {
	for _, name := range []string{"missing-owner", "missing-project", "wrong-project", "negative-version", "wrong-version-type", "session-denied", "owner-denied"} {
		t.Run(name, func(t *testing.T) {
			f := newHTTPFixture(t, func(a *dm.HTTPAuth, f *httpFixture) {
				if name == "session-denied" {
					a.Session = func(c *fiber.Ctx) error { return response.CodedError(c, 401, "MANAGEMENT_UNAUTHENTICATED", "denied") }
					return
				}
				if name == "owner-denied" {
					a.Owner = func(bool) fiber.Handler {
						return func(c *fiber.Ctx) error { return response.CodedError(c, 404, "RESOURCE_NOT_FOUND", "denied") }
					}
					return
				}
				a.Owner = func(bool) fiber.Handler {
					return func(c *fiber.Ctx) error {
						if name != "missing-project" {
							c.Locals("management_owner_project", f.project)
						}
						switch name {
						case "missing-owner":
							c.Locals("admin_id", nil)
						case "wrong-project":
							c.Locals("management_owner_project", uuid.New())
						case "negative-version":
							c.Locals("admin_session_version", int64(-1))
						case "wrong-version-type":
							c.Locals("admin_session_version", 0)
						}
						return c.Next()
					}
				}
			})
			status := 403
			if name == "session-denied" {
				status = 401
			}
			if name == "owner-denied" {
				status = 404
			}
			requireHTTP(t, f.create(t, f.createBody("index.create")), status)
			if len(f.probe.calls) != 0 {
				t.Fatal("unverified owner reached service")
			}
		})
	}
}
func TestDashboardHTTPRegistrationAndErrorsFailClosed(t *testing.T) {
	app := fiber.New()
	owner := func(bool) fiber.Handler { return func(c *fiber.Ctx) error { return c.Next() } }
	session := func(c *fiber.Ctx) error { return c.Next() }
	limit := func(bool) fiber.Handler { return session }
	var typedNil *httpProbe
	for _, item := range []struct {
		name    string
		service dm.HTTPService
		auth    dm.HTTPAuth
	}{{"nil-limit", &httpProbe{}, dm.HTTPAuth{Session: session, Owner: owner}}, {"nil-limit-handler", &httpProbe{}, dm.HTTPAuth{Session: session, Owner: owner, Limit: func(bool) fiber.Handler { return nil }}}, {"nil-service", nil, dm.HTTPAuth{Session: session, Owner: owner, Limit: limit}}, {"typed-nil-service", typedNil, dm.HTTPAuth{Session: session, Owner: owner, Limit: limit}}, {"nil-session", &httpProbe{}, dm.HTTPAuth{Owner: owner, Limit: limit}}, {"nil-owner", &httpProbe{}, dm.HTTPAuth{Session: session, Limit: limit}}, {"nil-owner-handler", &httpProbe{}, dm.HTTPAuth{Session: session, Owner: func(bool) fiber.Handler { return nil }, Limit: limit}}} {
		t.Run(item.name, func(t *testing.T) {
			before := len(app.GetRoutes())
			if dm.RegisterHTTP(app, item.service, item.auth) == nil {
				t.Fatal("incomplete dependencies registered")
			}
			if len(app.GetRoutes()) != before {
				t.Fatal("failure partially registered routes")
			}
		})
	}
	for _, item := range []struct {
		name   string
		err    error
		status int
		code   string
	}{{"classified", &management.Fault{Status: 409, Code: "VERSION_CONFLICT", Message: "synthetic-private-diagnostic"}, 409, "VERSION_CONFLICT"}, {"unclassified", errors.New("synthetic-private-diagnostic"), 503, "MANAGEMENT_UNAVAILABLE"}, {"unsafe-code", &management.Fault{Status: 400, Code: "synthetic-private-diagnostic"}, 503, "MANAGEMENT_UNAVAILABLE"}} {
		t.Run(item.name, func(t *testing.T) {
			f := newHTTPFixture(t, nil)
			f.probe.err = item.err
			res := f.create(t, f.createBody("index.create"))
			requireHTTP(t, res, item.status)
			b, _ := io.ReadAll(res.Body)
			if bytes.Contains(b, []byte("synthetic-private-diagnostic")) || !bytes.Contains(b, []byte(item.code)) {
				t.Fatal("unsafe or missing error classification")
			}
		})
	}
	t.Run("nil-view", func(t *testing.T) {
		f := newHTTPFixture(t, nil)
		f.probe.view = nil
		requireHTTP(t, f.create(t, f.createBody("index.create")), 503)
	})
}

func TestDashboardHTTPCanonicalThrottleBeforeService(t *testing.T) {
	for _, action := range []string{"create", "get", "apply", "cancel"} {
		t.Run(action, func(t *testing.T) {
			var order []string
			var write bool
			f := newHTTPFixture(t, func(a *dm.HTTPAuth, _ *httpFixture) {
				session, owner := a.Session, a.Owner
				a.Session = func(c *fiber.Ctx) error { order = append(order, "session"); return session(c) }
				a.Owner = func(recent bool) fiber.Handler {
					next := owner(recent)
					return func(c *fiber.Ctx) error { order = append(order, "owner"); return next(c) }
				}
				a.Limit = func(w bool) fiber.Handler {
					return func(c *fiber.Ctx) error {
						write = w
						order = append(order, "limit")
						c.Set("Retry-After", "60")
						return response.CodedError(c, 429, "RATE_LIMITED", "try later")
					}
				}
			})
			method, path, body := "POST", f.path(), httpJSON(t, f.createBody("index.create"))
			if action != "create" {
				path += "/" + f.intent.String()
				if action == "get" {
					method = "GET"
					body = nil
				} else {
					path += "/" + action
					body = []byte(`{}`)
				}
			}
			res := f.send(t, method, path, body, map[string][]string{"Idempotency-Key": {f.key.String()}})
			requireHTTP(t, res, 429)
			if !reflect.DeepEqual(order, []string{"session", "owner", "limit"}) || write != (action != "get") || len(f.probe.calls) != 0 || res.Header.Get("Retry-After") != "60" {
				t.Fatal("canonical throttle ordering failed")
			}
		})
	}
}

func TestDashboardHTTPDuplicateAuthorityHeadersRejectBeforeSession(t *testing.T) {
	for _, key := range []string{"Content-Type", "Idempotency-Key", "Authorization", "Cookie", "X-Request-ID"} {
		t.Run(key, func(t *testing.T) {
			sessionCalls := 0
			f := newHTTPFixture(t, func(a *dm.HTTPAuth, _ *httpFixture) {
				session := a.Session
				a.Session = func(c *fiber.Ctx) error { sessionCalls++; return session(c) }
			})
			values := []string{"synthetic-hidden-first", "synthetic-hidden-second"}
			if key == "Content-Type" {
				values = []string{"application/json", "application/json"}
			}
			if key == "Idempotency-Key" || key == "X-Request-ID" {
				values = []string{uuid.NewString(), uuid.NewString()}
			}
			headers := map[string][]string{"Idempotency-Key": {f.key.String()}, key: values}
			res := f.send(t, "POST", f.path(), httpJSON(t, f.createBody("index.create")), headers)
			requireHTTP(t, res, 400)
			if sessionCalls != 0 || len(f.probe.calls) != 0 {
				t.Fatal("duplicate authority header reached session or service")
			}
			b, _ := io.ReadAll(res.Body)
			if bytes.Contains(b, []byte("synthetic-hidden")) {
				t.Fatal("header values exposed")
			}
		})
	}
}

// Ordinary real service/identity composition in a disposable canonical schema.
// The coordinator adapter below is metadata-only; no worker or native DDL runs.
type httpMetadataAdapter struct{}

func (*httpMetadataAdapter) Snapshot(context.Context, *sql.Tx, uuid.UUID) (json.RawMessage, map[string]any, error) {
	return json.RawMessage(`{}`), map[string]any{}, nil
}
func (*httpMetadataAdapter) Plan(context.Context, *sql.Tx, uuid.UUID, json.RawMessage) ([]management.Command, error) {
	return nil, errors.New("configuration unsupported in fixture")
}
func (*httpMetadataAdapter) Validate(context.Context, *sql.Tx, uuid.UUID, []management.Command) (map[string]any, error) {
	return map[string]any{}, nil
}
func (*httpMetadataAdapter) Apply(context.Context, *sql.Tx, uuid.UUID, management.Command) (management.Step, error) {
	return management.Step{}, nil
}

func httpPGOwner(ctx context.Context, tx *sql.Tx, p, a uuid.UUID, v int64) error {
	var enabled bool
	if e := tx.QueryRowContext(ctx, `SELECT enabled FROM admin_developer_login_policy WHERE singleton FOR SHARE`).Scan(&enabled); e != nil {
		return e
	}
	var state middleware.AccountState
	if e := tx.QueryRowContext(ctx, `SELECT role,status,session_version,deactivated_at IS NOT NULL,must_change_password FROM admins WHERE id=$1 FOR SHARE`, a).Scan(&state.Role, &state.Status, &state.SessionVersion, &state.Deactivated, &state.MustChangePassword); e != nil {
		return e
	}
	state.DeveloperLoginBlocked = !enabled
	if !middleware.AccountStateActive(state, v) {
		return errors.New("fixture owner unavailable")
	}
	var owner uuid.UUID
	var status string
	var archived bool
	if e := tx.QueryRowContext(ctx, `SELECT developer_id,status,is_archived FROM projects WHERE id=$1 FOR SHARE`, p).Scan(&owner, &status, &archived); e != nil {
		return e
	}
	if owner != a || status != "active" || archived {
		return errors.New("fixture project unavailable")
	}
	return nil
}
func httpPGDatabase(t *testing.T) *database.DB {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace MGMT_CORE_TEST_DSN required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture dashboard HTTP database")
	}
	for k, v := range u.Query() {
		if len(v) != 1 || (k != "host" && k != "port" && k != "user" && k != "sslmode") {
			t.Fatal("invalid fixture options")
		}
	}
	admin, e := database.Connect(raw)
	if e != nil {
		t.Fatal("fixture unavailable")
	}
	if e = testsupport.EnsurePublicUUIDExtension(context.Background(), admin); e != nil {
		admin.Close()
		t.Fatal(e)
	}
	schema := "dashboard_http_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec("CREATE SCHEMA " + schema); e != nil {
		admin.Close()
		t.Fatal("fixture schema unavailable")
	}
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		admin.Close()
		t.Fatal("fixture connection unavailable")
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	for _, catalog := range [][]migrations.Migration{adminmigrations.All, projectmigrations.All, managementauth.Migrations, management.Migrations, dm.Migrations} {
		for _, m := range catalog {
			if _, e = db.Exec(m.SQL); e != nil {
				t.Fatalf("canonical fixture migration failed: %s", m.Name)
			}
		}
	}
	return db
}
func TestDashboardHTTPPGCanonicalIdentityAndIntentService(t *testing.T) {
	db := httpPGDatabase(t)
	project, owner, other := uuid.New(), uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{owner, other} {
		if _, e := db.Exec(`INSERT INTO admins(id,username,email,password_hash,full_name,role)VALUES($1,$2,$3,'synthetic-not-password','HTTP fixture','developer')`, id, "http_"+id.String()[:8], id.String()+"@example.invalid"); e != nil {
			t.Fatal("fixture owner unavailable")
		}
	}
	if _, e := db.Exec(`INSERT INTO projects(id,developer_id,name,slug)VALUES($1,$2,'HTTP fixture',$3)`, project, owner, "http-"+project.String()); e != nil {
		t.Fatal("fixture project unavailable")
	}
	secret := "synthetic-dashboard-http-not-production"
	auth, e := managementauth.New(db, managementauth.Options{Audience: "dashboard-http-fixture", HashKey: bytes.Repeat([]byte{41}, 32), JWTSecret: secret, DashboardBaseURL: "http://localhost:5173", CurrentOwnerTx: httpPGOwner, CurrentOwner: func(ctx context.Context, p, a uuid.UUID, v int64) error {
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		return httpPGOwner(ctx, tx, p, a, v)
	}})
	if e != nil {
		t.Fatal("canonical auth unavailable")
	}
	coord := management.New(db, &httpMetadataAdapter{}, func(context.Context, management.Actor) error { return errors.New("external path denied") })
	if e = coord.SetCommitFence(func(context.Context, *sql.Tx, management.Actor) error { return errors.New("external path denied") }); e != nil {
		t.Fatal("commit fence unavailable")
	}
	svc, e := dm.NewService(db.DB, auth, coord)
	if e != nil {
		t.Fatal("service unavailable")
	}
	if e = coord.SetDashboardIntentBindings(svc); e != nil {
		t.Fatal("bindings unavailable")
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var state middleware.AccountState
		e := db.QueryRowContext(ctx, `SELECT role,email,status,session_version,deactivated_at IS NOT NULL,must_change_password FROM admins WHERE id=$1`, id).Scan(&state.Role, &state.Email, &state.Status, &state.SessionVersion, &state.Deactivated, &state.MustChangePassword)
		return state, e
	})
	t.Cleanup(func() { middleware.ConfigureAccountLookup(nil) })
	token, e := pkgauth.GenerateVersionedToken(owner, "fixture@example.invalid", "developer", 0, secret)
	if e != nil {
		t.Fatal("synthetic session unavailable")
	}
	otherToken, e := pkgauth.GenerateVersionedToken(other, "other@example.invalid", "developer", 0, secret)
	if e != nil {
		t.Fatal("synthetic other session unavailable")
	}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	if e = dm.RegisterHTTP(app.Group("/api/v1"), svc, dm.HTTPAuth{Session: middleware.JWTProtected(secret), Owner: auth.Owner, Limit: auth.OwnerRateLimit}); e != nil {
		t.Fatal("actual adapter registration failed")
	}
	f := &httpFixture{app: app, project: project, owner: owner, key: uuid.New(), collection: uuid.New()}
	body := f.createBody("index.create")
	body["base_revision"] = "0"
	headers := func(tok string) map[string][]string {
		return map[string][]string{"Authorization": {"Bearer " + tok}, "Idempotency-Key": {f.key.String()}}
	}
	for _, item := range []struct {
		name, token, origin string
		status              int
	}{{"no-session", "", "", 401}, {"runtime-credential", "smg_synthetic-not-a-session", "", 401}, {"non-owner", otherToken, "", 404}, {"untrusted-origin", token, "https://untrusted.example", 403}} {
		t.Run(item.name, func(t *testing.T) {
			h := headers(item.token)
			if item.origin != "" {
				h["Origin"] = []string{item.origin}
			}
			requireHTTP(t, f.send(t, "POST", f.path(), httpJSON(t, body), h), item.status)
		})
	}
	t.Run("cookie-write-requires-origin", func(t *testing.T) {
		requireHTTP(t, f.send(t, "POST", f.path(), httpJSON(t, body), map[string][]string{"Cookie": {middleware.DashboardCookieName() + "=" + token}, "Idempotency-Key": {f.key.String()}}), 403)
	})
	contextRead := f.send(t, "GET", f.path()+"/context", nil, map[string][]string{"Authorization": {"Bearer " + token}})
	requireHTTP(t, contextRead, 200)
	var contextEnvelope struct {
		Data dm.Context `json:"data"`
	}
	if json.NewDecoder(contextRead.Body).Decode(&contextEnvelope) != nil || contextEnvelope.Data.ProjectRevision != "0" {
		t.Fatal("actual owner context revision missing")
	}
	var count int
	if e = db.QueryRow(`SELECT count(*) FROM management_dashboard_intents`).Scan(&count); e != nil || count != 0 {
		t.Fatal("denied transport created authority")
	}
	created := f.send(t, "POST", f.path(), httpJSON(t, body), headers(token))
	requireHTTP(t, created, 201)
	decodeView := func(res *http.Response) dm.View {
		t.Helper()
		var envelope struct {
			Success bool    `json:"success"`
			Data    dm.View `json:"data"`
		}
		if json.NewDecoder(res.Body).Decode(&envelope) != nil || !envelope.Success {
			t.Fatal("safe service view unavailable")
		}
		return envelope.Data
	}
	view := decodeView(created)
	if view.Plan == nil || view.Operation != nil || view.State != dm.StatePlanned {
		t.Fatal("creation implicitly applied or omitted plan")
	}
	f.intent = view.ID
	replay := f.send(t, "POST", f.path(), httpJSON(t, body), headers(token))
	requireHTTP(t, replay, 201)
	if decodeView(replay).ID != view.ID {
		t.Fatal("idempotency replay replaced intent")
	}
	cookieReplay := f.send(t, "POST", f.path(), httpJSON(t, body), map[string][]string{"Cookie": {middleware.DashboardCookieName() + "=" + token}, "Origin": {"http://example.com"}, "Idempotency-Key": {f.key.String()}})
	requireHTTP(t, cookieReplay, 201)
	if decodeView(cookieReplay).ID != view.ID {
		t.Fatal("same-origin session cookie failed idempotent planning")
	}
	read := f.send(t, "GET", f.path()+"/"+view.ID.String(), nil, map[string][]string{"Authorization": {"Bearer " + token}})
	requireHTTP(t, read, 200)
	if decodeView(read).Plan.Digest != view.Plan.Digest {
		t.Fatal("read changed bound plan")
	}
	// The adapter does not confirm. A separate canonical owner confirmation is
	// required before HTTP apply can queue its immutable bound operation.
	applyBody := map[string]any{"approval_id": uuid.NewString(), "expected_plan_digest": view.Plan.Digest}
	applyPath := f.path() + "/" + view.ID.String() + "/apply"
	denied := f.send(t, "POST", applyPath, httpJSON(t, applyBody), map[string][]string{"Authorization": {"Bearer " + token}})
	if denied.StatusCode < 400 {
		t.Fatal("apply accepted absent owner approval")
	}
	requireHTTP(t, denied, denied.StatusCode)
	if e = db.QueryRow(`SELECT count(*) FROM management_operations`).Scan(&count); e != nil || count != 0 {
		t.Fatal("unapproved apply queued operation")
	}
	approval, e := coord.ConfirmOwner(context.Background(), owner, project, view.Plan.ID, view.Plan.Digest, "0", "synthetic-separate-confirmation")
	if e != nil {
		t.Fatal("separate canonical approval failed")
	}
	approvalRead := f.send(t, "GET", f.path()+"/"+view.ID.String(), nil, map[string][]string{"Authorization": {"Bearer " + token}})
	requireHTTP(t, approvalRead, 200)
	approvedView := decodeView(approvalRead)
	if approvedView.Approval == nil || approvedView.Approval.ID != approval.ID || approvedView.Approval.PlanID != view.Plan.ID || approvedView.Approval.Digest != view.Plan.Digest {
		t.Fatal("safe approval receipt unavailable for explicit apply")
	}
	applyBody["approval_id"] = approval.ID.String()
	applied := f.send(t, "POST", applyPath, httpJSON(t, applyBody), map[string][]string{"Authorization": {"Bearer " + token}})
	requireHTTP(t, applied, 202)
	queued := decodeView(applied)
	if queued.Operation == nil || queued.Operation.State != "queued" {
		t.Fatal("approved HTTP apply not bound to queue")
	}
	repeated := f.send(t, "POST", applyPath, httpJSON(t, applyBody), map[string][]string{"Authorization": {"Bearer " + token}})
	requireHTTP(t, repeated, 202)
	if decodeView(repeated).Operation.ID != queued.Operation.ID {
		t.Fatal("apply replay duplicated operation")
	}
	cancelled := f.send(t, "POST", f.path()+"/"+view.ID.String()+"/cancel", nil, map[string][]string{"Authorization": {"Bearer " + token}})
	requireHTTP(t, cancelled, 200)
	if decodeView(cancelled).Operation.State != "cancelled" {
		t.Fatal("canonical queued cancel failed")
	}
	if e = db.QueryRow(`SELECT count(*) FROM management_grants`).Scan(&count); e != nil || count != 1 {
		t.Fatal("HTTP replay leaked grants")
	}
	if e = db.QueryRow(`SELECT count(*) FROM management_operations`).Scan(&count); e != nil || count != 1 {
		t.Fatal("HTTP replay duplicated operations")
	}
	claims, e := pkgauth.ValidateToken(token, secret)
	if e != nil {
		t.Fatal("synthetic claims unavailable")
	}
	claims.IssuedAt = jwt.NewNumericDate(time.Now().Add(-10 * time.Minute))
	old, e := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(tokenkeys.DashboardAccessKey(secret))
	if e != nil {
		t.Fatal("synthetic old session unavailable")
	}
	t.Run("post-needs-recent-session", func(t *testing.T) { requireHTTP(t, f.send(t, "POST", f.path(), httpJSON(t, body), headers(old)), 403) })
	t.Run("read-does-not-delegate", func(t *testing.T) {
		requireHTTP(t, f.send(t, "GET", f.path()+"/"+view.ID.String(), nil, map[string][]string{"Authorization": {"Bearer " + old}}), 200)
	})
}

func TestDashboardHTTPContextUsesOwnerReadPath(t *testing.T) {
	f := newHTTPFixture(t, nil)
	res := f.send(t, "GET", f.path()+"/context", nil, nil)
	requireHTTP(t, res, 200)
	var envelope struct {
		Success bool       `json:"success"`
		Data    dm.Context `json:"data"`
	}
	if json.NewDecoder(res.Body).Decode(&envelope) != nil || !envelope.Success || envelope.Data.ProjectRevision != "9007199254740993" {
		t.Fatal("context revision lost precision or route shadowed by intent ID")
	}
	if len(f.probe.calls) != 1 || f.probe.calls[0].action != "context" || !reflect.DeepEqual(f.recent, []bool{false}) {
		t.Fatal("context did not use owner-read path")
	}
	requireHTTP(t, f.send(t, "GET", f.path()+"/context?project_id=forged", nil, nil), 400)
	requireHTTP(t, f.send(t, "GET", f.path()+"/context", []byte(`{}`), nil), 400)
	if len(f.probe.calls) != 1 {
		t.Fatal("invalid context request reached service")
	}
	t.Run("read-throttle", func(t *testing.T) {
		seenWrite := true
		limited := newHTTPFixture(t, func(a *dm.HTTPAuth, _ *httpFixture) {
			a.Limit = func(write bool) fiber.Handler {
				return func(c *fiber.Ctx) error {
					seenWrite = write
					return response.CodedError(c, 429, "RATE_LIMITED", "limited")
				}
			}
		})
		requireHTTP(t, limited.send(t, "GET", limited.path()+"/context", nil, nil), 429)
		if seenWrite || len(limited.probe.calls) != 0 {
			t.Fatal("context bypassed owner-read throttle")
		}
	})
}
