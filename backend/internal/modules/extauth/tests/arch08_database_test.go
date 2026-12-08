package tests

// ARCH-08 (workstream C, C1): database policies — owner, owner_field, role
// documents in the project's own collection, any/all, server-side list
// filtering, role-source protection and trusted server keys. Real HTTP
// against the SDK routes and a disposable PostgreSQL.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/authz"
	projectRepository "superso.io/core/internal/modules/project/repository"
	securityRoutes "superso.io/core/internal/modules/security"

	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	dbService "superso.io/core/internal/modules/database/service"
)

type c1Env struct {
	e          *env
	tn         *tenant
	alice, bob *user
	tokA, tokB string
	adminU     *user
	tokAdmin   string
}

func c1Setup(t *testing.T) *c1Env {
	t.Helper()
	e := getEnv(t)
	ensureAuthz(t, e)
	tn := newTenant(t, e)
	c := &c1Env{e: e, tn: tn, alice: newUser(t, e, tn), bob: newUser(t, e, tn), adminU: newUser(t, e, tn)}
	c.tokA, c.tokB, c.tokAdmin = login(t, e, tn, c.alice).Access, login(t, e, tn, c.bob).Access, login(t, e, tn, c.adminU).Access
	return c
}

func (c *c1Env) h(tok string) map[string]string {
	m := map[string]string{"X-API-Key": c.tn.Key}
	if tok != "" {
		m["Authorization"] = "Bearer " + tok
	}
	return m
}

func (c *c1Env) rules(t *testing.T, collection, rules string) {
	t.Helper()
	mustExec(t, c.e, `INSERT INTO db_rules(project_id,collection,rules,version,is_deployed) VALUES($1,$2,$3::jsonb,1,TRUE)
		ON CONFLICT (project_id,collection) DO UPDATE SET rules=EXCLUDED.rules, version=db_rules.version+1, is_deployed=TRUE`, c.tn.ProjectID, collection, rules)
}

func (c *c1Env) create(t *testing.T, tok, collection, id string, data map[string]interface{}) resp {
	t.Helper()
	return call(t, c.e, http.MethodPost, "/v1/database/collections/"+collection+"/documents", map[string]interface{}{"doc_id": id, "data": data}, c.h(tok))
}

func docIDs(r resp) map[string]bool {
	out := map[string]bool{}
	docs, _ := r.data()["documents"].([]interface{})
	for _, d := range docs {
		if m, ok := d.(map[string]interface{}); ok {
			id, _ := m["doc_id"].(string)
			out[id] = true
		}
	}
	return out
}

const c1Admin = `{"role":{"collection":"members","field":"role","in":["admin"]}}`

