package service

// ARCH-08: end-user creation through POST /v1/users. Implemented on the email
// service because it already owns the user repository, the project's auth
// settings (password policy) and the identity-profile validator used by
// self-registration.

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extErrors "superso.io/core/internal/modules/extauth/errors"
)

// ErrInvalidEmail reports a malformed email on administrative user creation.
var ErrInvalidEmail = errors.New("invalid email address")

// ErrContactRequired reports a creation request with neither email nor phone.
var ErrContactRequired = errors.New("email or phone is required")

// UserCreator creates end users on behalf of an authorised administrator
// (trusted server key, legacy users:admin key or users.create policy).
type UserCreator interface {
	CreateUser(ctx context.Context, projectID uuid.UUID, req *extDto.CreateUserRequest) (*authModel.AuthUser, error)
}

var _ UserCreator = (*emailService)(nil)

// CreateUser creates an unverified end user. A supplied password must meet
// the project's password policy; none is stored otherwise. The returned user
// never carries a password hash (json:"-").
func (s *emailService) CreateUser(ctx context.Context, projectID uuid.UUID, req *extDto.CreateUserRequest) (*authModel.AuthUser, error) {
	email := strings.TrimSpace(req.Email)
	rawPhone := strings.TrimSpace(req.Phone)
	if email == "" && rawPhone == "" {
		return nil, ErrContactRequired
	}
	if email != "" {
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || addr.Name != "" {
			return nil, ErrInvalidEmail
		}
	}
	var phone string
	if rawPhone != "" {
		canonical, ok := authModel.CanonicalPhone(rawPhone)
		if !ok {
			return nil, authErrors.ErrInvalidPhoneFormat
		}
		phone = canonical
	}
	metadata, err := validateIdentityCreate(ctx, s.identity, projectID, req.Metadata)
	if err != nil {
		return nil, err
	}
	var hash string
	if req.Password != "" {
		settings, err := s.settingsRepo.GetOrCreate(ctx, projectID)
		if err != nil {
			return nil, fmt.Errorf("emailService.CreateUser settings: %w", err)
		}
		if !meetsPasswordPolicy(req.Password, settings.MinPasswordLength, settings.PasswordPolicy) {
			return nil, extErrors.ErrPasswordPolicy
		}
		b, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("emailService.CreateUser hash: %w", err)
		}
		hash = string(b)
	}
	if email != "" {
		if _, err := s.userRepo.FindByEmail(ctx, email, projectID); err == nil {
			return nil, extErrors.ErrEmailAlreadyExists
		} else if !errors.Is(err, authErrors.ErrUserNotFound) {
			return nil, fmt.Errorf("emailService.CreateUser email lookup: %w", err)
		}
	}
	if phone != "" {
		if _, err := s.userRepo.FindByPhone(ctx, phone, projectID); err == nil {
			return nil, extErrors.ErrPhoneAlreadyExists
		} else if !errors.Is(err, authErrors.ErrUserNotFound) {
			return nil, fmt.Errorf("emailService.CreateUser phone lookup: %w", err)
		}
	}
	u := &authModel.AuthUser{
		PublicID:     authModel.GeneratePublicID(),
		ProjectID:    projectID,
		PasswordHash: hash,
		Provider:     "email",
		FullName:     strings.TrimSpace(req.FullName),
		Metadata:     metadata,
	}
	if email != "" {
		u.Email = &email
	}
	if phone != "" {
		u.Phone = &phone
		if email == "" {
			u.Provider = "phone"
		}
	}
	saved, err := s.userRepo.Create(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("emailService.CreateUser create: %w", err)
	}
	return adminIdentity(saved), nil
}

// meetsPasswordPolicy applies the project's password policy (same rule as
// password reset): minimum length, bcrypt's 72-byte limit and, for "strong",
// upper, lower, digit and symbol characters.
func meetsPasswordPolicy(pw string, minLen int, policy string) bool {
	upper, lower, digit, symbol := false, false, false, false
	for _, ch := range pw {
		upper = upper || unicode.IsUpper(ch)
		lower = lower || unicode.IsLower(ch)
		digit = digit || unicode.IsDigit(ch)
		symbol = symbol || (!unicode.IsLetter(ch) && !unicode.IsDigit(ch) && !unicode.IsSpace(ch))
	}
	if len([]rune(pw)) < minLen || len(pw) > 72 {
		return false
	}
	return policy != "strong" || (upper && lower && digit && symbol)
}
