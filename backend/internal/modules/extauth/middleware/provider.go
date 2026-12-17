package middleware

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	"superso.io/core/pkg/response"
)

// ProviderOperation is the action controlled by a per-project provider row.
// Existing projects without a row retain their previous behavior; an explicit
// disabled row always denies new authentication and OTP operations.
type ProviderOperation string

const (
	ProviderRegister ProviderOperation = "register"
	ProviderLogin    ProviderOperation = "login"
	ProviderOTP      ProviderOperation = "otp"
	ProviderRecovery ProviderOperation = "recovery"
)

func ProviderPolicy(repo authRepo.ProviderRepository, provider authModel.ProviderType, operation ProviderOperation) fiber.Handler {
	return func(c *fiber.Ctx) error {
		projectID := GetProjectID(c)
		cfg, err := repo.FindByProvider(c.UserContext(), projectID, provider)
		if errors.Is(err, authErrors.ErrProviderNotFound) {
			// A missing row predates provider controls. Do not silently disable
			// existing projects during rollout.
			return c.Next()
		}
		if err != nil {
			slog.Error("provider policy lookup failed", "project_id", projectID, "provider", provider, "error", err)
			return response.AuthError(c, fiber.StatusServiceUnavailable, "PROVIDER_POLICY_UNAVAILABLE", "Authentication policy is temporarily unavailable", 0, nil)
		}
		// Recovery consumes a pre-existing, purpose-bound challenge and never
		// creates a session. It remains available to avoid locking users out.
		allowed := operation == ProviderRecovery || cfg.IsEnabled
		if allowed && cfg.IsEnabled && provider == authModel.ProviderEmail {
			if operation == ProviderRegister {
				allowed = providerFlag(cfg.Config, "allow_registration")
			} else if operation == ProviderLogin {
				allowed = providerFlag(cfg.Config, "allow_login")
			}
		}
		if !allowed {
			return response.AuthError(c, fiber.StatusForbidden, extErrors.CodeProviderDisabled, "This authentication method is disabled for this project", 0, nil)
		}
		return c.Next()
	}
}

func providerFlag(cfg authModel.ProviderConfigMap, key string) bool {
	value, exists := cfg[key]
	if !exists {
		return true // older config rows did not have the flag
	}
	flag, ok := value.(bool)
	return ok && flag
}
