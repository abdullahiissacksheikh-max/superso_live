package tests

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	akHandler "superso.io/core/internal/modules/apikey/handler"
	akRepo "superso.io/core/internal/modules/apikey/repository"
	akRoutes "superso.io/core/internal/modules/apikey/routes"
	akService "superso.io/core/internal/modules/apikey/service"
	projRepo "superso.io/core/internal/modules/project/repository"
)

func TestRepeatableCopySecretProtectionAndRotation(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	other := newTenant(t, e)
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	path := "/projects/" + tn.ProjectID.String() + "/api-keys/" + k.ID
	var hash string
	var cipher []byte
	if err := e.db.QueryRowContext(context.Background(), `SELECT key_hash,encrypted_secret FROM api_keys WHERE id=$1`, k.ID).Scan(&hash, &cipher); err != nil {
		t.Fatal(err)
	}
	wantHash := sha256.Sum256([]byte(k.Plain))
	if hash != hex.EncodeToString(wantHash[:]) || len(cipher) < 30 || bytes.Contains(cipher, []byte(k.Plain)) {
		t.Fatal("database must contain existing hash plus encrypted secret")
	}
	for i := 0; i < 3; i++ {
		r := admin(t, e, tn, "POST", path+"/copy", nil)
		if r.Status != 200 || r.CacheControl != "no-store" || r.data()["plain_key"] != k.Plain {
			t.Fatalf("copy %d failed: status %d", i, r.Status)
		}
	}
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 200 {
		t.Fatal("copy changed authentication")
	}
	for _, suffix := range []string{"", "/"} {
		r := admin(t, e, tn, "GET", path+suffix, nil)
		if r.Status == 200 && (strings.Contains(r.Raw, k.Plain) || strings.Contains(r.Raw, "encrypted_secret") || strings.Contains(r.Raw, hash)) {
			t.Fatal("ordinary response leaked secret material")
		}
	}
	for name, r := range map[string]resp{
		"missing JWT":   do(t, e, e.base, "POST", "/api/v1"+path+"/copy", nil, nil),
		"API key alone": do(t, e, e.base, "POST", "/api/v1"+path+"/copy", nil, map[string]string{"x-api-key": k.Plain}),
		"other owner":   admin(t, e, other, "POST", path+"/copy", nil),
		"wrong project": admin(t, e, other, "POST", "/projects/"+other.ProjectID.String()+"/api-keys/"+k.ID+"/copy", nil),
	} {
		if r.Status != 401 && r.Status != 404 {
			t.Errorf("%s unexpected status %d", name, r.Status)
		}
		if strings.Contains(r.Raw, k.Plain) || r.CacheControl != "no-store" {
			t.Errorf("%s secret/cache protection failed", name)
		}
	}
	// Rotation atomically replaces both hash and envelope, without metadata changes.
	r := admin(t, e, tn, "PUT", path+"/rotate", nil)
	newPlain, _ := r.data()["plain_key"].(string)
	if r.Status != 200 || newPlain == "" || newPlain == k.Plain {
		t.Fatal("rotation failed")
	}
	copied := admin(t, e, tn, "POST", path+"/copy", nil)
	if copied.Status != 200 || copied.data()["plain_key"] != newPlain {
		t.Fatal("copy did not return rotated secret")
	}
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 401 {
		t.Fatal("old key still authenticates")
	}
	if s, _ := probe(t, e, e.base, "read", newPlain, nil); s != 200 {
		t.Fatal("new key does not authenticate")
	}
	// Hash-only legacy keys remain usable, are never invented/recovered, upgrade on explicit rotation.
	exec(t, e, `UPDATE api_keys SET encrypted_secret=NULL WHERE id=$1`, k.ID)
	legacy := admin(t, e, tn, "POST", path+"/copy", nil)
	if legacy.Status != 409 || !strings.Contains(legacy.Raw, "Rotate it once") {
		t.Fatal("legacy key must explain one-time rotation")
	}
	if s, _ := probe(t, e, e.base, "read", newPlain, nil); s != 200 {
		t.Fatal("legacy auth changed")
	}
	rot := admin(t, e, tn, "PUT", path+"/rotate", nil)
	if rot.Status != 200 || admin(t, e, tn, "POST", path+"/copy", nil).data()["plain_key"] != rot.data()["plain_key"] {
		t.Fatal("explicit legacy rotation must enable copying")
	}
	// Tampering fails closed while one-way hash authentication still works.
	exec(t, e, `UPDATE api_keys SET encrypted_secret=$1 WHERE id=$2`, cipher, k.ID)
	bad := admin(t, e, tn, "POST", path+"/copy", nil)
	if bad.Status != 503 || strings.Contains(bad.Raw, k.Plain) || strings.Contains(bad.Raw, "cipher") {
		t.Fatal("tamper failure must be generic")
	}
}

func TestMissingEncryptionConfigurationFailsClosed(t *testing.T) {
	e := getEnv(t)
	tn := newTenant(t, e)
	k := createKey(t, e, tn, map[string]interface{}{"permissions": []string{"read"}})
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	akRoutes.RegisterAPIKeyRoutes(app.Group("/api/v1"), akHandler.NewAPIKeyHandler(akService.NewAPIKeyService(akRepo.NewAPIKeyRepository(e.db), projRepo.NewProjectRepository(e.db))), secret)
	base, err := listen(app)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	root := "/api/v1/projects/" + tn.ProjectID.String() + "/api-keys/"
	headers := map[string]string{"Authorization": "Bearer " + tn.AdminJWT}
	for _, tc := range []struct {
		method, path string
		body         interface{}
	}{
		{"POST", root, map[string]interface{}{"name": "disabled-encryption", "permissions": []string{"read"}}},
		{"PUT", root + k.ID + "/rotate", nil}, {"POST", root + k.ID + "/copy", nil},
	} {
		r := do(t, e, base, tc.method, tc.path, tc.body, headers)
		if r.Status != 503 {
			t.Errorf("unconfigured %s: status %d", tc.method, r.Status)
		}
	}
	if s, _ := probe(t, e, e.base, "read", k.Plain, nil); s != 200 {
		t.Fatal("failed rotate must preserve old auth")
	}
	if r := do(t, e, base, "GET", root, nil, headers); r.Status != 200 {
		t.Fatal("list must work without encryption config")
	}
	var count int
	if err := e.db.QueryRowContext(context.Background(), `SELECT count(*) FROM api_keys WHERE project_id=$1 AND name='disabled-encryption'`, tn.ProjectID).Scan(&count); err != nil || count != 0 {
		t.Fatal("unconfigured create persisted")
	}
	if r := admin(t, e, tn, "POST", "/projects/"+tn.ProjectID.String()+"/api-keys/"+uuid.NewString()+"/copy", nil); r.Status != 404 {
		t.Fatal("missing key must return 404")
	}
}
