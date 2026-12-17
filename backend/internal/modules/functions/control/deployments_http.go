package control

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/pkg/response"
)

type DeploymentService interface {
	Prepare(context.Context, deployments.Principal, uuid.UUID, uuid.UUID, deployments.Create) (deployments.Deployment, error)
	Rollback(context.Context, deployments.Principal, uuid.UUID, uuid.UUID, deployments.Rollback) (deployments.Deployment, error)
	Cancel(context.Context, deployments.Principal, uuid.UUID, uuid.UUID, uuid.UUID, deployments.Cancel) (deployments.Deployment, error)
}

func registerDeployments(router fiber.Router, s DeploymentService) {
	base := "/projects/:projectId/functions/:functionId/deployments"
	request := func(action string) fiber.Handler {
		return func(c *fiber.Ctx) error {
			p, e := principal(c)
			if e != nil {
				return httpError(c, e)
			}
			fid, e := paramID(c, "functionId")
			if e != nil {
				return httpError(c, e)
			}
			var did uuid.UUID
			if action == "cancel" {
				did, e = paramID(c, "deploymentId")
				if e != nil {
					return httpError(c, e)
				}
			}
			key, e := triggerMutation(c, true)
			if e != nil {
				return mutationError(c, e)
			}
			owner := deployments.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}
			var out deployments.Deployment
			switch action {
			case "prepare":
				var req deployments.Create
				req, e = deployments.DecodeCreate(c.BodyRaw())
				if e == nil {
					out, e = s.Prepare(c.UserContext(), owner, fid, key, req)
				}
			case "rollback":
				var req deployments.Rollback
				req, e = deployments.DecodeRollback(c.BodyRaw())
				if e == nil {
					out, e = s.Rollback(c.UserContext(), owner, fid, key, req)
				}
			case "cancel":
				var req deployments.Cancel
				req, e = deployments.DecodeCancel(c.BodyRaw())
				if e == nil {
					out, e = s.Cancel(c.UserContext(), owner, fid, did, key, req)
				}
			default:
				e = ErrInvalid
			}
			if e != nil {
				return deploymentError(c, e)
			}
			return response.Success(c, 202, "Function deployment operation accepted", out)
		}
	}
	router.Post(base, request("prepare"))
	router.Post(base+"/rollback", request("rollback"))
	router.Post(base+"/:deploymentId/cancel", request("cancel"))
}

func deploymentError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, deployments.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, deployments.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, deployments.ErrConflict):
		e = ErrConflict
	case errors.Is(e, deployments.ErrUnavailable):
		e = ErrUnavailable
	case errors.Is(e, deployments.ErrQuota):
		// A minimum backoff hint, never a worker-capacity availability promise.
		c.Set("Retry-After", "60")
		return response.CodedError(c, 429, "QUOTA_EXCEEDED", "Functions readiness admission capacity exceeded")
	}
	return httpError(c, e)
}
