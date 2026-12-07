package dto

import (
	"superso.io/core/internal/modules/auth/model"
)

// ── Request DTOs ──────────────────────────────────────────────────────────────

// ListUsersParams carries filter and pagination options.
type ListUsersParams struct {
	Search   string // matches email, phone, full_name, username
	Provider string // "email" | "google" | "facebook" | "phone" | ""
	Status   string // "active" | "disabled" | "unverified" | ""
	Sort     string // "newest" | "oldest" | "last_login"
	Page     int    // 1-based
	Limit    int    // max 100
}

// CreateUserRequest allows a developer to manually create an auth user.
type CreateUserRequest struct {
	FullName string  `json:"full_name"`
	Username string  `json:"username"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Password *string `json:"password"` // hashed before storage
	Provider string  `json:"provider"`  // "email" | "google" | "facebook" | "phone"
	Verified bool    `json:"verified"`
	Active   bool    `json:"active"` // true = not disabled
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// UpdateUserProfileRequest is the owner's profile edit. Omitted fields are
// unchanged; "" clears an optional field. Unknown fields are rejected, so
// identifiers, verification flags, provider data and timestamps cannot be set.
type UpdateUserProfileRequest struct {
	FullName *string `json:"full_name,omitempty"`
	Username *string `json:"username,omitempty"`
	Email    *string `json:"email,omitempty"`
	Phone    *string `json:"phone,omitempty"`
	Country  *string `json:"country,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
}

// ResetPasswordRequest allows an admin to set a new password for a user.
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// ── Response DTOs ─────────────────────────────────────────────────────────────

// AuthUserResponse is the safe public representation of an auth user.
// PasswordHash and VerificationToken are never included.
type AuthUserResponse struct {
	ID                 string  `json:"id"`
	PublicID           string  `json:"public_id"`
	ProjectID          string  `json:"project_id"`
	Email              *string `json:"email"`
	Phone              *string `json:"phone"`
	Provider           string  `json:"provider"`
	ProviderUID        *string `json:"provider_uid"`
	FullName           string  `json:"full_name"`
	Role               string  `json:"role"` // display label, not authorization
	Metadata           map[string]interface{} `json:"metadata"`
	Username           *string `json:"username"`
	AvatarURL          *string `json:"avatar_url"`
	Country            *string `json:"country"`
	Timezone           *string `json:"timezone"`
	Verified           bool    `json:"verified"` // email verified
	PhoneVerified      bool    `json:"phone_verified"`
	// IdentityVerified: the account's sign-in identity is verified (phone for
	// phone accounts, email otherwise). AccountStatus: active|unverified|disabled.
	IdentityVerified bool    `json:"identity_verified"`
	AccountStatus    string  `json:"account_status"`
	Disabled         bool    `json:"disabled"`
	LastLoginAt      *string `json:"last_login_at"`
	LastIP             *string `json:"last_ip"`
	VerificationSentAt *string `json:"verification_sent_at"`
	DeletedAt          *string `json:"deleted_at"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// ToAuthUserResponse converts a domain model to the safe response DTO.
func ToAuthUserResponse(u *model.AuthUser) AuthUserResponse {
	r := AuthUserResponse{
		ID:            u.ID.String(),
		PublicID:      u.PublicID,
		ProjectID:     u.ProjectID.String(),
		Email:         u.Email,
		Phone:         u.Phone,
		Provider:      u.Provider,
		ProviderUID:   u.ProviderUID,
		FullName:      u.FullName,
		Role:          u.Role,
		Metadata:      u.Metadata,
		Username:      u.Username,
		AvatarURL:     u.AvatarURL,
		Country:       u.Country,
		Timezone:      u.Timezone,
		Verified:      u.Verified,
		PhoneVerified: u.PhoneVerified,
		IdentityVerified: u.IdentityVerified(),
		AccountStatus: u.AccountStatus(),
		Disabled:      u.Disabled,
		LastIP:        u.LastIP,
		CreatedAt:     u.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     u.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if u.LastLoginAt != nil {
		s := u.LastLoginAt.UTC().Format("2006-01-02T15:04:05Z")
		r.LastLoginAt = &s
	}
	if u.VerificationSentAt != nil {
		s := u.VerificationSentAt.UTC().Format("2006-01-02T15:04:05Z")
		r.VerificationSentAt = &s
	}
	if u.DeletedAt != nil {
		s := u.DeletedAt.UTC().Format("2006-01-02T15:04:05Z")
		r.DeletedAt = &s
	}
	return r
}

// ListUsersResponse wraps paginated user results.
type ListUsersResponse struct {
	Users      []AuthUserResponse `json:"users"`
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	TotalPages int                `json:"total_pages"`
}
