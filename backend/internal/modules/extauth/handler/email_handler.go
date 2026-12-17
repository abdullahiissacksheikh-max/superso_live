package handler

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// EmailHandler handles all /v1/auth/email/* endpoints.
type EmailHandler struct {
	emailSvc extSvc.EmailService
}

// NewEmailHandler constructs an EmailHandler.
func NewEmailHandler(emailSvc extSvc.EmailService) *EmailHandler {
	return &EmailHandler{emailSvc: emailSvc}
}

// Register creates a new user account with email + password.
// POST /v1/auth/email/register
func (h *EmailHandler) Register(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.EmailRegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Password == "" {
		return badRequest(c, "email and password are required")
	}

	result, meta, err := h.emailSvc.Register(c.UserContext(), projectID, &req, clientIP(c), clientUA(c))
	if err != nil {
		return domainError(c, err)
	}
	return created(c, "Registration successful", result, meta)
}

// Login authenticates a user with email + password.
// POST /v1/auth/email/login
func (h *EmailHandler) Login(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.EmailLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Password == "" {
		return badRequest(c, "email and password are required")
	}

	result, meta, err := h.emailSvc.Login(c.UserContext(), projectID, &req, clientIP(c), clientUA(c))
	if err != nil {
		return domainError(c, err)
	}
	return ok(c, "Login successful", result, meta)
}

// SendVerification sends a verification OTP to the user's email.
// POST /v1/auth/email/send-verification
func (h *EmailHandler) SendVerification(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var body struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&body); err != nil || body.Email == "" {
		return badRequest(c, "email is required")
	}

	if err := h.emailSvc.SendVerification(c.UserContext(), projectID, body.Email, clientIP(c)); err != nil {
		return domainError(c, err)
	}
	return ok(c, "Verification code sent", nil, nil)
}

// VerifyEmail confirms an email address using an OTP code (OTP method).
// POST /v1/auth/email/verify
func (h *EmailHandler) VerifyEmail(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	slog.Info("extauth: incoming request", "endpoint", "email/verify", "project", projectID)

	var req extDto.VerifyEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Code == "" {
		return badRequest(c, "email and code are required")
	}
	slog.Info("extauth: validation passed", "endpoint", "email/verify", "project", projectID)

	if err := h.emailSvc.VerifyEmail(c.UserContext(), projectID, req.Email, req.Code); err != nil {
		slog.Error("extauth: email/verify failed", "project", projectID, "error", err)
		return domainError(c, err)
	}
	slog.Info("extauth: response returned", "endpoint", "email/verify", "project", projectID, "status", "success")
	return ok(c, "Email verified", nil, nil)
}

// SendEmailChange initiates an email change (sends OTP to new email).
// POST /v1/auth/email/change  (requires authenticated user)
func (h *EmailHandler) SendEmailChange(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID := mustUserID(c)
	slog.Info("extauth: incoming request", "endpoint", "email/change", "project", projectID)
	slog.Info("extauth: authenticated", "endpoint", "email/change", "project", projectID, "user", userID)

	var req extDto.ChangeEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.NewEmail == "" {
		return badRequest(c, "new_email is required")
	}
	slog.Info("extauth: validation passed", "endpoint", "email/change", "project", projectID, "user", userID)

	if err := h.emailSvc.SendEmailChange(callerSession(c), projectID, userID, &req, clientIP(c)); err != nil {
		slog.Error("extauth: email/change failed", "project", projectID, "user", userID, "error", err)
		return domainError(c, err)
	}
	slog.Info("extauth: response returned", "endpoint", "email/change", "project", projectID, "user", userID, "status", "success")
	return ok(c, "Verification code sent to new email", nil, nil)
}

// ConfirmEmailChange completes an email change using the OTP.
// POST /v1/auth/email/confirm-change  (requires authenticated user)
func (h *EmailHandler) ConfirmEmailChange(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID := mustUserID(c)

	var req extDto.ConfirmEmailChangeRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.NewEmail == "" || req.Code == "" {
		return badRequest(c, "new_email and code are required")
	}

	if err := h.emailSvc.ConfirmEmailChange(c.UserContext(), projectID, userID, &req); err != nil {
		return domainError(c, err)
	}
	return ok(c, "Email changed successfully", nil, nil)
}

// ForgotPassword sends a password reset OTP.
// POST /v1/auth/email/forgot-password
func (h *EmailHandler) ForgotPassword(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	slog.Info("extauth: incoming request", "endpoint", "email/forgot-password", "project", projectID)

	var req extDto.ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" {
		return badRequest(c, "email is required")
	}
	slog.Info("extauth: validation passed", "endpoint", "email/forgot-password", "project", projectID)

	meta, err := h.emailSvc.ForgotPassword(c.UserContext(), projectID, &req, clientIP(c))
	if err != nil {
		slog.Error("extauth: email/forgot-password failed", "project", projectID, "error", err)
		// Previously always internalError(c, err) — a bare, unlogged 500 for
		// EVERY failure here, including a legitimate OTP-policy rate limit
		// (evaluateOTPSend denying the send), which should be a 429 with a
		// retry_after, not an opaque server error. domainError already knows
		// how to map policy-engine AuthErrors correctly.
		return domainError(c, err)
	}
	slog.Info("extauth: response returned", "endpoint", "email/forgot-password", "project", projectID, "status", "success")
	return ok(c, "If that email is registered, a reset code has been sent", nil, meta)
}

// ResetPassword sets a new password using the OTP code.
// POST /v1/auth/email/reset-password
func (h *EmailHandler) ResetPassword(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Code == "" || req.NewPassword == "" {
		return badRequest(c, "email, code, and new_password are required")
	}

	if err := h.emailSvc.ResetPassword(c.UserContext(), projectID, &req); err != nil {
		return domainError(c, err)
	}
	return ok(c, "Password reset successfully", nil, nil)
}

// SendEmailOTP sends a generic OTP to an email address.
// POST /v1/auth/email/send-otp
func (h *EmailHandler) SendEmailOTP(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.SendEmailOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Purpose == "" {
		return badRequest(c, "email and purpose are required")
	}

	if err := h.emailSvc.SendOTP(c.UserContext(), projectID, req.Email, req.Purpose, clientIP(c), ""); err != nil {
		return domainError(c, err)
	}
	return ok(c, "OTP sent", nil, nil)
}

// VerifyEmailOTP validates a generic OTP sent to an email.
// POST /v1/auth/email/verify-otp
func (h *EmailHandler) VerifyEmailOTP(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.VerifyEmailOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Code == "" || req.Purpose == "" {
		return badRequest(c, "email, code, and purpose are required")
	}

	if err := h.emailSvc.VerifyOTP(c.UserContext(), projectID, req.Email, req.Code, req.Purpose); err != nil {
		return domainError(c, err)
	}
	return ok(c, "OTP verified", nil, nil)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func callerSession(c *fiber.Ctx) context.Context {
	sid, _ := c.Locals(extMiddleware.LocalSessionID).(string)
	return extSvc.WithSessionID(c.UserContext(), sid)
}

func mustUserID(c *fiber.Ctx) uuid.UUID {
	s, _ := c.Locals("user_id").(string)
	id, _ := uuid.Parse(s)
	return id
}