// "owner": users create their own documents; everyone else is denied on
// every path; lists, queries and counts are filtered server-side.
func TestARCH08OwnerRule(t *testing.T) {
	c := c1Setup(t)
	c.rules(t, "notes", `{"read":"owner","write":"owner"}`)
	if r := c.create(t, c.tokA, "notes", "a1", map[string]interface{}{"v": 1}); r.Status != 201 {
		t.Fatalf("alice create: %d %s", r.Status, r.Raw)
	}
	if r := c.create(t, c.tokB, "notes", "b1", map[string]interface{}{"v": 2}); r.Status != 201 {
		t.Fatalf("bob create: %d %s", r.Status, r.Raw)
	}
	if r := c.create(t, "", "notes", "k1", map[string]interface{}{"v": 3}); r.Status != 403 {
		t.Errorf("key-only create under owner: %d", r.Status)
	}
	base := "/v1/database/collections/notes/documents/"
	for _, tc := range []struct {
		m, p string
		body interface{}
	}{
		{http.MethodGet, base + "a1", nil},
		{http.MethodPut, base + "a1", map[string]interface{}{"data": map[string]interface{}{"v": "x"}}},
		{http.MethodPatch, base + "a1", map[string]interface{}{"data": map[string]interface{}{"v": "x"}}},
		{http.MethodDelete, base + "a1", nil},
		{http.MethodPost, "/v1/database/exists", map[string]interface{}{"collection": "notes", "doc_id": "a1"}},
	} {
		if r := call(t, c.e, tc.m, tc.p, tc.body, c.h(c.tokB)); r.Status != 403 || r.errCode() != "ACCESS_DENIED" {
			t.Errorf("bob %s %s on alice's doc: %d %s", tc.m, tc.p, r.Status, r.Raw)
		}
	}
	// A missing document answers like a foreign one (no existence oracle).
	if r := call(t, c.e, http.MethodGet, base+"nope", nil, c.h(c.tokB)); r.Status != 403 {
		t.Errorf("missing doc: %d", r.Status)
	}
	if r := call(t, c.e, http.MethodGet, base+"a1", nil, c.h(c.tokA)); r.Status != 200 {
		t.Errorf("alice reads own: %d %s", r.Status, r.Raw)
	}
	lists := []struct {
		m, p string
		body interface{}
	}{
		{http.MethodGet, "/v1/database/collections/notes/documents", nil},
		{http.MethodPost, "/v1/database/query", map[string]interface{}{"collection": "notes"}},
	}
	for _, l := range lists {
		r := call(t, c.e, l.m, l.p, l.body, c.h(c.tokA))
		ids := docIDs(r)
		if r.Status != 200 || !ids["a1"] || ids["b1"] || len(ids) != 1 {
			t.Errorf("alice %s %s: %d %v", l.m, l.p, r.Status, ids)
		}
	}
	if r := call(t, c.e, http.MethodPost, "/v1/database/count", map[string]interface{}{"collection": "notes"}, c.h(c.tokA)); r.Status != 200 || r.data()["count"] != float64(1) {
		t.Errorf("alice count: %d %s", r.Status, r.Raw)
	}
	if r := call(t, c.e, http.MethodGet, "/v1/database/collections/notes/documents", nil, c.h("")); r.Status != 403 {
		t.Errorf("key-only list under owner: %d", r.Status)
	}
	// Bob deletes his own; Alice's survives.
	if r := call(t, c.e, http.MethodDelete, base+"b1", nil, c.h(c.tokB)); r.Status != 200 {
		t.Errorf("bob deletes own: %d %s", r.Status, r.Raw)
	}
	// Restore is checked against update with the (deleted) document.
	if r := call(t, c.e, http.MethodPost, base+"b1/restore", nil, c.h(c.tokA)); r.Status != 403 {
		t.Errorf("alice restores bob's: %d", r.Status)
	}
	if r := call(t, c.e, http.MethodPost, base+"b1/restore", nil, c.h(c.tokB)); r.Status != 200 {
		t.Errorf("bob restores own: %d %s", r.Status, r.Raw)
	}
}

