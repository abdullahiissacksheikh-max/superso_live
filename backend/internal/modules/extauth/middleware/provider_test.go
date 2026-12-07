package middleware

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apiKeyModel "superso.io/core/internal/modules/apikey/model"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
)

type fakeProviderRepo struct {
	config *authModel.AuthProviderConfig
	err    error
}

func TestPrivilegedUserKeyDoesNotInheritOrdinaryPermissions(t *testing.T) {
	for _, tt := range []struct {
		name        string
		permissions []string
		want        int
	}{
		{"read", []string{"read"}, 403},
		{"write", []string{"write"}, 403},
		{"delete", []string{"delete"}, 403},
		{"explicit", []string{"read", "users:admin"}, 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				c.Locals(LocalAPIKey, &apiKeyModel.APIKey{Permissions: tt.permissions})
				return c.Next()
			})
			called := false
			app.Get("/users", PrivilegedUserKey(), func(c *fiber.Ctx) error {
				called = true
				return c.SendStatus(200)
			})
			resp, err := app.Test(httptest.NewRequest("GET", "/users", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.want || called != (tt.want == 200) {
				t.Fatalf("status=%d called=%v want=%d", resp.StatusCode, called, tt.want)
			}
		})
	}
}

func (r *fakeProviderRepo) Upsert(context.Context, *authModel.AuthProviderConfig) (*authModel.AuthProviderConfig, error) {
	panic("not called")
}
func (r *fakeProviderRepo) UpsertGuarded(context.Context, *authModel.AuthProviderConfig, bool) (*authModel.AuthProviderConfig, error) {
	panic("not called")
}
func (r *fakeProviderRepo) FindAllByProject(context.Context, uuid.UUID) ([]*authModel.AuthProviderConfig, error) {
	panic("not called")
}
func (r *fakeProviderRepo) FindByProvider(context.Context, uuid.UUID, authModel.ProviderType) (*authModel.AuthProviderConfig, error) {
	return r.config, r.err
}

func TestProviderPolicyRejectsBeforeSideEffects(t *testing.T) {
	projectID := uuid.New()
	cases := []struct {
		name      string
		config    *authModel.AuthProviderConfig
		err       error
		operation ProviderOperation
		want      int
		code      string
	}{
		{"legacy row absent", nil, authErrors.ErrProviderNotFound, ProviderLogin, 200, ""},
		{"disabled login", &authModel.AuthProviderConfig{IsEnabled: false}, nil, ProviderLogin, 403, "AUTH_PROVIDER_DISABLED"},
		{"disabled registration", &authModel.AuthProviderConfig{IsEnabled: false}, nil, ProviderRegister, 403, "AUTH_PROVIDER_DISABLED"},
		{"disabled recovery", &authModel.AuthProviderConfig{IsEnabled: false}, nil, ProviderRecovery, 200, ""},
		{"registration flag", &authModel.AuthProviderConfig{IsEnabled: true, Config: authModel.ProviderConfigMap{"allow_registration": false}}, nil, ProviderRegister, 403, "AUTH_PROVIDER_DISABLED"},
		{"login flag", &authModel.AuthProviderConfig{IsEnabled: true, Config: authModel.ProviderConfigMap{"allow_login": false}}, nil, ProviderLogin, 403, "AUTH_PROVIDER_DISABLED"},
		{"lookup unavailable", nil, errors.New("db unavailable"), ProviderOTP, 503, "PROVIDER_POLICY_UNAVAILABLE"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error { c.Locals(LocalProjectID, projectID); return c.Next() })
			called := 0
			app.Post("/test", ProviderPolicy(&fakeProviderRepo{config: tt.config, err: tt.err}, authModel.ProviderEmail, tt.operation), func(c *fiber.Ctx) error {
				called++
				return c.SendStatus(fiber.StatusOK)
			})
			resp, err := app.Test(httptest.NewRequest("POST", "/test", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.want {
				t.Fatalf("status=%d want=%d", resp.StatusCode, tt.want)
			}
			if tt.want == 200 && called != 1 || tt.want != 200 && called != 0 {
				t.Fatalf("handler side effects=%d", called)
			}
			if tt.code != "" {
				buf := make([]byte, 4096)
				n, _ := resp.Body.Read(buf)
				if !strings.Contains(string(buf[:n]), tt.code) {
					t.Fatalf("missing code %s in %s", tt.code, buf[:n])
				}
			}
		})
	}
}
