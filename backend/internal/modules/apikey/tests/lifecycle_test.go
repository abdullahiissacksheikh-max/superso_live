// Package tests: API key lifecycle/enforcement and project archive/restore/
// delete integration suite. REAL admin routes (api keys, projects), REAL
// shared APIKeyMiddleware and realtime WebSocket upgrade check, REAL
// migrations and a REAL PostgreSQL database.
//
// Skipped unless MEDIA_TEST_DATABASE_URL points at a disposable database;
// refuses DATABASE_URL. Run with -p 1 when sharing the database.
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	aiMigrations "superso.io/core/internal/modules/ai/migrations"
	akHandler "superso.io/core/internal/modules/apikey/handler"
	apiKeyMigrations "superso.io/core/internal/modules/apikey/migrations"
	akRepo "superso.io/core/internal/modules/apikey/repository"
	akRoutes "superso.io/core/internal/modules/apikey/routes"
	akService "superso.io/core/internal/modules/apikey/service"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extauthMigrations "superso.io/core/internal/modules/extauth/migrations"
	mediaEngine "superso.io/core/internal/modules/media/engine"
	mediaMigrations "superso.io/core/internal/modules/media/migrations"
	mediaService "superso.io/core/internal/modules/media/service"
	notificationMigrations "superso.io/core/internal/modules/notification/migrations"
	paymentMigrations "superso.io/core/internal/modules/payment/migrations"
	projHandler "superso.io/core/internal/modules/project/handler"
	projectMigrations "superso.io/core/internal/modules/project/migrations"
	projRepo "superso.io/core/internal/modules/project/repository"
	projRoutes "superso.io/core/internal/modules/project/routes"
	projService "superso.io/core/internal/modules/project/service"
	rtMigrations "superso.io/core/internal/modules/realtime/migrations"
	rtRoutes "superso.io/core/internal/modules/realtime/sdk/routes"
	rtService "superso.io/core/internal/modules/realtime/service"
	storageMigrations "superso.io/core/internal/modules/storage/migrations"
	storageService "superso.io/core/internal/modules/storage/service"
	stripeMigrations "superso.io/core/internal/modules/stripe/migrations"
	"superso.io/core/internal/testsupport"
	pkgauth "superso.io/core/pkg/auth"
)

const secret = "apikey-lifecycle-integration-secret-0123456789"

type env struct {
	db      *database.DB
	base    string // app as wired in main.go (no trusted proxies)
	proxied string // same probes, 127.0.0.1 configured as trusted proxy (X-Real-IP)
	client  *http.Client
}

var (
	once   sync.Once
	envVal *env
	envErr error
)

func getEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("MEDIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set — API key lifecycle integration tests skipped")
	}
	if p := os.Getenv("DATABASE_URL"); p != "" && p == dsn {
		t.Fatal("refusing to run against DATABASE_URL")
	}
	once.Do(func() { envVal, envErr = setup(dsn) })
	if envErr != nil {
		t.Fatalf("setup: %v", envErr)
	}
	return envVal
}

func allMigrations() []migrations.Migration {
	all := []migrations.Migration{}
	all = append(all, adminMigrations.All...)
	all = append(all, projectMigrations.All...)
	all = append(all, apiKeyMigrations.All...)
	all = append(all, authMigrations.All[:4]...)
	all = append(all, extauthMigrations.All...)
	all = append(all, authMigrations.All[4:]...)
	all = append(all, dbMigrations.All...)
	all = append(all, rtMigrations.All...)
	all = append(all, mediaMigrations.All...)
	all = append(all, storageMigrations.All...)
	all = append(all, notificationMigrations.All...)
	all = append(all, paymentMigrations.All...)
	all = append(all, stripeMigrations.All...)
	all = append(all, aiMigrations.All...)
	return all
}

func listen(app *fiber.App) (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	go func() { _ = app.Listener(ln) }()
	return "http://" + ln.Addr().String(), nil
}

func probes(app *fiber.App, keys akRepo.APIKeyRepository) {
	ok := func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) }
	g := app.Group("/probe")
	g.Get("/read", extMiddleware.APIKeyMiddleware(keys, "read"), ok)
	g.Post("/write", extMiddleware.APIKeyMiddleware(keys, "write"), ok)
	g.Delete("/delete", extMiddleware.APIKeyMiddleware(keys, "delete"), ok)
}