// owner_field: create needs the field to equal the caller; updates must
// keep it (no hand-over to another user); batch checks every operation.
func TestARCH08OwnerFieldIntegrity(t *testing.T) {
	c := c1Setup(t)
	c.rules(t, "tasks", `{"read":{"owner_field":"assignee"},"write":{"owner_field":"assignee"}}`)
	a := c.alice.ID.String()
	if r := c.create(t, c.tokA, "tasks", "t1", map[string]interface{}{"assignee": a}); r.Status != 201 {
		t.Fatalf("own assignee: %d %s", r.Status, r.Raw)
	}
	if r := c.create(t, c.tokA, "tasks", "t2", map[string]interface{}{"assignee": c.bob.ID.String()}); r.Status != 403 {
		t.Errorf("create for another user: %d", r.Status)
	}
	p := "/v1/database/collections/tasks/documents/t1"
	if r := call(t, c.e, http.MethodPatch, p, map[string]interface{}{"data": map[string]interface{}{"assignee": c.bob.ID.String()}}, c.h(c.tokA)); r.Status != 403 {
		t.Errorf("hand-over by patch: %d", r.Status)
	}
	if r := call(t, c.e, http.MethodPut, p, map[string]interface{}{"data": map[string]interface{}{"title": "x"}}, c.h(c.tokA)); r.Status != 403 {
		t.Errorf("PUT dropping the owner field: %d", r.Status)
	}
	if r := call(t, c.e, http.MethodPatch, p, map[string]interface{}{"data": map[string]interface{}{"title": "y"}}, c.h(c.tokA)); r.Status != 200 {
		t.Errorf("patch keeping the owner: %d %s", r.Status, r.Raw)
	}
	r := call(t, c.e, http.MethodPost, "/v1/database/batch", map[string]interface{}{"operations": []map[string]interface{}{
		{"operation": "create", "collection": "tasks", "doc_id": "t3", "data": map[string]interface{}{"assignee": a}},
		{"operation": "create", "collection": "tasks", "doc_id": "t4", "data": map[string]interface{}{"assignee": c.bob.ID.String()}},
		{"operation": "delete", "collection": "tasks", "doc_id": "t1"},
	}}, c.h(c.tokB))
	// Only Bob's own task (t4) is written; alice's assignment and deleting
	// alice's task are denied.
	if r.Status != 200 || r.data()["succeeded"] != float64(1) || r.data()["failed"] != float64(2) {
		t.Errorf("bob's batch: %d %s", r.Status, r.Raw)
	}
	var n int
	_ = c.e.db.QueryRow(`SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection='tasks' AND is_deleted=FALSE`, c.tn.ProjectID).Scan(&n)
	if n != 2 {
		t.Errorf("tasks after the batch: %d, want 2 (t1, t4)", n)
	}
}

// Roles live in the developer's own collection; Core never names them.
// Removing the role document revokes on the next request.
func TestARCH08RoleRulesAndRevocation(t *testing.T) {
	c := c1Setup(t)
	c.rules(t, "members", `{"read":"auth","write":false}`)
	c.rules(t, "courses", `{"read":"auth","create":`+c1Admin+`,"update":{"any":["owner",`+c1Admin+`]},"delete":`+c1Admin+`}`)
	mustExec(t, c.e, `INSERT INTO db_documents(project_id,collection,doc_id,path,data,created_by) VALUES($1,'members',$2,'members/'||$2,'{"role":"admin"}'::jsonb,'owner')`, c.tn.ProjectID, c.adminU.ID.String())
	if r := c.create(t, c.tokA, "courses", "c1", map[string]interface{}{"t": 1}); r.Status != 403 {
		t.Errorf("non-admin create: %d", r.Status)
	}
	if r := c.create(t, c.tokAdmin, "courses", "c1", map[string]interface{}{"t": 1}); r.Status != 201 {
		t.Fatalf("admin create: %d %s", r.Status, r.Raw)
	}
	// Self-promotion: a user cannot write a role document.
	if r := c.create(t, c.tokA, "members", c.alice.ID.String(), map[string]interface{}{"role": "admin"}); r.Status != 403 {
		t.Errorf("self-promotion: %d %s", r.Status, r.Raw)
	}
	// Metadata is never a role source: only the members collection counts.
	if r := call(t, c.e, http.MethodDelete, "/v1/database/collections/courses/documents/c1", nil, c.h(c.tokA)); r.Status != 403 {
		t.Errorf("non-admin delete: %d", r.Status)
	}
	// Revocation: remove the admin's role document → next request denied.
	mustExec(t, c.e, `UPDATE db_documents SET is_deleted=TRUE WHERE project_id=$1 AND path='members/'||$2`, c.tn.ProjectID, c.adminU.ID.String())
	if r := call(t, c.e, http.MethodDelete, "/v1/database/collections/courses/documents/c1", nil, c.h(c.tokAdmin)); r.Status != 403 {
		t.Errorf("revoked admin delete: %d", r.Status)
	}
	// any(owner, admin) list scope: the (re-instated) admin sees everything.
	mustExec(t, c.e, `UPDATE db_documents SET is_deleted=FALSE WHERE project_id=$1 AND path='members/'||$2`, c.tn.ProjectID, c.adminU.ID.String())
	c.rules(t, "journal", `{"read":{"any":["owner",`+c1Admin+`]},"write":"auth"}`)
	c.create(t, c.tokA, "journal", "ja", map[string]interface{}{"v": 1})
	c.create(t, c.tokB, "journal", "jb", map[string]interface{}{"v": 1})
	if ids := docIDs(call(t, c.e, http.MethodGet, "/v1/database/collections/journal/documents", nil, c.h(c.tokAdmin))); !ids["ja"] || !ids["jb"] {
		t.Errorf("admin list: %v", ids)
	}
	if ids := docIDs(call(t, c.e, http.MethodGet, "/v1/database/collections/journal/documents", nil, c.h(c.tokB))); ids["ja"] || !ids["jb"] {
		t.Errorf("bob list: %v", ids)
	}
	// Cross-project: a role document in another project does not count.
	other := newTenant(t, c.e)
	mustExec(t, c.e, `INSERT INTO db_documents(project_id,collection,doc_id,path,data,created_by) VALUES($1,'members',$2,'members/'||$2,'{"role":"admin"}'::jsonb,'owner')`, other.ProjectID, c.alice.ID.String())
	if r := c.create(t, c.tokA, "courses", "c2", map[string]interface{}{"t": 1}); r.Status != 403 {
		t.Errorf("role document from another project counted: %d", r.Status)
	}
}

