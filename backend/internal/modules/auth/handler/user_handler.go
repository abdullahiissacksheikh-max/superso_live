package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/service"
	"superso.io/core/pkg/response"
)

// UserHandler handles HTTP requests for end-user management.
type UserHandler struct {
	svc         service.UserService
	trackingSvc service.UserTrackingService
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(svc service.UserService, trackingSvc service.UserTrackingService) *UserHandler {
	return &UserHandler{svc: svc, trackingSvc: trackingSvc}
}

// CreateUser handles POST /api/v1/projects/:projectId/auth/users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	var req dto.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if strings.TrimSpace(req.FullName) == "" {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  fiber.Map{"full_name": "full name is required"},
		})
	}

	u, err := h.svc.CreateUser(c.UserContext(), projectID, developerID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusCreated, "user created", u)
}

// ListUsers handles GET /api/v1/projects/:projectId/auth/users
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}

	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 20)
	if limit > 100 {
		limit = 100
	}

	params := dto.ListUsersParams{
		Search:   strings.TrimSpace(c.Query("q", "")),
		Provider: c.Query("provider", ""),
		Status:   c.Query("status", ""),
		Sort:     c.Query("sort", "newest"),
		Page:     page,
		Limit:    limit,
	}

	result, err := h.svc.ListUsers(c.UserContext(), projectID, developerID, params)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "users retrieved", result)
}

// GetUser handles GET /api/v1/projects/:projectId/auth/users/:userId
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	u, err := h.svc.GetUser(c.UserContext(), projectID, developerID, userID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user retrieved", u)
}

// DisableUser handles POST /api/v1/projects/:projectId/auth/users/:userId/disable
func (h *UserHandler) DisableUser(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	u, err := h.svc.DisableUser(c.UserContext(), projectID, developerID, userID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user disabled", u)
}

// EnableUser handles POST /api/v1/projects/:projectId/auth/users/:userId/enable
func (h *UserHandler) EnableUser(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	u, err := h.svc.EnableUser(c.UserContext(), projectID, developerID, userID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user enabled", u)
}

// ResetPassword handles POST /api/v1/projects/:projectId/auth/users/:userId/reset-password
func (h *UserHandler) ResetPassword(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	var req dto.ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if strings.TrimSpace(req.NewPassword) == "" {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  fiber.Map{"new_password": "new password is required"},
		})
	}
	if len(req.NewPassword) < 8 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  fiber.Map{"new_password": "password must be at least 8 characters"},
		})
	}

	if err := h.svc.ResetPassword(c.UserContext(), projectID, developerID, userID, req.NewPassword); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "password reset successfully", nil)
}

// DeleteUser handles DELETE /api/v1/projects/:projectId/auth/users/:userId
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	if err := h.svc.DeleteUser(c.UserContext(), projectID, developerID, userID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user deleted", nil)
}

// GetUserSessions handles GET /api/v1/projects/:projectId/auth/users/:userId/sessions
func (h *UserHandler) GetUserSessions(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	sessions, err := h.trackingSvc.GetSessions(c.UserContext(), projectID, developerID, userID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "sessions retrieved", sessions)
}

// RevokeUserSession handles DELETE /api/v1/projects/:projectId/auth/users/:userId/sessions/:sessionId
func (h *UserHandler) RevokeUserSession(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}
	sessionID, err := uuid.Parse(c.Params("sessionId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid session id")
	}

	if err := h.trackingSvc.RevokeSession(c.UserContext(), projectID, developerID, userID, sessionID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "session revoked", nil)
}

// GetUserDevices handles GET /api/v1/projects/:projectId/auth/users/:userId/devices
func (h *UserHandler) GetUserDevices(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	devices, err := h.trackingSvc.GetDevices(c.UserContext(), projectID, developerID, userID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "devices retrieved", devices)
}

// GetUserActivity handles GET /api/v1/projects/:projectId/auth/users/:userId/activity
func (h *UserHandler) GetUserActivity(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)
	if limit > 100 {
		limit = 100
	}

	activities, total, err := h.trackingSvc.GetActivity(c.UserContext(), projectID, developerID, userID, limit, offset)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "activity retrieved", fiber.Map{
		"activity": activities,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// TrustUserDevice handles POST /api/v1/projects/:projectId/auth/users/:userId/devices/:deviceId/trust
func (h *UserHandler) TrustUserDevice(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}
	deviceID, err := uuid.Parse(c.Params("deviceId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid device id")
	}

	if err := h.trackingSvc.TrustDevice(c.UserContext(), projectID, developerID, userID, deviceID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "device trusted", nil)
}

// UntrustUserDevice handles DELETE /api/v1/projects/:projectId/auth/users/:userId/devices/:deviceId/trust
func (h *UserHandler) UntrustUserDevice(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}
	deviceID, err := uuid.Parse(c.Params("deviceId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid device id")
	}

	if err := h.trackingSvc.UntrustDevice(c.UserContext(), projectID, developerID, userID, deviceID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "device untrusted", nil)
}

// GetUserSecurityOverride handles GET /api/v1/projects/:projectId/auth/users/:userId/security
func (h *UserHandler) GetUserSecurityOverride(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	override, err := h.trackingSvc.GetUserSecurityOverride(c.UserContext(), projectID, developerID, userID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user security override retrieved", override)
}

// UpsertUserSecurityOverride handles PUT /api/v1/projects/:projectId/auth/users/:userId/security
func (h *UserHandler) UpsertUserSecurityOverride(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	var req dto.UpsertUserSecurityOverrideRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	override, err := h.trackingSvc.UpsertUserSecurityOverride(c.UserContext(), projectID, developerID, userID, &req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user security override saved", override)
}

// DeleteUserSecurityOverride handles DELETE /api/v1/projects/:projectId/auth/users/:userId/security
func (h *UserHandler) DeleteUserSecurityOverride(c *fiber.Ctx) error {
	developerID := mustDeveloperID(c)
	if developerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	projectID, err := uuid.Parse(c.Params("projectId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid project id")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid user id")
	}

	if err := h.trackingSvc.DeleteUserSecurityOverride(c.UserContext(), projectID, developerID, userID); err != nil {
		return mapAuthError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "user security override removed", nil)
}
