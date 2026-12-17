package control

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

type QuotaService interface {
	GetQuotas(context.Context, Principal) (Quotas, error)
	PutQuotas(context.Context, Principal, uuid.UUID, QuotaPut) (Quotas, error)
}

func registerQuotas(router fiber.Router, service QuotaService) {
	base := "/projects/:projectId/functions/quotas"
	router.Get(base, func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return httpError(c, e)
		}
		if len(c.Context().URI().QueryString()) != 0 || len(c.BodyRaw()) != 0 {
			return httpError(c, ErrInvalid)
		}
		v, e := service.GetQuotas(c.UserContext(), p)
		if e != nil {
			return httpError(c, e)
		}
		return response.Success(c, 200, "Functions quotas retrieved", v)
	})
	router.Put(base, func(c *fiber.Ctx) error {
		p, e := principal(c)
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
		var req QuotaPut
		if e = strictFields(c, []string{"max_concurrency", "max_queue", "max_storage_bytes", "expected_revision"}, &req); e != nil {
			return httpError(c, e)
		}
		v, e := service.PutQuotas(c.UserContext(), p, key, req)
		if e != nil {
			return httpError(c, e)
		}
		return response.Success(c, 200, "Functions quotas updated", v)
	})
}
