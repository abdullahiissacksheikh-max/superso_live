package middleware

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

// ProjectOwnerCheck returns nil when developerID owns the project.
type ProjectOwnerCheck func(ctx context.Context, projectID, developerID uuid.UUID) error

// ProjectOwner (ARCH-13) enforces tenant isolation for every dashboard
// route under /api/v1/projects/:projectId/...: the signed-in developer must
// own the project. Mount it with JWTProtected before every module router.
// Before this, several module routers checked only that a dashboard session
// existed, so one developer could read and change another developer's
// project (payment gateway, database, storage, notifications, …).
// A project that does not exist and a foreign project answer the same 404.
func ProjectOwner(owns ProjectOwnerCheck) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// The same param the module handlers read (routing is case-insensitive,
		// so the id must never be re-parsed from the raw path).
		pid, err := uuid.Parse(c.Params("projectId"))
		if err != nil {
			return response.CodedError(c, fiber.StatusNotFound, "PROJECT_NOT_FOUND", "project not found")
		}
		adminID, _ := c.Locals("admin_id").(uuid.UUID)
		if adminID == uuid.Nil {
			return response.Error(c, fiber.StatusUnauthorized, "authentication required")
		}
		if err := owns(c.UserContext(), pid, adminID); err != nil {
			// Not found, another developer's project or a lookup failure: all
			// fail closed with the same answer; the cause is logged.
			slog.Warn("dashboard: project access refused", "project_id", pid, "admin_id", adminID, "path", c.Path(), "reason", err.Error())
			return response.CodedError(c, fiber.StatusNotFound, "PROJECT_NOT_FOUND", "project not found")
		}
		return c.Next()
	}
}
