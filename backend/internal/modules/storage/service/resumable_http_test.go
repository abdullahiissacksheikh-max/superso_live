package storageservice_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	keys "superso.io/core/internal/modules/apikey/model"
	repo "superso.io/core/internal/modules/apikey/repository"
	routes "superso.io/core/internal/modules/storage/sdk/routes"
	s "superso.io/core/internal/modules/storage/service"
)

type uploadKeys struct {
	repo.APIKeyRepository
	values map[string]*keys.APIKey
}

func (k uploadKeys) FindByKeyHash(_ context.Context, hash string) (*keys.APIKey, error) {
	if key := k.values[hash]; key != nil {
		return key, nil
	}
	return nil, fmt.Errorf("fixture key absent")
}
func (uploadKeys) UpdateLastUsed(context.Context, uuid.UUID) error { return nil }

func exerciseHTTP(t *testing.T, svc *s.StorageServices, p, b uuid.UUID) {
	t.Helper()
	k := uploadKeys{values: map[string]*keys.APIKey{}}
	for _, label := range []string{"author", "reader", "other", "foreign", "inactive"} {
		v := &keys.APIKey{ID: uuid.New(), ProjectID: p, IsActive: true, ProjectActive: label != "inactive", TrustedServer: true, Permissions: []string{"read", "write"}}
		if label == "reader" {
			v.Permissions = []string{"read"}
		}
		if label == "foreign" {
			v.ProjectID = uuid.New()
		}
		k.values[fmt.Sprintf("%x", sha256.Sum256([]byte(label)))] = v
	}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	routes.RegisterSDKStorageRoutes(app, svc, k, "test-only")
	send := func(method, path, key, body string, want int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if key != "" {
			req.Header.Set("X-API-Key", key)
		}
		req.Header.Set("Content-Type", "application/json")
		r, e := app.Test(req, 5000)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		data, e := io.ReadAll(r.Body)
		if e != nil || r.StatusCode != want {
			t.Fatalf("%s want %d got %d err=%v", method, want, r.StatusCode, e)
		}
		return data
	}
	get := func(data []byte, field string) string {
		t.Helper()
		var v struct{ Data map[string]any }
		if json.Unmarshal(data, &v) != nil {
			t.Fatal("invalid response")
		}
		value, _ := v.Data[field].(string)
		if value == "" {
			t.Fatal("missing " + field)
		}
		return value
	}
	const base = "/v1/storage/uploads"
	payload := fmt.Sprintf(`{"bucket_id":%q,"file_name":"demo","total_size":3,"mime_type":"text/plain","chunk_size":3}`, b.String())
	send("POST", base, "", payload, 401)
	send("POST", base, "reader", payload, 403)
	send("POST", base, "inactive", payload, 403)
	id := get(send("POST", base, "author", payload, 201), "id")
	u := base + "/" + id
	send("GET", u, "other", "", 404)
	send("GET", u, "author", "", 200)
	send("PUT", u+"/parts/0", "reader", `{"data":"YWJj"}`, 403)
	send("PUT", u+"/parts/0", "author", `{"data":[97,98,99]}`, 400)
	send("PUT", u+"/parts/0", "author", `{"data":"YWJj"}`, 200)
	send("POST", u+"/complete", "foreign", "", 404)
	send("DELETE", u, "other", "", 404)
	file := get(send("POST", u+"/complete", "author", "", 200), "file_id")
	if get(send("POST", u+"/complete", "author", "", 200), "file_id") != file {
		t.Fatal("duplicate")
	}
	link := get(send("POST", "/v1/storage/files/"+file+"/tokens", "author", `{"max_downloads":1}`, 201), "signed_url")
	send("HEAD", link, "", "", 405)
	if string(send("GET", link, "", "", 200)) != "abc" {
		t.Fatal("content mismatch")
	}
	send("GET", link, "", "", 404)
	t.Run("dual-sdk", func(child *testing.T) {
		if os.Getenv("SUPERSO_STORAGE_CLIENTS") != "1" {
			child.Skip("requires JS build and offline Flutter")
		}
		exerciseClients(child, app, svc, p, b)
	})
}

func exerciseClients(t *testing.T, app *fiber.App, svc *s.StorageServices, p, b uuid.UUID) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	defer app.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Second)
	defer cancel()
	base := "http://" + ln.Addr().String() + "/v1"
	root, err := filepath.Abs("../../../../..")
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(t.TempDir(), "file")
	for _, lang := range []string{"js", "flutter"} {
		var cmd *exec.Cmd
		if lang == "js" {
			cmd = exec.CommandContext(ctx, "node", filepath.Join(root, "local/engineering-tools/storage-client.mjs"), base, b.String())
		} else {
			cmd = exec.CommandContext(ctx, "flutter", "test", "--no-pub", "--reporter", "expanded", filepath.Join(root, "local/engineering-tools/storage-client.dart"))
			cmd.Dir = filepath.Join(root, "superso_flutter_sdk")
			cmd.Env = append(os.Environ(), "STORAGE_TEST_HTTP="+base, "STORAGE_TEST_BUCKET="+b.String(), "STORAGE_RESULT="+result)
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s fixture %v %s", lang, err, out)
		}
		if lang == "flutter" {
			out, err = os.ReadFile(result)
			if err != nil {
				t.Fatal(err)
			}
		}
		id, err := uuid.Parse(strings.TrimSpace(string(out)))
		if err != nil {
			t.Fatal(lang, err)
		}
		f, stream, err := svc.ReadFile(ctx, p, id)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil || string(data) != "abcde" || f.Checksum != fmt.Sprintf("%x", sha256.Sum256(data)) {
			t.Fatal(lang, "file mismatch")
		}
		t.Log(lang, "verified two SDK instances, resume, completion, metadata, body and checksum")
	}
}