func setup(dsn string) (*env, error) {
	db, err := database.Connect(dsn)
	if err != nil {
		return nil, err
	}
	testsupport.ConfigureDashboardAuth(db)
	if err := migrations.NewRunner(db).Run(context.Background(), allMigrations()); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	pRepo := projRepo.NewProjectRepository(db)
	keys := akRepo.NewAPIKeyRepository(db)

	// Services wired exactly as cmd/api/main.go does for project lifecycle.
	rtSvcs := rtService.NewRealtimeServices(db)
	mediaSvcs, err := mediaService.NewMediaServices(db, secret, mediaEngine.NetworkConfig{IncludeLoopback: true})
	if err != nil {
		return nil, err
	}
	storageSvcs := storageService.NewStorageServices(db)
	pSvc := projService.NewProjectService(pRepo)
	disconnect := projService.LifecycleStep{Name: "realtime connections", Run: func(_ context.Context, pid uuid.UUID) error {
		for _, cl := range rtSvcs.Hub().ListConnections(pid) {
			rtSvcs.Hub().DisconnectClient(pid, cl.ID)
		}
		return nil
	}}
	pSvc.SetLifecycleSteps([]projService.LifecycleStep{disconnect}, []projService.LifecycleStep{
		disconnect,
		{Name: "media sessions", Run: mediaSvcs.EndAllForProject},
		{Name: "stored objects", External: true, Run: func(ctx context.Context, pid uuid.UUID) error {
			res, err := storageSvcs.PurgeProjectObjects(ctx, pid)
			if err != nil {
				return err
			}
			if res.Failed > 0 {
				return fmt.Errorf("%d stored object(s) could not be removed (%s)", res.Failed, res.FirstError)
			}
			return nil
		}},
	})

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	api := app.Group("/api/v1")
	projRoutes.RegisterProjectRoutes(api, projHandler.NewProjectHandler(pSvc), secret)
	testCipher, err := akService.NewSecretCipher("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		return nil, err
	}
	akRoutes.RegisterAPIKeyRoutes(api, akHandler.NewAPIKeyHandler(akService.NewAPIKeyService(keys, pRepo, testCipher)), secret)
	rtRoutes.RegisterSDKRealtimeRoutes(app, rtSvcs, keys, secret)
	probes(app, keys)
	base, err := listen(app)
	if err != nil {
		return nil, err
	}

	// Trusted-proxy variant: same Fiber settings main.go applies when
	// TRUSTED_PROXIES=127.0.0.1 (header X-Real-IP).
	papp := fiber.New(fiber.Config{DisableStartupMessage: true,
		EnableTrustedProxyCheck: true, TrustedProxies: []string{"127.0.0.1"}, ProxyHeader: "X-Real-IP"})
	probes(papp, keys)
	proxied, err := listen(papp)
	if err != nil {
		return nil, err
	}
	return &env{db: db, base: base, proxied: proxied, client: &http.Client{Timeout: 20 * time.Second}}, nil
}

// ── fixtures & HTTP ───────────────────────────────────────────────────────────

type tenant struct {
	AdminJWT  string
	ProjectID uuid.UUID
	Name      string
}

