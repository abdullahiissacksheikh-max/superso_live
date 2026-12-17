package control

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

type RuntimeValidationService interface {
	ValidateRuntime(context.Context, Principal, uuid.UUID, RuntimeValidate) (RuntimeValidation, error)
}

// Root RegisterOwner must register this static route before dynamic runtime and
// function routes, after native dashboard authentication/request accounting.
func registerRuntimeValidate(router fiber.Router, service RuntimeValidationService) {
	router.Post("/projects/:projectId/functions/runtimes/validate", func(c *fiber.Ctx) error {
		p, err := principal(c)
		if err != nil {
			return httpError(c, err)
		}
		if len(c.Context().URI().QueryString()) != 0 {
			return httpError(c, ErrInvalid)
		}
		key, err := managementMutation(c, true)
		if err != nil {
			return mutationError(c, err)
		}
		var req RuntimeValidate
		if strictFields(c, []string{"runtime_id", "manifest"}, &req) != nil {
			return httpError(c, ErrInvalid)
		}
		if _, err = decodeRuntimeManifest(req); err != nil {
			return httpError(c, err)
		}
		value, err := service.ValidateRuntime(c.UserContext(), p, key, req)
		if err != nil {
			return httpError(c, err)
		}
		return response.Success(c, 200, "Runtime manifest validation completed", value)
	})
}
