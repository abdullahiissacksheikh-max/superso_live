package management

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

func registerResources(g fiber.Router, s *Service, auth HTTPAuth, scoped scopedHandler) {
	type resourceRoute struct{ path, scope string }
	reads := []resourceRoute{
		{"/database/collections", "collections.read"}, {"/database/collections/:id", "collections.read"},
		{"/database/rules", "rules.read"}, {"/database/rules/:scope/history", "rules.read"}, {"/database/rules/:scope", "rules.read"},
		{"/database/indexes", "indexes.read"}, {"/database/indexes/:id/status", "indexes.read"}, {"/database/indexes/:id", "indexes.read"},
		{"/policies", "policies.read"}, {"/policies/:name", "policies.read"},
		{"/security/enforcement", "security.read"}, {"/security/would-deny/summary", "security.read"}, {"/security/would-deny", "security.read"},
	}
	// Literal validation routes precede param routes for POST/PUT dispatch.
	for _, v := range []resourceRoute{{"/database/collections/validate", "collections.read"}, {"/database/rules/validate", "rules.read"}, {"/database/indexes/validate", "indexes.read"}, {"/policies/validate", "policies.read"}} {
		route := v
		g.Post(route.path, scoped([]string{route.scope}, 30, func(c *fiber.Ctx, a Actor) error {
			reader, ok := s.adapter.(ResourceReader)
			if !ok {
				return writeFailure(c, fault(503, "MANAGEMENT_UNAVAILABLE"))
			}
			var raw json.RawMessage
			if e := body(c, &raw); e != nil {
				return writeFailure(c, e)
			}
			tx, e := s.begin(c.UserContext())
			if e != nil {
				return writeFailure(c, e)
			}
			defer tx.Rollback()
			result, e := reader.ValidateResource(c.UserContext(), tx, a.ProjectID, relativeRoute(c), raw)
			if e != nil {
				return writeFailure(c, e)
			}
			return response.Success(c, 200, "", result)
		})...)
	}
	for _, v := range reads {
		route := v
		g.Get(route.path, scoped([]string{route.scope}, 120, func(c *fiber.Ctx, a Actor) error {
			reader, ok := s.adapter.(ResourceReader)
			if !ok {
				return writeFailure(c, fault(503, "MANAGEMENT_UNAVAILABLE"))
			}
			query, e := url.ParseQuery(string(c.Request().URI().QueryString()))
			if e != nil {
				return writeFailure(c, fault(400, "VALIDATION_FAILED"))
			}
			for _, vs := range query {
				if len(vs) != 1 {
					return writeFailure(c, fault(400, "VALIDATION_FAILED"))
				}
			}
			tx, e := s.begin(c.UserContext())
			if e != nil {
				return writeFailure(c, e)
			}
			defer tx.Rollback()
			result, version, e := reader.Read(c.UserContext(), tx, a.ProjectID, relativeRoute(c), query)
			if e != nil {
				return writeFailure(c, e)
			}
			if version != "" {
				c.Set("ETag", etag(version))
				if c.Get("If-None-Match") == etag(version) {
					return c.SendStatus(304)
				}
			}
			return response.Success(c, 200, "", result)
		})...)
	}
	mutations := []struct{ method, path string }{
		{"POST", "/database/collections"}, {"DELETE", "/database/collections/:id"}, {"POST", "/database/collections/:id/restore"},
		{"POST", "/database/rules"}, {"PUT", "/database/rules/:scope/draft"}, {"POST", "/database/rules/:scope/deploy"}, {"DELETE", "/database/rules/:scope"}, {"POST", "/database/rules/:scope/rollback"},
		{"POST", "/database/indexes"}, {"DELETE", "/database/indexes/:id"}, {"POST", "/database/indexes/:id/rebuild"}, {"PATCH", "/database/indexes/:id/ttl"},
		{"PUT", "/policies/:name"}, {"DELETE", "/policies/:name"}, {"PUT", "/security/enforcement"},
	}
	for _, v := range mutations {
		route := v
		handlers := scoped([]string{"configuration.apply"}, 10, func(c *fiber.Ctx, a Actor) error {
			planID, e := uuid.Parse(c.Get("X-Superso-Plan-ID"))
			if e != nil {
				return writeFailure(c, fault(428, "PRECONDITION_REQUIRED"))
			}
			approvalID, e := uuid.Parse(c.Get("X-Superso-Approval-ID"))
			if e != nil {
				return writeFailure(c, fault(428, "PRECONDITION_REQUIRED"))
			}
			key, e := uuid.Parse(c.Get("Idempotency-Key"))
			if e != nil {
				return writeFailure(c, fault(428, "PRECONDITION_REQUIRED"))
			}
			spec := json.RawMessage(c.Body())
			if len(spec) == 0 {
				spec = json.RawMessage(`{}`)
			}
			normalized, e := canonical(spec)
			if e != nil {
				return writeFailure(c, e)
			}
			p, e := s.GetPlan(c.UserContext(), a, planID)
			if e != nil {
				return writeFailure(c, e)
			}
			if len(p.Commands) != 1 {
				return writeFailure(c, fault(412, "APPROVAL_INVALID"))
			}
			cmd := p.Commands[0]
			if cmd.Method != c.Method() || cmd.Route != relativeRoute(c) || string(cmd.Spec) != string(normalized) {
				return writeFailure(c, fault(412, "APPROVAL_INVALID"))
			}
			if cmd.ExpectedRevision == "" {
				if c.Get("If-None-Match") != "*" {
					return writeFailure(c, fault(428, "PRECONDITION_REQUIRED"))
				}
			} else if precondition(c) != cmd.ExpectedRevision {
				return writeFailure(c, fault(409, "VERSION_CONFLICT"))
			}
			op, e := s.Apply(c.UserContext(), a, planID, approvalID, key, p.BaseRevision, c.GetRespHeader("X-Request-ID"))
			if e != nil {
				return writeFailure(c, e)
			}
			return response.Success(c, 202, "", op)
		})
		g.Add(route.method, route.path, handlers...)
	}
}
func relativeRoute(c *fiber.Ctx) string {
	prefix := "/v1/management/projects/" + c.Params("projectId")
	return strings.TrimPrefix(c.Path(), prefix)
}
