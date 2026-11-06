package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	authRepo "superso.io/core/internal/modules/auth/repository"
	authModel "superso.io/core/internal/modules/auth/model"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
	"superso.io/core/pkg/fingerprint"
	"superso.io/core/pkg/ua"
)

// DeviceHandler handles end-user device management endpoints:
//
//	GET    /v1/auth/devices               — list devices (current device marked)
//	POST   /v1/auth/devices/:id/trust     — trust a device
//	DELETE /v1/auth/devices/:id/trust     — untrust a device
type DeviceHandler struct {
	deviceRepo authRepo.DeviceRepository
	tracking   extSvc.TrackingService
}

// NewDeviceHandler constructs a DeviceHandler.
func NewDeviceHandler(deviceRepo authRepo.DeviceRepository, tracking extSvc.TrackingService) *DeviceHandler {
	return &DeviceHandler{deviceRepo: deviceRepo, tracking: tracking}
}

// deviceResponse is the JSON response for a single device, augmented with
// the IsCurrent flag that the repository model doesn't carry.
type deviceResponse struct {
	*authModel.AuthDevice
	IsCurrent bool `json:"is_current"`
}

// ListDevices returns all devices for the authenticated user.
// The device whose fingerprint matches the current request is marked is_current=true.
func (h *DeviceHandler) ListDevices(c *fiber.Ctx) error {
	userID, projectID, err := extractUserAndProject(c)
	if err != nil {
		return unauthorized(c, "authentication required")
	}

	devices, err := h.deviceRepo.ListByUser(context.Background(), userID, projectID)
	if err != nil {
		return internalError(c, err)
	}

	// Compute current device fingerprint so we can mark it.
	currentFP := currentFingerprint(c)

	result := make([]deviceResponse, 0, len(devices))
	for _, d := range devices {
		isCurrent := currentFP != "" && d.Fingerprint != nil && *d.Fingerprint == currentFP
		result = append(result, deviceResponse{AuthDevice: d, IsCurrent: isCurrent})
	}

	return ok(c, "devices retrieved", result, nil)
}

// TrustDevice marks a device as trusted.
func (h *DeviceHandler) TrustDevice(c *fiber.Ctx) error {
	userID, projectID, err := extractUserAndProject(c)
	if err != nil {
		return unauthorized(c, "authentication required")
	}

	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid device ID")
	}

	if err := h.deviceRepo.TrustDevice(context.Background(), deviceID, userID, projectID); err != nil {
		return internalError(c, err)
	}

	// Record trust event in activity log.
	bgCtx := context.Background()
	go h.tracking.RecordActivity(bgCtx, userID, projectID,
		authModel.EventTrustedDeviceAdded, clientIP(c), clientUA(c),
		map[string]string{"device_id": deviceID.String()})

	return ok(c, "device trusted", nil, nil)
}

// UntrustDevice removes trust from a device.
func (h *DeviceHandler) UntrustDevice(c *fiber.Ctx) error {
	userID, projectID, err := extractUserAndProject(c)
	if err != nil {
		return unauthorized(c, "authentication required")
	}

	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid device ID")
	}

	if err := h.deviceRepo.UntrustDevice(context.Background(), deviceID, userID, projectID); err != nil {
		return internalError(c, err)
	}

	bgCtx := context.Background()
	go h.tracking.RecordActivity(bgCtx, userID, projectID,
		authModel.EventTrustedDeviceRemoved, clientIP(c), clientUA(c),
		map[string]string{"device_id": deviceID.String()})

	return ok(c, "device untrusted", nil, nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

// extractUserAndProject reads user_id and project_id from Fiber locals set by
// UserAuthMiddleware and APIKeyMiddleware.
func extractUserAndProject(c *fiber.Ctx) (uuid.UUID, uuid.UUID, error) {
	userIDStr, _ := c.Locals(extMiddleware.LocalUserID).(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	projectID := extMiddleware.GetProjectID(c)
	if projectID == uuid.Nil {
		return uuid.Nil, uuid.Nil, fiber.ErrUnauthorized
	}
	return userID, projectID, nil
}

// currentFingerprint generates the fingerprint for the current HTTP request.
// Used to mark the active device in list responses.
func currentFingerprint(c *fiber.Ctx) string {
	uaStr := c.Get("User-Agent")
	if uaStr == "" {
		return ""
	}
	parsed := ua.Parse(uaStr)
	platform := parsed.Platform
	if p := c.Get("X-Platform"); p != "" {
		platform = p
	}
	sdkMajor := sdkMajor(c.Get("X-SDK-Version"))
	acceptLang := acceptLangPrimary(c.Get("Accept-Language"))
	return fingerprint.Generate(parsed.Browser, parsed.OS, parsed.DeviceType, platform, sdkMajor, acceptLang)
}

func sdkMajor(v string) string {
	for i, ch := range v {
		if ch == '.' {
			return v[:i]
		}
	}
	return v
}

func acceptLangPrimary(s string) string {
	for i, ch := range s {
		if ch == ',' || ch == ';' {
			return s[:i]
		}
	}
	return s
}