func exec(t *testing.T, e *env, q string, args ...interface{}) {
	t.Helper()
	if _, err := e.db.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

func newTenant(t *testing.T, e *env) *tenant {
	t.Helper()
	admin, pid := uuid.New(), uuid.New()
	sfx := admin.String()[:8]
	exec(t, e, `INSERT INTO admins (id, username, email, password_hash, full_name) VALUES ($1,$2,$3,'x','Owner')`, admin, "ak"+sfx, "ak"+sfx+"@example.test")
	exec(t, e, `INSERT INTO projects (id, developer_id, name, slug) VALUES ($1,$2,$3,$4)`, pid, admin, "Proj "+sfx, "proj-"+sfx)
	tok, err := pkgauth.GenerateToken(admin, "ak"+sfx+"@example.test", "admin", secret)
	if err != nil {
		t.Fatal(err)
	}
	return &tenant{AdminJWT: tok, ProjectID: pid, Name: "Proj " + sfx}
}

type resp struct {
	Status       int
	CacheControl string
	Raw          string
	Body         map[string]interface{}
}

func (r resp) data() map[string]interface{} {
	d, _ := r.Body["data"].(map[string]interface{})
	return d
}
func (r resp) code() string {
	if e, ok := r.Body["error"].(map[string]interface{}); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

func do(t *testing.T, e *env, base, method, path string, body interface{}, h map[string]string) resp {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, base+path, rd)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range h {
		req.Header.Set(k, v)
	}
	res, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	r := resp{Status: res.StatusCode, CacheControl: res.Header.Get("Cache-Control"), Raw: string(raw)}
	_ = json.Unmarshal(raw, &r.Body)
	return r
}

func admin(t *testing.T, e *env, tn *tenant, method, path string, body interface{}) resp {
	t.Helper()
	return do(t, e, e.base, method, "/api/v1"+path, body, map[string]string{"Authorization": "Bearer " + tn.AdminJWT})
}

type key struct {
	ID    string
	Plain string
}

func createKey(t *testing.T, e *env, tn *tenant, body map[string]interface{}) key {
	t.Helper()
	if body["name"] == nil {
		body["name"] = "k"
	}
	r := admin(t, e, tn, "POST", "/projects/"+tn.ProjectID.String()+"/api-keys/", body)
	if r.Status != 201 && r.Status != 200 {
		t.Fatalf("create key %v: %d %s", body, r.Status, r.Raw)
	}
	if r.CacheControl != "no-store" {
		t.Fatal("secret issuance must prohibit HTTP caching")
	}
	d := r.data()
	ak, _ := d["api_key"].(map[string]interface{})
	pk, _ := d["plain_key"].(string)
	if pk == "" || ak == nil {
		t.Fatalf("create response: %s", r.Raw)
	}
	return key{ID: ak["id"].(string), Plain: pk}
}

// probe calls a probe route with the key; returns status and error code.
func probe(t *testing.T, e *env, base, perm, plain string, h map[string]string) (int, string) {
	t.Helper()
	method := map[string]string{"read": "GET", "write": "POST", "delete": "DELETE"}[perm]
	hh := map[string]string{"x-api-key": plain}
	for k, v := range h {
		hh[k] = v
	}
	r := do(t, e, base, method, "/probe/"+perm, nil, hh)
	return r.Status, r.code()
}

// ── Workstream 1: secret lifecycle ───────────────────────────────────────────

func TestSecretRevealOnceAndRotation(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 200 {
		t.Fatalf("new key: %d", s)
	}
	// Ordinary list and get responses show only the prefix.
	list := admin(t, e, tn, "GET", "/projects/"+tn.ProjectID.String()+"/api-keys/", nil)
	get := admin(t, e, tn, "GET", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID, nil)
	for _, r := range []resp{list, get} {
		if r.Status != 200 || strings.Contains(r.Raw, k.Plain) || strings.Contains(r.Raw, k.Plain[8:]) || strings.Contains(r.Raw, "key_hash") || strings.Contains(r.Raw, "plain_key") {
			t.Fatalf("ordinary response leaked secret material or failed: status %d", r.Status)
		}
	}
	// Editing metadata does not change the secret.
	upd := admin(t, e, tn, "PUT", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID,
		map[string]interface{}{"name": "renamed", "description": "d", "permissions": []string{"read"}})
	if upd.Status != 200 || strings.Contains(upd.Raw, k.Plain) {
		t.Fatalf("update: %d %s", upd.Status, upd.Raw)
	}
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 200 {
		t.Fatal("edit must not change the secret")
	}
	// Rotation: new secret works, old secret fails immediately.
	rot := admin(t, e, tn, "PUT", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID+"/rotate", nil)
	if rot.CacheControl != "no-store" {
		t.Fatal("rotation secret must prohibit HTTP caching")
	}
	newPlain, _ := rot.data()["plain_key"].(string)
	if rot.Status != 200 || newPlain == "" || newPlain == k.Plain {
		t.Fatalf("rotation failed or returned invalid secret: status %d", rot.Status)
	}
	if s, c := probe(t, e, e.base, "read", k.Plain, nil); s != 401 || c != "INVALID_API_KEY" {
		t.Fatalf("old secret after rotation: %d %s", s, c)
	}
	if s, _ := probe(t, e, e.base, "read", newPlain, nil); s != 200 {
		t.Fatal("rotated secret must work")
	}
	// Only a SHA-256 hash is stored.
	var stored string
	if err := e.db.QueryRowContext(context.Background(), `SELECT key_hash FROM api_keys WHERE id=$1`, k.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, newPlain) || len(stored) != 64 {
		t.Fatalf("stored value is not a sha256 hex hash")
	}
}

// ── Workstream 2: permissions ────────────────────────────────────────────────

func TestPermissionMatrixDocumentedHierarchy(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	// docs/auth.md hierarchical model: write ⊇ read; delete ⊇ write ⊇ read.
	for _, c := range []struct {
		perms []string
		want  [3]int // read, write, delete
	}{
		{[]string{"read"}, [3]int{200, 403, 403}},
		{[]string{"write"}, [3]int{200, 200, 403}},
		{[]string{"delete"}, [3]int{200, 200, 200}},
		{[]string{"read", "write"}, [3]int{200, 200, 403}},
		{[]string{"read", "delete"}, [3]int{200, 200, 200}},
		{[]string{"write", "delete"}, [3]int{200, 200, 200}},
		{[]string{"read", "write", "delete"}, [3]int{200, 200, 200}},
	} {
		k := createKey(t, e, tn, map[string]interface{}{"permissions": c.perms})
		for i, p := range []string{"read", "write", "delete"} {
			s, code := probe(t, e, e.base, p, k.Plain, nil)
			if s != c.want[i] || (s == 403 && code != "INSUFFICIENT_PERMISSIONS") {
				t.Errorf("%v on %s: %d %s (want %d)", c.perms, p, s, code, c.want[i])
			}
		}
	}
	for _, body := range []map[string]interface{}{
		{"name": "x", "permissions": []string{}},
		{"name": "x"},
		{"name": "x", "permissions": []string{"admin"}},
	} {
		if r := admin(t, e, tn, "POST", "/projects/"+tn.ProjectID.String()+"/api-keys/", body); r.Status != 422 && r.Status != 400 {
			t.Errorf("%v accepted: %d", body, r.Status)
		}
	}
	// Permission changes apply to the next request (no cache).
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"delete"}})
	if s, _ := probe(t, e, e.base, "delete", k.Plain, nil); s != 200 {
		t.Fatal(s)
	}
	admin(t, e, tn, "PUT", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID, map[string]interface{}{"name": "k", "permissions": []string{"read"}})
	if s, _ := probe(t, e, e.base, "delete", k.Plain, nil); s != 403 {
		t.Fatalf("downgraded key still deletes: %d", s)
	}
	if r := admin(t, e, tn, "PUT", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID, map[string]interface{}{"name": "k", "permissions": []string{}}); r.Status != 422 && r.Status != 400 {
		t.Fatalf("empty permissions on update accepted: %d", r.Status)
	}
}

