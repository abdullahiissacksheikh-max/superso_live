package middleware

import (
	"context"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"net/http/httptest"
	"superso.io/core/pkg/auth"
	"testing"
)

func TestDashboardAccountRevocation(t *testing.T) {
	defer ConfigureAccountLookup(nil)
	id := uuid.New()
	secret := "disposable-test-signing-secret-value"
	token, e := auth.GenerateToken(id, "test@example.test", "super_admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	state := AccountState{Role: "developer", Status: "active", Email: "test@example.test"}
	var lookupErr error
	ConfigureAccountLookup(func(context.Context, uuid.UUID) (AccountState, error) { return state, lookupErr })
	app := fiber.New()
	app.Get("/protected", JWTProtected(secret), func(c *fiber.Ctx) error {
		if c.Locals("admin_role") != "developer" {
			t.Fatal("trusted JWT role instead of DB role")
		}
		return c.SendStatus(200)
	})
	check := func(want int) {
		t.Helper()
		r := httptest.NewRequest("GET", "/protected", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		res, e := app.Test(r)
		if e != nil {
			t.Fatal(e)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("got %d want%d", res.StatusCode, want)
		}
	}
	check(200)
	state.Status = "inactive"
	check(403)
	state.Status = "active"
	state.SessionVersion++
	check(401)
	state.SessionVersion = 0
	state.Deactivated = true
	check(403)
	state.Deactivated = false
	state.MustChangePassword = true
	check(403)
	state.MustChangePassword = false
	lookupErr = errors.New("db down")
	check(401)
	ConfigureAccountLookup(nil)
	check(503)
}
