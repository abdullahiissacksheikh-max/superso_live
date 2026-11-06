// Package routes registers the Analytics admin routes:
//
//	GET /api/v1/projects/:projectId/analytics/overview
//	GET /api/v1/projects/:projectId/analytics/activity
//
// Both require the admin JWT (middleware.JWTProtected) and that the caller
// owns :projectId. A project that does not exist and one owned by another
// developer both return 404, so existence is not revealed (same rule as the
// Auth and Project modules).
package routes

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"superso.io/core/internal/middleware"
	anErrors "superso.io/core/internal/modules/analytics/errors"
	"superso.io/core/internal/modules/analytics/handler"
	"superso.io/core/internal/modules/analytics/service"
	projectErrors "superso.io/core/internal/modules/project/errors"
	projectRepo "superso.io/core/internal/modules/project/repository"
	"superso.io/core/pkg/response"
)

// RegisterAnalyticsRoutes mounts the Analytics admin routes on api (/api/v1).
func RegisterAnalyticsRoutes(api fiber.Router, svc service.Service, projects projectRepo.ProjectRepository, jwtSecret string) {
	h := handler.New(svc)
	g := api.Group("/projects/:projectId/analytics", middleware.JWTProtected(jwtSecret), ownedProject(projects))
	g.Get("/overview", h.Overview)
	g.Get("/activity", h.Activity)
}

// ownedProject requires the authenticated developer to own :projectId and
// stores the project for the handlers.
func ownedProject(projects projectRepo.ProjectRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		adminID, ok := c.Locals("admin_id").(uuid.UUID)
		if !ok || adminID == uuid.Nil {
			return response.CodedError(c, fiber.StatusUnauthorized, anErrors.CodeUnauthorized, "admin authentication required")
		}
		pid, err := uuid.Parse(c.Params("projectId"))
		if err != nil {
			return response.CodedError(c, fiber.StatusNotFound, anErrors.CodeProjectNotFound, "project not found")
		}
		p, err := projects.FindByID(c.UserContext(), pid, adminID)
		switch {
		case errors.Is(err, projectErrors.ErrProjectNotFound), errors.Is(err, projectErrors.ErrNotProjectOwner), err == nil && p == nil:
			return response.CodedError(c, fiber.StatusNotFound, anErrors.CodeProjectNotFound, "project not found")
		case err != nil:
			slog.Error("analytics: project lookup failed", "project_id", pid, "error", err)
			return response.CodedError(c, fiber.StatusInternalServerError, anErrors.CodeQueryFailed, "project could not be loaded; please retry")
		}
		c.Locals(handler.LocalProject, p)
		return c.Next()
	}
}
