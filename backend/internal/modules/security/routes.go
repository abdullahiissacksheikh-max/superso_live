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
	"strconv"
	"strings"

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
	_, err := authz.Parse(body.Expression)
	if err != nil {
		return response.CodedError(c, fiber.StatusBadRequest, "INVALID_POLICY", err.Error())
	}
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	expected, valid := policyPrecondition(c.Get("If-Match"))
	if !valid {
		return response.CodedError(c, 400, "INVALID_PRECONDITION", "invalid security configuration version")
	}
	if err := h.store.SetPolicyCAS(c.UserContext(), pid, name, body.Expression, adminID.String(), expected); err != nil {
		return securityMutationError(c, err)
	}
	slog.Info("security: policy updated", "project_id", pid, "policy", name, "admin_id", adminID)
	return response.Success(c, fiber.StatusOK, "policy saved", fiber.Map{"name": name, "expression": body.Expression})
}

func (h *handler) deletePolicy(c *fiber.Ctx) error {
	pid, name := pidOf(c), c.Params("name")
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	expected, valid := policyPrecondition(c.Get("If-Match"))
	if !valid {
		return response.CodedError(c, 400, "INVALID_PRECONDITION", "invalid security configuration version")
	}
	if err := h.store.DeletePolicyCAS(c.UserContext(), pid, name, expected, adminID.String()); err != nil {
		return securityMutationError(c, err)
	}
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
	if c.Query("versioned") == "1" {
		m, err := h.store.VersionedModes(c.UserContext(), pidOf(c))
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, "failed to load versioned modes")
		}
		return response.Success(c, fiber.StatusOK, "modes loaded", m)
	}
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
	if (svc != authz.ServiceNotifications && svc != authz.ServiceStorage && svc != authz.ServiceAI) || (body.Mode != authz.ModeEnforced && body.Mode != authz.ModeReportOnly) {
		return response.CodedError(c, 400, "INVALID_MODE", "invalid enforcement mode")
	}
	adminID, _ := c.Locals("admin_id").(uuid.UUID)
	expected, valid := policyPrecondition(c.Get("If-Match"))
	if !valid {
		return response.CodedError(c, 400, "INVALID_PRECONDITION", "invalid security configuration version")
	}
	if err := h.store.SetModeCAS(c.UserContext(), pid, svc, body.Mode, expected, adminID.String()); err != nil {
		return securityMutationError(c, err)
	}
	slog.Info("security: enforcement mode changed", "project_id", pid, "service", svc, "mode", body.Mode, "admin_id", adminID)
	return response.Success(c, fiber.StatusOK, "mode saved", fiber.Map{"service": svc, "mode": body.Mode})
}

// Existing dashboard clients remain valid without If-Match; updated clients can send
// the exact numeric version. All legacy mutations still invalidate management plans.
func policyPrecondition(raw string) (*int64, bool) {
	if raw == "" {
		return nil, true
	}
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return nil, false
	}
	return &n, true
}
func securityMutationError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, authz.ErrUnknownPolicy):
		return response.CodedError(c, 404, "UNKNOWN_POLICY", "unknown policy name")
	case errors.Is(err, authz.ErrVersionConflict):
		return response.CodedError(c, 409, "VERSION_CONFLICT", "security configuration has changed")
	case errors.Is(err, authz.ErrInvalid):
		return response.CodedError(c, 400, "INVALID_POLICY", "invalid policy expression")
	case errors.Is(err, authz.ErrPolicyValidatorUnavailable):
		return response.CodedError(c, 503, "SECURITY_UNAVAILABLE", "transactional security validation unavailable")
	}
	var de *dbErrors.DatabaseError
	if errors.As(err, &de) {
		return response.CodedError(c, de.StatusCode, de.Code, de.Message)
	}
	// Root coordinator errors may expose only a safe stable code/status interface.
	var coded interface {
		HTTPStatus() int
		ErrorCode() string
	}
	if errors.As(err, &coded) {
		return response.CodedError(c, coded.HTTPStatus(), coded.ErrorCode(), "security configuration mutation rejected")
	}
	return response.CodedError(c, 503, "SECURITY_UNAVAILABLE", "security configuration mutation unavailable")
}
