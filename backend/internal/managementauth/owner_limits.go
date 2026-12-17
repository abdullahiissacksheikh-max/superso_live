package managementauth

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// OwnerRateLimit reuses the canonical owner buckets for first-party adapters.
// It must follow the session and Owner middleware; it does not authenticate.
func (s *Service) OwnerRateLimit(write bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		noStore(c)
		actor, ok := c.Locals("admin_id").(uuid.UUID)
		project, projectOK := c.Locals("management_owner_project").(uuid.UUID)
		version, versionOK := c.Locals("admin_session_version").(int64)
		path, err := uuid.Parse(c.Params("projectId"))
		if !ok || actor == uuid.Nil || !projectOK || project == uuid.Nil || !versionOK || version < 0 || err != nil || path != project {
			return writeErr(c, fail(401, "MANAGEMENT_UNAUTHENTICATED"))
		}
		if write {
			err = s.limited(c.UserContext(), "owner-write", actor.String(), 10, time.Minute)
		} else {
			err = s.inventoryLimit(c, actor)
		}
		if err != nil {
			return writeErr(c, err)
		}
		return c.Next()
	}
}