// Role sources must be write-protected: saving rules that make one
// user-writable (directly, through the project default or by deleting its
// row) is refused; collections referenced as role sources cannot be
// renamed or deleted; new role-source collections are provisioned
// write-protected.
func TestARCH08RoleSourceProtection(t *testing.T) {
	c := c1Setup(t)
	svc := dbService.NewDatabaseServices(c.e.db).Rules
	ctx := context.Background()
	col := func(s string) *string { return &s }
	expectProtection := func(label string, err error) {
		t.Helper()
		var de *dbErrors.DatabaseError
		if !errors.As(err, &de) || de.Code != "ROLE_SOURCE_NOT_PROTECTED" {
			t.Errorf("%s: want ROLE_SOURCE_NOT_PROTECTED, got %v", label, err)
		}
	}
	adminRule := map[string]interface{}{"role": map[string]interface{}{"collection": "staff", "field": "role", "in": []interface{}{"admin"}}}
	// Referencing an unprotected collection (no row → project default none → deny) is fine.
	if _, err := svc.Upsert(ctx, c.tn.ProjectID, col("reports"), model.RuleSet{Read: "auth", Write: adminRule}); err != nil {
		t.Fatalf("role rule over an unconfigured collection: %v", err)
	}
	for _, unsafe := range []interface{}{"auth", "public", true, "owner", map[string]interface{}{"owner_field": "id"}} {
		_, err := svc.Upsert(ctx, c.tn.ProjectID, col("staff"), model.RuleSet{Read: "auth", Write: unsafe})
		expectProtection("staff write rule", err)
	}
	if _, err := svc.Upsert(ctx, c.tn.ProjectID, col("staff"), model.RuleSet{Read: "auth", Write: false, Update: adminRule}); err != nil {
		t.Errorf("role-only update rule refused: %v", err)
	}
	_, err := svc.Upsert(ctx, c.tn.ProjectID, nil, model.RuleSet{Read: "auth", Write: "auth"})
	if err != nil {
		t.Errorf("project default with a protected role source: %v", err)
	}
	expectProtection("delete the role source's own rules (default is auth)", svc.Delete(ctx, c.tn.ProjectID, "staff"))
	// Invalid expressions are rejected at save.
	_, err = svc.Upsert(ctx, c.tn.ProjectID, col("x"), model.RuleSet{Read: "admin", Write: false})
	var de *dbErrors.DatabaseError
	if !errors.As(err, &de) || de.Code != "INVALID_RULES" {
		t.Errorf("unknown expression: %v", err)
	}
	// Management of a role source is refused even for a trusted key.
	mustExec(t, c.e, `UPDATE api_keys SET trusted_server=TRUE WHERE project_id=$1`, c.tn.ProjectID)
	if r := call(t, c.e, http.MethodDelete, "/v1/database/collections/staff", nil, c.h("")); r.Status != 409 || r.errCode() != "ROLE_SOURCE_IN_USE" {
		t.Errorf("delete a role source: %d %s", r.Status, r.Raw)
	}
	// With an "auth" project default, referencing a collection that has no
	// rules of its own would make it user-writable: refused.
	_, err = svc.Upsert(ctx, c.tn.ProjectID, col("reports"), model.RuleSet{Read: "auth", Write: map[string]interface{}{"role": map[string]interface{}{"collection": "unset_roles", "field": "r", "in": []interface{}{"a"}}}})
	expectProtection("role source governed by an auth default", err)

	// EnsureDefault provisions a referenced role source as write-protected
	// (fresh project without a project default).
	other := newTenant(t, c.e)
	if _, err := svc.Upsert(ctx, other.ProjectID, col("reports"), model.RuleSet{Read: "auth", Write: map[string]interface{}{"role": map[string]interface{}{"collection": "later_roles", "field": "r", "in": []interface{}{"a"}}}}); err != nil {
		t.Fatal(err)
	}
	if err := svc.EnsureDefault(ctx, other.ProjectID, "later_roles", "test"); err != nil {
		t.Fatal(err)
	}
	r, _ := svc.Get(ctx, other.ProjectID, col("later_roles"))
	if r == nil || r.Rules.Write != false {
		t.Errorf("role source provisioned writable: %+v", r)
	}
}

