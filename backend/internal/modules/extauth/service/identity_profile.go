package service

import (
	"context"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	authSvc "superso.io/core/internal/modules/auth/service"
)

// A missing validator is supported by legacy unit-test constructors only. It
// must never allow an unvalidated custom field into a user record.
func validateIdentityCreate(ctx context.Context, identity authSvc.IdentityService, projectID uuid.UUID, supplied map[string]interface{}) (map[string]interface{}, error) {
	if identity == nil {
		if len(supplied) != 0 {
			return nil, authSvc.ErrInvalidMetadata
		}
		return map[string]interface{}{}, nil
	}
	return identity.ValidateCreate(ctx, projectID, supplied, false)
}

func validateIdentityPatch(ctx context.Context, identity authSvc.IdentityService, projectID uuid.UUID, supplied map[string]interface{}, admin bool) (map[string]interface{}, error) {
	if identity == nil {
		if len(supplied) != 0 {
			return nil, authSvc.ErrInvalidMetadata
		}
		return nil, nil
	}
	return identity.ValidatePatch(ctx, projectID, supplied, admin)
}

func publicIdentity(ctx context.Context, identity authSvc.IdentityService, user *authModel.AuthUser) *authModel.AuthUser {
	if user == nil {
		return nil
	}
	copy := *user
	copy.PublicMetadata = nil
	if identity != nil {
		if visible, err := identity.Visible(ctx, user.ProjectID, user.Metadata); err == nil {
			copy.PublicMetadata = visible
		}
	}
	return &copy
}

func adminIdentity(user *authModel.AuthUser) *authModel.AuthUser {
	if user == nil {
		return nil
	}
	copy := *user
	copy.PublicMetadata = user.Metadata
	return &copy
}