// ── Workstreams 3/4: domains and IPs ─────────────────────────────────────────

func TestAllowedDomains(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"},
		"allowed_domains": []string{"https://App.Example.com/", "*.example.org"}})
	got := admin(t, e, tn, "GET", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID, nil).data()["allowed_domains"]
	if fmt.Sprint(got) != "[app.example.com *.example.org]" {
		t.Fatalf("not normalised: %v", got)
	}
	for _, c := range []struct {
		h    map[string]string
		want int
	}{
		{map[string]string{"Origin": "https://app.example.com"}, 200},
		{map[string]string{"Origin": "https://shop.example.org"}, 200},
		{map[string]string{"Referer": "https://app.example.com/page"}, 200},
		{map[string]string{"Origin": "https://evil.com"}, 403},
		{map[string]string{"Origin": "https://example.org"}, 403},
		{map[string]string{"Origin": "https://app.example.com.evil.com"}, 403},
		{map[string]string{"Origin": "null"}, 403},
		{nil, 403}, // no browser context: a domain-restricted key is a browser key
	} {
		if s, code := probe(t, e, e.base, "read", k.Plain, c.h); s != c.want || (s == 403 && code != "ORIGIN_NOT_ALLOWED") {
			t.Errorf("%v: %d %s", c.h, s, code)
		}
	}
	for _, bad := range []string{"*", "example.com:8080", "example.com/path", "a.*.b.com", "nodot"} {
		r := admin(t, e, tn, "POST", "/projects/"+tn.ProjectID.String()+"/api-keys/", map[string]interface{}{"name": "x", "permissions": []string{"read"}, "allowed_domains": []string{bad}})
		if r.Status != 422 && r.Status != 400 {
			t.Errorf("domain %q accepted: %d", bad, r.Status)
		}
	}
	open := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	if s, _ := probe(t, e, e.base, "read", open.Plain, map[string]string{"Origin": "https://anything.test"}); s != 200 {
		t.Fatal("empty domain list must be unrestricted")
	}
}

func TestAllowedIPsAndTrustedProxy(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	loop := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "allowed_ips": []string{"127.0.0.1"}})
	cidr := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "allowed_ips": []string{"127.0.0.0/8"}})
	other := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "allowed_ips": []string{"192.168.1.0/24", "2001:db8::/32"}})
	if s, _ := probe(t, e, e.base, "read", loop.Plain, nil); s != 200 {
		t.Fatalf("exact IP: %d", s)
	}
	if s, _ := probe(t, e, e.base, "read", cidr.Plain, nil); s != 200 {
		t.Fatalf("CIDR: %d", s)
	}
	if s, c := probe(t, e, e.base, "read", other.Plain, nil); s != 403 || c != "IP_NOT_ALLOWED" {
		t.Fatalf("out of range: %d %s", s, c)
	}
	// Untrusted client cannot spoof its address with forwarding headers.
	spoof := map[string]string{"X-Forwarded-For": "192.168.1.5", "X-Real-IP": "192.168.1.5"}
	if s, _ := probe(t, e, e.base, "read", other.Plain, spoof); s != 403 {
		t.Fatalf("spoofed header honoured without trusted proxy: %d", s)
	}
	// Behind a configured trusted proxy, its header is the client IP.
	if s, _ := probe(t, e, e.proxied, "read", other.Plain, map[string]string{"X-Real-IP": "192.168.1.5"}); s != 200 {
		t.Fatalf("trusted proxy header: %d", s)
	}
	if s, _ := probe(t, e, e.proxied, "read", other.Plain, map[string]string{"X-Real-IP": "10.9.9.9"}); s != 403 {
		t.Fatalf("trusted proxy, disallowed client: %d", s)
	}
	if s, _ := probe(t, e, e.proxied, "read", other.Plain, map[string]string{"X-Real-IP": "2001:db8::5"}); s != 200 {
		t.Fatalf("IPv6 via trusted proxy: %d", s)
	}
	got := admin(t, e, tn, "GET", "/projects/"+tn.ProjectID.String()+"/api-keys/"+other.ID, nil).data()["allowed_ips"]
	if fmt.Sprint(got) != "[192.168.1.0/24 2001:db8::/32]" {
		t.Fatalf("stored: %v", got)
	}
	for _, bad := range []string{"300.1.1.1", "10.0.0.0/33", "abc", "10.0.0"} {
		r := admin(t, e, tn, "POST", "/projects/"+tn.ProjectID.String()+"/api-keys/", map[string]interface{}{"name": "x", "permissions": []string{"read"}, "allowed_ips": []string{bad}})
		if r.Status != 422 && r.Status != 400 {
			t.Errorf("ip %q accepted: %d", bad, r.Status)
		}
	}
}

