package control

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/management"
	pkgauth "superso.io/core/pkg/auth"
)

func TestRuntimeValidationNativeOwnerAssembly(t *testing.T) {
	s, p := runtimeValidationFixture(t)
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("native-runtime-review-key-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "m08@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	path := "/api/v1/projects/" + p.ProjectID.String() + "/functions/runtimes/validate"
	raw, _ := json.Marshal(runtimeRequest("javascript"))
	key := uuid.NewString()
	call := func(token, origin string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", path, bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		resp, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%d want%d %s", resp.StatusCode, want, body)
		}
		if want == 200 {
			var reply struct {
				Data RuntimeValidation `json:"data"`
			}
			if json.Unmarshal(body, &reply) != nil || !reply.Data.Valid || len(reply.Data.Diagnostics) != 0 {
				t.Fatal("wrong validation projection")
			}
		}
	}
	call("", "", 401)
	call(token, "https://foreign.invalid", 403)
	call(token, "", 200)
	if _, e = s.DB.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE runtime_key='validate-javascript'`); e != nil {
		t.Fatal(e)
	}
	call(token, "", 422)
	var count int
	if e = s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_sources)+(SELECT count(*) FROM functions_builds)+(SELECT count(*) FROM functions_jobs)`).Scan(&count); e != nil || count != 0 {
		t.Fatal("static validator fabricated source/build/worker state", count, e)
	}
}
