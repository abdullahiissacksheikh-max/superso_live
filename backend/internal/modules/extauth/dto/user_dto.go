package dto

// ── Profile update ────────────────────────────────────────────────────────────

// UpdateProfileRequest is the body for PATCH /v1/auth/profile.
type UpdateProfileRequest struct {
	FullName  *string                `json:"full_name"`
	Username  *string                `json:"username"`
	AvatarURL *string                `json:"avatar_url"`
	Country   *string                `json:"country"`
	Timezone  *string                `json:"timezone"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// ── User management (admin-facing external API) ───────────────────────────────

// ListUsersQuery holds query params for GET /v1/users.
type ListUsersQuery struct {
	Search   string `query:"search"`
	Provider string `query:"provider"`
	Status   string `query:"status"`
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
}

// UpdateUserRequest is the body for PATCH /v1/users/:id.
type UpdateUserRequest struct {
	FullName  *string                `json:"full_name"`
	Username  *string                `json:"username"`
	AvatarURL *string                `json:"avatar_url"`
	Country   *string                `json:"country"`
	Timezone  *string                `json:"timezone"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// DisableEnableRequest is the body for POST /v1/users/disable and /enable.
type DisableEnableRequest struct {
	UserID string `json:"user_id"`
}

// CreateUserRequest is the body for POST /v1/users (ARCH-08, users.create).
// At least one of email or phone is required. Without a password the user
// signs in through OTP or password-reset flows. Role, verification flags and
// provider identities cannot be set here.
type CreateUserRequest struct {
	Email    string                 `json:"email"`
	Phone    string                 `json:"phone"`
	FullName string                 `json:"full_name"`
	Password string                 `json:"password"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}
