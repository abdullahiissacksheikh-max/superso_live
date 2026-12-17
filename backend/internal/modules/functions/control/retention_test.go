package control

import (
	"context"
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
	"superso.io/core/internal/modules/functions/management"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
	pkgauth "superso.io/core/pkg/auth"
)

func retentionFixture(t *testing.T) (*Store, Principal, uuid.UUID) {
	t.Helper()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fn.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	var p Principal
	if e := db.QueryRow(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('retention@example.invalid','fixture','Retention','retention') RETURNING id`).Scan(&p.DeveloperID); e != nil {
		t.Fatal(e)
	}
	if e := db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Retention','retention') RETURNING id`, p.DeveloperID).Scan(&p.ProjectID); e != nil {
		t.Fatal(e)
	}
	var fid uuid.UUID
	if e := db.QueryRow(`WITH r AS (INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('retention','javascript','fixture',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','{}','disabled','node') RETURNING id) INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT $1,'development','retention',id,'draft' FROM r RETURNING id`, p.ProjectID).Scan(&fid); e != nil {
		t.Fatal(e)
	}
	return &Store{DB: db.DB}, p, fid
}

func TestRetentionDurablePolicyReplayAndCleanupEnqueue(t *testing.T) {
	s, p, fid := retentionFixture(t)
	ctx := context.Background()
	initial, e := s.GetRetention(ctx, p, fid)
	if e != nil || initial != (Retention{30, 5}) {
		t.Fatal("effective default", initial, e)
	}
	var count int
	s.DB.QueryRow(`SELECT count(*) FROM functions_operations`).Scan(&count)
	if count != 0 {
		t.Fatal("GET enqueued mutation")
	}
	if _, e = s.GetRetention(ctx, Principal{p.ProjectID, uuid.New()}, fid); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign owner", e)
	}
	if _, e = s.GetRetention(ctx, Principal{uuid.New(), p.DeveloperID}, fid); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign project", e)
	}
	key := uuid.New()
	req := Retention{7, 2}
	var wg sync.WaitGroup
	out := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := s.PutRetention(ctx, p, fid, key, req)
			if e == nil && v != req {
				e = errors.New("wrong replay")
			}
			out <- e
		}()
	}
	wg.Wait()
	close(out)
	for e := range out {
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.DB.QueryRow(`SELECT count(*) FROM functions_operations WHERE kind='retention_cleanup' AND state='pending' AND resource_id=$1`, fid).Scan(&count); e != nil || count != 1 {
		t.Fatal("duplicate cleanup", count, e)
	}
	if e = s.DB.QueryRow(`SELECT count(*) FROM functions_audit WHERE request_id=$1 AND resource_id IS NOT NULL`, key).Scan(&count); e != nil || count != 2 {
		t.Fatal("policy and operation audit", count, e)
	}
	var generation int
	if e = s.DB.QueryRow(`SELECT generation FROM functions_functions WHERE id=$1`, fid).Scan(&generation); e != nil || generation != 0 {
		t.Fatal("policy changed configuration CAS", e)
	}
	if _, e = s.PutRetention(ctx, p, fid, key, Retention{8, 2}); !errors.Is(e, ErrConflict) {
		t.Fatal("changed replay", e)
	}
	if _, e = s.PutRetention(ctx, p, fid, uuid.New(), Retention{90, 20}); e != nil {
		t.Fatal(e)
	}
	replay, e := s.PutRetention(ctx, p, fid, key, req)
	if e != nil || replay != req {
		t.Fatal("original replay", e)
	}
	current, e := s.GetRetention(ctx, p, fid)
	if e != nil || current != (Retention{90, 20}) {
		t.Fatal("replay rewrote current policy", e)
	}
	if _, e = s.DB.Exec(`UPDATE functions_functions SET state='deleting' WHERE id=$1`, fid); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PutRetention(ctx, p, fid, uuid.New(), req); !errors.Is(e, ErrNotFound) {
		t.Fatal("deleting mutation", e)
	}
	if _, e = s.GetRetention(ctx, p, fid); e != nil {
		t.Fatal("deleting read", e)
	}
	if _, e = s.DB.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, p.ProjectID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PutRetention(ctx, p, fid, key, req); !errors.Is(e, ErrConflict) {
		t.Fatal("delete fence replay", e)
	}
}

