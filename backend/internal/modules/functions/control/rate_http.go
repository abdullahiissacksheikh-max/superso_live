package control

import (
	"database/sql"
	"errors"
	"github.com/gofiber/fiber/v2"
	"strconv"
	"superso.io/core/internal/modules/functions/ownerrate"
	"superso.io/core/pkg/response"
)

// Native JWT precedes this middleware. Its short accounting transaction is
// committed before a domain handler takes any admission or resource lock.
func ownerRequestLimit(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		p, e := principal(c)
		if e != nil {
			return httpError(c, e)
		}
		action := ownerrate.Mutation
		if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead || c.Method() == fiber.MethodOptions {
			action = ownerrate.Read
		}
		decision, e := (&ownerrate.Store{DB: db}).Consume(c.UserContext(), ownerrate.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, action)
		if e != nil {
			switch {
			case errors.Is(e, ownerrate.ErrLimited):
				c.Set("Retry-After", strconv.Itoa(decision.RetryAfterSeconds))
				return response.AuthError(c, 429, "RATE_LIMITED", "Functions request rate exhausted", decision.RetryAfterSeconds, nil)
			case errors.Is(e, ownerrate.ErrNotFound):
				return httpError(c, ErrNotFound)
			case errors.Is(e, ownerrate.ErrConflict):
				return httpError(c, ErrConflict)
			case errors.Is(e, ownerrate.ErrInvalid):
				return httpError(c, ErrInvalid)
			default:
				return httpError(c, ErrUnavailable)
			}
		}
		return c.Next()
	}
}
