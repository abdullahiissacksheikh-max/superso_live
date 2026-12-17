package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/admin/websettings"
	"superso.io/core/internal/modules/storage/provider/cloudinary"
	"superso.io/core/pkg/auth"
)

type websiteCloudinaryTransport func(*http.Request) (*http.Response, error)

func (fn websiteCloudinaryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestWebsiteSettingsLifecyclePostgres(t *testing.T) {
	dsn := os.Getenv("WEBSITE_SETTINGS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WEBSITE_SETTINGS_TEST_DATABASE_URL disposable local database required")
	}
	parsed, e := websiteSettingsWorkspaceDSN(dsn)
	if e != nil {
		t.Fatal("expected a disposable local database")
	}
	db, e := database.Connect(dsn)
	if e != nil {
		t.Fatal(e)
	}
	websiteSettingsWorkspaceServer(t, db, strings.TrimPrefix(parsed.Path, "/"))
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
	RegisterWebsiteAssetRoutes(app.Group("/api/v1"), db, secret, "test-cloud", cloudinary.New(cloudinary.Config{
		CloudName: "test-cloud", UploadPreset: "test-unsigned",
	}))
	// Exercise the real provider and multipart upload without writing to Cloudinary.
	providerStatus := http.StatusOK
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = websiteCloudinaryTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.String() != "https://api.cloudinary.com/v1_1/test-cloud/image/upload" {
			return nil, fmt.Errorf("unexpected Cloudinary request")
		}
		if err := req.ParseMultipartForm(2 << 20); err != nil {
			return nil, err
		}
		defer req.MultipartForm.RemoveAll()
		if req.FormValue("upload_preset") != "test-unsigned" || req.FormValue("api_key") != "" || req.FormValue("signature") != "" {
			return nil, fmt.Errorf("invalid unsigned Cloudinary parameters")
		}
		file, _, err := req.FormFile("file")
		if err != nil {
			return nil, err
		}
		defer file.Close()
		if _, err = png.Decode(file); err != nil {
			return nil, err
		}
		if providerStatus != http.StatusOK {
			body := `{"error":{"message":"fixture upload rejection"}}`
			return &http.Response{StatusCode: providerStatus, Body: io.NopCloser(strings.NewReader(body))}, nil
		}
		id := uuid.NewString()
		body := fmt.Sprintf(`{"public_id":%q,"secure_url":%q}`, id, "https://res.cloudinary.com/test-cloud/image/upload/"+id+".png")
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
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
	var imageData bytes.Buffer
	if err := png.Encode(&imageData, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	upload := func(contents []byte, want int, code string, purpose ...string) (id string) {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		file, err := form.CreateFormFile("file", "branding.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write(contents); err != nil {
			t.Fatal(err)
		}
		if err = form.Close(); err != nil {
			t.Fatal(err)
		}
		uploadPath := api + "/assets"
		if len(purpose) > 0 {
			uploadPath += "?purpose=" + purpose[0]
		}
		req := httptest.NewRequest(http.MethodPost, uploadPath, &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+ownerJWT)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("upload returned %d, want %d", res.StatusCode, want)
		}
		if want != http.StatusCreated {
			var failure struct {
				Error struct{ Code string }
			}
			if err := json.NewDecoder(res.Body).Decode(&failure); err != nil || failure.Error.Code != code {
				t.Fatalf("upload error code %q, want %q (%v)", failure.Error.Code, code, err)
			}
			return ""
		}
		var uploaded struct {
			Data struct{ ID, URL string }
		}
		err = json.NewDecoder(res.Body).Decode(&uploaded)
		if err != nil || uploaded.Data.ID == "" || !websiteCDNURL(uploaded.Data.URL, "test-cloud") {
			t.Fatalf("upload returned %d, want 201 with asset, %v", res.StatusCode, err)
		}
		return uploaded.Data.ID
	}
	for _, id := range []*string{&s.Logo, &s.AlternateLogo, &s.Icon, &s.BackgroundImage, &s.OwnerAvatar} {
		*id = upload(imageData.Bytes(), http.StatusCreated, "")
	}
	boundaryImage := make([]byte, websiteImageLimit)
	copy(boundaryImage, imageData.Bytes())
	s.BackgroundImage = upload(boundaryImage, http.StatusCreated, "")
	payload := func() any { return map[string]any{"settings": s, "revision": w.Revision} }
	bad := s
	bad.ContactLink = "javascript:alert(1)"
	check("PUT", api, ownerJWT, map[string]any{"settings": bad, "revision": w.Revision}, 422, nil)
	bad = s
	bad.Logo = uuid.NewString()
	check("PUT", api, ownerJWT, map[string]any{"settings": bad, "revision": w.Revision}, 422, nil)
	check("PUT", api, ownerJWT, payload(), 200, &w)
	check("GET", api, ownerJWT, nil, 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != "Superso Live" || len(live.Assets) != 0 || w.Draft != s || len(w.Assets) != 5 {
		t.Fatal("draft leaked or missing references")
	}
	check("POST", api+"/publish", ownerJWT, payload(), 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != s.Name || len(live.Assets) != 4 || live.Assets[s.Logo] == "" || live.Settings.OwnerName != "" || live.Settings.OwnerEmail != "" || live.Settings.OwnerIntro != "" || live.Settings.OwnerAvatar != "" || live.Settings.ContactLink != "" {
		t.Fatal("public projection exposed private data or omitted live content")
	}
	s.Name = "Published Studio"
	s.OwnerPublic = true
	check("POST", api+"/publish", ownerJWT, payload(), 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings != s || len(live.Assets) != 5 || live.Assets[s.OwnerAvatar] == "" {
		t.Fatal("explicit contact or image not public")
	}
	upload(make([]byte, websiteImageLimit+1), http.StatusRequestEntityTooLarge, "WEBSITE_IMAGE_TOO_LARGE")
	providerStatus = http.StatusBadRequest
	upload(imageData.Bytes(), http.StatusBadGateway, "WEBSITE_IMAGE_STORAGE_FAILED")
	providerStatus = http.StatusOK
	check("GET", api, ownerJWT, nil, 200, &w)
	check("GET", public, "", nil, 200, &live)
	if w.Draft != s || live.Settings != s || len(live.Assets) != 5 {
		t.Fatal("failed upload changed draft or published images")
	}
	previousMain := s.Logo
	s.Logo = upload(imageData.Bytes(), http.StatusCreated, "")
	s.AlternateLogo = ""
	check("PUT", api, ownerJWT, payload(), 200, &w)
	check("GET", public, "", nil, 200, &live)
	if w.Draft != s || live.Settings.Logo != previousMain || live.Settings.AlternateLogo == "" {
		t.Fatal("saving a replacement and removal changed public branding")
	}
	check("POST", api+"/publish", ownerJWT, payload(), 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings != s || live.Assets[s.Logo] == "" || live.Assets[previousMain] != "" {
		t.Fatal("publication did not apply image replacement and removal")
	}
	s.Name = "Discard this"
	check("PUT", api, ownerJWT, payload(), 200, &w)
	check("POST", api+"/discard", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	if w.Draft.Name != "Published Studio" {
		t.Fatal("discard did not restore live")
	}
	check("POST", api+"/restore", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != "Published Studio" || live.Settings.Logo != previousMain || live.Settings.AlternateLogo == "" {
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
	// The extension shares the existing snapshot, revision and asset infrastructure.
	check("GET", api, ownerJWT, nil, 200, &w)
	founderImage := upload(imageData.Bytes(), http.StatusCreated, "")
	projectImage := upload(imageData.Bytes(), http.StatusCreated, "")
	rich := w.Draft
	rich.OwnerPublic = false
	rich.Presentation = &websettings.Presentation{
		Hero:        websettings.Hero{Headline: "Build with a unified backend"},
		Founder:     websettings.Founder{Name: "Unpublished founder", Image: founderImage},
		Projects:    []websettings.FeaturedProject{{Name: "Unpublished project", Image: projectImage}, {Name: "Public example project", Visible: true}},
		SocialLinks: []websettings.PublicLink{{Label: "Hidden profile", URL: "https://example.test/hidden"}, {Label: "Public website", URL: "https://example.test", Visible: true}},
		Contact:     websettings.Contact{Email: "unpublished@example.test"},
	}
	richPayload := func() any { return map[string]any{"settings": rich, "revision": w.Revision} }
	check("PUT", api, ownerJWT, richPayload(), 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Presentation != nil {
		t.Fatal("draft presentation leaked")
	}
	check("GET", api, ownerJWT, nil, 200, &w)
	if w.Draft.Presentation.Founder.Name != "Unpublished founder" || w.Draft.Logo != rich.Logo {
		t.Fatal("draft extension or branding not persisted")
	}
	check("POST", api+"/publish", ownerJWT, richPayload(), 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	raw, _ := json.Marshal(live)
	for _, private := range []string{"Unpublished", "unpublished@example.test", "Hidden profile", founderImage, projectImage} {
		if bytes.Contains(raw, []byte(private)) {
			t.Fatal("hidden presentation data or assets leaked")
		}
	}
	if len(live.Settings.Presentation.Projects) != 1 || live.Settings.Presentation.Hero.Headline != rich.Presentation.Hero.Headline {
		t.Fatal("published public content missing")
	}
	// An older branding editor must not erase an extension it does not understand.
	legacy := rich
	legacy.Presentation = nil
	legacy.Description = "Legacy branding edit"
	check("PUT", api, ownerJWT, map[string]any{"settings": legacy, "revision": w.Revision}, 200, &w)
	if w.Draft.Presentation == nil || w.Draft.Presentation.Founder.Name != "Unpublished founder" {
		t.Fatal("legacy save erased extension")
	}
	rich = w.Draft
	rich.Presentation.Founder.Visible = true
	rich.Presentation.Contact.Visible = true
	check("POST", api+"/publish", ownerJWT, richPayload(), 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Presentation.Founder.Name != "Unpublished founder" || live.Assets[founderImage] == "" || live.Settings.Presentation.Contact.Email != "unpublished@example.test" {
		t.Fatal("explicitly published content or image missing")
	}
	rich.Presentation.Hero.Headline = "Discard this new presentation"
	check("PUT", api, ownerJWT, richPayload(), 200, &w)
	check("POST", api+"/discard", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	if w.Draft.Presentation.Hero.Headline != "Build with a unified backend" {
		t.Fatal("discard failed for nested content")
	}
	check("POST", api+"/restore", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Presentation.Founder.Name != "" || live.Assets[founderImage] != "" {
		t.Fatal("restoring hidden founder publication leaked private content")
	}

	// Independent favicon lifecycle, using the same authenticated upload and snapshots.
	check("GET", api, ownerJWT, nil, 200, &w)
	badFav := w.Draft
	normalImage := s.Logo
	badFav.Favicon = &normalImage
	check("PUT", api, ownerJWT, map[string]any{"settings": badFav, "revision": w.Revision}, 422, nil)
	var square bytes.Buffer
	png.Encode(&square, image.NewNRGBA(image.Rect(0, 0, 180, 180)))
	favicon := upload(square.Bytes(), 201, "", "favicon")
	upload([]byte{0, 0, 1, 0}, 422, "WEBSITE_FAVICON_INVALID", "favicon")
	var rectangle bytes.Buffer
	png.Encode(&rectangle, image.NewNRGBA(image.Rect(0, 0, 32, 48)))
	upload(rectangle.Bytes(), 422, "WEBSITE_FAVICON_INVALID", "favicon")
	custom := w.Draft
	custom.Favicon = &favicon
	check("PUT", api, ownerJWT, map[string]any{"settings": custom, "revision": w.Revision}, 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.FaviconID() != "" || live.Assets[favicon] != "" {
		t.Fatal("draft favicon leaked")
	}
	check("POST", api+"/publish", ownerJWT, map[string]any{"settings": custom, "revision": w.Revision}, 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.FaviconID() != favicon || !websettings.IsFaviconAsset(live.Assets[favicon]) {
		t.Fatal("favicon not published")
	}
	legacy = w.Draft
	legacy.Favicon = nil
	check("PUT", api, ownerJWT, map[string]any{"settings": legacy, "revision": w.Revision}, 200, &w)
	if w.Draft.FaviconID() != favicon {
		t.Fatal("legacy save erased favicon")
	}
	removed := w.Draft
	empty := ""
	removed.Favicon = &empty
	check("PUT", api, ownerJWT, map[string]any{"settings": removed, "revision": w.Revision}, 200, &w)
	check("POST", api+"/discard", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	if w.Draft.FaviconID() != favicon {
		t.Fatal("discard did not restore favicon")
	}
	check("POST", api+"/publish", ownerJWT, map[string]any{"settings": removed, "revision": w.Revision}, 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.FaviconID() != "" || live.Assets[favicon] != "" {
		t.Fatal("favicon removal not public")
	}
	check("POST", api+"/restore", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	if w.Published.FaviconID() != favicon {
		t.Fatal("restore lost favicon")
	}

	// Logo-only display and independent dimensions share the existing lifecycle.
	check("GET", api, ownerJWT, nil, 200, &w)
	logoOnly := w.Draft
	logoOnly.Name = ""
	logoOnly.Logo = s.Logo
	logoOnly.LogoDimensions = &websettings.LogoDimensions{HeaderWidth: 240, HeaderHeight: 64, LoginWidth: 360, LoginHeight: 96}
	check("PUT", api, ownerJWT, map[string]any{"settings": logoOnly, "revision": w.Revision}, 200, &w)
	if w.Draft.Name != "" || w.Draft.LogoDimensions.HeaderWidth != 240 {
		t.Fatal("logo controls not saved")
	}
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name == "" {
		t.Fatal("unpublished logo-only draft leaked")
	}
	check("POST", api+"/publish", ownerJWT, map[string]any{"settings": logoOnly, "revision": w.Revision}, 200, &w)
	live = websettings.PublicConfiguration{}
	check("GET", public, "", nil, 200, &live)
	if live.Settings.Name != "" || live.Assets[logoOnly.Logo] == "" || live.Settings.LogoDimensions.LoginWidth != 360 {
		t.Fatal("logo-only publication lost data")
	}
	invalidLogo := logoOnly
	invalidLogo.Logo = ""
	check("PUT", api, ownerJWT, map[string]any{"settings": invalidLogo, "revision": w.Revision}, 422, nil)
	invalidLogo.Logo = uuid.NewString()
	check("PUT", api, ownerJWT, map[string]any{"settings": invalidLogo, "revision": w.Revision}, 422, nil)
	legacyLogo := logoOnly
	legacyLogo.LogoDimensions = nil
	check("PUT", api, ownerJWT, map[string]any{"settings": legacyLogo, "revision": w.Revision}, 200, &w)
	if w.Draft.LogoDimensions == nil || w.Draft.LogoDimensions.LoginWidth != 360 {
		t.Fatal("legacy save erased dimensions")
	}
	check("POST", api+"/restore", ownerJWT, map[string]any{"revision": w.Revision}, 200, &w)
	if w.Published.Name == "" {
		t.Fatal("restore did not preserve prior identity")
	}

}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func websiteSettingsWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_website_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func websiteSettingsWorkspaceServer(t *testing.T, db *database.DB, expected string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var name, user, port, sockets string
	var unix bool
	err := db.QueryRowContext(ctx, `SELECT current_database(),current_user,inet_server_addr() IS NULL,current_setting('port'),current_setting('unix_socket_directories')`).Scan(&name, &user, &unix, &port, &sockets)
	if err != nil || name != expected || user != "postgres" || !unix || port != "55510" || sockets != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" {
		db.Close()
		t.Fatal("refusing unqualified workspace fixture server")
	}
}
func TestWebsiteSettingsWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_website_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := websiteSettingsWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_website_test_", "not_owned_", 1),
		strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("a", 31), 1),
		strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("A", 32), 1),
		strings.Replace(valid, "&port=55510", "", 1),
		strings.Replace(valid, "port=55510", "port=5432", 1),
		strings.Replace(valid, "user=postgres", "user=other", 1),
		strings.Replace(valid, "sslmode=disable", "sslmode=require", 1),
		valid + "&host=%2Ftmp",
		valid + "&user=postgres",
		valid + "&search_path=public",
		valid + "#fragment",
		valid + "&bad=%ZZ",
		valid + "&bad=x;y",
	} {
		if _, err := websiteSettingsWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
