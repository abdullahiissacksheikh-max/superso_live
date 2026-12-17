package control

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
	"superso.io/core/internal/modules/functions/artifact"
)

func uploadFixture(t *testing.T, archive []byte, manifest string, extra bool) (string, []byte) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	p, e := w.CreateFormFile("archive", "source.zip")
	if e != nil {
		t.Fatal(e)
	}
	_, _ = p.Write(archive)
	h := textproto.MIMEHeader{"Content-Disposition": {`form-data; name="manifest"`}, "Content-Type": {"application/json"}}
	p, e = w.CreatePart(h)
	if e != nil {
		t.Fatal(e)
	}
	_, _ = io.WriteString(p, manifest)
	sum := sha256.Sum256(archive)
	_ = w.WriteField("sha256", hex.EncodeToString(sum[:]))
	if extra {
		_ = w.WriteField("sha256", hex.EncodeToString(sum[:]))
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return w.FormDataContentType(), b.Bytes()
}

const sourceManifestFixture = `{"runtime_id":"node-v1","entry_point":"main.mjs","dependency_manifest":"package.json","lockfile":"package-lock.json","protocol":"superso.functions/1"}`

func TestSourceMultipartBoundsAndExactFields(t *testing.T) {
	tests := []struct {
		name, manifest string
		extra          bool
		size           int
		valid          bool
	}{
		{"valid", sourceManifestFixture, false, 32, true},
		{"duplicatepart", sourceManifestFixture, true, 32, false},
		{"aliasmanifest", strings.Replace(sourceManifestFixture, `"runtime_id":`, `"RuntimeID":"other","runtime_id":`, 1), false, 32, false},
		{"nullmanifest", strings.Replace(sourceManifestFixture, `"main.mjs"`, `null`, 1), false, 32, false},
		{"overarchive", sourceManifestFixture, false, artifact.MaxSourceBytes + 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			typ, body := uploadFixture(t, bytes.Repeat([]byte{42}, tt.size), tt.manifest, tt.extra)
			archive, _, _, e := parseSourceUpload(typ, body)
			defer clear(archive)
			if (e == nil) != tt.valid {
				t.Fatalf("valid=%v error=%v", tt.valid, e)
			}
		})
	}
	typ, body := uploadFixture(t, []byte("trusted fixture bytes"), sourceManifestFixture, false)
	body = bytes.Replace(body, []byte("trusted fixture bytes"), []byte("changed fixture bytes"), 1)
	if _, _, _, e := parseSourceUpload(typ, body); e == nil {
		t.Fatal("digest mismatch accepted")
	}
}
func TestSourceBodyBudgetOnlyExactNativeUpload(t *testing.T) {
	pid, fid := uuid.NewString(), uuid.NewString()
	path := fmt.Sprintf("/api/v1/projects/%s/functions/%s/sources", pid, fid)
	for _, tt := range []struct {
		method, path string
		want         bool
	}{{"POST", path, true}, {"POST", path + "?x=1", true}, {"GET", path, false}, {"POST", path + "/extra", false}, {"POST", strings.Replace(path, pid, "not-a-project", 1), false}, {"POST", "/v1" + path, false}, {"POST", strings.Replace(path, "/sources", "/builds", 1), false}} {
		var h fasthttp.RequestHeader
		h.SetMethod(tt.method)
		h.SetRequestURI(tt.path)
		got := SourceRequestBudget(&h)
		if (got.MaxRequestBodySize == sourceWireLimit) != tt.want {
			t.Errorf("unexpected budget for %s %s", tt.method, tt.path)
		}
	}
	app := fiber.New(fiber.Config{DisablePreParseMultipartForm: true, DisableStartupMessage: true})
	app.Server().HeaderReceived = SourceRequestBudget
	app.Post(path, func(c *fiber.Ctx) error { return c.SendStatus(204) })
	app.Post("/ordinary", func(c *fiber.Ctx) error { return c.SendStatus(204) })
	payload := strings.Repeat("x", 5<<20)
	for _, tt := range []struct {
		path   string
		status int
	}{{path, 204}, {"/ordinary", 413}} {
		req := httptest.NewRequest("POST", tt.path, strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/octet-stream")
		resp, e := app.Test(req, 10000)
		// Fiber Test returns the fasthttp rejection rather than decoding its 413 response.
		if tt.status == 413 && errors.Is(e, fasthttp.ErrBodyTooLarge) {
			continue
		}
		if e != nil {
			t.Fatalf("%s: %v", tt.path, e)
		}
		resp.Body.Close()
		if resp.StatusCode != tt.status {
			t.Errorf("status %d expected %d", resp.StatusCode, tt.status)
		}
	}
}

func TestEncodedFunctionsBodyDeniedBeforeDecode(t *testing.T) {
	app := fiber.New()
	called := false
	app.Use(NoStore, rejectEncodedBody)
	app.Post("/", func(c *fiber.Ctx) error { called = true; return c.SendStatus(204) })
	req := httptest.NewRequest("POST", "/", strings.NewReader("not-even-a-valid-compressed-body"))
	req.Header.Set("Content-Encoding", "gzip")
	resp, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 415 || called || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("encoded body reached decoder or lost safe response")
	}
}
