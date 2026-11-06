package validator

import (
	"regexp"
	"strings"

	"superso.io/core/internal/modules/admin/dto"
)

// ValidationError represents a single field-level validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a slice of ValidationError that also satisfies the error interface.
type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return ""
	}
	msgs := make([]string, len(v))
	for i, e := range v {
		msgs[i] = e.Field + ": " + e.Message
	}
	return strings.Join(msgs, "; ")
}

var (
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)
	phoneRegex    = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
)

// ValidateRegister validates the admin registration payload.
func ValidateRegister(req *dto.RegisterRequest) ValidationErrors {
	var errs ValidationErrors

	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		errs = append(errs, ValidationError{Field: "full_name", Message: "full name is required"})
	} else if len(fullName) < 2 || len(fullName) > 100 {
		errs = append(errs, ValidationError{Field: "full_name", Message: "full name must be between 2 and 100 characters"})
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		errs = append(errs, ValidationError{Field: "username", Message: "username is required"})
	} else if !usernameRegex.MatchString(username) {
		errs = append(errs, ValidationError{Field: "username", Message: "username must be 3–30 characters using only letters, numbers, and underscores"})
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		errs = append(errs, ValidationError{Field: "email", Message: "email is required"})
	} else if len(email) > 255 || !emailRegex.MatchString(email) {
		errs = append(errs, ValidationError{Field: "email", Message: "invalid email address"})
	}

	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		errs = append(errs, ValidationError{Field: "phone", Message: "phone number is required"})
	} else if !phoneRegex.MatchString(phone) {
		errs = append(errs, ValidationError{Field: "phone", Message: "invalid phone number format"})
	}

	if req.Password == "" {
		errs = append(errs, ValidationError{Field: "password", Message: "password is required"})
	} else if len(req.Password) < 8 || len(req.Password) > 72 {
		errs = append(errs, ValidationError{Field: "password", Message: "password must be between 8 and 72 bytes"})
	}

	if req.ConfirmPassword == "" {
		errs = append(errs, ValidationError{Field: "confirm_password", Message: "please confirm your password"})
	} else if req.Password != req.ConfirmPassword {
		errs = append(errs, ValidationError{Field: "confirm_password", Message: "passwords do not match"})
	}

	return errs
}

// ValidateLogin validates the admin login payload.
func ValidateLogin(req *dto.LoginRequest) ValidationErrors {
	var errs ValidationErrors

	email := strings.TrimSpace(req.Email)
	if email == "" {
		errs = append(errs, ValidationError{Field: "email", Message: "email is required"})
	} else if len(email) > 255 || !emailRegex.MatchString(email) {
		errs = append(errs, ValidationError{Field: "email", Message: "invalid email address"})
	}

	if req.Password == "" {
		errs = append(errs, ValidationError{Field: "password", Message: "password is required"})
	}

	return errs
}

// ValidateUpdateProfile validates the update profile payload.
func ValidateUpdateProfile(req *dto.UpdateProfileRequest) ValidationErrors {
	var errs ValidationErrors

	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		errs = append(errs, ValidationError{Field: "full_name", Message: "full name is required"})
	} else if len(fullName) < 2 || len(fullName) > 100 {
		errs = append(errs, ValidationError{Field: "full_name", Message: "full name must be between 2 and 100 characters"})
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		errs = append(errs, ValidationError{Field: "username", Message: "username is required"})
	} else if !usernameRegex.MatchString(username) {
		errs = append(errs, ValidationError{Field: "username", Message: "username must be 3–30 characters using only letters, numbers, and underscores"})
	}

	if req.Phone != "" {
		phone := strings.TrimSpace(req.Phone)
		if !phoneRegex.MatchString(phone) {
			errs = append(errs, ValidationError{Field: "phone", Message: "invalid phone number format"})
		}
	}

	if req.Country != "" && len(strings.TrimSpace(req.Country)) > 100 {
		errs = append(errs, ValidationError{Field: "country", Message: "country must be at most 100 characters"})
	}

	return errs
}

// ValidateChangePassword validates the change password payload.
func ValidateChangePassword(req *dto.ChangePasswordRequest) ValidationErrors {
	var errs ValidationErrors

	if req.CurrentPassword == "" {
		errs = append(errs, ValidationError{Field: "current_password", Message: "current password is required"})
	}

	if req.NewPassword == "" {
		errs = append(errs, ValidationError{Field: "new_password", Message: "new password is required"})
	} else if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
		errs = append(errs, ValidationError{Field: "new_password", Message: "new password must be between 8 and 72 bytes"})
	}

	if req.ConfirmPassword == "" {
		errs = append(errs, ValidationError{Field: "confirm_password", Message: "please confirm your new password"})
	} else if req.NewPassword != req.ConfirmPassword {
		errs = append(errs, ValidationError{Field: "confirm_password", Message: "passwords do not match"})
	}

	if req.CurrentPassword != "" && req.NewPassword != "" && req.CurrentPassword == req.NewPassword {
		errs = append(errs, ValidationError{Field: "new_password", Message: "new password must differ from current password"})
	}

	return errs
}
