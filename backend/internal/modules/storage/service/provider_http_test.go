package storageservice_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	storagehandler "superso.io/core/internal/modules/storage/handler"
	s "superso.io/core/internal/modules/storage/service"
)

// exerciseProviderHTTP checks the dashboard PUT /providers contract for a
// blank secret against a stored S3 configuration (real database).
func exerciseProviderHTTP(t *testing.T, svc *s.StorageServices, project uuid.UUID) {
	t.Helper()
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Put("/projects/:projectId/storage/providers", storagehandler.NewStorageHandler(svc).UpsertProviderConfig)
	put := func(cfg map[string]any) (int, string) {
		body, _ := json.Marshal(map[string]any{"provider": "s3", "is_enabled": true, "config": cfg})
		req := httptest.NewRequest("PUT", "/projects/"+project.String()+"/storage/providers", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r, err := app.Test(req, 5000)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var env struct {
			Error *struct{ Code string } `json:"error"`
		}
		_ = json.NewDecoder(r.Body).Decode(&env)
		code := ""
		if env.Error != nil {
			code = env.Error.Code
		}
		return r.StatusCode, code
	}
	base := map[string]any{"region": "superso-vds", "bucket": "b", "access_key_id": "AK", "endpoint": "https://s3.example.com", "use_path_style": true}
	if status, _ := put(base); status != 200 {
		t.Fatalf("unchanged identity with blank secret: status %d", status)
	}
	moved := map[string]any{}
	for k, v := range base {
		moved[k] = v
	}
	moved["endpoint"] = "https://attacker.example"
	if status, code := put(moved); status != 400 || code != "VALIDATION_ERROR" {
		t.Fatalf("endpoint change with blank secret: %d %s", status, code)
	}
}
