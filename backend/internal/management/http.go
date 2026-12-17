package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

type HTTPAuth struct {
	Require func(...string) fiber.Handler
	Subject func(*fiber.Ctx) (Actor, bool)
	Owner   func(bool) fiber.Handler
}

// ResourceReader belongs to the authoritative module adapter, not an SDK-side
// policy engine. ETags are returned with metadata, never derived from secrets.
type ResourceReader interface {
	Read(context.Context, *sql.Tx, uuid.UUID, string, url.Values) (any, string, error)
	ValidateResource(context.Context, *sql.Tx, uuid.UUID, string, json.RawMessage) (Validation, error)
}
type limitWindow struct {
	start time.Time
	count int
}
type routeLimits struct {
	mu      sync.Mutex
	windows map[string]limitWindow
}

func (l *routeLimits) allow(key string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if l.windows == nil {
		l.windows = map[string]limitWindow{}
	}
	if len(l.windows) > 10000 {
		for k, w := range l.windows {
			if now.Sub(w.start) > time.Minute {
				delete(l.windows, k)
			}
		}
		if len(l.windows) > 10000 {
			return false
		}
	}
	w := l.windows[key]
	if now.Sub(w.start) >= time.Minute {
		w = limitWindow{start: now}
	}
	w.count++
	l.windows[key] = w
	return w.count <= max
}
func writeFailure(c *fiber.Ctx, err error) error {
	if f, ok := classifiedFault(err); ok {
		return response.CodedError(c, f.Status, f.Code, f.Message)
	}
	return response.CodedError(c, 503, "MANAGEMENT_UNAVAILABLE", "management operation unavailable")
}
func uuidParam(c *fiber.Ctx, name string) (uuid.UUID, error) {
	v, e := uuid.Parse(c.Params(name))
	if e != nil {
		return uuid.Nil, fault(400, "VALIDATION_FAILED")
	}
	return v, nil
}
func etag(v string) string { return `"` + v + `"` }
func precondition(c *fiber.Ctx) string {
	v := c.Get("If-Match")
	if len(v) < 3 || !strings.HasPrefix(v, `"`) || !strings.HasSuffix(v, `"`) || strings.HasPrefix(v, "W/") {
		return ""
	}
	return strings.Trim(v, `"`)
}
func body(c *fiber.Ctx, v any) error { return decodeStrict(c.Body(), v) }