// A trusted server key bypasses rules inside its project; an ordinary key
// does not gain anything.
func TestARCH08TrustedKeyBypassesRules(t *testing.T) {
	c := c1Setup(t)
	c.rules(t, "vault", `{"read":false,"write":false}`)
	if r := c.create(t, "", "vault", "v1", map[string]interface{}{"x": 1}); r.Status != 403 {
		t.Errorf("ordinary key: %d", r.Status)
	}
	trusted := addKey(t, c.e, c.tn, `["read","write","delete"]`)
	mustExec(t, c.e, `UPDATE api_keys SET trusted_server=TRUE WHERE key_prefix=$1`, trusted[:12])
	h := map[string]string{"X-API-Key": trusted}
	if r := call(t, c.e, http.MethodPost, "/v1/database/collections/vault/documents", map[string]interface{}{"doc_id": "v1", "data": map[string]interface{}{"x": 1}}, h); r.Status != 201 {
		t.Errorf("trusted create: %d %s", r.Status, r.Raw)
	}
	if r := call(t, c.e, http.MethodGet, "/v1/database/collections/vault/documents", nil, h); r.Status != 200 || !docIDs(r)["v1"] {
		t.Errorf("trusted list: %d %s", r.Status, r.Raw)
	}
	if r := call(t, c.e, http.MethodGet, "/v1/database/collections/vault/documents/v1", nil, c.h(c.tokA)); r.Status != 403 {
		t.Errorf("user after trusted write: %d", r.Status)
	}
}

