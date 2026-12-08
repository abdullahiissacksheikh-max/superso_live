package tests

// ARCH-03 (A0): database security rules must stop SDK requests.
//
// Before the fix, checkRule wrote a 403 but returned nil, so every caller
// continued and performed the operation (see
// audits/superso_general_purpose_architecture/08_DATABASE_POLICY_SECURITY.md).
// These tests exercise every SDK call site and the legacy shorthand routes,
// and prove that a denied request leaves the database unchanged.

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"superso.io/core/internal/authz"
	"superso.io/core/internal/migrations"
	dbService "superso.io/core/internal/modules/database/service"
)

type arch03Env struct {
	e      *env
	tn     *tenant
	user   *user
	access string
}

func arch03Setup(t *testing.T) *arch03Env {
	t.Helper()
	e := getEnv(t)
	ensureAuthz(t, e)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	a := &arch03Env{e: e, tn: tn, user: u, access: login(t, e, tn, u).Access}
	// Collection with one existing document, created while rules are public.
	a.setRules(t, `{"read":"public","write":"public"}`)
	if r := call(t, e, http.MethodPost, "/v1/database/collections", map[string]interface{}{"name": "secrets"}, a.h("")); r.Status != 201 && r.Status != 200 {
		t.Fatalf("create collection: %d %s", r.Status, r.Raw)
	}
	a.setRules(t, `{"read":"public","write":"public"}`)
	if r := call(t, e, http.MethodPost, "/v1/database/collections/secrets/documents", map[string]interface{}{"doc_id": "d1", "data": map[string]interface{}{"v": "original"}}, a.h("")); r.Status != 201 {
		t.Fatalf("seed document: %d %s", r.Status, r.Raw)
	}
	return a
}

func (a *arch03Env) h(token string) map[string]string {
	m := map[string]string{"X-API-Key": a.tn.Key}
	if token != "" {
		m["Authorization"] = "Bearer " + token
	}
	return m
}

func (a *arch03Env) setRules(t *testing.T, rules string) {
	t.Helper()
	mustExec(t, a.e, `INSERT INTO db_rules(project_id,collection,rules,version,is_deployed) VALUES($1,'secrets',$2::jsonb,1,TRUE)
		ON CONFLICT (project_id,collection) DO UPDATE SET rules=EXCLUDED.rules, version=db_rules.version+1, is_deployed=TRUE`, a.tn.ProjectID, rules)
}

