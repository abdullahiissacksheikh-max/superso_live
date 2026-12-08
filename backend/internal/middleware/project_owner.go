package middleware

import (
	"context"
	"log/slog"
	"strings"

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
		// Use-middlewares do not receive route params: read the segment after
		// "/projects/" from the path.
		pid, err := uuid.Parse(projectSegment(c.Path()))
		if err != nil {
			return response.CodedError(c, fiber.StatusNotFound, "PROJECT_NOT_FOUND", "project not found")
		}
		adminID, _ := c.Locals("admin_id").(uuid.UUID)
		if adminID == uuid.Nil {
			return response.Error(c, fiber.StatusUnauthorized, "authentication required")
		}
		if err := owns(c.UserContext(), pid, adminID); err != nil {
			slog.Warn("dashboard: project access refused", "project_id", pid, "admin_id", adminID, "path", c.Path())
			return response.CodedError(c, fiber.StatusNotFound, "PROJECT_NOT_FOUND", "project not found")
		}
		return c.Next()
	}
}

// projectSegment returns the path segment after "/projects/".
func projectSegment(path string) string {
	i := strings.Index(path, "/projects/")
	if i < 0 {
		return ""
	}
	rest := path[i+len("/projects/"):]
	if j := strings.IndexByte(rest, '/'); j >= 0 {
		rest = rest[:j]
	}
	return rest
}
