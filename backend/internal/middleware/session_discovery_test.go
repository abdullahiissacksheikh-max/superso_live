package middleware

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"io"
	"net/http/httptest"
	"strings"
	auth "superso.io/core/pkg/auth"
	"testing"
	"time"
)

func TestOptionalSessionDiscovery(t *testing.T) {
	const secret = "local-session-fixture"
	id := uuid.New()
	valid, e := auth.GenerateVersionedToken(id, "fixture@example.test", "developer", 1, secret)
	if e != nil {
		t.Fatal(e)
	}
	expired, e := jwt.NewWithClaims(jwt.SigningMethodHS256, auth.Claims{AdminID: id, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}}).SignedString([]byte(secret))
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"guest", "expired", "invalid", "revoked", "disabled", "blocked", "deleted", "lookup-failed", "developer", "super_admin", "password-change"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			ConfigureAccountLookup(func(context.Context, uuid.UUID) (AccountState, error) {
				calls++
				s := AccountState{Role: "developer", Status: "active", SessionVersion: 1}
				switch name {
				case "revoked":
					s.SessionVersion = 2
				case "disabled":
					s.Deactivated = true
				case "blocked":
					s.DeveloperLoginBlocked = true
				case "deleted":
					return s, sql.ErrNoRows
				case "lookup-failed":
					return s, errors.New("private connection failure")
				case "super_admin":
					s.Role = "super_admin"
				case "password-change":
					s.MustChangePassword = true
				}
				return s, nil
			})
			defer ConfigureAccountLookup(nil)
			app := fiber.New()
			app.Get("/api/v1/session", OptionalDashboardSession(secret), func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"verified": true}) })
			app.Get("/api/v1/admin/me", JWTProtected(secret), func(c *fiber.Ctx) error { return c.SendString("protected") })
			req := httptest.NewRequest("GET", "/api/v1/session", nil)
			token := valid
			switch name {
			case "guest":
				token = ""
			case "expired":
				token = expired
			case "invalid":
				token = "invalid-fixture"
			}
			if token != "" {
				req.Header.Set("Cookie", DashboardSessionCookie+"="+token)
			}
			r, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			raw, _ := io.ReadAll(r.Body)
			want := 200
			if name == "lookup-failed" {
				want = 503
			}
			if r.StatusCode != want {
				t.Fatalf("status %d, want %d", r.StatusCode, want)
			}
			if (token != "" && strings.Contains(string(raw), token)) || strings.Contains(string(raw), "private connection") {
				t.Fatal("sensitive diagnostic or token returned")
			}
			active := name == "developer" || name == "super_admin" || name == "password-change"
			if strings.Contains(string(raw), `"verified":true`) != active {
				t.Fatal("wrong session discovery result")
			}
			if name == "guest" && calls != 0 {
				t.Fatal("guest queried identity storage")
			}
			denied, err := app.Test(httptest.NewRequest("GET", "/api/v1/admin/me", nil))
			if err != nil {
				t.Fatal(err)
			}
			denied.Body.Close()
			if denied.StatusCode != 401 {
				t.Fatal("protected identity made public")
			}
		})
	}
}