func Register(root, dashboard fiber.Router, s *Service, auth HTTPAuth) {
	if s.commitFence == nil {
		panic("management requires a transactional delegation fence before routing")
	}
	if auth.Require == nil || auth.Subject == nil || auth.Owner == nil {
		panic("management requires explicit authorization adapters")
	}
	limits := &routeLimits{}
	scoped := func(scopes []string, max int, h func(*fiber.Ctx, Actor) error) []fiber.Handler {
		return []fiber.Handler{auth.Require(scopes...), func(c *fiber.Ctx) error {
			a, ok := auth.Subject(c)
			if !ok {
				return writeFailure(c, fault(401, "MANAGEMENT_UNAUTHENTICATED"))
			}
			// Private dashboard intent actors never enter generic management
			// HTTP inventory/resource/history or token plan/operation routes.
			if internalIntent(a) {
				return writeFailure(c, intentDenied())
			}
			p, e := uuidParam(c, "projectId")
			if e != nil {
				return writeFailure(c, e)
			}
			if e = a.check(p, scopes...); e != nil {
				return writeFailure(c, e)
			}
			c.SetUserContext(withActor(c.UserContext(), a))
			c.Set("Cache-Control", "no-store")
			rid := c.Get("X-Request-ID")
			if id, e := uuid.Parse(rid); e != nil {
				rid = uuid.NewString()
			} else {
				rid = id.String()
			}
			c.Set("X-Request-ID", rid)
			if !limits.allow(a.GrantID.String()+c.Route().Path, max) || !limits.allow(p.String()+c.Route().Path, max*3) {
				c.Set("Retry-After", "60")
				return writeFailure(c, fault(429, "RATE_LIMITED"))
			}
			return h(c, a)
		}}
	}
	g := root.Group("/v1/management/projects/:projectId")
	readScopes := []string{"configuration.read", "collections.read", "rules.read", "indexes.read", "policies.read", "security.read"}
	for _, path := range []string{"/configuration", "/configuration/export"} {
		endpoint := path
		g.Get(path, scoped(readScopes, 120, func(c *fiber.Ctx, a Actor) error {
			snapshot, e := s.Discover(c.UserContext(), a)
			if e != nil {
				return writeFailure(c, e)
			}
			c.Set("ETag", etag(snapshot.ProjectRevision))
			if c.Get("If-None-Match") == etag(snapshot.ProjectRevision) {
				return c.SendStatus(304)
			}
			if endpoint == "/configuration/export" {
				var config map[string]any
				if err := json.Unmarshal(snapshot.Configuration, &config); err != nil {
					return writeFailure(c, err)
				}
				config["baseline"] = fiber.Map{"project_revision": snapshot.ProjectRevision, "digest": snapshot.Digest}
				return response.Success(c, 200, "", config)
			}
			return response.Success(c, 200, "", snapshot)
		})...)
	}
	g.Post("/configuration/validate", scoped(readScopes, 30, func(c *fiber.Ctx, a Actor) error {
		var config json.RawMessage
		if e := body(c, &config); e != nil {
			return writeFailure(c, e)
		}
		tx, e := s.begin(c.UserContext())
		if e != nil {
			return writeFailure(c, e)
		}
		defer tx.Rollback()
		rev, _, e := head(c.UserContext(), tx, a.ProjectID, false)
		if e != nil {
			return writeFailure(c, e)
		}
		commands, e := s.adapter.Plan(c.UserContext(), tx, a.ProjectID, config)
		v := Validation{ProjectRevision: revision(rev), Errors: []Diagnostic{}, Warnings: []Diagnostic{}, Dependencies: []string{}}
		if e == nil {
			commands, e = normalizeCommands(commands)
		}
		if e == nil {
			_, e = s.adapter.Validate(c.UserContext(), tx, a.ProjectID, commands)
		}
		if e != nil {
			v.Errors = append(v.Errors, Diagnostic{Path: "/", Code: safeError(e)})
		} else {
			v.Valid = true
			v.Normalized = json.RawMessage(config)
			v.Digest, _ = digest(json.RawMessage(config))
		}
		return response.Success(c, 200, "", v)
	})...)
	g.Post("/configuration/plans", scoped([]string{"configuration.plan"}, 10, func(c *fiber.Ctx, a Actor) error {
		var input PlanInput
		if e := body(c, &input); e != nil {
			return writeFailure(c, e)
		}
		p, e := s.Plan(c.UserContext(), a, input, c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 201, "", p)
	})...)
	g.Get("/configuration/plans/:planId", scoped([]string{"configuration.read"}, 120, func(c *fiber.Ctx, a Actor) error {
		id, e := uuidParam(c, "planId")
		if e != nil {
			return writeFailure(c, e)
		}
		p, e := s.GetPlan(c.UserContext(), a, id)
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 200, "", p)
	})...)
	g.Get("/configuration/plans/:planId/approval", scoped([]string{"configuration.read", "configuration.apply"}, 120, func(c *fiber.Ctx, a Actor) error {
		id, e := uuidParam(c, "planId")
		if e != nil {
			return writeFailure(c, e)
		}
		v, e := s.GetApproval(c.UserContext(), a, id)
		if errors.Is(e, ErrNotFound) {
			return response.Success(c, 200, "", fiber.Map{"status": "pending"})
		}
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 200, "", v)
	})...)
	g.Post("/configuration/plans/:planId/approvals", scoped([]string{"configuration.approve"}, 10, func(c *fiber.Ctx, a Actor) error {
		var in struct {
			Digest    string    `json:"digest"`
			ReceiptID uuid.UUID `json:"receipt_id"`
		}
		if e := body(c, &in); e != nil {
			return writeFailure(c, e)
		}
		id, e := uuidParam(c, "planId")
		if e != nil {
			return writeFailure(c, e)
		}
		v, e := s.GetApproval(c.UserContext(), a, id)
		if e != nil {
			return writeFailure(c, e)
		}
		if in.Digest != v.Digest || in.ReceiptID != v.ReceiptID {
			return writeFailure(c, fault(412, "APPROVAL_INVALID"))
		}
		return response.Success(c, 200, "", v)
	})...)
	g.Post("/configuration/plans/:planId/apply", scoped([]string{"configuration.apply"}, 10, func(c *fiber.Ctx, a Actor) error {
		var in struct {
			ApprovalID uuid.UUID `json:"approval_id"`
		}
		if e := body(c, &in); e != nil {
			return writeFailure(c, e)
		}
		id, e := uuidParam(c, "planId")
		if e != nil {
			return writeFailure(c, e)
		}
		key, e := uuid.Parse(c.Get("Idempotency-Key"))
		if e != nil || precondition(c) == "" {
			return writeFailure(c, fault(428, "PRECONDITION_REQUIRED"))
		}
		op, e := s.Apply(c.UserContext(), a, id, in.ApprovalID, key, precondition(c), c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 202, "", op)
	})...)
	g.Get("/operations/:id", scoped([]string{"operations.read"}, 120, func(c *fiber.Ctx, a Actor) error {
		id, e := uuidParam(c, "id")
		if e != nil {
			return writeFailure(c, e)
		}
		op, e := s.GetOperation(c.UserContext(), a, id)
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 200, "", op)
	})...)
	g.Post("/operations/:id/cancel", scoped([]string{"operations.cancel", "configuration.apply"}, 10, func(c *fiber.Ctx, a Actor) error {
		var in struct {
			Reason string `json:"reason"`
		}
		if e := body(c, &in); e != nil || in.Reason == "" || len(in.Reason) > 256 {
			return writeFailure(c, fault(400, "VALIDATION_FAILED"))
		}
		id, e := uuidParam(c, "id")
		if e != nil {
			return writeFailure(c, e)
		}
		op, e := s.Cancel(c.UserContext(), a, id, c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 200, "", op)
	})...)
	g.Post("/configuration/verify", scoped(readScopes, 30, func(c *fiber.Ctx, a Actor) error {
		var in struct {
			ExpectedDigest string     `json:"expected_digest"`
			OperationID    *uuid.UUID `json:"operation_id,omitempty"`
		}
		if e := body(c, &in); e != nil || len(in.ExpectedDigest) != 64 {
			return writeFailure(c, fault(400, "VALIDATION_FAILED"))
		}
		snapshot, e := s.Discover(c.UserContext(), a)
		if e != nil {
			return writeFailure(c, e)
		}
		drift := []any{}
		if snapshot.Digest != in.ExpectedDigest {
			drift = append(drift, fiber.Map{"resource": "configuration", "code": "DIGEST_MISMATCH", "expected_digest": in.ExpectedDigest, "actual_digest": snapshot.Digest})
		}
		return response.Success(c, 200, "", fiber.Map{"converged": snapshot.Digest == in.ExpectedDigest, "expected_digest": in.ExpectedDigest, "actual_digest": snapshot.Digest, "drift": drift, "runtime_evidence": []any{}, "limitations": []string{"configuration convergence does not prove runtime application flows"}})
	})...)
	dashboard.Get("/projects/:projectId/management/plans/:planId", auth.Owner(false), func(c *fiber.Ctx) error {
		owner, ok := c.Locals("admin_id").(uuid.UUID)
		if !ok {
			return writeFailure(c, fault(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		project, e := uuidParam(c, "projectId")
		if e != nil {
			return writeFailure(c, e)
		}
		id, e := uuidParam(c, "planId")
		if e != nil {
			return writeFailure(c, e)
		}
		plan, e := s.GetOwnerPlan(c.UserContext(), owner, project, id)
		if e != nil {
			return writeFailure(c, e)
		}
		c.Set("Cache-Control", "no-store")
		return response.Success(c, 200, "", plan)
	})
	dashboard.Post("/projects/:projectId/management/plans/:planId/confirm", auth.Owner(true), func(c *fiber.Ctx) error {
		var in struct {
			Digest            string   `json:"digest"`
			ExpectedRevision  string   `json:"expected_revision"`
			Decision          string   `json:"decision"`
			ConfirmationNames []string `json:"confirmation_names"`
		}
		if e := body(c, &in); e != nil {
			return writeFailure(c, e)
		}
		if in.Decision != "approve" {
			return writeFailure(c, fault(400, "VALIDATION_FAILED"))
		}
		owner, ok := c.Locals("admin_id").(uuid.UUID)
		if !ok {
			return writeFailure(c, fault(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		project, e := uuidParam(c, "projectId")
		if e != nil {
			return writeFailure(c, e)
		}
		id, e := uuidParam(c, "planId")
		if e != nil {
			return writeFailure(c, e)
		}
		// Exact destructive confirmation strings must match the adapter-produced impact.
		p, e := s.GetOwnerPlan(c.UserContext(), owner, project, id)
		if e != nil {
			return writeFailure(c, e)
		}
		if expected, ok := p.Impact["confirmation_names"].([]any); ok {
			if len(expected) != len(in.ConfirmationNames) {
				return writeFailure(c, fault(400, "VALIDATION_FAILED"))
			}
			for i, n := range expected {
				if n != in.ConfirmationNames[i] {
					return writeFailure(c, fault(400, "VALIDATION_FAILED"))
				}
			}
		}
		approval, e := s.ConfirmOwner(c.UserContext(), owner, project, id, in.Digest, in.ExpectedRevision, c.Get("X-Request-ID"))
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 200, "", approval)
	})
	registerResources(g, s, auth, scoped)
	registerHistory(g, s, scoped)
}

type scopedHandler func([]string, int, func(*fiber.Ctx, Actor) error) []fiber.Handler