// Owner API for policies and modes: owner only; invalid expressions and
// policies that would make a role source user-writable are refused.
func TestARCH08SecurityOwnerAPI(t *testing.T) {
	c := c1Setup(t)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	dbs := dbService.NewDatabaseServices(c.e.db)
	securityRoutes.RegisterRoutes(app.Group("/api/v1"), authz.NewStore(c.e.db), projectRepository.NewProjectRepository(c.e.db), dbs.Rules, testSecret)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	defer app.Shutdown()
	se := &env{db: c.e.db, base: "http://" + ln.Addr().String(), client: c.e.client}
	base := "/api/v1/projects/" + c.tn.ProjectID.String() + "/security"
	owner := map[string]string{"Authorization": "Bearer " + c.tn.AdminJWT}
	stranger := newTenant(t, c.e)
	if r := call(t, se, http.MethodGet, base+"/policies", nil, map[string]string{"Authorization": "Bearer " + stranger.AdminJWT}); r.Status != 404 {
		t.Errorf("another developer: %d %s", r.Status, r.Raw)
	}
	r := call(t, se, http.MethodGet, base+"/policies", nil, owner)
	if r.Status != 200 {
		t.Fatalf("list policies: %d %s", r.Status, r.Raw)
	}
	if r := call(t, se, http.MethodPut, base+"/policies/users.read", map[string]interface{}{"expression": "admin"}, owner); r.Status != 400 || r.errCode() != "INVALID_POLICY" {
		t.Errorf("invalid expression: %d %s", r.Status, r.Raw)
	}
	if r := call(t, se, http.MethodPut, base+"/policies/not.a.policy", map[string]interface{}{"expression": true}, owner); r.Status != 404 {
		t.Errorf("unknown policy: %d %s", r.Status, r.Raw)
	}
	if r := call(t, se, http.MethodPut, base+"/policies/users.read", map[string]interface{}{"expression": "owner"}, owner); r.Status != 400 {
		t.Errorf("ownership in a service policy: %d %s", r.Status, r.Raw)
	}
	// Referencing a user-writable collection as role source is refused.
	c.rules(t, "crew", `{"read":"auth","write":"auth"}`)
	roleExpr := map[string]interface{}{"role": map[string]interface{}{"collection": "crew", "field": "role", "in": []string{"admin"}}}
	if r := call(t, se, http.MethodPut, base+"/policies/users.read", map[string]interface{}{"expression": roleExpr}, owner); r.Status != 422 || r.errCode() != "ROLE_SOURCE_NOT_PROTECTED" {
		t.Errorf("unprotected role source: %d %s", r.Status, r.Raw)
	}
	c.rules(t, "crew", `{"read":"auth","write":false}`)
	if r := call(t, se, http.MethodPut, base+"/policies/users.read", map[string]interface{}{"expression": roleExpr}, owner); r.Status != 200 {
		t.Errorf("protected role source: %d %s", r.Status, r.Raw)
	}
	// The stored policy now protects crew: making crew writable is refused.
	if _, err := dbs.Rules.Upsert(context.Background(), c.tn.ProjectID, strp("crew"), model.RuleSet{Read: "auth", Write: "auth"}); err == nil {
		t.Error("rules made a policy role source writable")
	}
	if r := call(t, se, http.MethodPut, base+"/modes/notifications", map[string]interface{}{"mode": "enforced"}, owner); r.Status != 200 {
		t.Errorf("set mode: %d %s", r.Status, r.Raw)
	}
	if r := call(t, se, http.MethodPut, base+"/modes/database", map[string]interface{}{"mode": "enforced"}, owner); r.Status != 400 {
		t.Errorf("unknown service: %d %s", r.Status, r.Raw)
	}
	if r := call(t, se, http.MethodGet, base+"/modes", nil, owner); r.Status != 200 || r.data()["notifications"] != "enforced" {
		t.Errorf("modes: %d %s", r.Status, r.Raw)
	}
}

