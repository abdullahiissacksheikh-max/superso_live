package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// CommonHandler handles /v1/auth/* endpoints that are not email/phone specific.
type CommonHandler struct {
	sessionSvc extSvc.SessionService
	userSvc    extSvc.UserService
}

// NewCommonHandler constructs a CommonHandler.
func NewCommonHandler(sessionSvc extSvc.SessionService, userSvc extSvc.UserService) *CommonHandler {
	return &CommonHandler{sessionSvc: sessionSvc, userSvc: userSvc}
}

// Logout revokes the caller's refresh token session.
// POST /v1/auth/logout
func (h *CommonHandler) Logout(c *fiber.Ctx) error {
	var req extDto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.RefreshToken == "" {
		return badRequest(c, "refresh_token is required")
	}
	_ = h.sessionSvc.Revoke(c.UserContext(), req.RefreshToken)
	return ok(c, "Logged out successfully", nil, nil)
}

// Refresh rotates the refresh token and issues a new access token.
// POST /v1/auth/refresh
func (h *CommonHandler) Refresh(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.RefreshToken == "" {
		return badRequest(c, "refresh_token is required")
	}

	access, refresh, expiresIn, err := h.sessionSvc.Refresh(c.UserContext(), projectID, req.RefreshToken)
	if err != nil {
		if err == extErrors.ErrSessionExpired || err == extErrors.ErrSessionNotFound {
			return unauthorized(c, err.Error())
		}
		return internalError(c, err)
	}

	return ok(c, "Token refreshed", extDto.RefreshResult{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, nil)
}

// Me returns the profile of the currently authenticated user.
// GET /v1/auth/me
func (h *CommonHandler) Me(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID, err := localUserID(c)
	if err != nil {
		return unauthorized(c, "invalid access token")
	}

	user, err := h.userSvc.GetByID(c.UserContext(), userID, projectID)
	if err != nil {
		return notFound(c, err.Error())
	}
	return ok(c, "User retrieved", user, nil)
}

// UpdateProfile patches the authenticated user's profile.
// PATCH /v1/auth/profile
func (h *CommonHandler) UpdateProfile(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID, err := localUserID(c)
	if err != nil {
		return unauthorized(c, "invalid access token")
	}

	var req extDto.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}

	user, err := h.userSvc.UpdateProfile(c.UserContext(), userID, projectID, &req)
	if err != nil {
		return domainError(c, err)
	}
	return ok(c, "Profile updated", user, nil)
}

// DeleteAccount soft-deletes the authenticated user's account.
// DELETE /v1/auth/account
func (h *CommonHandler) DeleteAccount(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID, err := localUserID(c)
	if err != nil {
		return unauthorized(c, "invalid access token")
	}

	if err := h.userSvc.Delete(c.UserContext(), userID, projectID, h.sessionSvc); err != nil {
		return notFound(c, err.Error())
	}
	return ok(c, "Account deleted", nil, nil)
}

// localUserID safely extracts the user UUID set by UserAuthMiddleware.
func localUserID(c *fiber.Ctx) (uuid.UUID, error) {
	s, ok := c.Locals("user_id").(string)
	if !ok || s == "" {
		return uuid.Nil, extErrors.ErrUserNotFound
	}
	return uuid.Parse(s)
}
