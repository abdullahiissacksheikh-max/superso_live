package control

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

type RetentionService interface {
	GetRetention(context.Context, Principal, uuid.UUID) (Retention, error)
	PutRetention(context.Context, Principal, uuid.UUID, uuid.UUID, Retention) (Retention, error)
}

func registerRetention(router fiber.Router, service RetentionService) {
	base := "/projects/:projectId/functions/:functionId/retention"
	router.Get(base, func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return httpError(c, e)
		}
		id, e := paramID(c, "functionId")
		if e != nil {
			return httpError(c, e)
		}
		if len(c.Context().URI().QueryString()) != 0 || len(c.BodyRaw()) != 0 {
			return httpError(c, ErrInvalid)
		}
		v, e := service.GetRetention(c.UserContext(), p, id)
		if e != nil {
			return httpError(c, e)
		}
		return response.Success(c, 200, "Function retention retrieved", v)
	})
	router.Put(base, func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return httpError(c, e)
		}
		id, e := paramID(c, "functionId")
		if e != nil {
			return httpError(c, e)
		}
		if len(c.Context().URI().QueryString()) != 0 {
			return httpError(c, ErrInvalid)
		}
		key, e := managementMutation(c, true)
		if e != nil {
			return mutationError(c, e)
		}
		var req Retention
		if strictFields(c, []string{"unreferenced_days", "successful_versions"}, &req) != nil {
			return httpError(c, ErrInvalid)
		}
		v, e := service.PutRetention(c.UserContext(), p, id, key, req)
		if e != nil {
			return httpError(c, e)
		}
		return response.Success(c, 200, "Retention policy stored; cleanup queued", v)
	})
}
