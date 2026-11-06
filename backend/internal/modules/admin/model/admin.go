package model

import (
	"time"

	"github.com/google/uuid"
)

// AdminRole defines the set of valid roles an admin can hold.
type AdminRole string

// AdminStatus defines the set of valid lifecycle states for an admin account.
type AdminStatus string

const (
	RoleSuperAdmin AdminRole = "super_admin"
	RoleAdmin      AdminRole = "admin" // Legacy developer role.
	RoleDeveloper  AdminRole = "developer"
)

const (
	StatusActive   AdminStatus = "active"
	StatusInactive AdminStatus = "inactive"
	StatusBanned   AdminStatus = "banned"
)

// Admin is the domain model for an admin account.
// PasswordHash is always excluded from JSON serialization.
type Admin struct {
	SessionVersion     int64       `json:"-"`
	MustChangePassword bool        `json:"must_change_password"`
	DeactivatedAt      *time.Time  `json:"deactivated_at"`
	ID                 uuid.UUID   `json:"id"`
	Username           string      `json:"username"`
	Email              string      `json:"email"`
	PasswordHash       string      `json:"-"`
	FullName           string      `json:"full_name"`
	Phone              string      `json:"phone"`
	Country            string      `json:"country"`
	Role               AdminRole   `json:"role"`
	Status             AdminStatus `json:"status"`
	AvatarURL          *string     `json:"avatar_url"`
	EmailVerified      bool        `json:"email_verified"`
	LastLoginAt        *time.Time  `json:"last_login_at"`
	CreatedAt          time.Time   `json:"created_at"`
	UpdatedAt          time.Time   `json:"updated_at"`
}