// ── Workstream 5: expiry ─────────────────────────────────────────────────────

func expiresAt(t *testing.T, e *env, id string) *time.Time {
	t.Helper()
	var v *time.Time
	if err := e.db.QueryRowContext(context.Background(), `SELECT expires_at FROM api_keys WHERE id=$1`, id).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestExpiryOptionsBoundaryAndKeep(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	never := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "expires_in": "never"})
	if expiresAt(t, e, never.ID) != nil {
		t.Fatal("never must have no expiry")
	}
	for in, days := range map[string]int{"30d": 30, "90d": 90} {
		before := time.Now().UTC()
		k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "expires_in": in})
		exp := expiresAt(t, e, k.ID)
		want := before.AddDate(0, 0, days)
		if exp == nil || exp.Before(want.Add(-time.Minute)) || exp.After(want.Add(time.Minute)) {
			t.Fatalf("%s: %v want ≈%v", in, exp, want)
		}
	}
	future := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	custom := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}, "expires_in": "custom", "expires_at": future.Format(time.RFC3339)})
	if exp := expiresAt(t, e, custom.ID); exp == nil || !exp.Equal(future) {
		t.Fatalf("custom: %v", exp)
	}
	for _, body := range []map[string]interface{}{
		{"expires_in": "custom", "expires_at": time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)},
		{"expires_in": "custom", "expires_at": "tomorrow"},
		{"expires_in": "custom"},
		{"expires_in": "7d"},
	} {
		body["name"], body["permissions"] = "x", []string{"read"}
		if r := admin(t, e, tn, "POST", "/projects/"+tn.ProjectID.String()+"/api-keys/", body); r.Status != 422 && r.Status != 400 {
			t.Errorf("%v accepted: %d", body, r.Status)
		}
	}
	// Server-side boundary (now >= expires_at is expired).
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	exec(t, e, `UPDATE api_keys SET expires_at = NOW() + INTERVAL '5 seconds' WHERE id=$1`, k.ID)
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 200 {
		t.Fatalf("just before expiry: %d", s)
	}
	exec(t, e, `UPDATE api_keys SET expires_at = NOW() - INTERVAL '1 millisecond' WHERE id=$1`, k.ID)
	r := do(t, e, e.base, "GET", "/probe/read", nil, map[string]string{"x-api-key": k.Plain})
	if r.Status != 401 || r.code() != "INVALID_API_KEY" || !strings.Contains(r.Raw, `"reason":"expired"`) {
		t.Fatalf("after expiry: %d %s", r.Status, r.Raw)
	}
	// Editing metadata (expires_in omitted → keep) never revives an expired key.
	before := expiresAt(t, e, k.ID)
	upd := admin(t, e, tn, "PUT", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID,
		map[string]interface{}{"name": "renamed", "permissions": []string{"read"}})
	if upd.Status != 200 || !expiresAt(t, e, k.ID).Equal(*before) {
		t.Fatalf("keep: %d %s", upd.Status, upd.Raw)
	}
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 401 {
		t.Fatal("expired key revived by metadata edit")
	}
	// An explicit new expiry is the only way to extend it.
	admin(t, e, tn, "PUT", "/projects/"+tn.ProjectID.String()+"/api-keys/"+k.ID,
		map[string]interface{}{"name": "renamed", "permissions": []string{"read"}, "expires_in": "30d"})
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 200 {
		t.Fatal("explicit new expiry should re-enable")
	}
	// Realtime WebSocket upgrade applies the same expiry rule.
	exec(t, e, `UPDATE api_keys SET expires_at = NOW() - INTERVAL '1 second' WHERE id=$1`, k.ID)
	ws := do(t, e, e.base, "GET", "/v1/realtime?api_key="+k.Plain, nil, map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ=="})
	if ws.Status != 401 || ws.code() != "API_KEY_INVALID" {
		t.Fatalf("realtime upgrade with expired key: %d %s", ws.Status, ws.Raw)
	}
}

