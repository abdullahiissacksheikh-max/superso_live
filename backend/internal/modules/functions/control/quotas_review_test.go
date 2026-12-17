package control

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"io"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/middleware"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/limits"
	"superso.io/core/internal/modules/functions/management"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	pkgauth "superso.io/core/pkg/auth"
	"testing"
)

func quotaReviewFixture(t *testing.T) (*Store, Principal) {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	var p Principal
	if e := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('quota-review@example.invalid','fixture','Review','quota-review') RETURNING id`).Scan(&p.DeveloperID); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Quota review','quota-review') RETURNING id`, p.DeveloperID).Scan(&p.ProjectID); e != nil {
		t.Fatal(e)
	}
	return &Store{DB: db.DB}, p
}
func TestReviewQuotaAuditHasCanonicalProjectResource(t *testing.T) {
	s, p := quotaReviewFixture(t)
	key := uuid.New()
	if _, e := s.PutQuotas(context.Background(), p, key, QuotaPut{2, 100, limits.DefaultStorageBytes, 1}); e != nil {
		t.Fatal(e)
	}
	var valid bool
	if e := s.DB.QueryRow(`SELECT resource_id IS NOT NULL AND resource_id=$2 FROM functions_audit WHERE project_id=$2 AND request_id=$1 AND action='quotas.update'`, key, p.ProjectID).Scan(&valid); e != nil || !valid {
		t.Fatal("M56 audit cannot satisfy required M59 Audit.resource_id", valid, e)
	}
}
func TestReviewQuotaReductionCountsAllLivePendingBuilds(t *testing.T) {
	s, p := quotaReviewFixture(t)
	ctx := context.Background()
	if _, e := s.PutQuotas(ctx, p, uuid.New(), QuotaPut{2, 100, limits.DefaultStorageBytes, 1}); e != nil {
		t.Fatal(e)
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := s.DB.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('quota-review','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','disabled','node') RETURNING id`)
	fid := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','quota-review',$2,'draft') RETURNING id`, p.ProjectID, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','synthetic-review-only',repeat('2',64),0,'verified') RETURNING id`, p.ProjectID)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, p.ProjectID, fid, object)
	for _, state := range []string{"leased", "queued"} {
		build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,$5,clock_timestamp()+interval '5 minutes') RETURNING id`, p.ProjectID, fid, source, runtime, state)
		if _, e := s.DB.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) VALUES($1,'development','build',$2,$3,$4,clock_timestamp(),clock_timestamp()+interval '5 minutes')`, p.ProjectID, fid, build, state); e != nil {
			t.Fatal(e)
		}
	}
	// SQL metadata fixture only: no physical worker or runtime acceptance.
	if _, e := s.PutQuotas(ctx, p, uuid.New(), QuotaPut{2, 1, limits.DefaultStorageBytes, 2}); !errors.Is(e, ErrConflict) {
		t.Fatal("lowered queue below the build admission service's existing live pending count", e)
	}
}

type quotaHTTPReview struct{ gets, puts int }

func (s *quotaHTTPReview) GetQuotas(context.Context, Principal) (Quotas, error) {
	s.gets++
	return Quotas{MaxConcurrency: 2, MaxQueue: 100, MaxStorageBytes: limits.DefaultStorageBytes, Revision: 1}, nil
}
func (s *quotaHTTPReview) PutQuotas(_ context.Context, _ Principal, _ uuid.UUID, r QuotaPut) (Quotas, error) {
	s.puts++
	return Quotas{MaxConcurrency: r.MaxConcurrency, MaxQueue: r.MaxQueue, MaxStorageBytes: r.MaxStorageBytes, Revision: 2}, nil
}
func TestReviewQuotaHTTPRejectsNoncanonicalInput(t *testing.T) {
	app := fiber.New()
	p := uuid.New()
	owner := uuid.New()
	fake := &quotaHTTPReview{}
	app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", owner); return c.Next() })
	registerQuotas(app, fake)
	valid := `{"max_concurrency":2,"max_queue":100,"max_storage_bytes":1073741824,"expected_revision":1}`
	cases := []struct {
		method, query, body, origin string
		want                        int
	}{
		{"GET", "", "", "", 200}, {"GET", "?x=1", "", "", 400}, {"GET", "", "{}", "", 400},
		{"PUT", "", valid, "", 200}, {"PUT", "?x=1", valid, "", 400},
		{"PUT", "", strings.Replace(valid, `"max_queue":100`, `"max_queue":100,"Max_queue":100`, 1), "", 400},
		{"PUT", "", strings.Replace(valid, `"max_queue":100`, `"max_queue":100,"max_queue":100`, 1), "", 400},
		{"PUT", "", strings.Replace(valid, `"max_queue":100`, `"max_queue":null`, 1), "", 400},
		{"PUT", "", valid, "https://untrusted.invalid", 403},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "http://localhost/projects/"+p.String()+"/functions/quotas"+c.query, strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.NewString())
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		resp, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != c.want {
			t.Fatalf("%s status%d want%d body%s", c.method, resp.StatusCode, c.want, b)
		}
		if c.want == 200 {
			var decoded map[string]any
			if json.Unmarshal(b, &decoded) != nil || decoded["success"] != true {
				t.Fatal("noncanonical response")
			}
		}
	}
	if fake.gets != 1 || fake.puts != 1 {
		t.Fatal("rejected input reached mutation service", fake.gets, fake.puts)
	}
}

func TestReviewQuotaNativeOwnerRouteAssembly(t *testing.T) {
	s, p := quotaReviewFixture(t)
	ctx := context.Background()
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var state middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&state.Email, &state.Role, &state.Status)
		return state, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	const secret = "quota-review-synthetic-signing-material-only"
	token, e := pkgauth.GenerateToken(p.DeveloperID, "quota-review@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	var foreign uuid.UUID
	if e = s.DB.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('foreign-quota@example.invalid','fixture','Foreign','foreign-quota') RETURNING id`).Scan(&foreign); e != nil {
		t.Fatal(e)
	}
	foreignToken, e := pkgauth.GenerateToken(foreign, "foreign-quota@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	path := "/api/v1/projects/" + p.ProjectID.String() + "/functions/quotas"
	request := func(method, url, body, token, origin string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Idempotency-Key", uuid.NewString())
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d want%d cache=%s: %s", resp.StatusCode, want, resp.Header.Get("Cache-Control"), raw)
		}
	}
	request("GET", path, "", "", "", 401)
	request("GET", path, "", foreignToken, "", 404)
	request("GET", path, "", token, "", 200)
	var count int
	if e = s.DB.QueryRowContext(ctx, `SELECT count(*) FROM functions_quotas WHERE project_id=$1`, p.ProjectID).Scan(&count); e != nil || count != 0 {
		t.Fatal("default GET created domain quota", count, e)
	}
	body := `{"max_concurrency":2,"max_queue":100,"max_storage_bytes":1073741824,"expected_revision":1}`
	request("PUT", path, body, token, "https://untrusted.invalid", 403)
	request("PUT", path, body, token, "", 200)
	if _, e = s.DB.Exec(`UPDATE admins SET status='inactive' WHERE id=$1`, p.DeveloperID); e != nil {
		t.Fatal(e)
	}
	request("GET", path, "", token, "", 403)
}
