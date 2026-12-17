package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/deletion"
	"superso.io/core/internal/modules/functions/management"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

func pointer[T any](v T) *T { return &v }
func TestNativeFunctionUpdateCASDisableAndReplay(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	var owner, pid uuid.UUID
	if e := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('update@example.invalid','fixture','Update','update') RETURNING id`).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Update','update') RETURNING id`, owner).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	for _, r := range []struct{ key, language, family string }{{"node-v1", "javascript", "node"}, {"node-v2", "typescript", "node"}, {"go-v1", "go", "go"}} {
		if _, e := db.Exec(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES($1,$2,'synthetic',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','qualified',$3)`, r.key, r.language, r.family); e != nil {
			t.Fatal(e)
		}
	}
	signer, e := fncursor.New(bytes.Repeat([]byte{6}, 32))
	if e != nil {
		t.Fatal(e)
	}
	s := &Store{DB: db.DB, Cursors: signer}
	p := Principal{pid, owner}
	f, e := s.CreateDraft(ctx, p, uuid.New(), Create{Name: "update-test", RuntimeID: "node-v1"})
	if e != nil {
		t.Fatal(e)
	}
	key := uuid.New()
	request := Update{ExpectedGeneration: 0, Description: pointer(strings.Repeat("界", 500))}
	first, e := s.Update(ctx, p, f.ID, key, request)
	if e != nil || first.Generation != 1 {
		t.Fatal("metadata update", e)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, text := range []string{"left", "right"} {
		wg.Add(1)
		go func(v string) {
			defer wg.Done()
			_, e := s.Update(ctx, p, f.ID, uuid.New(), Update{ExpectedGeneration: 1, Description: &v})
			results <- e
		}(text)
	}
	wg.Wait()
	close(results)
	ok, conflict := 0, 0
	for e := range results {
		if e == nil {
			ok++
		} else if errors.Is(e, ErrConflict) {
			conflict++
		} else {
			t.Fatal(e)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatal("CAS did not choose one writer")
	}
	disabled, e := s.Update(ctx, p, f.ID, uuid.New(), Update{ExpectedGeneration: 2, Enabled: pointer(false)})
	if e != nil || disabled.Enabled || disabled.State != "disabled" || disabled.Generation != 3 {
		t.Fatal("disable", e)
	}
	var epoch int
	if e := db.QueryRow(`SELECT policy_epoch FROM functions_functions WHERE id=$1`, f.ID).Scan(&epoch); e != nil || epoch != 1 {
		t.Fatal("disable did not fence epoch", e)
	}
	replay, e := s.Update(ctx, p, f.ID, key, request)
	if e != nil || replay.Generation != first.Generation || replay.Description != first.Description {
		t.Fatal("immutable replay", e)
	}
	if _, e = s.Update(ctx, p, f.ID, key, Update{ExpectedGeneration: 0, Description: pointer("changed")}); !errors.Is(e, ErrConflict) {
		t.Fatal("changed replay", e)
	}
	if _, e = s.Update(ctx, Principal{pid, uuid.New()}, f.ID, uuid.New(), Update{ExpectedGeneration: 3, Description: pointer("foreign")}); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign owner", e)
	}
	if _, e = s.Update(ctx, p, f.ID, uuid.New(), Update{ExpectedGeneration: 3, Enabled: pointer(true), Description: pointer("must roll back")}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("unqualified enable", e)
	}
	current, e := s.Get(ctx, p, f.ID)
	if e != nil || current.Generation != 3 || current.Description == "must roll back" {
		t.Fatal("failed enable mutated metadata", e)
	}
	if _, e = s.Update(ctx, p, f.ID, uuid.New(), Update{ExpectedGeneration: 3, RuntimeID: pointer("go-v1")}); !errors.Is(e, ErrRuntimeUnsupported) {
		t.Fatal("cross family", e)
	}
	current, e = s.Update(ctx, p, f.ID, uuid.New(), Update{ExpectedGeneration: 3, RuntimeID: pointer("node-v2")})
	if e != nil || current.RuntimeID != "node-v2" || current.Generation != 4 {
		t.Fatal("same family default", e)
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := db.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("fixture-only-update-key-", 2)
	token, e := pkgauth.GenerateToken(owner, "update@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: db.DB, Cursors: signer}}, secret)
	for _, tt := range []struct {
		body   string
		status int
	}{{`{"expected_generation":4,"description":"native patch"}`, 200}, {`{"expected_generation":5,"Description":"case alias"}`, 400}, {`{"expected_generation":5,"enabled":null}`, 400}, {`{"expected_generation":5}`, 400}, {`{"expected_generation":4,"enabled":false}`, 409}} {
		req := httptest.NewRequest("PATCH", "/api/v1/projects/"+pid.String()+"/functions/"+f.ID.String(), strings.NewReader(tt.body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.NewString())
		resp, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tt.status || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("patch=%d want%d %s", resp.StatusCode, tt.status, body)
		}
	}

	// Real owner HTTP deletion creates a durable draining operation, never a
	// fabricated physical purge; all native stores share this disposable DB.
	base := "/api/v1/projects/" + pid.String() + "/functions"
	deleteKey := uuid.NewString()
	call := func(method, path string) (int, []byte) {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Idempotency-Key", deleteKey)
		resp, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("missingno-store")
		}
		return resp.StatusCode, b
	}
	if status, _ := call("DELETE", base+"/"+f.ID.String()+"?expected_generation=5&expected_generation=5"); status != 400 {
		t.Fatal("duplicatedCASqueryaccepted", status)
	}
	if status, _ := call("DELETE", base+"/"+f.ID.String()+"?expected_generation=4"); status != 409 {
		t.Fatal("staleCASdeleteaccepted", status)
	}
	var operation deletion.Operation
	for i := 0; i < 2; i++ {
		status, b := call("DELETE", base+"/"+f.ID.String()+"?expected_generation=5")
		if status != 202 {
			t.Fatalf("drainresponse=%d %s", status, b)
		}
		var envelope struct {
			Data deletion.Operation `json:"data"`
		}
		if json.Unmarshal(b, &envelope) != nil || envelope.Data.State != "draining" || envelope.Data.Kind != "function_delete" {
			t.Fatal("fakepurgesuccess")
		}
		if i == 0 {
			operation = envelope.Data
		} else if operation.ID != envelope.Data.ID {
			t.Fatal("delete replaycreatednewoperation")
		}
	}
	if status, b := call("GET", base+"/operations/"+operation.ID.String()); status != 200 || !bytes.Contains(b, []byte(`"state":"draining"`)) {
		t.Fatal("durableoperationlookupfailed", status)
	}
	if status, b := call("GET", base+"/audit?limit=2"); status != 200 || bytes.Contains(b, []byte(`"metadata"`)) {
		t.Fatal("auditprojection/staticroutingfailed", status)
	}
	current, e = s.Get(ctx, p, f.ID)
	if e != nil || current.State != "deleting" || current.Enabled {
		t.Fatal("functiondrainnotpersisted", e)
	}
	if _, e = db.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, pid); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Update(ctx, p, f.ID, uuid.New(), Update{ExpectedGeneration: 5, Description: pointer("blocked")}); !errors.Is(e, ErrConflict) {
		t.Fatal("deletion fence", e)
	}
	if _, e = s.CreateDraft(ctx, p, uuid.New(), Create{Name: "fenced-new", RuntimeID: "node-v1"}); !errors.Is(e, ErrConflict) {
		t.Fatal("create bypassed fence", e)
	}
	var replayRows int
	if e = db.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND operation='M04'`, pid).Scan(&replayRows); e != nil || replayRows != 5 {
		t.Fatal("unexpected replay side effects", replayRows, e)
	}
}
func TestMissingMetadataDatabaseFailsClosed(t *testing.T) {
	var s *Store
	ctx := context.Background()
	p := Principal{uuid.New(), uuid.New()}
	calls := []func() error{func() error {
		_, e := s.CreateDraft(ctx, p, uuid.New(), Create{Name: "nil", RuntimeID: "node-v1"})
		return e
	}, func() error { _, e := s.Get(ctx, p, uuid.New()); return e }, func() error { _, e := s.List(ctx, p, ListOptions{Limit: 20}); return e }, func() error { _, e := s.Runtimes(ctx, p, ListOptions{Limit: 20}); return e }, func() error { _, e := s.Runtime(ctx, p, "node-v1"); return e }, func() error {
		_, e := s.Update(ctx, p, uuid.New(), uuid.New(), Update{Description: pointer("nil")})
		return e
	}}
	for _, call := range calls {
		if e := call(); !errors.Is(e, ErrUnavailable) {
			t.Fatal("missing DB not unavailable", e)
		}
	}
	if _, e := decodeCreate(bytes.Repeat([]byte("x"), 64)); e == nil {
		t.Fatal("invalid create")
	}
}