// ── Workstream 6: archive / restore ──────────────────────────────────────────

func TestArchiveRestore(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	pid := tn.ProjectID.String()
	active := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	disabled := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	admin(t, e, tn, "PUT", "/projects/"+pid+"/api-keys/"+disabled.ID+"/status", map[string]interface{}{"is_active": false})
	expired := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	exec(t, e, `UPDATE api_keys SET expires_at = NOW() - INTERVAL '1 minute' WHERE id=$1`, expired.ID)
	exec(t, e, `INSERT INTO db_collections (project_id, path, name) VALUES ($1, 'kept', 'kept')`, tn.ProjectID)

	for i := 0; i < 2; i++ { // idempotent
		r := admin(t, e, tn, "POST", "/projects/"+pid+"/archive", nil)
		if r.Status != 200 || r.data()["is_archived"] != true || r.data()["status"] != "archived" {
			t.Fatalf("archive: %d %s", r.Status, r.Raw)
		}
	}
	if s, c := probe(t, e, e.base, "read", active.Plain, nil); s != 403 || c != "PROJECT_INACTIVE" {
		t.Fatalf("archived project key: %d %s", s, c)
	}
	ws := do(t, e, e.base, "GET", "/v1/realtime?api_key="+active.Plain, nil, map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ=="})
	if ws.Status != 403 || ws.code() != "PROJECT_INACTIVE" {
		t.Fatalf("realtime upgrade on archived project: %d %s", ws.Status, ws.Raw)
	}
	for i := 0; i < 2; i++ {
		r := admin(t, e, tn, "POST", "/projects/"+pid+"/restore", nil)
		if r.Status != 200 || r.data()["is_archived"] != false || r.data()["status"] != "active" {
			t.Fatalf("restore: %d %s", r.Status, r.Raw)
		}
	}
	if s, _ := probe(t, e, e.base, "read", active.Plain, nil); s != 200 {
		t.Fatal("restored project key must work")
	}
	if s, _ := probe(t, e, e.base, "read", disabled.Plain, nil); s != 401 {
		t.Fatal("restore must not re-enable a disabled key")
	}
	if s, _ := probe(t, e, e.base, "read", expired.Plain, nil); s != 401 {
		t.Fatal("restore must not revive an expired key")
	}
	var n int
	_ = e.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM db_collections WHERE project_id=$1`, tn.ProjectID).Scan(&n)
	if n != 1 {
		t.Fatalf("data not preserved through archive/restore: %d", n)
	}
	// Status edits keep is_archived consistent (no drift).
	exec(t, e, `UPDATE projects SET status='archived', is_archived=($1::text='archived') WHERE id=$2`, "archived", tn.ProjectID)
	if s, _ := probe(t, e, e.base, "read", active.Plain, nil); s != 403 {
		t.Fatal("status archived must block keys")
	}
	admin(t, e, tn, "POST", "/projects/"+pid+"/restore", nil)
	// Another developer cannot archive/restore/delete it.
	other := newTenant(t, e)
	for _, p := range []string{"/archive", "/restore"} {
		if r := do(t, e, e.base, "POST", "/api/v1/projects/"+pid+p, nil, map[string]string{"Authorization": "Bearer " + other.AdminJWT}); r.Status != 404 {
			t.Fatalf("cross-tenant %s: %d", p, r.Status)
		}
	}
	if r := do(t, e, e.base, "DELETE", "/api/v1/projects/"+pid, nil, map[string]string{"Authorization": "Bearer " + other.AdminJWT}); r.Status != 404 {
		t.Fatalf("cross-tenant delete: %d", r.Status)
	}
}

// ── Workstream 7: delete ─────────────────────────────────────────────────────

// projectTables lists every table with a project_id column (from the live
// schema, not a hand-written list).
func projectTables(t *testing.T, e *env) []string {
	t.Helper()
	rows, err := e.db.QueryContext(context.Background(), `
		SELECT table_name FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name = 'project_id'
		  AND table_name IN (SELECT table_name FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE')
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		_ = rows.Scan(&n)
		out = append(out, n)
	}
	return out
}

func countsFor(t *testing.T, e *env, tables []string, pid uuid.UUID) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, tb := range tables {
		var n int
		if err := e.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM `+tb+` WHERE project_id = $1`, pid).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", tb, err)
		}
		if n > 0 {
			out[tb] = n
		}
	}
	return out
}

// seedProject writes rows across every service for one project.
func seedProject(t *testing.T, e *env, pid uuid.UUID, admin uuid.UUID) {
	t.Helper()
	uid, sid, part := uuid.New(), uuid.New(), uuid.New()
	exec(t, e, `INSERT INTO auth_users (id, public_id, project_id, email, full_name, verified, provider) VALUES ($1,$2,$3,$4,'U',TRUE,'email')`, uid, "usr_"+uid.String()[:12], pid, uid.String()[:8]+"@example.test")
	exec(t, e, `INSERT INTO auth_activity (user_id, project_id, event_type) VALUES ($1,$2,'login')`, uid, pid)
	exec(t, e, `INSERT INTO auth_settings (project_id) VALUES ($1) ON CONFLICT DO NOTHING`, pid)
	exec(t, e, `INSERT INTO db_collections (project_id, path, name) VALUES ($1,'c','c')`, pid)
	exec(t, e, `INSERT INTO db_audit_logs (project_id, collection, operation) VALUES ($1,'c','create')`, pid)
	exec(t, e, `INSERT INTO rt_audit (project_id, event_type) VALUES ($1,'CONNECTED')`, pid)
	exec(t, e, `INSERT INTO live_sessions (id, project_id, title, created_by, status) VALUES ($1,$2,'S',$3,'ended')`, sid, pid, uuid.New())
	exec(t, e, `INSERT INTO live_session_events (session_id, project_id, event_type) VALUES ($1,$2,'session.created')`, sid, pid)
	exec(t, e, `INSERT INTO permission_audit_log (session_id, participant_id, project_id, action) VALUES ($1,$2,$3,'mute')`, sid, part, pid)
	exec(t, e, `INSERT INTO storage_buckets (id, project_id, name, provider) VALUES ($1,$2,'b','cloudinary')`, uuid.New(), pid)
	exec(t, e, `INSERT INTO notification_logs (project_id, channel, status) VALUES ($1,'email','sent')`, pid)
	exec(t, e, `INSERT INTO payment_logs (project_id, operation, status) VALUES ($1,'purchase','success')`, pid)
	exec(t, e, `INSERT INTO ai_usage_logs (project_id, provider, model) VALUES ($1,'openai','m')`, pid)
	exec(t, e, `INSERT INTO api_keys (project_id, name, created_by, key_prefix, key_hash, permissions) VALUES ($1,'k',$2,'sp_test_',$3,'["read"]'::jsonb)`, pid, admin, uuid.NewString()+uuid.NewString())
}

func adminOf(t *testing.T, e *env, pid uuid.UUID) uuid.UUID {
	var a uuid.UUID
	if err := e.db.QueryRowContext(context.Background(), `SELECT developer_id FROM projects WHERE id=$1`, pid).Scan(&a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestDeleteRemovesAllProjectDataOnly(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	seedProject(t, e, a.ProjectID, adminOf(t, e, a.ProjectID))
	seedProject(t, e, b.ProjectID, adminOf(t, e, b.ProjectID))
	k := createKey(t, e, a, map[string]interface{}{"permissions": []string{"read"}})
	tables := projectTables(t, e)
	if len(tables) < 60 {
		t.Fatalf("schema scan found only %d project tables", len(tables))
	}
	bBefore := countsFor(t, e, tables, b.ProjectID)
	if len(countsFor(t, e, tables, a.ProjectID)) < 10 {
		t.Fatal("seed did not reach enough tables")
	}

	r := admin(t, e, a, "DELETE", "/projects/"+a.ProjectID.String(), nil)
	if r.Status != 200 {
		t.Fatalf("delete: %d %s", r.Status, r.Raw)
	}
	if left := countsFor(t, e, tables, a.ProjectID); len(left) != 0 {
		t.Fatalf("project-owned rows remain: %v", left)
	}
	var exists bool
	_ = e.db.QueryRowContext(context.Background(), `SELECT EXISTS(SELECT 1 FROM projects WHERE id=$1)`, a.ProjectID).Scan(&exists)
	if exists {
		t.Fatal("project row remains")
	}
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 401 {
		t.Fatalf("deleted project's key still authenticates: %d", s)
	}
	if got := admin(t, e, a, "GET", "/projects/"+a.ProjectID.String(), nil); got.Status != 404 {
		t.Fatalf("old URL: %d", got.Status)
	}
	if again := admin(t, e, a, "DELETE", "/projects/"+a.ProjectID.String(), nil); again.Status != 404 {
		t.Fatalf("repeat delete: %d", again.Status)
	}
	// Other project and shared data untouched.
	if after := countsFor(t, e, tables, b.ProjectID); fmt.Sprint(after) != fmt.Sprint(bBefore) {
		t.Fatalf("other project changed: %v → %v", bBefore, after)
	}
	var admins int
	_ = e.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM admins WHERE id=$1`, adminOf(t, e, b.ProjectID)).Scan(&admins)
	if admins != 1 {
		t.Fatal("shared admin row affected")
	}
}