// snapshot returns a fingerprint of every document row of the collection,
// including soft-deleted rows, versions and data.
func (a *arch03Env) snapshot(t *testing.T) string {
	t.Helper()
	var s string
	if err := a.e.db.QueryRow(`SELECT COALESCE(string_agg(doc_id||':'||version||':'||is_deleted||':'||data::text, '|' ORDER BY doc_id),'')
		FROM db_documents WHERE project_id=$1 AND collection='secrets'`, a.tn.ProjectID).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

type arch03Call struct {
	name, method, path string
	body               interface{}
}

func arch03Calls() []arch03Call {
	docs := "/v1/database/collections/secrets/documents"
	return []arch03Call{
		{"list", http.MethodGet, docs, nil},
		{"get", http.MethodGet, docs + "/d1", nil},
		{"create", http.MethodPost, docs, map[string]interface{}{"doc_id": "x1", "data": map[string]interface{}{"v": "new"}}},
		{"put", http.MethodPut, docs + "/d1", map[string]interface{}{"data": map[string]interface{}{"v": "pwned"}}},
		{"patch", http.MethodPatch, docs + "/d1", map[string]interface{}{"data": map[string]interface{}{"v": "pwned"}}},
		{"delete", http.MethodDelete, docs + "/d1", nil},
		{"restore", http.MethodPost, docs + "/d1/restore", nil},
		{"query", http.MethodPost, "/v1/database/query", map[string]interface{}{"collection": "secrets"}},
		{"count", http.MethodPost, "/v1/database/count", map[string]interface{}{"collection": "secrets"}},
		{"exists", http.MethodPost, "/v1/database/exists", map[string]interface{}{"collection": "secrets", "doc_id": "d1"}},
		{"bulk", http.MethodPost, "/v1/database/bulk", map[string]interface{}{"collection": "secrets", "documents": []map[string]interface{}{{"doc_id": "b1", "data": map[string]interface{}{"v": 1}}}}},
		{"legacy list", http.MethodGet, "/v1/database/secrets", nil},
		{"legacy get", http.MethodGet, "/v1/database/secrets/d1", nil},
		{"legacy create", http.MethodPost, "/v1/database/secrets", map[string]interface{}{"doc_id": "l1", "data": map[string]interface{}{"v": 1}}},
		{"legacy put", http.MethodPut, "/v1/database/secrets/d1", map[string]interface{}{"data": map[string]interface{}{"v": "pwned"}}},
		{"legacy delete", http.MethodDelete, "/v1/database/secrets/d1", nil},
	}
}

// A denied request returns 403 ACCESS_DENIED and changes nothing.
func TestARCH03DeniedRequestsStopWithoutSideEffects(t *testing.T) {
	a := arch03Setup(t)
	for _, tc := range []struct {
		label, rules string
		token        func() string
	}{
		{"deny-all, key only", `{"read":false,"write":false}`, func() string { return "" }},
		{"deny-all, signed-in user", `{"read":false,"write":false}`, func() string { return a.access }},
		{"auth rule, no user token", `{"read":"auth","write":"auth"}`, func() string { return "" }},
		{"owner expression, key only (no user)", `{"read":"owner","write":"owner"}`, func() string { return "" }},
	} {
		a.setRules(t, tc.rules)
		for _, c := range arch03Calls() {
			before := a.snapshot(t)
			r := call(t, a.e, c.method, c.path, c.body, a.h(tc.token()))
			if r.Status != http.StatusForbidden || r.errCode() != "ACCESS_DENIED" {
				t.Errorf("%s / %s: want 403 ACCESS_DENIED, got %d %s", tc.label, c.name, r.Status, r.Raw)
			}
			if after := a.snapshot(t); after != before {
				t.Errorf("%s / %s: denied request changed the database:\nbefore %s\nafter  %s", tc.label, c.name, before, after)
			}
			if r.Status == http.StatusForbidden && r.data() != nil {
				t.Errorf("%s / %s: denied response carries data: %s", tc.label, c.name, r.Raw)
			}
		}
	}
}

// Allowed requests keep working.
func TestARCH03AllowedRequestsUnchanged(t *testing.T) {
	a := arch03Setup(t)
	for _, tc := range []struct {
		label, rules string
		token        string
	}{
		{"public, key only", `{"read":"public","write":"public"}`, ""},
		{"auth, signed-in user", `{"read":"auth","write":"auth"}`, a.access},
	} {
		a.setRules(t, tc.rules)
		for _, c := range []arch03Call{arch03Calls()[0], arch03Calls()[1], arch03Calls()[7], arch03Calls()[8], arch03Calls()[9]} {
			if r := call(t, a.e, c.method, c.path, c.body, a.h(tc.token)); r.Status != http.StatusOK {
				t.Errorf("%s / %s: want 200, got %d %s", tc.label, c.name, r.Status, r.Raw)
			}
		}
		id := "ok-" + uuid.NewString()[:8]
		if r := call(t, a.e, http.MethodPost, "/v1/database/collections/secrets/documents", map[string]interface{}{"doc_id": id, "data": map[string]interface{}{"v": 1}}, a.h(tc.token)); r.Status != 201 {
			t.Errorf("%s / create: %d %s", tc.label, r.Status, r.Raw)
		}
		if r := call(t, a.e, http.MethodDelete, "/v1/database/collections/secrets/documents/"+id, nil, a.h(tc.token)); r.Status != 200 {
			t.Errorf("%s / delete: %d %s", tc.label, r.Status, r.Raw)
		}
	}
}

// Batch evaluates per operation and reports denials without performing them.
func TestARCH03BatchDeniesPerOperation(t *testing.T) {
	a := arch03Setup(t)
	a.setRules(t, `{"read":false,"write":false}`)
	before := a.snapshot(t)
	r := call(t, a.e, http.MethodPost, "/v1/database/batch", map[string]interface{}{"operations": []map[string]interface{}{
		{"operation": "create", "collection": "secrets", "doc_id": "b2", "data": map[string]interface{}{"v": 1}},
		{"operation": "update", "collection": "secrets", "doc_id": "d1", "data": map[string]interface{}{"v": "pwned"}},
		{"operation": "delete", "collection": "secrets", "doc_id": "d1"},
	}}, a.h(""))
	if r.Status != http.StatusOK || r.data()["succeeded"] != float64(0) || r.data()["failed"] != float64(3) {
		t.Fatalf("batch: %d %s", r.Status, r.Raw)
	}
	if after := a.snapshot(t); after != before {
		t.Fatalf("batch changed data: %s -> %s", before, after)
	}
}

// Invalid, expired, cross-project and disabled-user tokens never reach rule
// evaluation with an identity.
func TestARCH03TokenStatesOnDatabaseRoutes(t *testing.T) {
	a := arch03Setup(t)
	a.setRules(t, `{"read":"auth","write":"auth"}`)
	get := "/v1/database/collections/secrets/documents/d1"

	if r := call(t, a.e, http.MethodGet, get, nil, a.h("not-a-jwt")); r.Status != http.StatusUnauthorized {
		t.Errorf("invalid token: %d %s", r.Status, r.Raw)
	}
	c := unverifiedClaims(t, a.access)
	c.IssuedAt = jwt.NewNumericDate(time.Now().Add(-2 * time.Hour))
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
	if r := call(t, a.e, http.MethodGet, get, nil, a.h(signFor(t, a.tn.ProjectID, *c))); r.Status != http.StatusUnauthorized {
		t.Errorf("expired token: %d %s", r.Status, r.Raw)
	}
	other := newTenant(t, a.e)
	ou := newUser(t, a.e, other)
	if r := call(t, a.e, http.MethodGet, get, nil, a.h(login(t, a.e, other, ou).Access)); r.Status != http.StatusUnauthorized {
		t.Errorf("other project's token: %d %s", r.Status, r.Raw)
	}
	// Other project's key cannot see this project's document.
	if r := call(t, a.e, http.MethodGet, get, nil, map[string]string{"X-API-Key": other.Key}); r.Status == http.StatusOK {
		t.Errorf("cross-project key read the document: %s", r.Raw)
	}
	// Disabled user: existing token stops working.
	d := newUser(t, a.e, a.tn)
	dt := login(t, a.e, a.tn, d).Access
	mustExec(t, a.e, `UPDATE api_keys SET permissions='["read","write","delete","users:admin"]'::jsonb WHERE project_id=$1`, a.tn.ProjectID)
	if r := call(t, a.e, http.MethodPost, "/v1/users/disable", map[string]string{"user_id": d.ID.String()}, map[string]string{"X-API-Key": a.tn.Key}); r.Status != 200 {
		t.Fatalf("disable: %d %s", r.Status, r.Raw)
	}
	if r := call(t, a.e, http.MethodGet, get, nil, a.h(dt)); r.Status != http.StatusUnauthorized {
		t.Errorf("disabled user's token: %d %s", r.Status, r.Raw)
	}
	// Signed-in active user is allowed.
	if r := call(t, a.e, http.MethodGet, get, nil, a.h(a.access)); r.Status != http.StatusOK {
		t.Errorf("active user: %d %s", r.Status, r.Raw)
	}
}

// ARCH-04 (A0b) → ARCH-08 (C): collection rename and delete need a trusted
// server key or the project's database.manage policy (default deny),
// whatever the collection's document rules say.
func TestARCH04CollectionManagementFollowsRules(t *testing.T) {
	a := arch03Setup(t)
	rename := map[string]string{"new_name": "renamed"}
	for _, tc := range []struct {
		label, rules, token string
		want                int
	}{
		{"deny-all, key only", `{"read":false,"write":false}`, "", http.StatusForbidden},
		{"auth, key only", `{"read":"auth","write":"auth"}`, "", http.StatusForbidden},
		{"auth, signed-in user", `{"read":"auth","write":"auth","delete":false}`, "user", http.StatusForbidden},
		{"public rules, signed-in user (rules no longer suffice)", `{"read":"public","write":"public"}`, "user", http.StatusForbidden},
	} {
		a.setRules(t, tc.rules)
		tok := ""
		if tc.token != "" {
			tok = a.access
		}
		before := a.snapshot(t)
		if r := call(t, a.e, http.MethodPatch, "/v1/database/collections/secrets", rename, a.h(tok)); r.Status != tc.want {
			t.Errorf("%s / rename: want %d, got %d %s", tc.label, tc.want, r.Status, r.Raw)
		}
		if r := call(t, a.e, http.MethodDelete, "/v1/database/collections/secrets", nil, a.h(tok)); r.Status != tc.want {
			t.Errorf("%s / delete: want %d, got %d %s", tc.label, tc.want, r.Status, r.Raw)
		}
		if after := a.snapshot(t); after != before {
			t.Errorf("%s: collection changed after denied management call", tc.label)
		}
	}
	// Allowed for a signed-in user when database.manage allows them.
	a.setRules(t, `{"read":"auth","write":"auth"}`)
	mustExec(t, a.e, `INSERT INTO project_policies(project_id,name,expression) VALUES($1,'database.manage','"auth"'::jsonb)`, a.tn.ProjectID)
	if r := call(t, a.e, http.MethodDelete, "/v1/database/collections/secrets", nil, a.h(a.access)); r.Status != http.StatusOK {
		t.Errorf("allowed delete: %d %s", r.Status, r.Raw)
	}
}

// Review finding F1: a collection without its own rule row is governed by
// the deployed project default; requests must not provision an auth-only row
// that overrides it, and denied requests write no rule rows.
func TestARCH03ProjectDefaultIsNotOverridden(t *testing.T) {
	e := getEnv(t)
	ensureAuthz(t, e)
	tn := newTenant(t, e)
	u := newUser(t, e, tn)
	tok := login(t, e, tn, u).Access
	h := map[string]string{"X-API-Key": tn.Key, "Authorization": "Bearer " + tok}
	mustExec(t, e, `INSERT INTO db_rules(project_id,collection,rules,version,is_deployed) VALUES($1,NULL,'{"read":false,"write":false}'::jsonb,1,TRUE)`, tn.ProjectID)
	rows := func() int {
		var n int
		if err := e.db.QueryRow(`SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection IS NOT NULL`, tn.ProjectID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, c := range []struct{ m, p string; b interface{} }{
		{http.MethodPost, "/v1/database/collections/locked/documents", map[string]interface{}{"doc_id": "x", "data": map[string]interface{}{"v": 1}}},
		{http.MethodPatch, "/v1/database/collections/locked/documents/x", map[string]interface{}{"data": map[string]interface{}{"v": 2}}},
		{http.MethodDelete, "/v1/database/collections/locked/documents/x", nil},
		{http.MethodDelete, "/v1/database/collections/never-existed", nil},
	} {
		if r := call(t, e, c.m, c.p, c.b, h); r.Status != http.StatusForbidden {
			t.Errorf("%s %s under deny-all project default: %d %s", c.m, c.p, r.Status, r.Raw)
		}
	}
	if n := rows(); n != 0 {
		t.Errorf("denied requests provisioned %d collection rule rows", n)
	}
}

var authzOnce sync.Once

// ensureAuthz applies the ARCH-08 policy migrations and installs the policy
// checker for the shared test environment (cmd/api does both at startup).
func ensureAuthz(t *testing.T, e *env) {
	t.Helper()
	var err error
	authzOnce.Do(func() {
		err = migrations.NewRunner(e.db).Run(context.Background(), authz.Migrations)
		authz.SetDefault(&authz.Checker{Store: authz.NewStore(e.db), Roles: dbService.NewDatabaseServices(e.db).Roles})
	})
	if err != nil {
		t.Fatalf("authz migrations: %v", err)
	}
}
