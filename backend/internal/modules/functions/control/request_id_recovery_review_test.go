package control

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

func TestFunctionsRequestIDRecoveryEarlyGuardErrors(t *testing.T) {
	for _, encoded := range []bool{false, true} {
		name := "missing-auth"
		want := 401
		if encoded {
			name = "encoded-body"
			want = 415
		}
		t.Run(name, func(t *testing.T) {
			app := fiber.New()
			RegisterMetadata(app.Group("/api/v1"), Handler{}, "synthetic-not-a-credential")
			req := httptest.NewRequest("POST", "http://fixture.invalid/api/v1/projects/11111111-2222-3333-4444-555555555555/functions", strings.NewReader("not parsed"))
			req.Header.Set(response.RequestIDHeader, uuid.NewString())
			if encoded {
				req.Header.Set("Content-Encoding", "gzip")
			}
			r, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			defer r.Body.Close()
			var body response.Response
			if e = json.NewDecoder(r.Body).Decode(&body); e != nil {
				t.Fatal(e)
			}
			id := r.Header.Get(response.RequestIDHeader)
			if _, e := uuid.Parse(id); e != nil || id == req.Header.Get(response.RequestIDHeader) || r.StatusCode != want || body.Error == nil || body.Error.Details["request_id"] != id || r.Header.Get("Cache-Control") != "no-store" {
				t.Fatal("early guard lost correlation or invoked later service")
			}
		})
	}
}
