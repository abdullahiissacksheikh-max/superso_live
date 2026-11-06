// Package handler serves the Analytics admin endpoints.
package handler

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	anErrors "superso.io/core/internal/modules/analytics/errors"
	"superso.io/core/internal/modules/analytics/service"
	"superso.io/core/internal/modules/analytics/validator"
	projectModel "superso.io/core/internal/modules/project/model"
	"superso.io/core/pkg/response"
)

// LocalProject is the Fiber local holding the owned *projectModel.Project,
// set by the routes' ownership middleware.
const LocalProject = "analytics_project"

// Handler serves /api/v1/projects/:projectId/analytics/*.
type Handler struct {
	svc service.Service
	now func() time.Time
}

// New constructs a Handler.
func New(svc service.Service) *Handler { return &Handler{svc: svc, now: time.Now} }

func projectContext(c *fiber.Ctx) (service.ProjectContext, string, bool) {
	p, ok := c.Locals(LocalProject).(*projectModel.Project)
	if !ok || p == nil {
		return service.ProjectContext{}, "", false
	}
	return service.ProjectContext{ID: p.ID, Environment: string(p.Environment), Timezone: p.Timezone}, p.Timezone, true
}

// reportTimezone returns the project timezone if the database supports it,
// otherwise "" (→ UTC with timezone_fallback=true).
func (h *Handler) reportTimezone(c *fiber.Ctx, tz string) (string, error) {
	loc, name, fallback := validator.ResolveLocation(tz)
	if fallback || loc == nil {
		return "", nil
	}
	ok, err := h.svc.TimezoneSupported(c.UserContext(), name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	return name, nil
}

func invalid(c *fiber.Ctx, errs validator.Errors) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "errors": errs})
}

func merge(dst, src validator.Errors) validator.Errors {
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func serviceError(c *fiber.Ctx, err error) error {
	if errors.Is(err, anErrors.ErrAllSourcesFailed) {
		return response.CodedError(c, fiber.StatusServiceUnavailable, anErrors.CodeQueryFailed,
			"analytics data could not be read; please retry")
	}
	return response.CodedError(c, fiber.StatusInternalServerError, anErrors.CodeQueryFailed,
		"analytics data could not be read; please retry")
}

// Overview handles GET /analytics/overview?from&to&services.
func (h *Handler) Overview(c *fiber.Ctx) error {
	p, tz, ok := projectContext(c)
	if !ok {
		return response.CodedError(c, fiber.StatusNotFound, anErrors.CodeProjectNotFound, "project not found")
	}
	tz, err := h.reportTimezone(c, tz)
	if err != nil {
		slog.Error("analytics: timezone lookup failed", "project_id", p.ID, "error", err)
		return serviceError(c, err)
	}
	errs := validator.Errors{}
	r, rErrs := validator.ParseRange(c.Query("from"), c.Query("to"), tz, h.now())
	merge(errs, rErrs)
	services, sErrs := validator.ParseServices(c.Query("services"), h.svc.Sources())
	merge(errs, sErrs)
	if len(errs) > 0 {
		return invalid(c, errs)
	}
	out, err := h.svc.Overview(c.UserContext(), p, r, services)
	if err != nil {
		return serviceError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "analytics overview", out)
}

// Activity handles GET /analytics/activity?from&to&services&outcome&limit&offset.
func (h *Handler) Activity(c *fiber.Ctx) error {
	p, tz, ok := projectContext(c)
	if !ok {
		return response.CodedError(c, fiber.StatusNotFound, anErrors.CodeProjectNotFound, "project not found")
	}
	tz, err := h.reportTimezone(c, tz)
	if err != nil {
		slog.Error("analytics: timezone lookup failed", "project_id", p.ID, "error", err)
		return serviceError(c, err)
	}
	errs := validator.Errors{}
	r, rErrs := validator.ParseRange(c.Query("from"), c.Query("to"), tz, h.now())
	merge(errs, rErrs)
	services, sErrs := validator.ParseServices(c.Query("services"), h.svc.Sources())
	merge(errs, sErrs)
	outcome, oErrs := validator.ParseOutcome(c.Query("outcome"))
	merge(errs, oErrs)
	limit, offset, pErrs := validator.ParsePage(c.Query("limit"), c.Query("offset"))
	merge(errs, pErrs)
	if len(errs) > 0 {
		return invalid(c, errs)
	}
	out, err := h.svc.Activity(c.UserContext(), p, r, services, outcome, limit, offset)
	if err != nil {
		return serviceError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "analytics activity", out)
}
