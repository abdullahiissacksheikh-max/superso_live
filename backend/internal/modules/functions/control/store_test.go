package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"superso.io/core/internal/middleware"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/management"
	projectdto "superso.io/core/internal/modules/project/dto"
	projecterr "superso.io/core/internal/modules/project/errors"
	projectrepo "superso.io/core/internal/modules/project/repository"
	pkgauth "superso.io/core/pkg/auth"
	"sync"
	"testing"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	media "superso.io/core/internal/modules/media/migrations"
	project "superso.io/core/internal/modules/project/migrations"
)

func TestDisposableControlTransactions(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	all = append(all, media.All...)
	if err := core.NewRunner(db).Run(ctx, all); err != nil {
		t.Fatal(err)
	}
	var owner, pid uuid.UUID
	if err := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('control@example.invalid','fixture','Control','control') RETURNING id`).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Control','control') RETURNING id`, owner).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v1','javascript','fixture',repeat('a',64),repeat('b',64),'linux','arm64','superso.functions/1','[]','qualified','node')`)
	if err != nil {
		t.Fatal(err)
	}
	signer, e := fncursor.New(bytes.Repeat([]byte{9}, 32))
	if e != nil {
		t.Fatal(e)
	}
	s := Store{DB: db.DB, Cursors: signer}
	p := Principal{pid, owner}
	key := uuid.New()
	req := Create{"hello", "fixture", "node-v1"}
	var wg sync.WaitGroup
	results := make(chan Function, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); f, e := s.CreateDraft(ctx, p, key, req); results <- f; errs <- e }()
	}
	wg.Wait()
	close(results)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	var id uuid.UUID
	for f := range results {
		if id == uuid.Nil {
			id = f.ID
		}
		if f.ID != id {
			t.Fatal("duplicate durable create")
		}
	}
	var n int
	for _, table := range []string{"functions_functions", "functions_audit", "functions_idempotency"} {
		if e := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); e != nil || n != 1 {
			t.Fatalf("%s rows=%d %v", table, n, e)
		}
	}
	req.Description = "changed"
	if _, e := s.CreateDraft(ctx, p, key, req); !errors.Is(e, ErrConflict) {
		t.Fatalf("idempotency conflict %v", e)
	}
	if _, e := s.Get(ctx, Principal{pid, uuid.New()}, id); !errors.Is(e, ErrNotFound) {
		t.Fatalf("foreign owner %v", e)
	}
	if _, e := s.Get(ctx, Principal{uuid.New(), owner}, id); !errors.Is(e, ErrNotFound) {
		t.Fatalf("foreign project %v", e)
	}
	if _, e := s.Get(ctx, p, id); e != nil {
		t.Fatal(e)
	}
	req.Name = "second"
	if _, e := s.CreateDraft(ctx, p, uuid.New(), req); e != nil {
		t.Fatal(e)
	}
	page, e := s.List(ctx, p, ListOptions{Limit: 1})
	if e != nil || len(page.Items) != 1 || !page.Page.HasMore || page.Page.NextCursor == nil {
		t.Fatalf("page %+v %v", page, e)
	}
	second, e := s.List(ctx, p, ListOptions{Limit: 1, Cursor: *page.Page.NextCursor})
	if e != nil || len(second.Items) != 1 || second.Page.HasMore || second.Items[0].ID == page.Items[0].ID {
		t.Fatalf("next page %+v %v", second, e)
	}
	if _, e := s.List(ctx, p, ListOptions{Limit: 1, Cursor: *page.Page.NextCursor, Search: "hello"}); !errors.Is(e, ErrInvalid) {
		t.Fatalf("unbound cursor %v", e)
	}

	// Runtime listing must honor canonical limit/filter/cursor instead of silently
	// treating a qualified registry as an unpaginated selector.
	if _, e := db.Exec(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v2','javascript','fixture',repeat('c',64),repeat('d',64),'linux','arm64','superso.functions/1','[]','qualified','node'),('node-disabled','javascript','fixture',repeat('e',64),repeat('f',64),'linux','arm64','superso.functions/1','[]','disabled','node')`); e != nil {
		t.Fatal(e)
	}
	rp, e := s.Runtimes(ctx, p, ListOptions{Limit: 1})
	if e != nil || len(rp.Items) != 1 || !rp.Page.HasMore || rp.Page.NextCursor == nil {
		t.Fatalf("runtime page %+v %v", rp, e)
	}
	rn, e := s.Runtimes(ctx, p, ListOptions{Limit: 1, Cursor: *rp.Page.NextCursor})
	if e != nil || len(rn.Items) != 1 || rn.Page.HasMore || rn.Items[0].ID == rp.Items[0].ID {
		t.Fatalf("runtime next %+v %v", rn, e)
	}
	rf, e := s.Runtimes(ctx, p, ListOptions{Limit: 20, Search: "node-v2", Sort: "created_at"})
	if e != nil || len(rf.Items) != 1 || rf.Items[0].ID != "node-v2" {
		t.Fatalf("runtime filter %+v %v", rf, e)
	}
	if _, e := s.Runtimes(ctx, p, ListOptions{Limit: 1, Cursor: *rp.Page.NextCursor, Search: "node-v2"}); !errors.Is(e, ErrInvalid) {
		t.Fatalf("runtime cursor binding %v", e)
	}
	if _, e := s.Runtimes(ctx, p, ListOptions{Limit: 20, Environment: "production"}); !errors.Is(e, ErrConflict) {
		t.Fatalf("runtime environment binding %v", e)
	}
	for _, key := range []string{"node-disabled", "node-unknown"} {
		r := Create{"unsupported", "", key}
		if _, e := s.CreateDraft(ctx, p, uuid.New(), r); !errors.Is(e, ErrRuntimeUnsupported) {
			t.Fatalf("unsupported runtime %s: %v", key, e)
		}
	}

	// Exercise actual native JWT/account middleware and SQL-backed handlers,
	// never a mock durable success. Synthetic fixture identities/keys only.
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := db.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	fixtureSecret := "functions-fixture-only-signing-material-not-a-deployed-secret"
	token, e := pkgauth.GenerateToken(owner, "control@example.invalid", "admin", fixtureSecret)
	if e != nil {
		t.Fatal(e)
	}
	var foreign uuid.UUID
	if e = db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('foreign@example.invalid','fixture','Foreign','foreign') RETURNING id`).Scan(&foreign); e != nil {
		t.Fatal(e)
	}
	foreignToken, e := pkgauth.GenerateToken(foreign, "foreign@example.invalid", "admin", fixtureSecret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	fixtureCustody, e := management.NewDedicatedKeys("http-fixture", make([]byte, 32), bytes.Repeat([]byte{1}, 32))
	if e != nil {
		t.Fatal(e)
	}
	RegisterOwner(app.Group("/api/v1"), Handler{&s}, ManagementHandler{&management.Store{DB: db.DB, Custody: fixtureCustody, Cursors: signer}}, fixtureSecret)
	request := func(method, path, body, auth string, key uuid.UUID) (int, []byte) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if key != uuid.Nil {
			r.Header.Set("Idempotency-Key", key.String())
		}
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, e := io.ReadAll(resp.Body)
		if e != nil {
			t.Fatal(e)
		}
		return resp.StatusCode, b
	}
	path := "/api/v1/projects/" + pid.String() + "/functions"
	for _, tc := range []struct {
		auth   string
		status int
	}{{"", 401}, {foreignToken, 404}, {token, 200}} {
		status, b := request("GET", path, "", tc.auth, uuid.Nil)
		if status != tc.status {
			t.Fatalf("native auth status=%d expected=%d body=%s", status, tc.status, b)
		}
	}
	httpKey := uuid.New()
	var firstID uuid.UUID
	for i := 0; i < 2; i++ {
		status, b := request("POST", path, `{"name":"http-fixture","runtime_id":"node-v1"}`, token, httpKey)
		if status != 201 {
			t.Fatalf("native create status=%d %s", status, b)
		}
		var reply struct {
			Data Function `json:"data"`
		}
		if json.Unmarshal(b, &reply) != nil || reply.Data.ID == uuid.Nil {
			t.Fatal("invalid function projection")
		}
		if i == 0 {
			firstID = reply.Data.ID
		} else if firstID != reply.Data.ID {
			t.Fatal("HTTP replay duplicated function")
		}
	}
	for _, sub := range []string{"/" + firstID.String(), "/runtimes?limit=1", "/runtimes/node-v1"} {
		status, b := request("GET", path+sub, "", token, uuid.Nil)
		if status != 200 {
			t.Fatalf("native read status=%d %s", status, b)
		}
	}
	status, b := request("POST", path, `{"name":"unsupported-http","runtime_id":"unknown-runtime"}`, token, uuid.New())
	if status != 422 {
		t.Fatalf("unsupported=%d %s", status, b)
	}

	// Static path ordering and wire-vs-plaintext caps must follow the canonical
	// contract even when runtime keys resemble dynamic management subresources.
	if _, e := db.Exec(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('configurations','javascript','fixture',repeat('a',64),repeat('b',64),'linux','arm64','superso.functions/1','[]','disabled','node')`); e != nil {
		t.Fatal(e)
	}
	status, b = request("GET", path+"/runtimes/configurations", "", token, uuid.Nil)
	if status != 200 {
		t.Fatalf("static runtime route collision %d %s", status, b)
	}
	status, b = request("GET", path+"/secrets", "", token, uuid.Nil)
	if status != 200 {
		t.Fatalf("static secrets route collision %d %s", status, b)
	}
	secretWire, _ := json.Marshal(map[string]string{"name": "HTTP_ESCAPED", "value": strings.Repeat("\x01", 16384)})
	if len(secretWire) <= 65536 {
		t.Fatal("fixture did not exceed old incorrect wire cap")
	}
	status, b = request("POST", path+"/secrets", string(secretWire), token, uuid.New())
	if status != 201 {
		t.Fatalf("valid escaped secret wire rejected %d", status)
	}
	var safe map[string]any
	if json.Unmarshal(b, &safe) != nil {
		t.Fatal("secret metadata invalid")
	}
	if strings.Contains(string(b), "ciphertext") || strings.Contains(string(b), "wrapped_key") || strings.Contains(string(b), "value") {
		t.Fatal("secret contents in response")
	}

	// Restore before the archive callback must never resurrect earlier authority.
	if _, e := db.Exec(`UPDATE functions_functions SET state='enabled',enabled=true WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	native := projectrepo.NewProjectRepository(db)
	if _, e := native.SetArchived(ctx, pid, owner, true, "archived"); e != nil {
		t.Fatal(e)
	}
	if _, e := native.SetArchived(ctx, pid, owner, false, "active"); e != nil {
		t.Fatal(e)
	}
	var enabled bool
	var epoch int64
	if e := db.QueryRow(`SELECT enabled,policy_epoch FROM functions_functions WHERE id=$1`, id).Scan(&enabled, &epoch); e != nil || enabled || epoch != 1 {
		t.Fatalf("archive/restore revived old authority enabled=%v epoch=%d err=%v", enabled, epoch, e)
	}

	// Common owner rate limits are enforced in real native JWT+SQL routing, with
	// retry metadata and no downstream fabricated response after exhaustion.
	for _, method := range []string{"GET", "POST"} {
		limited := false
		for i := 0; i < 125; i++ {
			body := ""
			key := uuid.Nil
			if method == "POST" {
				body = `{"name":"rate-fixture","runtime_id":"unqualified-runtime"}`
				key = uuid.New()
			}
			r := httptest.NewRequest(method, path, strings.NewReader(body))
			r.Header.Set("Authorization", "Bearer "+token)
			if body != "" {
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("Idempotency-Key", key.String())
			}
			reply, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			data, _ := io.ReadAll(reply.Body)
			reply.Body.Close()
			if reply.StatusCode == 429 {
				if reply.Header.Get("Retry-After") == "" || reply.Header.Get("Cache-Control") != "no-store" || !strings.Contains(string(data), "RATE_LIMITED") {
					t.Fatal("incomplete rate response")
				}
				limited = true
				break
			}
			expected := 200
			if method == "POST" {
				expected = 422
			}
			if reply.StatusCode != expected {
				t.Fatalf("unexpected prelimit status %d", reply.StatusCode)
			}
		}
		if !limited {
			t.Fatalf("%s owner rate never enforced", method)
		}
	}
	// Native project update shares the same project lock as Functions creation.
	update := &projectdto.UpdateProjectRequest{Name: "Control", Environment: "production", Region: "us", Timezone: "UTC", Color: "blue", Status: "active"}
	if _, e := projectrepo.NewProjectRepository(db).Update(ctx, pid, owner, update); !errors.Is(e, projecterr.ErrFunctionsPreventRelabel) {
		t.Fatalf("native relabel was not fenced: %v", e)
	}
	update.Environment = "development"
	if _, e := projectrepo.NewProjectRepository(db).Update(ctx, pid, owner, update); e != nil {
		t.Fatal("unchanged environment rejected", e)
	}
	if _, e := db.Exec(`UPDATE projects SET is_archived=true WHERE id=$1`, pid); e != nil {
		t.Fatal(e)
	}
	req.Name = "archived"
	if _, e := s.CreateDraft(ctx, p, uuid.New(), req); !errors.Is(e, ErrConflict) {
		t.Fatalf("archived admission %v", e)
	}

	lifecycle := Lifecycle{DB: db.DB}
	if e := lifecycle.RevokeProject(ctx, pid); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','synthetic-never-stored',repeat('a',64),0,'quarantined')`, pid); e != nil {
		t.Fatal(e)
	}
	if e := lifecycle.DeleteProject(ctx, pid); !errors.Is(e, ErrCleanupIncomplete) {
		t.Fatalf("missing private erasure was not blocked: %v", e)
	}
	if _, e := db.Exec(`UPDATE functions_objects SET state='deleted' WHERE project_id=$1`, pid); e != nil {
		t.Fatal(e)
	}
	if e := lifecycle.DeleteProject(ctx, pid); e != nil {
		t.Fatal("metadata-only lifecycle purge", e)
	}
	for _, table := range projectEraseOrder {
		var n int
		want := 0
		if table == "functions_operations" {
			want = 1
		}
		if e := db.QueryRow(`SELECT count(*) FROM `+table+` WHERE project_id=$1`, pid).Scan(&n); e != nil || n != want {
			t.Fatalf("tenant erasure %s count=%d err=%v", table, n, e)
		}
	}
	if e := lifecycle.DeleteProject(ctx, pid); e != nil {
		t.Fatal("retry purge", e)
	}
	if _, e := projectrepo.NewProjectRepository(db).SetArchived(ctx, pid, owner, false, "active"); !errors.Is(e, projecterr.ErrProjectDeletionFenced) {
		t.Fatalf("restore crossed durable delete fence: %v", e)
	}
	update.Status = "active"
	if _, e := projectrepo.NewProjectRepository(db).Update(ctx, pid, owner, update); !errors.Is(e, projecterr.ErrProjectDeletionFenced) {
		t.Fatalf("update crossed durable delete fence: %v", e)
	}
	if _, e := s.CreateDraft(ctx, p, uuid.New(), Create{"must-stay-denied", "", "node-v1"}); !errors.Is(e, ErrConflict) {
		t.Fatalf("create crossed durable delete fence: %v", e)
	}
	// A legitimate owner read can recreate platform-only accounting between
	// cleanup and final physical deletion; final deletion must absorb it.
	if _, e := db.Exec(`INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_metadata,expires_at) VALUES($1,'development',repeat('a',64),'internal_owner_rate_read',$2,repeat('b',64),'{}',clock_timestamp()+interval '1 minute')`, pid, uuid.New()); e != nil {
		t.Fatal(e)
	}
	if e := projectrepo.NewProjectRepository(db).Delete(ctx, pid, owner); e != nil {
		t.Fatal("native physical project delete", e)
	}
	if e := db.QueryRow(`SELECT count(*) FROM functions_runtimes`).Scan(&n); e != nil || n != 4 {
		t.Fatal("global runtimes removed", e, n)
	}
}

func TestProjectEraseCoversCanonicalTenantTables(t *testing.T) {
	b, e := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "SUPERSO_FUNCTIONS_RESEARCH", "schema.proposed.json"))
	if e != nil {
		t.Fatal(e)
	}
	var tables []struct {
		Name   string `json:"name"`
		Global bool   `json:"global_"`
	}
	if e = json.Unmarshal(b, &tables); e != nil {
		t.Fatal(e)
	}
	owned := map[string]bool{}
	for _, n := range projectEraseOrder {
		if owned[n] {
			t.Fatal("duplicate erase table")
		}
		owned[n] = true
	}
	for _, table := range tables {
		if owned[table.Name] == table.Global {
			t.Fatalf("incorrect erase ownership: %s", table.Name)
		}
	}
}