func TestRetentionTransactionRollbackAndStoredPolicyCorruption(t *testing.T) {
	s, p, fid := retentionFixture(t)
	ctx := context.Background()
	// Fail the final audit after policy, cleanup and replay writes: every write
	// must roll back together; no cleanup worker is simulated here.
	if _, e := s.DB.Exec(`CREATE FUNCTION retention_test_reject() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic audit failure'; END $$; CREATE TRIGGER retention_test_reject BEFORE INSERT ON functions_audit FOR EACH ROW EXECUTE FUNCTION retention_test_reject()`); e != nil {
		t.Fatal(e)
	}
	if _, e := s.PutRetention(ctx, p, fid, uuid.New(), Retention{7, 2}); e == nil {
		t.Fatal("audit failure ignored")
	}
	v, e := s.GetRetention(ctx, p, fid)
	if e != nil || v != defaultRetention {
		t.Fatal("policy escaped rollback", v, e)
	}
	var count int
	if e = s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_operations)+(SELECT count(*) FROM functions_idempotency)`).Scan(&count); e != nil || count != 0 {
		t.Fatal("operation or replay escaped rollback", count, e)
	}
	for _, raw := range []string{`null`, `{"unreferenced_days":7}`, `{"unreferenced_days":7,"successful_versions":2,"x":0}`, `{"unreferenced_days":7,"successful_versions":null}`, `{"unreferenced_days":6,"successful_versions":2}`} {
		if _, e = s.DB.Exec(`UPDATE functions_functions SET retention_policy=$2 WHERE id=$1`, fid, raw); e != nil {
			t.Fatal(e)
		}
		if _, e = s.GetRetention(ctx, p, fid); !errors.Is(e, ErrUnavailable) {
			t.Fatal("corrupt stored policy accepted", raw, e)
		}
	}
}

func TestRetentionNativeOwnerHTTPStrictContract(t *testing.T) {
	s, p, fid := retentionFixture(t)
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("retention-synthetic-key-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String() + "/retention"
	for _, tt := range []struct {
		name, method, path, body, token, origin string
		status                                  int
	}{
		{"get", "GET", base, "", token, "", 200},
		{"put", "PUT", base, `{"unreferenced_days":7,"successful_versions":2}`, token, "", 200},
		{"missing-owner", "GET", base, "", "", "", 401},
		{"foreign-origin", "PUT", base, `{"unreferenced_days":7,"successful_versions":2}`, token, "https://foreign.invalid", 403},
		{"case-alias", "PUT", base, `{"Unreferenced_days":7,"successful_versions":2}`, token, "", 400},
		{"duplicate", "PUT", base, `{"unreferenced_days":7,"unreferenced_days":8,"successful_versions":2}`, token, "", 400},
		{"null", "PUT", base, `{"unreferenced_days":7,"successful_versions":null}`, token, "", 400},
		{"missing", "PUT", base, `{"unreferenced_days":7}`, token, "", 400},
		{"lower-bound", "PUT", base, `{"unreferenced_days":6,"successful_versions":2}`, token, "", 400},
		{"query", "GET", base + "?limit=1", "", token, "", 400},
		{"get-body", "GET", base, `{}`, token, "", 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			r.Header.Set("Authorization", "Bearer "+tt.token)
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Idempotency-Key", uuid.NewString())
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			resp, e := app.Test(r)
			if e != nil {
				t.Fatal(e)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != tt.status || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%d want %d %s", resp.StatusCode, tt.status, b)
			}
		})
	}
}

func TestRetentionBoundsAndMissingDatabase(t *testing.T) {
	for _, r := range []Retention{{6, 2}, {91, 2}, {7, 1}, {7, 21}} {
		if !errors.Is(r.validate(), ErrInvalid) {
			t.Fatal(r)
		}
	}
	if _, e := (*Store)(nil).GetRetention(context.Background(), Principal{}, uuid.New()); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	if _, e := (*Store)(nil).PutRetention(context.Background(), Principal{}, uuid.New(), uuid.New(), defaultRetention); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
