package control

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	fnlogs "superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/management"
	pkgauth "superso.io/core/pkg/auth"
)

// An independently configured pool cannot supply log custody across the native
// management database boundary, even for an otherwise genuinely empty resource.
func TestReviewNativeLogHTTPRejectsDifferentDatabasePlane(t *testing.T) {
	s, p, fid, dep, _ := activationFixture(t)
	s.LogPlane = &fnlogs.Store{DB: new(sql.DB)} // identity sentinel; must never be queried
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var state middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&state.Email, &state.Role, &state.Status)
		return state, e
	})
	defer middleware.ConfigureAccountLookup(nil)
	secret := strings.Repeat("review-native-logs-fixture-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	req := httptest.NewRequest("GET", "/api/v1/projects/"+p.ProjectID.String()+"/functions/"+fid.String()+"/deployments/"+dep.String()+"/logs", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 503 || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("cross-pool log plane: status=%d cache=%q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
}
