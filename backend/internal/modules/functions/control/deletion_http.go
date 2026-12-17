package control

import (
	"context"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/deletion"
	"superso.io/core/pkg/response"
)

type DeletionService interface {
	DeleteFunction(context.Context, deletion.Principal, uuid.UUID, uuid.UUID, int64) (deletion.Operation, error)
	GetOperation(context.Context, deletion.Principal, uuid.UUID) (deletion.Operation, error)
	ListAudit(context.Context, deletion.Principal, deletion.AuditOptions) (deletion.AuditPage, error)
}

func deletionError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, deletion.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, deletion.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, deletion.ErrConflict):
		e = ErrConflict
	}
	return mutationError(c, e)
}

// Called only inside RegisterOwner after native JWT/request accounting, and
// before the final dynamic function route. Cleanup is never an owner HTTP action.
func registerDeletion(router fiber.Router, s DeletionService) {
	base := "/projects/:projectId/functions"
	router.Get(base+"/audit", func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return deletionError(c, e)
		}
		o, e := managementOptions(c)
		if e != nil {
			return deletionError(c, e)
		}
		page, e := s.ListAudit(c.UserContext(), deletion.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, deletion.AuditOptions{Limit: o.Limit, Cursor: o.Cursor, Status: o.Status, Search: o.Search, Sort: o.Sort, Environment: o.Environment})
		if e != nil {
			return deletionError(c, e)
		}
		return response.Success(c, 200, "Functions audit retrieved", page)
	})
	router.Get(base+"/operations/:operationId", func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return deletionError(c, e)
		}
		id, e := paramID(c, "operationId")
		if e != nil {
			return deletionError(c, e)
		}
		if len(c.Context().URI().QueryString()) != 0 || len(c.BodyRaw()) != 0 {
			return deletionError(c, ErrInvalid)
		}
		value, e := s.GetOperation(c.UserContext(), deletion.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, id)
		if e != nil {
			return deletionError(c, e)
		}
		return response.Success(c, 200, "Functions operation retrieved", value)
	})
	router.Delete(base+"/:functionId", func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return deletionError(c, e)
		}
		id, e := paramID(c, "functionId")
		if e != nil {
			return deletionError(c, e)
		}
		seen := 0
		valid := true
		c.Context().QueryArgs().VisitAll(func(k, v []byte) {
			if string(k) != "expected_generation" {
				valid = false
			}
			seen++
		})
		if !valid || seen != 1 || len(c.BodyRaw()) != 0 {
			return deletionError(c, ErrInvalid)
		}
		generation, e := strconv.ParseInt(c.Query("expected_generation"), 10, 64)
		if e != nil || generation < 0 {
			return deletionError(c, ErrInvalid)
		}
		key, e := managementMutation(c, false)
		if e != nil {
			return mutationError(c, e)
		}
		value, e := s.DeleteFunction(c.UserContext(), deletion.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, id, key, generation)
		if e != nil {
			return deletionError(c, e)
		}
		return response.Success(c, 202, "Function drain accepted", value)
	})
}