// Review C findings F1-F4.
func TestARCH08ReviewFindings(t *testing.T) {
	c := c1Setup(t)
	svc := dbService.NewDatabaseServices(c.e.db).Rules
	ctx := context.Background()
	member := map[string]interface{}{"role": map[string]interface{}{"collection": "members", "field": "role", "in": []interface{}{"member"}}}
	admin := map[string]interface{}{"role": map[string]interface{}{"collection": "members", "field": "role", "in": []interface{}{"admin"}}}
	c.rules(t, "members", `{"read":"auth","write":false}`)
	c.rules(t, "admin_area", `{"read":`+c1Admin+`,"write":false}`)

	// F1: a role-only write rule containing "owner" is not protection.
	_, err := svc.Upsert(ctx, c.tn.ProjectID, strp("members"), model.RuleSet{Read: "auth", Write: false, Update: map[string]interface{}{"all": []interface{}{member, "owner"}}})
	var de *dbErrors.DatabaseError
	if !errors.As(err, &de) || de.Code != "ROLE_SOURCE_NOT_PROTECTED" {
		t.Errorf("F1 all(role, owner) on a role source: %v", err)
	}
	// F1: even a legitimate admin cannot rewrite their own role document.
	c.rules(t, "members", `{"read":"auth","create":`+c1Admin+`,"update":`+c1Admin+`,"delete":false}`)
	for _, u := range []*user{c.adminU, c.alice} {
		mustExec(t, c.e, `INSERT INTO db_documents(project_id,collection,doc_id,path,data,created_by) VALUES($1,'members',$2,'members/'||$2,'{"role":"member"}'::jsonb,'owner') ON CONFLICT DO NOTHING`, c.tn.ProjectID, u.ID.String())
	}
	mustExec(t, c.e, `UPDATE db_documents SET data='{"role":"admin"}'::jsonb WHERE project_id=$1 AND path='members/'||$2`, c.tn.ProjectID, c.adminU.ID.String())
	self := "/v1/database/collections/members/documents/" + c.adminU.ID.String()
	if r := call(t, c.e, http.MethodPatch, self, map[string]interface{}{"data": map[string]interface{}{"role": "superadmin"}}, c.h(c.tokAdmin)); r.Status != 403 {
		t.Errorf("F1 admin edits own role document: %d %s", r.Status, r.Raw)
	}
	other := "/v1/database/collections/members/documents/" + c.alice.ID.String()
	if r := call(t, c.e, http.MethodPatch, other, map[string]interface{}{"data": map[string]interface{}{"role": "teacher"}}, c.h(c.tokAdmin)); r.Status != 200 {
		t.Errorf("F1 admin edits another member: %d %s", r.Status, r.Raw)
	}
	if r := c.create(t, c.tokB, "members", c.bob.ID.String(), map[string]interface{}{"role": "admin"}); r.Status != 403 {
		t.Errorf("F1 bob creates own role document: %d", r.Status)
	}
	_ = admin

	// F2: a cursor on another user's document answers like a missing one.
	c.rules(t, "diary", `{"read":"owner","write":"owner"}`)
	c.create(t, c.tokA, "diary", "da", map[string]interface{}{"secret": 5})
	c.create(t, c.tokB, "diary", "db", map[string]interface{}{"secret": 7})
	q := func(cursor string) resp {
		return call(t, c.e, http.MethodPost, "/v1/database/query", map[string]interface{}{"collection": "diary", "start_after": map[string]interface{}{"document_id": cursor}}, c.h(c.tokA))
	}
	foreign, missing := q("db"), q("does-not-exist")
	if foreign.Status != missing.Status || foreign.errCode() != missing.errCode() {
		t.Errorf("F2 cursor oracle: foreign %d %s vs missing %d %s", foreign.Status, foreign.Raw, missing.Status, missing.Raw)
	}

	// F3: explain is dropped for non-trusted callers.
	r := call(t, c.e, http.MethodPost, "/v1/database/query", map[string]interface{}{"collection": "diary", "explain": true}, c.h(c.tokA))
	if r.Status != 200 || r.data()["explain"] != nil {
		t.Errorf("F3 explain for an end user: %d %s", r.Status, r.Raw)
	}

	// F4: a role document written by its own subject is listed for review.
	mustExec(t, c.e, `INSERT INTO db_documents(project_id,collection,doc_id,path,data,created_by) VALUES($1,'members',$2,'members/'||$2,'{"role":"admin"}'::jsonb,$2)`, c.tn.ProjectID, c.bob.ID.String())
	items, err := svc.RoleSourceReview(ctx, c.tn.ProjectID)
	found := false
	for _, it := range items {
		if it.Collection == "members" && it.DocID == c.bob.ID.String() {
			found = true
		}
		if it.DocID == c.alice.ID.String() {
			t.Errorf("F4 listed a document not written by its subject: %+v", it)
		}
	}
	if err != nil || !found {
		t.Errorf("F4 review: %v %+v", err, items)
	}
}
