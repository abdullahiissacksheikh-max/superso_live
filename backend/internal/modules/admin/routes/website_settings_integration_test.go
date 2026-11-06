package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/admin/websettings"
	"superso.io/core/pkg/auth"
)

func TestWebsiteSettingsLifecyclePostgres(t *testing.T) {
	dsn := os.Getenv("WEBSITE_SETTINGS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WEBSITE_SETTINGS_TEST_DATABASE_URL disposable local database required")
	}
	parsed, e := url.Parse(dsn)
	if e != nil || parsed.Host != "" || parsed.Query().Get("host") != "/tmp" || !strings.HasPrefix(parsed.Path, "/superso_website_test_") {
		t.Fatal("expected a disposable local database")
	}
	db, e := database.Connect(dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = migrations.NewRunner(db).Run(context.Background(), adminMigrations.All); e != nil {
		t.Fatal(e)
	}
	owner, developer := uuid.New(), uuid.New()
	middleware.ConfigureAccountLookup(func(_ context.Context, id uuid.UUID) (middleware.AccountState, error) {
		role := "developer"
		if id == owner {
			role = "super_admin"
		}
		return middleware.AccountState{Role: role, Status: "active"}, nil
	})
	defer middleware.ConfigureAccountLookup(nil)
	const secret = "website-settings-disposable-test-secret"
	ownerJWT, e := auth.GenerateToken(owner, "", "super_admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	developerJWT, e := auth.GenerateToken(developer, "", "super_admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterWebsiteSettingsRoutes(app.Group("/api/v1"), db, secret)
	request := func(method, path, token string, body any) (int, []byte, error) {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := app.Test(req)
		if err != nil {
			return 0, nil, err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		return res.StatusCode, data, err
	}
	check := func(method, path, token string, body any, want int, dst any) {
		t.Helper()
		status, raw, e := request(method, path, token, body)
		if e != nil || status != want {
			t.Fatalf("%s %s returned %d, want %d, %s, %v", method, path, status, want, raw, e)
		}
		if dst != nil {
			var envelope struct {
				Data json.RawMessage `json:"data"`
			}
			if e = json.Unmarshal(raw, &envelope); e != nil {
				t.Fatal(e)
			}
			if e = json.Unmarshal(envelope.Data, dst); e != nil {
				t.Fatal(e)
			}
		}
	}
	const api = "/api/v1/admin/website-settings"
	const public = "/api/v1/website-settings/login"
	var w websettings.Workspace
	var live websettings.PublicConfiguration
	check("GET", api, "", nil, 401, nil)
	check("GET", api, developerJWT, nil, 403, nil)
	check("POST", api+"/publish", developerJWT, map[string]any{}, 403, nil)
	check("PUT", public, ownerJWT, map[string]any{}, 405, nil)
	check("GET", api, ownerJWT, nil, 200, &w)
	check("GET", public, "", nil, 200, &live)
	if w.Revision != 1 || w.Published != nil || live.Settings != websettings.Defaults() {
		t.Fatal("wrong initial snapshots")
	}
	s := w.Draft
	s.Name = "Draft Studio"
	s.OwnerName = "Private owner"
	s.OwnerEmail = "private@example.test"
	s.OwnerIntro = "private intro"
	s.ContactLink = "https://example.test/private"
	avatar := uuid.New()
	logo := uuid.New()
	if _, e = db.Exec(`INSERT INTO website_login_assets(id,url) VALUES ($1,$2),($3,$4)`, avatar, "https://example.test/avatar.png", logo, "https://example.test/logo.png"); e != nil {
		t.Fatal(e)
	}
	s.OwnerAvatar = avatar.String()
	s.Logo = logo.String()
	payload := func() any { return map[string]any{"settings": s, "revision": w.Revision} }
	bad := s
	bad.ContactLink = "javascript:alert(1)"
	check("PUT", api, ownerJWT, map[string]any{"settings": bad, "revision": w.Revision}, 422, nil)
	bad = s
	bad.Logo = uuid.NewString()
	check("PUT", api, ownerJWT, map[string]any{"settings": bad, "revision": w.Revision}, 422, nil)
	check("PUT", api, ownerJWT, payload(), 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != "Superso Live" || len(live.Assets) != 0 || len(w.Assets) != 2 {
		t.Fatal("draft leaked or missing references")
	}
	check("POST", api+"/publish", ownerJWT, payload(), 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != s.Name || len(live.Assets) != 1 || live.Assets[logo.String()] == "" || live.Settings.OwnerName != "" || live.Settings.OwnerEmail != "" || live.Settings.OwnerIntro != "" || live.Settings.OwnerAvatar != "" || live.Settings.ContactLink != "" {
		t.Fatal("public projection exposed private data or omitted live content")
	}
	s.Name = "Published Studio"
	s.OwnerPublic = true
	check("POST", api+"/publish", ownerJWT, payload(), 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.OwnerEmail != s.OwnerEmail || len(live.Assets) != 2 {
		t.Fatal("explicit contact or image not public")
	}
	s.Name = "Discard this"
	check("PUT", api, ownerJWT, payload(), 200, &w)
	check("POST", api+"/discard", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	if w.Draft.Name != "Published Studio" {
		t.Fatal("discard did not restore live")
	}
	check("POST", api+"/restore", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != "Draft Studio" || live.Settings.OwnerPublic {
		t.Fatal("restore did not swap public snapshot")
	}
	// Two editors cannot silently overwrite one another.
	stale := payload()
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, _, err := request(http.MethodPut, api, ownerJWT, stale)
			if err != nil {
				t.Error(err)
			}
			codes <- code
		}()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatal(fmt.Sprintf("concurrent results %v, want one save and one conflict", counts))
	}
}
