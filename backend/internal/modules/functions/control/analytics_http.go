package control

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/analytics"
	"superso.io/core/pkg/response"
)

// Root registers these static paths before /:functionId only after review. The
// existing owner JWT/current project middleware and request budget remain shared.
func registerAnalytics(router fiber.Router, service analytics.Service) {
	for _, name := range []string{"usage", "metrics"} {
		operation := name
		router.Get("/projects/:projectId/functions/"+operation, func(c *fiber.Ctx) error {
			p, e := principal(c)
			if e != nil {
				return httpError(c, e)
			}
			if len(c.BodyRaw()) != 0 {
				return httpError(c, ErrInvalid)
			}
			o, e := analyticsOptions(c)
			if e != nil {
				return httpError(c, ErrInvalid)
			}
			if service == nil {
				return httpError(c, ErrUnavailable)
			}
			c.Set("Cache-Control", "no-store")
			owner := analytics.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}
			var result any
			if operation == "usage" {
				result, e = service.Usage(c.UserContext(), owner, o)
			} else {
				result, e = service.Metrics(c.UserContext(), owner, o)
			}
			if e != nil {
				switch {
				case errors.Is(e, analytics.ErrInvalid):
					e = ErrInvalid
				case errors.Is(e, analytics.ErrNotFound):
					e = ErrNotFound
				default:
					e = ErrUnavailable
				}
				return httpError(c, e)
			}
			return response.Success(c, 200, "Function "+operation+" retrieved", result)
		})
	}
}
func analyticsOptions(c *fiber.Ctx) (analytics.Options, error) {
	var o analytics.Options
	seen := map[string]bool{}
	valid := true
	c.Context().QueryArgs().VisitAll(func(k, v []byte) {
		key := string(k)
		if seen[key] || (key != "from" && key != "to" && key != "function_id") || len(v) == 0 || len(v) > 128 {
			valid = false
		}
		seen[key] = true
	})
	if !valid {
		return o, ErrInvalid
	}
	for _, key := range []string{"from", "to"} {
		if seen[key] {
			value, e := time.Parse(time.RFC3339Nano, c.Query(key))
			if e != nil {
				return o, ErrInvalid
			}
			value = value.UTC()
			if key == "from" {
				o.From = &value
			} else {
				o.To = &value
			}
		}
	}
	if seen["function_id"] {
		id, e := uuid.Parse(c.Query("function_id"))
		if e != nil || id == uuid.Nil {
			return o, ErrInvalid
		}
		o.FunctionID = &id
	}
	return o, nil
}
