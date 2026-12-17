package control

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/management"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

func TestNativeBuildRoutesDenyMissingQualificationAndForeignOwner(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	var owner, foreign, pid uuid.UUID
	for i, target := range []*uuid.UUID{&owner, &foreign} {
		if e := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES($1,'fixture','Build',$2) RETURNING id`, []string{"owner-build@example.invalid", "foreign-build@example.invalid"}[i], []string{"owner-build", "foreign-build"}[i]).Scan(target); e != nil {
			t.Fatal(e)
		}
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Build','build-native') RETURNING id`, owner).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	// A synthetic registry row permits draft metadata setup only. It does not
	// supply the independently qualified build policy or encrypted custody.
	if _, e := db.Exec(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v1','javascript','synthetic',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','qualified','node')`); e != nil {
		t.Fatal(e)
	}
	store := &Store{DB: db.DB}
	f, e := store.CreateDraft(ctx, Principal{ProjectID: pid, DeveloperID: owner}, uuid.New(), Create{Name: "native-build", RuntimeID: "node-v1"})
	if e != nil {
		t.Fatal(e)
	}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		err := db.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, err
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("synthetic-http-signing-key-", 2)
	token, e := pkgauth.GenerateToken(owner, "owner-build@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	foreignToken, e := pkgauth.GenerateToken(foreign, "foreign-build@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New(fiber.Config{DisablePreParseMultipartForm: true})
	app.Server().HeaderReceived = SourceRequestBudget
	RegisterOwner(app.Group("/api/v1"), Handler{store}, ManagementHandler{&management.Store{DB: db.DB}}, secret, &buildplane.Store{DB: db.DB})
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	for _, name := range []string{"main.mjs", "package.json", "package-lock.json"} {
		p, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		_, _ = io.WriteString(p, "trusted fixture; never executed")
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	typ, body := uploadFixture(t, archive.Bytes(), sourceManifestFixture, false)
	path := "/api/v1/projects/" + pid.String() + "/functions/" + f.ID.String()
	for _, tt := range []struct {
		auth string
		want int
	}{{"", 401}, {foreignToken, 404}, {token, 503}} {
		req := httptest.NewRequest("POST", path+"/sources", bytes.NewReader(body))
		req.Header.Set("Content-Type", typ)
		req.Header.Set("Idempotency-Key", uuid.NewString())
		if tt.auth != "" {
			req.Header.Set("Authorization", "Bearer "+tt.auth)
		}
		resp, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		payload, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tt.want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("upload status=%d want=%d", resp.StatusCode, tt.want)
		}
		if bytes.Contains(payload, []byte("trusted fixture")) {
			t.Fatal("source leaked in error")
		}
	}
	unknown := uuid.NewString()
	for _, tt := range []struct{ method, suffix, body string }{{"POST", "/builds", `{"source_id":"` + unknown + `"}`}, {"POST", "/sources/" + unknown + "/validate", ""}, {"POST", "/builds/" + unknown + "/cancel", `{"reason":"test"}`}, {"POST", "/builds/" + unknown + "/retry", `{"acknowledge_duplicate_risk":true}`}, {"GET", "/sources/" + unknown + "/content", ""}} {
		req := httptest.NewRequest(tt.method, path+tt.suffix, strings.NewReader(tt.body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.NewString())
		resp, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != 404 {
			t.Fatalf("%s status=%d want404", tt.suffix, resp.StatusCode)
		}
	}
	for _, table := range []string{"functions_sources", "functions_objects", "functions_builds", "functions_jobs"} {
		var n int
		if e := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); e != nil || n != 0 {
			t.Fatalf("denied route wrote %s", table)
		}
	}
}