func TestDeleteFailsSafelyAndRetriesIdempotently(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	seedProject(t, e, a.ProjectID, adminOf(t, e, a.ProjectID))
	k := createKey(t, e, a, map[string]interface{}{"permissions": []string{"read"}})
	var bucket uuid.UUID
	_ = e.db.QueryRowContext(context.Background(), `SELECT id FROM storage_buckets WHERE project_id=$1`, a.ProjectID).Scan(&bucket)
	// An object whose provider cannot be reached (no provider configured).
	exec(t, e, `INSERT INTO storage_files (project_id, bucket_id, name, path, mime_type, size_bytes, checksum, provider, provider_id, provider_url)
		VALUES ($1,$2,'f.png','f.png','image/png',1,'00','cloudinary','folder/f','https://res.cloudinary.com/x/f')`, a.ProjectID, bucket)
	tables := projectTables(t, e)

	for i := 0; i < 2; i++ {
		r := admin(t, e, a, "DELETE", "/projects/"+a.ProjectID.String(), nil)
		if r.Status != 409 || r.code() != "PROJECT_DELETE_INCOMPLETE" || !strings.Contains(r.Raw, "stored objects") {
			t.Fatalf("attempt %d: %d %s", i, r.Status, r.Raw)
		}
	}
	// Nothing was deleted from the database, and the project is archived.
	if left := countsFor(t, e, tables, a.ProjectID); left["storage_files"] != 1 || left["auth_users"] != 1 {
		t.Fatalf("partial deletion happened: %v", left)
	}
	if s, c := probe(t, e, e.base, "read", k.Plain, nil); s != 403 || c != "PROJECT_INACTIVE" {
		t.Fatalf("project left usable during failed deletion: %d %s", s, c)
	}
	// Explicit override for the external step completes the deletion.
	r := admin(t, e, a, "DELETE", "/projects/"+a.ProjectID.String()+"?force_external=true", nil)
	if r.Status != 200 || !strings.Contains(r.Raw, "skipped_by_request") {
		t.Fatalf("forced delete: %d %s", r.Status, r.Raw)
	}
	if left := countsFor(t, e, tables, a.ProjectID); len(left) != 0 {
		t.Fatalf("rows remain: %v", left)
	}
}

