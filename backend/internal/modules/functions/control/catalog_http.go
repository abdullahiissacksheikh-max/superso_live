package control

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"strconv"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/catalog"
	"superso.io/core/pkg/response"
)

func registerCatalogReads(router fiber.Router, s *catalog.Store, jwtSecret string) {
	for _, kind := range []catalog.Kind{catalog.Sources, catalog.Builds, catalog.Versions, catalog.Deployments, catalog.Executions} {
		k := kind
		base := "/projects/:projectId/functions/:functionId/" + string(k)
		jwt := middleware.JWTProtected(jwtSecret)
		router.Get(base, jwt, func(c *fiber.Ctx) error {
			p, e := principal(c)
			if e != nil {
				return httpError(c, e)
			}
			fid, e := paramID(c, "functionId")
			if e != nil {
				return httpError(c, e)
			}
			o, e := catalogListOptions(c, k)
			if e != nil {
				return httpError(c, e)
			}
			page, e := s.List(c.UserContext(), catalog.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, fid, k, o)
			if e != nil {
				return catalogError(c, e)
			}
			return response.Success(c, 200, "Functions history retrieved", page)
		})
		router.Get(base+"/:"+map[catalog.Kind]string{catalog.Sources: "sourceId", catalog.Builds: "buildId", catalog.Versions: "versionId", catalog.Deployments: "deploymentId", catalog.Executions: "executionId"}[k], jwt, func(c *fiber.Ctx) error {
			p, e := principal(c)
			if e != nil {
				return httpError(c, e)
			}
			fid, e := paramID(c, "functionId")
			if e != nil {
				return httpError(c, e)
			}
			id, e := paramID(c, map[catalog.Kind]string{catalog.Sources: "sourceId", catalog.Builds: "buildId", catalog.Versions: "versionId", catalog.Deployments: "deploymentId", catalog.Executions: "executionId"}[k])
			if e != nil {
				return httpError(c, e)
			}
			value, e := s.Get(c.UserContext(), catalog.Principal{ProjectID: p.ProjectID, DeveloperID: p.DeveloperID}, fid, id, k)
			if e != nil {
				return catalogError(c, e)
			}
			return response.Success(c, 200, "Functions history resource retrieved", value)
		})
	}
}
func catalogError(c *fiber.Ctx, e error) error {
	switch {
	case errors.Is(e, catalog.ErrInvalid):
		e = ErrInvalid
	case errors.Is(e, catalog.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, catalog.ErrConflict):
		e = ErrConflict
	}
	return httpError(c, e)
}

// New filters belong only to M33, not the shared management-list parser.
func catalogListOptions(c *fiber.Ctx, kind catalog.Kind) (catalog.Options, error) {
	if kind != catalog.Executions {
		o, e := managementOptions(c)
		return catalog.Options{Limit: o.Limit, Cursor: o.Cursor, Status: o.Status, Search: o.Search, Sort: o.Sort, Environment: o.Environment}, e
	}
	allowed := map[string]bool{"limit": true, "cursor": true, "status": true, "search": true, "sort": true, "environment": true, "deployment_id": true, "from": true, "to": true}
	seen := map[string]bool{}
	valid := true
	c.Context().QueryArgs().VisitAll(func(key, value []byte) {
		k := string(key)
		if !allowed[k] || seen[k] {
			valid = false
		}
		seen[k] = true
		if (k == "limit" || k == "deployment_id" || k == "from" || k == "to") && len(value) == 0 {
			valid = false
		}
	})
	if !valid {
		return catalog.Options{}, ErrInvalid
	}
	limit, e := strconv.Atoi(c.Query("limit", "20"))
	if e != nil || limit < 1 || limit > 100 {
		return catalog.Options{}, ErrInvalid
	}
	return catalog.Options{Limit: limit, Cursor: c.Query("cursor"), Status: c.Query("status"), Search: c.Query("search"), Sort: c.Query("sort"), Environment: c.Query("environment"), DeploymentID: c.Query("deployment_id"), From: c.Query("from"), To: c.Query("to")}, nil
}
