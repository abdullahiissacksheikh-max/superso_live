package control

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/persistence"
	"superso.io/core/pkg/response"
)

type ActivationService interface {
	ActivateDeployment(context.Context, Principal, uuid.UUID, uuid.UUID, uuid.UUID, Activation) (persistence.Deployment, error)
}

func registerActivation(router fiber.Router, s ActivationService) {
	router.Post("/projects/:projectId/functions/:functionId/deployments/:deploymentId/activate", func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return httpError(c, e)
		}
		fid, e := paramID(c, "functionId")
		if e != nil {
			return httpError(c, e)
		}
		did, e := paramID(c, "deploymentId")
		if e != nil {
			return httpError(c, e)
		}
		key, e := triggerMutation(c, true)
		if e != nil {
			return mutationError(c, e)
		}
		var r Activation
		keys := []string{"expected_generation"}
		if triggerBody(c, keys, keys, &r) != nil {
			return httpError(c, ErrInvalid)
		}
		v, e := s.ActivateDeployment(c.UserContext(), p, fid, did, key, r)
		if e != nil {
			return httpError(c, e)
		}
		return response.Success(c, 200, "Function deployment activated", v)
	})
}
