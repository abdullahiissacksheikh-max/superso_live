package control

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/pkg/response"
)

// registerOwnerRetry belongs under RegisterOwner's native JWT, no-store/body and
// durable request limit middleware. It creates a new owner execution only.
func registerOwnerRetry(router fiber.Router, s *OwnerExecutionPlane) {
	router.Post("/projects/:projectId/functions/:functionId/executions/:executionId/retry", func(c *fiber.Ctx) error {
		p, err := principal(c)
		if err != nil {
			return httpError(c, err)
		}
		fid, err := paramID(c, "functionId")
		if err != nil {
			return httpError(c, err)
		}
		eid, err := paramID(c, "executionId")
		if err != nil {
			return httpError(c, err)
		}
		if len(c.Context().URI().QueryString()) != 0 {
			return httpError(c, ErrInvalid)
		}
		key, err := triggerMutation(c, true)
		if err != nil {
			return mutationError(c, err)
		}
		fields, err := ownerExecutionBody(c, "acknowledge_duplicate_risk")
		if err != nil {
			return httpError(c, err)
		}
		var acknowledged bool
		if json.Unmarshal(fields["acknowledge_duplicate_risk"], &acknowledged) != nil || !acknowledged {
			return httpError(c, ErrInvalid)
		}
		actor, err := s.actor(c.UserContext(), p, fid)
		if err != nil {
			return ownerExecutionError(c, err)
		}
		out, err := s.Service.RetryOwner(c.UserContext(), actor, execution.OwnerRetry{FunctionID: fid, ExecutionID: eid, IdempotencyKey: key, AcknowledgeDuplicateRisk: acknowledged})
		if err != nil {
			return ownerExecutionError(c, err)
		}
		if out.Kind != "accepted" || out.Execution.ID == eid || out.Execution.FunctionID != fid || out.Execution.ProjectID != actor.ProjectID || out.Execution.Environment != actor.Environment {
			return httpError(c, ErrUnavailable)
		}
		return response.Success(c, 202, "Execution retry accepted", out.Execution)
	})
}
