package control

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	fnlogs "superso.io/core/internal/modules/functions/logs"
	"superso.io/core/pkg/response"
)

func registerLogReads(router fiber.Router, s *fnlogs.Store) {
	for _, kind := range []string{"build", "execution", "deployment"} {
		k := kind
		idParam := k + "Id"
		router.Get("/projects/:projectId/functions/:functionId/"+k+"s/:"+idParam+"/logs", func(c *fiber.Ctx) error {
			p, e := principal(c)
			if e != nil {
				return httpError(c, e)
			}
			fid, e := paramID(c, "functionId")
			if e != nil {
				return httpError(c, e)
			}
			id, e := paramID(c, idParam)
			if e != nil {
				return httpError(c, e)
			}
			if len(c.BodyRaw()) != 0 {
				return httpError(c, ErrInvalid)
			}
			o, e := logOptions(c)
			if e != nil {
				return httpError(c, e)
			}
			owner := fnlogs.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}
			var out fnlogs.Page
			switch k {
			case "build":
				out, e = s.Build(c.UserContext(), owner, fid, id, o)
			case "execution":
				out, e = s.Execution(c.UserContext(), owner, fid, id, o)
			case "deployment":
				out, e = s.Deployment(c.UserContext(), owner, fid, id, o)
			}
			if e != nil {
				switch {
				case errors.Is(e, fnlogs.ErrInvalid):
					e = ErrInvalid
				case errors.Is(e, fnlogs.ErrNotFound):
					e = ErrNotFound
				case errors.Is(e, fnlogs.ErrUnavailable):
					e = ErrUnavailable
				}
				return httpError(c, e)
			}
			return response.Success(c, 200, "Function logs retrieved", out)
		})
	}
}

func logOptions(c *fiber.Ctx) (fnlogs.Options, error) {
	seen := map[string]bool{}
	valid := true
	c.Context().QueryArgs().VisitAll(func(k, v []byte) {
		name := string(k)
		if seen[name] || (name != "limit" && name != "cursor" && name != "after_sequence") || len(v) == 0 {
			valid = false
		}
		seen[name] = true
	})
	if !valid {
		return fnlogs.Options{}, ErrInvalid
	}
	limit, e := strconv.Atoi(c.Query("limit", "20"))
	if e != nil || limit < 1 || limit > 100 {
		return fnlogs.Options{}, ErrInvalid
	}
	o := fnlogs.Options{Limit: limit, Cursor: c.Query("cursor")}
	if len(o.Cursor) > 2048 {
		return o, ErrInvalid
	}
	if seen["after_sequence"] {
		v, e := strconv.ParseInt(c.Query("after_sequence"), 10, 64)
		if e != nil || v < 0 {
			return o, ErrInvalid
		}
		o.AfterSequence = &v
	}
	return o, nil
}
