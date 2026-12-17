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
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	project "superso.io/core/internal/modules/project/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

// Registry qualification is synthetic metadata only. No host/source/artifact,
// runtime worker or language execution is created by these fixtures.
func runtimeValidationFixture(t *testing.T) (*Store, Principal) {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	if err := core.NewRunner(db).Run(context.Background(), all); err != nil {
		t.Fatal(err)
	}
	var p Principal
	if err := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('m08@example.invalid','fixture','M08','m08') RETURNING id`).Scan(&p.DeveloperID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'M08','m08') RETURNING id`, p.DeveloperID).Scan(&p.ProjectID); err != nil {
		t.Fatal(err)
	}
	for language, profile := range fnruntime.Profiles() {
		if _, err := db.Exec(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES($1,$2,'synthetic-only',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','qualified',$3)`, "validate-"+language, language, profile.Family); err != nil {
			t.Fatal(err)
		}
	}
	return &Store{DB: db.DB}, p
}
func runtimeRequest(language string) RuntimeValidate {
	p := fnruntime.Profiles()[language]
	key := "validate-" + language
	raw, _ := json.Marshal(fnruntime.SourceManifest{RuntimeID: key, EntryPoint: "handler" + p.EntryExtension, DependencyManifest: p.DependencyManifest, Lockfile: p.Lockfile, Protocol: fnruntime.Protocol})
	return RuntimeValidate{RuntimeID: key, Manifest: raw}
}
func TestRuntimeValidationStaticProfilesAndNoExecutionState(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	ctx := context.Background()
	for language := range fnruntime.Profiles() {
		v, err := s.ValidateRuntime(ctx, p, uuid.New(), runtimeRequest(language))
		if err != nil || !v.Valid || v.Diagnostics == nil || len(v.Diagnostics) != 0 {
			t.Fatal(language, v, err)
		}
	}
	bad := runtimeRequest("javascript")
	bad.Manifest = bytes.ReplaceAll(bad.Manifest, []byte("handler.mjs"), []byte("../handler.mjs"))
	v, err := s.ValidateRuntime(ctx, p, uuid.New(), bad)
	if err != nil || v.Valid || len(v.Diagnostics) != 1 || v.Diagnostics[0].Path != "manifest" || strings.Contains(v.Diagnostics[0].Message, "../") {
		t.Fatal(v, err)
	}
	var n int
	if err = s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_functions)+(SELECT count(*) FROM functions_sources)+(SELECT count(*) FROM functions_builds)+(SELECT count(*) FROM functions_workers)`).Scan(&n); err != nil || n != 0 {
		t.Fatal("validation created execution state", n, err)
	}
	if _, err = (*Store)(nil).ValidateRuntime(ctx, p, uuid.New(), runtimeRequest("javascript")); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}
func TestRuntimeValidationConcurrentReplayBodyAndRegistryBinding(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	ctx := context.Background()
	key := uuid.New()
	req := runtimeRequest("javascript")
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := s.ValidateRuntime(ctx, p, key, req)
			if e == nil && !v.Valid {
				e = errors.New("invalid replay")
			}
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var n int
	s.DB.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE operation='M08'`).Scan(&n)
	if n != 1 {
		t.Fatal("duplicate cache", n)
	}
	changed := req
	changed.Manifest = bytes.ReplaceAll(req.Manifest, []byte("handler.mjs"), []byte("other.mjs"))
	if _, err := s.ValidateRuntime(ctx, p, key, changed); !errors.Is(err, ErrConflict) {
		t.Fatal("changed body replay", err)
	}
	for _, statement := range []string{`UPDATE functions_runtimes SET status='revoked' WHERE language='javascript'`, `UPDATE functions_runtimes SET status='disabled' WHERE language='javascript'`, `UPDATE functions_runtimes SET status='qualified',image_digest=repeat('c',64) WHERE language='javascript'`} {
		if _, err := s.DB.Exec(statement); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ValidateRuntime(ctx, p, key, req); !errors.Is(err, ErrRuntimeUnsupported) {
			t.Fatal("registry changed replay accepted", err)
		}
	}
}
func TestRuntimeValidationCacheCorruptionAndExpiry(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	ctx := context.Background()
	req := runtimeRequest("javascript")
	for _, mutation := range []string{`'null'::jsonb`, `'{}'::jsonb`, `response_metadata #- '{validation,valid}'`, `jsonb_set(response_metadata,'{validation,diagnostics}','null')`, `jsonb_set(response_metadata,'{validation,valid}','false')`, `response_metadata || '{"unknown":1}'::jsonb`} {
		key := uuid.New()
		if _, err := s.ValidateRuntime(ctx, p, key, req); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=`+mutation+` WHERE operation='M08' AND key=$1`, key); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ValidateRuntime(ctx, p, key, req); !errors.Is(err, ErrUnavailable) {
			t.Fatal("corrupt cache accepted", mutation, err)
		}
		if _, err := s.DB.Exec(`UPDATE functions_idempotency SET expires_at=clock_timestamp()-interval '1 second' WHERE operation='M08' AND key=$1`, key); err != nil {
			t.Fatal(err)
		}
		if v, err := s.ValidateRuntime(ctx, p, key, req); err != nil || !v.Valid {
			t.Fatal("expired cache not replaced", v, err)
		}
	}
	// Missing required false is not equivalent to explicit valid:false.
	req.Manifest = bytes.ReplaceAll(req.Manifest, []byte("handler.mjs"), []byte("handler.py"))
	key := uuid.New()
	if v, err := s.ValidateRuntime(ctx, p, key, req); err != nil || v.Valid {
		t.Fatal(v, err)
	}
	if _, err := s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=response_metadata #- '{validation,valid}' WHERE key=$1`, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ValidateRuntime(ctx, p, key, req); !errors.Is(err, ErrUnavailable) {
		t.Fatal("omitted false accepted", err)
	}
}
func TestRuntimeValidationCurrentOwnerAndProjectFenceBeforeReplay(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	ctx := context.Background()
	req := runtimeRequest("javascript")
	key := uuid.New()
	if _, err := s.ValidateRuntime(ctx, p, key, req); err != nil {
		t.Fatal(err)
	}
	for _, foreign := range []Principal{{p.ProjectID, uuid.New()}, {uuid.New(), p.DeveloperID}} {
		if _, err := s.ValidateRuntime(ctx, foreign, key, req); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
	}
	if _, err := s.DB.Exec(`UPDATE projects SET is_archived=true WHERE id=$1`, p.ProjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ValidateRuntime(ctx, p, key, req); !errors.Is(err, ErrConflict) {
		t.Fatal("archived replay", err)
	}
	if _, err := s.DB.Exec(`UPDATE projects SET is_archived=false WHERE id=$1`, p.ProjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, p.ProjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ValidateRuntime(ctx, p, key, req); !errors.Is(err, ErrConflict) {
		t.Fatal("fenced replay", err)
	}
}
func TestRuntimeValidationNativeHTTPRequiredAndStrictSchema(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("m08-synthetic-key-", 3)
	token, err := pkgauth.GenerateToken(p.DeveloperID, "m08@example.invalid", "admin", secret)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	router := app.Group("/api/v1")
	router.Use("/projects/:projectId/functions", NoStore, rejectEncodedBody, middleware.JWTProtected(secret), ownerRequestLimit(s.DB))
	registerRuntimeValidate(router, s)
	good, _ := json.Marshal(runtimeRequest("javascript"))
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/runtimes/validate"
	cases := []struct {
		name, body, mime, key, origin, query, encoding, auth string
		status                                               int
	}{
		{name: "valid-static-only", body: string(good), status: 200},
		{name: "missing-key", body: string(good), key: "missing", status: 400},
		{name: "missing-owner", body: string(good), auth: "missing", status: 401},
		{name: "foreign-origin", body: string(good), origin: "https://foreign.invalid", status: 403},
		{name: "wrong-mime", body: string(good), mime: "text/plain", status: 415},
		{name: "query", body: string(good), query: "?limit=1", status: 400},
		{name: "encoded", body: string(good), encoding: "gzip", status: 415},
		{name: "unknown-top", body: strings.Replace(string(good), `"runtime_id":`, `"extra":1,"runtime_id":`, 1), status: 400},
		{name: "nested-alias", body: strings.Replace(string(good), `"entry_point":`, `"Entry_point":`, 1), status: 400},
		{name: "nested-null", body: strings.Replace(string(good), `"entry_point":"handler.mjs"`, `"entry_point":null`, 1), status: 400},
		{name: "nested-duplicate", body: strings.Replace(string(good), `"entry_point":`, `"entry_point":"other.mjs","entry_point":`, 1), status: 400},
		{name: "missing-manifest", body: `{"runtime_id":"validate-javascript"}`, status: 400},
		{name: "unequal-runtime", body: strings.Replace(string(good), `"runtime_id":"validate-javascript"`, `"runtime_id":"validate-python"`, 1), status: 400},
		{name: "unsupported", body: strings.ReplaceAll(string(good), "validate-javascript", "unknown-runtime"), status: 422},
		{name: "static-diagnostic", body: strings.Replace(string(good), "handler.mjs", "handler.py", 1), status: 200},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", base+tt.query, strings.NewReader(tt.body))
			typ := tt.mime
			if typ == "" {
				typ = "application/json"
			}
			r.Header.Set("Content-Type", typ)
			if tt.auth != "missing" {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			if tt.key != "missing" {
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
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.status || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%d want%d %s", resp.StatusCode, tt.status, b)
			}
			if tt.status == 200 {
				var wire struct {
					Data RuntimeValidation `json:"data"`
				}
				if json.Unmarshal(b, &wire) != nil || wire.Data.Diagnostics == nil || wire.Data.Valid != (tt.name == "valid-static-only") {
					t.Fatal("invalid validation wire", string(b))
				}
			}
		})
	}
}

func TestRuntimeValidationEnvironmentCacheAndPrivateRowIntegrity(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	ctx := context.Background()
	req := runtimeRequest("javascript")
	key := uuid.New()
	if _, err := s.ValidateRuntime(ctx, p, key, req); err != nil {
		t.Fatal(err)
	}
	// No Functions resources exist, so platform relabeling is permitted. Cache
	// scope must follow current environment instead of reusing a stale label.
	if _, err := s.DB.Exec(`UPDATE functions_idempotency SET response_metadata='{}' WHERE key=$1`, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`UPDATE projects SET environment='production' WHERE id=$1`, p.ProjectID); err != nil {
		t.Fatal(err)
	}
	if v, err := s.ValidateRuntime(ctx, p, key, req); err != nil || !v.Valid {
		t.Fatal("old environment cache replayed", v, err)
	}
	var n int
	if err := s.DB.QueryRow(`SELECT count(DISTINCT environment) FROM functions_idempotency WHERE operation='M08' AND key=$1`, key).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if _, err := s.DB.Exec(`UPDATE functions_idempotency SET response_status=201 WHERE key=$1 AND environment='production'`, key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ValidateRuntime(ctx, p, key, req); !errors.Is(err, ErrUnavailable) {
		t.Fatal("wrong cache status accepted", err)
	}
}
func TestRuntimeValidationRejectsNoncanonicalRegistryDefinition(t *testing.T) {
	good := Runtime{ID: "validate-javascript", Language: "javascript", ToolchainVersion: "synthetic-only", ImageDigest: strings.Repeat("a", 64), AdapterDigest: strings.Repeat("b", 64), OS: "linux", Arch: "amd64", Protocol: fnruntime.Protocol, Status: "qualified", Capabilities: json.RawMessage(`[]`), Family: "node"}
	mutations := []func(*Runtime){func(r *Runtime) { r.Status = "disabled" }, func(r *Runtime) { r.Language = "unsupported" }, func(r *Runtime) { r.Family = "go" }, func(r *Runtime) { r.Protocol = "other" }, func(r *Runtime) { r.OS = "darwin" }, func(r *Runtime) { r.Arch = "other" }, func(r *Runtime) { r.ImageDigest = strings.Repeat("A", 64) }, func(r *Runtime) { r.AdapterDigest = "short" }, func(r *Runtime) { r.Capabilities = json.RawMessage(`{}`) }, func(r *Runtime) { r.ToolchainVersion = "" }}
	for _, change := range mutations {
		bad := good
		change(&bad)
		if _, err := runtimeDefinition(bad); !errors.Is(err, ErrRuntimeUnsupported) {
			t.Fatal("noncanonical definition accepted", err)
		}
	}
}