// TestEveryProjectTableIsRemovedWithItsProject checks the live catalog: every
// table with a project_id column must be deleted with its project — by an
// ON DELETE CASCADE foreign key to projects, a cascading key to a parent that
// is itself removed with the project, or the explicit delete in
// project/repository Delete. A new table that breaks this fails here.
func TestEveryProjectTableIsRemovedWithItsProject(t *testing.T) {
	e := getEnv(t)
	// auth_sms_credit_reservations is billing history and is deliberately kept
	// after its project is deleted (auth_021).
	// Storage must purge provider objects before removing their locators.
	// A direct cascade here would discard recoverable work after an outage.
	var guarded int
	if err := e.db.QueryRowContext(context.Background(), `SELECT count(DISTINCT confrelid) FROM pg_constraint
 WHERE conrelid='public.storage_upload_intents'::regclass AND contype='f' AND confdeltype='r'
 AND confrelid IN ('public.storage_uploads'::regclass,'public.storage_provider_configs'::regclass)`).Scan(&guarded); err != nil || guarded != 2 {
		t.Fatalf("storage purge must guard sessions and destination records: %d %v", guarded, err)
	}
	explicit := map[string]bool{"storage_upload_intents": true, "permission_audit_log": true, "auth_sms_credit_reservations": true, "auth_sms_audit": true}
	rows, err := e.db.QueryContext(context.Background(), `
		SELECT c.table_name,
		       EXISTS (
		         SELECT 1 FROM pg_constraint k
		         JOIN pg_class t ON t.oid = k.conrelid
		         JOIN pg_class r ON r.oid = k.confrelid
		         WHERE t.relname = c.table_name AND k.contype = 'f' AND k.confdeltype = 'c'
		           AND (r.relname = 'projects'
		                OR EXISTS (SELECT 1 FROM information_schema.columns pc
		                           WHERE pc.table_schema='public' AND pc.table_name = r.relname AND pc.column_name='project_id'))
		       ) AS cascades
		FROM information_schema.columns c
		JOIN information_schema.tables tb ON tb.table_name = c.table_name AND tb.table_schema = 'public' AND tb.table_type = 'BASE TABLE'
		WHERE c.table_schema = 'public' AND c.column_name = 'project_id' AND c.table_name <> 'projects'
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var name string
		var cascades bool
		if err := rows.Scan(&name, &cascades); err != nil {
			t.Fatal(err)
		}
		n++
		if !cascades && !explicit[name] {
			t.Errorf("table %s has project_id but is not removed with its project", name)
		}
	}
	if n < 60 {
		t.Fatalf("catalog scan found only %d tables", n)
	}
}
