package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	extSvc "superso.io/core/internal/modules/extauth/service"
)

// PhoneHandler handles all /v1/auth/phone/* endpoints.
type PhoneHandler struct {
	phoneSvc extSvc.PhoneService
}

// NewPhoneHandler constructs a PhoneHandler.
func NewPhoneHandler(phoneSvc extSvc.PhoneService) *PhoneHandler {
	return &PhoneHandler{phoneSvc: phoneSvc}
}

// SendOTP sends an OTP to a phone number.
// POST /v1/auth/phone/send-otp
func (h *PhoneHandler) SendOTP(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.SendPhoneOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Phone == "" || req.Purpose == "" {
		return badRequest(c, "phone and purpose are required")
	}

	if err := h.phoneSvc.SendOTP(c.UserContext(), projectID, req.Phone, req.Purpose, clientIP(c), ""); err != nil {
		return domainError(c, err)
	}
	return ok(c, "OTP sent", nil, nil)
}

// VerifyOTP validates a phone OTP.
// POST /v1/auth/phone/verify-otp
func (h *PhoneHandler) VerifyOTP(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.VerifyPhoneOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Phone == "" || req.Code == "" || req.Purpose == "" {
		return badRequest(c, "phone, code, and purpose are required")
	}

	if err := h.phoneSvc.VerifyOTP(c.UserContext(), projectID, req.Phone, req.Code, req.Purpose); err != nil {
		return domainError(c, err)
	}
	return ok(c, "OTP verified", nil, nil)
}

// Login authenticates via phone OTP (passwordless).
// POST /v1/auth/phone/login
func (h *PhoneHandler) Login(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)

	var req extDto.PhoneLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Phone == "" || req.Code == "" {
		return badRequest(c, "phone and code are required")
	}

	result, meta, err := h.phoneSvc.Login(c.UserContext(), projectID, &req, clientIP(c), clientUA(c))
	if err != nil {
		return domainError(c, err)
	}
	return ok(c, "Login successful", result, meta)
}

// ChangePhone initiates a phone number change.
// POST /v1/auth/phone/change  (requires authenticated user)
func (h *PhoneHandler) ChangePhone(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID := mustUserID(c)
	slog.Info("extauth: incoming request", "endpoint", "phone/change", "project", projectID)
	slog.Info("extauth: authenticated", "endpoint", "phone/change", "project", projectID, "user", userID)

	var req extDto.ChangePhoneRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.NewPhone == "" {
		return badRequest(c, "new_phone is required")
	}
	slog.Info("extauth: validation passed", "endpoint", "phone/change", "project", projectID, "user", userID)

	if err := h.phoneSvc.ChangePhone(callerSession(c), projectID, userID, &req, clientIP(c)); err != nil {
		slog.Error("extauth: phone/change failed", "project", projectID, "user", userID, "error", err)
		return domainError(c, err)
	}
	slog.Info("extauth: response returned", "endpoint", "phone/change", "project", projectID, "user", userID, "status", "success")
	return ok(c, "Verification code sent to new phone", nil, nil)
}

// ConfirmPhoneChange completes a phone number change.
// POST /v1/auth/phone/confirm-change  (requires authenticated user)
func (h *PhoneHandler) ConfirmPhoneChange(c *fiber.Ctx) error {
	projectID := extMiddleware.GetProjectID(c)
	userID := mustUserID(c)

	var req extDto.ConfirmPhoneChangeRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.NewPhone == "" || req.Code == "" {
		return badRequest(c, "new_phone and code are required")
	}

	if err := h.phoneSvc.ConfirmPhoneChange(c.UserContext(), projectID, userID, &req); err != nil {
		return domainError(c, err)
	}
	return ok(c, "Phone number changed successfully", nil, nil)
}
