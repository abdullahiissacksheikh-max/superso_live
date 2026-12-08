// Package security is the owner (dashboard) API for project policies and
// per-service enforcement modes (ARCH-08, workstream C; UI in D).
//
//	GET    /api/v1/projects/:projectId/security/policies
//	PUT    /api/v1/projects/:projectId/security/policies/:name   {"expression": <expr>}
//	DELETE /api/v1/projects/:projectId/security/policies/:name   (restore default)
//	GET    /api/v1/projects/:projectId/security/modes
//	PUT    /api/v1/projects/:projectId/security/modes/:service   {"mode": "enforced"|"report_only"}
//
// Owner only (dashboard session of the project's developer). Saving a policy
// that references a role collection re-checks that every role source stays
// write-protected.
package security

import (
	"context"
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/middleware"
	apikeyValidator "superso.io/core/internal/modules/apikey/validator"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbSvc "superso.io/core/internal/modules/database/service"
	projectRepo "superso.io/core/internal/modules/project/repository"
	"superso.io/core/pkg/response"
)

// RoleSourceChecker verifies role-source protection with extra expressions
// (the database rules service implements it).
type RoleSourceChecker interface {
	CheckRoleSources(ctx context.Context, projectID uuid.UUID, extra ...*authz.Expr) error
	RoleSourceReview(ctx context.Context, projectID uuid.UUID) ([]dbSvc.RoleReviewItem, error)
}

type handler struct {
	store    *authz.Store
	projects projectRepo.ProjectRepository
	roles    RoleSourceChecker
}

// RegisterRoutes mounts the owner security API under router (/api/v1).
func RegisterRoutes(router fiber.Router, store *authz.Store, projects projectRepo.ProjectRepository, roles RoleSourceChecker, jwtSecret string) {
	h := &handler{store: store, projects: projects, roles: roles}
	g := router.Group("/projects/:projectId/security")
	g.Use(middleware.JWTProtected(jwtSecret))
	g.Use(h.owner)
	g.Get("/policies", h.listPolicies)
	g.Put("/policies/:name", h.setPolicy)
	g.Delete("/policies/:name", h.deletePolicy)
	g.Get("/modes", h.listModes)
	g.Get("/role-sources/review", h.roleReview)
	g.Get("/would-deny", h.wouldDeny)
	g.Get("/capabilities", h.capabilities)
	g.Put("/modes/:service", h.setMode)
}

// owner allows only the project's developer.
func (h *handler) owner(c *fiber.Ctx) error {
	pid, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project ID")
	}
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	p, err := h.projects.FindByID(c.UserContext(), pid, adminID)
	if err != nil || p == nil || adminID == uuid.Nil || p.DeveloperID != adminID {
		return response.Error(c, fiber.StatusNotFound, "project not found")
	}
	c.Locals("security_project_id", pid)
	return c.Next()
}

func pidOf(c *fiber.Ctx) uuid.UUID {
	v, _ := c.Locals("security_project_id").(uuid.UUID)
	return v
}

func (h *handler) listPolicies(c *fiber.Ctx) error {
	list, err := h.store.Policies(c.UserContext(), pidOf(c))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load policies")
	}
	return response.Success(c, fiber.StatusOK, "policies loaded", list)
}

func (h *handler) setPolicy(c *fiber.Ctx) error {
	pid, name := pidOf(c), c.Params("name")
	var body struct {
		Expression interface{} `json:"expression"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_POLICY", "invalid request body")
	}
	e, err := authz.Parse(body.Expression)
	if err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_POLICY", err.Error())
	}
	if h.roles != nil {
		if err := h.roles.CheckRoleSources(c.UserContext(), pid, e); err != nil {
			var de *dbErrors.DatabaseError
			if errors.As(err, &de) {
				return response.CodedError(c, de.StatusCode, de.Code, de.Message)
			}
			return response.Error(c, fiber.StatusInternalServerError, "failed to check role sources")
		}
	}
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	if err := h.store.SetPolicy(c.UserContext(), pid, name, body.Expression, adminID.String()); err != nil {
		switch {
		case errors.Is(err, authz.ErrUnknownPolicy):
			return response.CodedError(c, fiber.StatusNotFound, "UNKNOWN_POLICY", "unknown policy name")
		case errors.Is(err, authz.ErrInvalid):
			return response.CodedError(c, fiber.StatusBadRequest, "INVALID_POLICY", err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to save policy")
	}
	slog.Info("security: policy updated", "project_id", pid, "policy", name, "admin_id", adminID)
	return response.Success(c, fiber.StatusOK, "policy saved", fiber.Map{"name": name, "expression": body.Expression})
}

func (h *handler) deletePolicy(c *fiber.Ctx) error {
	pid, name := pidOf(c), c.Params("name")
	if err := h.store.DeletePolicy(c.UserContext(), pid, name); err != nil {
		if errors.Is(err, authz.ErrUnknownPolicy) {
			return response.CodedError(c, fiber.StatusNotFound, "UNKNOWN_POLICY", "unknown policy name")
		}
		return response.Error(c, fiber.StatusInternalServerError, "failed to delete policy")
	}
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	slog.Info("security: policy reset to default", "project_id", pid, "policy", name, "admin_id", adminID)
	return response.Success(c, fiber.StatusOK, "policy reset to default", nil)
}

// roleReview lists role documents written by the user they describe, for
// owner review after a collection becomes a role source (ids only).
func (h *handler) roleReview(c *fiber.Ctx) error {
	if h.roles == nil {
		return response.Success(c, fiber.StatusOK, "role documents to review", []dbSvc.RoleReviewItem{})
	}
	items, err := h.roles.RoleSourceReview(c.UserContext(), pidOf(c))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to review role sources")
	}
	return response.Success(c, fiber.StatusOK, "role documents to review", items)
}

// wouldDeny returns report-only denial counts per policy (?days=1..90,
// default 7) — evidence before switching a service to enforced.
func (h *handler) wouldDeny(c *fiber.Ctx) error {
	days := c.QueryInt("days", 7)
	if days <= 0 || days > 90 {
		days = 7
	}
	counts, err := h.store.WouldDeny(c.UserContext(), pidOf(c), days)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load counts")
	}
	return response.Success(c, fiber.StatusOK, "would-deny counts", fiber.Map{"days": days, "policies": counts})
}

// capabilities reports server settings the dashboard needs before offering
// options (no values, booleans only).
func (h *handler) capabilities(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, "capabilities", fiber.Map{
		"trusted_proxies_configured": apikeyValidator.TrustedProxiesConfigured(),
	})
}

func (h *handler) listModes(c *fiber.Ctx) error {
	m, err := h.store.Modes(c.UserContext(), pidOf(c))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "failed to load modes")
	}
	return response.Success(c, fiber.StatusOK, "modes loaded", m)
}

func (h *handler) setMode(c *fiber.Ctx) error {
	pid, svc := pidOf(c), c.Params("service")
	var body struct {
		Mode string `json:"mode"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_MODE", "invalid request body")
	}
	if err := h.store.SetMode(c.UserContext(), pid, svc, body.Mode); err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_MODE", err.Error())
	}
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	slog.Info("security: enforcement mode changed", "project_id", pid, "service", svc, "mode", body.Mode, "admin_id", adminID)
	return response.Success(c, fiber.StatusOK, "mode saved", fiber.Map{"service": svc, "mode": body.Mode})
}
