package middleware

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// DeviceActivityMiddleware updates device last_seen_at and last_ip in the background
// after every authenticated request. It must be placed AFTER UserAuthMiddleware so that
// LocalUserID is already set in Fiber locals.
//
// Failures are logged inside the TrackingService and never propagated to the caller.
// Uses context.Background() so the goroutine is safe after the Fiber handler returns.
func DeviceActivityMiddleware(tracking extSvc.TrackingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Let the handler run first.
		err := c.Next()

		// Extract user context set by UserAuthMiddleware.
		userIDStr, _ := c.Locals(LocalUserID).(string)
		if userIDStr == "" {
			return err
		}
		userID, parseErr := uuid.Parse(userIDStr)
		if parseErr != nil {
			return err
		}
		projectID := GetProjectID(c)
		if projectID == uuid.Nil {
			return err
		}

		ua := c.Get("User-Agent")
		ip := c.IP()

		go tracking.UpdateDeviceActivity(context.Background(), userID, projectID, ua, ip)

		return err
	}
}
