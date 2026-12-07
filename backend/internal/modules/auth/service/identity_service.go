package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

var (
	identityKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	ErrInvalidIdentityFields = errors.New("invalid identity fields")
	ErrInvalidMetadata = errors.New("invalid profile metadata")
)

var reservedIdentityKeys = map[string]bool{
	"role": true, "admin": true, "verified": true, "status": true,
	"project_id": true, "user_id": true, "id": true, "password": true,
	"password_hash": true, "otp": true, "token": true, "email": true,
	"phone": true, "username": true, "full_name": true,
}

// IdentityService is the only validator for project custom profile fields.
// It never interprets metadata as privileges or authentication state.
type IdentityService interface {
	GetFields(ctx context.Context, projectID, developerID uuid.UUID) ([]model.IdentityField, error)
	ReplaceFields(ctx context.Context, projectID, developerID uuid.UUID, fields []model.IdentityField) ([]model.IdentityField, error)
	ValidateCreate(ctx context.Context, projectID uuid.UUID, supplied map[string]interface{}, admin bool) (map[string]interface{}, error)
	ValidatePatch(ctx context.Context, projectID uuid.UUID, supplied map[string]interface{}, admin bool) (map[string]interface{}, error)
	Visible(ctx context.Context, projectID uuid.UUID, stored map[string]interface{}) (map[string]interface{}, error)
}

type identityService struct {
	repo authRepo.IdentityFieldRepository
	ownership projectOwnershipChecker
}

func NewIdentityService(repo authRepo.IdentityFieldRepository, checker projectOwnershipChecker) IdentityService {
	return &identityService{repo: repo, ownership: checker}
}

func (s *identityService) GetFields(ctx context.Context, projectID, developerID uuid.UUID) ([]model.IdentityField, error) {
	if err := s.ownership.assertOwnership(ctx, projectID, developerID); err != nil { return nil, err }
	return s.repo.List(ctx, projectID)
}

func (s *identityService) ReplaceFields(ctx context.Context, projectID, developerID uuid.UUID, fields []model.IdentityField) ([]model.IdentityField, error) {
	if err := s.ownership.assertOwnership(ctx, projectID, developerID); err != nil { return nil, err }
	if len(fields) > 32 { return nil, fmt.Errorf("%w: at most 32 fields", ErrInvalidIdentityFields) }
	seen := map[string]bool{}
	for i := range fields {
		f := &fields[i]
		f.Key = strings.TrimSpace(f.Key)
		if !identityKeyPattern.MatchString(f.Key) || reservedIdentityKeys[f.Key] || strings.Contains(f.Key, "secret") || strings.Contains(f.Key, "credential") {
			return nil, fmt.Errorf("%w: invalid or reserved key %q", ErrInvalidIdentityFields, f.Key)
		}
		if seen[f.Key] { return nil, fmt.Errorf("%w: duplicate key %q", ErrInvalidIdentityFields, f.Key) }
		seen[f.Key] = true
		if f.Type != "string" && f.Type != "number" && f.Type != "boolean" { return nil, fmt.Errorf("%w: invalid type for %q", ErrInvalidIdentityFields, f.Key) }
		if f.MaxLength == 0 { f.MaxLength = 256 }
		if f.MaxLength < 1 || f.MaxLength > 2048 { return nil, fmt.Errorf("%w: invalid max_length for %q", ErrInvalidIdentityFields, f.Key) }
		if f.DefaultValue != nil && !validIdentityValue(*f, f.DefaultValue) { return nil, fmt.Errorf("%w: invalid default for %q", ErrInvalidIdentityFields, f.Key) }
	}
	if err := s.repo.Replace(ctx, projectID, fields); err != nil { return nil, err }
	return s.repo.List(ctx, projectID)
}

func validIdentityValue(field model.IdentityField, value interface{}) bool {
	switch field.Type {
	case "string":
		v, ok := value.(string)
		return ok && len(v) <= field.MaxLength
	case "number":
		v, ok := value.(float64)
		return ok && !math.IsNaN(v) && !math.IsInf(v, 0)
	case "boolean":
		_, ok := value.(bool)
		return ok
	}
	return false
}

func (s *identityService) validate(ctx context.Context, projectID uuid.UUID, supplied map[string]interface{}, admin, create bool) (map[string]interface{}, error) {
	if supplied == nil { supplied = map[string]interface{}{} }
	encoded, err := json.Marshal(supplied)
	if err != nil || len(encoded) > 16384 { return nil, fmt.Errorf("%w: maximum size 16 KiB", ErrInvalidMetadata) }
	fields, err := s.repo.List(ctx, projectID)
	if err != nil { return nil, err }
	defined := map[string]model.IdentityField{}
	for _, f := range fields { defined[f.Key] = f }
	result := map[string]interface{}{}
	for key, value := range supplied {
		field, ok := defined[key]
		if !ok || (!admin && !field.WritableByUser) || !validIdentityValue(field, value) {
			return nil, fmt.Errorf("%w: invalid or disallowed field %q", ErrInvalidMetadata, key)
		}
		result[key] = value
	}
	if create {
		for _, f := range fields {
			if _, exists := result[f.Key]; exists { continue }
			if f.DefaultValue != nil { result[f.Key] = f.DefaultValue; continue }
			if f.Required { return nil, fmt.Errorf("%w: required field %q", ErrInvalidMetadata, f.Key) }
		}
	}
	return result, nil
}

func (s *identityService) ValidateCreate(ctx context.Context, projectID uuid.UUID, supplied map[string]interface{}, admin bool) (map[string]interface{}, error) {
	return s.validate(ctx, projectID, supplied, admin, true)
}
func (s *identityService) ValidatePatch(ctx context.Context, projectID uuid.UUID, supplied map[string]interface{}, admin bool) (map[string]interface{}, error) {
	return s.validate(ctx, projectID, supplied, admin, false)
}
func (s *identityService) Visible(ctx context.Context, projectID uuid.UUID, stored map[string]interface{}) (map[string]interface{}, error) {
	fields, err := s.repo.List(ctx, projectID)
	if err != nil { return nil, err }
	visible := map[string]interface{}{}
	for _, f := range fields { if f.VisibleToUser { if v, ok := stored[f.Key]; ok { visible[f.Key] = v } } }
	return visible, nil
}
