package dto

import (
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/admin/model"
)

// ── Auth ──────────────────────────────────────────────────────────────────────

// RegisterRequest is the payload for POST /api/v1/admin/register.
type RegisterRequest struct {
	FullName        string `json:"full_name"`
	Username        string `json:"username"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

// LoginRequest is the payload for POST /api/v1/admin/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse wraps the JWT and admin profile returned after a successful login.
type LoginResponse struct {
	Token string        `json:"token"`
	Admin AdminResponse `json:"admin"`
}

// ── Account Management ────────────────────────────────────────────────────────

// UpdateProfileRequest is the payload for PUT /api/v1/admin/profile.
// Email, Role, Status, and ID are not editable by the admin themselves.
type UpdateProfileRequest struct {
	FullName  string  `json:"full_name"`
	Username  string  `json:"username"`
	Phone     string  `json:"phone"`
	Country   string  `json:"country"`
	AvatarURL *string `json:"avatar_url"`
}

// ChangePasswordRequest is the payload for PUT /api/v1/admin/password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// ChangePasswordResponse returns a fresh JWT so the client remains logged in
// after the password change without requiring a manual re-login.
type ChangePasswordResponse struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}

// ── Shared Response ───────────────────────────────────────────────────────────

// AdminResponse is the public-facing representation of an admin.
// Sensitive fields (password_hash) are never included.
type AdminResponse struct {
	MustChangePassword bool              `json:"must_change_password"`
	DeactivatedAt      *time.Time        `json:"deactivated_at"`
	ID                 uuid.UUID         `json:"id"`
	Username           string            `json:"username"`
	Email              string            `json:"email"`
	FullName           string            `json:"full_name"`
	Phone              string            `json:"phone"`
	Country            string            `json:"country"`
	Role               model.AdminRole   `json:"role"`
	Status             model.AdminStatus `json:"status"`
	AvatarURL          *string           `json:"avatar_url"`
	EmailVerified      bool              `json:"email_verified"`
	LastLoginAt        *time.Time        `json:"last_login_at"`
	CreatedAt          time.Time         `json:"created_at"`
}

// ToAdminResponse maps the domain model to the public DTO.
func ToAdminResponse(a *model.Admin) AdminResponse {
	return AdminResponse{
		MustChangePassword: a.MustChangePassword,
		DeactivatedAt:      a.DeactivatedAt,
		ID:                 a.ID,
		Username:           a.Username,
		Email:              a.Email,
		FullName:           a.FullName,
		Phone:              a.Phone,
		Country:            a.Country,
		Role:               a.Role,
		Status:             a.Status,
		AvatarURL:          a.AvatarURL,
		EmailVerified:      a.EmailVerified,
		LastLoginAt:        a.LastLoginAt,
		CreatedAt:          a.CreatedAt,
	}
}
