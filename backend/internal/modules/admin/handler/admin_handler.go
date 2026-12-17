package handler

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/dto"
	adminErrors "superso.io/core/internal/modules/admin/errors"
	"superso.io/core/internal/modules/admin/service"
	"superso.io/core/internal/modules/admin/validator"
	"superso.io/core/pkg/response"
)

// AdminHandler handles HTTP requests for the admin domain.
type AdminHandler struct {
	service service.AdminService
}

// NewAdminHandler constructs an AdminHandler.
func NewAdminHandler(svc service.AdminService) *AdminHandler {
	return &AdminHandler{service: svc}
}

// ── Auth ──────────────────────────────────────────────────────────────────────

// Register handles POST /api/v1/admin/register
func (h *AdminHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := validator.ValidateRegister(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	admin, err := h.service.Register(c.UserContext(), &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "registration successful", admin)
}

// Login handles POST /api/v1/admin/login
func (h *AdminHandler) Login(c *fiber.Ctx) error {
	if !middleware.BrowserOriginAllowed(c, false) {
		return response.Error(c, 403, "browser origin denied")
	}
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := validator.ValidateLogin(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	result, err := h.service.Login(c.UserContext(), &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	middleware.SetDashboardSession(c, result.Token)
	return response.Success(c, fiber.StatusOK, "login successful", result)
}

// Logout also clears an expired/revoked cookie without allowing an old token to
// revoke a newly issued session. It never logs or returns the presented token.
func (h *AdminHandler) Logout(c *fiber.Ctx) error {
	if !middleware.BrowserOriginAllowed(c, c.Cookies(middleware.DashboardCookieName()) != "") {
		return response.Error(c, 403, "browser origin denied")
	}
	token := c.Cookies(middleware.DashboardCookieName())
	if parts := strings.SplitN(c.Get("Authorization"), " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		token = parts[1]
	}
	if err := h.service.Logout(c.UserContext(), token); err != nil {
		return response.Error(c, 503, "logout could not be completed; try again")
	}
	middleware.ClearDashboardSession(c)
	return response.Success(c, 200, "signed out", nil)
}

// ── Protected ─────────────────────────────────────────────────────────────────

// Me handles GET /api/v1/admin/me
func (h *AdminHandler) Me(c *fiber.Ctx) error {
	adminID := h.mustAdminID(c)
	if adminID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	admin, err := h.service.GetByID(c.UserContext(), adminID)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "admin retrieved", admin)
}

// UpdateProfile handles PUT /api/v1/admin/profile
func (h *AdminHandler) UpdateProfile(c *fiber.Ctx) error {
	adminID := h.mustAdminID(c)
	if adminID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var req dto.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := validator.ValidateUpdateProfile(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	admin, err := h.service.UpdateProfile(c.UserContext(), adminID, &req)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "profile updated", admin)
}

// ChangePassword handles PUT /api/v1/admin/password
func (h *AdminHandler) ChangePassword(c *fiber.Ctx) error {
	adminID := h.mustAdminID(c)
	if adminID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}

	var req dto.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}

	if errs := validator.ValidateChangePassword(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	version, ok := c.Locals("admin_session_version").(int64)
	if !ok {
		return response.Error(c, 401, "session verification required")
	}
	result, err := h.service.ChangePassword(c.UserContext(), adminID, &req, version)
	if err != nil {
		return h.mapServiceError(c, err)
	}

	middleware.SetDashboardSession(c, result.Token)
	return response.Success(c, fiber.StatusOK, result.Message, result)
}

// DeleteAccount handles DELETE /api/v1/admin/account
func (h *AdminHandler) DeleteAccount(c *fiber.Ctx) error {
	return response.Error(c, 403, "account deletion requires platform owner deactivation; projects are preserved")
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// mustAdminID extracts the admin UUID from Fiber locals (set by JWTProtected middleware).
func (h *AdminHandler) mustAdminID(c *fiber.Ctx) uuid.UUID {
	id, _ := c.Locals("admin_id").(uuid.UUID)
	return id
}

// mapServiceError translates domain errors to HTTP responses.
func (h *AdminHandler) mapServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrDeveloperLoginDisabled):
		return response.CodedError(c, 403, "DEVELOPER_LOGIN_DISABLED", err.Error())
	case errors.Is(err, adminErrors.ErrInvalidCredentials):
		return response.Error(c, fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, adminErrors.ErrCurrentPasswordIncorrect):
		return response.Error(c, fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, adminErrors.ErrEmailAlreadyExists):
		return response.Error(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, adminErrors.ErrUsernameAlreadyExists):
		return response.Error(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, adminErrors.ErrAdminNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, adminErrors.ErrAdminInactive):
		return response.Error(c, fiber.StatusForbidden, err.Error())
	case errors.Is(err, adminErrors.ErrAdminBanned):
		return response.Error(c, fiber.StatusForbidden, err.Error())
	default:
		slog.Error("unhandled service error", "error", err)
		return response.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
