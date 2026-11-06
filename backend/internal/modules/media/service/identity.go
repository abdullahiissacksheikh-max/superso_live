package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
)

// ── Identity resolution port ──────────────────────────────────────────────────
//
// Architecture: the ONLY identity Media stores for a participant is `user_id`.
// Every human-readable attribute (name, username, avatar, email) is owned by
// the Authentication module and resolved from it — Media never invents a
// display name and never treats a client-supplied one as authoritative for an
// authenticated user.
//
// This is expressed as a narrow port (UserDirectory) rather than a direct
// dependency on the auth repository so the media service layer depends on an
// interface it defines, not on another module's concrete implementation
// (dependency inversion). The concrete adapter below is constructed in
// cmd/api/main.go and injected via MediaServices.SetUserDirectory — the same
// wiring pattern already used for SetHub and for the notification module's
// shared auth integration repository.

// UserIdentity is the authoritative, Auth-owned profile for one end user.
// It is a read-only projection: Media never persists these fields as its own
// source of truth, it resolves them when recording a join.
type UserIdentity struct {
	UserID    uuid.UUID
	FullName  string
	Username  *string
	AvatarURL *string
	Email     *string
}

// DisplayName returns the best available human-readable name for this user,
// in the documented precedence order: full_name → username → email. Returns
// "" when the Auth record carries none of the three, in which case callers
// leave the participant's display name unset rather than substituting
// "Guest" — an authenticated user with a blank profile is still not a guest.
func (u *UserIdentity) DisplayName() string {
	if u.FullName != "" {
		return u.FullName
	}
	if u.Username != nil && *u.Username != "" {
		return *u.Username
	}
	if u.Email != nil && *u.Email != "" {
		return *u.Email
	}
	return ""
}

// UserDirectory resolves an authenticated end user's Auth-owned profile.
// Implemented by authUserDirectory below; may be nil on MediaServices, in
// which case no enrichment decorator is installed and Media degrades to plain
// persistence (see newIdentityEnrichingRepository).
type UserDirectory interface {
	LookupUser(ctx context.Context, userID, projectID uuid.UUID) (*UserIdentity, error)
	// LookupUsers batch-resolves many users in one query, keyed by user ID.
	// Used when enriching a list of participants so a 50-row participant list
	// costs one Auth query, not fifty. IDs with no live Auth record are simply
	// absent from the map.
	LookupUsers(ctx context.Context, userIDs []uuid.UUID, projectID uuid.UUID) (map[uuid.UUID]*UserIdentity, error)
}

// authUserDirectory adapts the Authentication module's UserRepository to the
// UserDirectory port. It is the single translation point between auth's
// AuthUser model and Media's UserIdentity projection.
type authUserDirectory struct {
	users authRepo.UserRepository
}

// NewAuthUserDirectory constructs the Auth-backed UserDirectory implementation.
func NewAuthUserDirectory(users authRepo.UserRepository) UserDirectory {
	return &authUserDirectory{users: users}
}

func (d *authUserDirectory) LookupUser(ctx context.Context, userID, projectID uuid.UUID) (*UserIdentity, error) {
	u, err := d.users.FindByID(ctx, userID, projectID)
	if err != nil {
		// A deleted/unknown user is a normal, expected outcome (the token may
		// outlive the account), not an infrastructure failure — report it as
		// "no identity" so the caller logs it at warn level rather than error.
		if errors.Is(err, authErrors.ErrUserNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("media: resolve user identity: %w", err)
	}
	if u == nil {
		return nil, nil
	}
	return toUserIdentity(u), nil
}

func (d *authUserDirectory) LookupUsers(ctx context.Context, userIDs []uuid.UUID, projectID uuid.UUID) (map[uuid.UUID]*UserIdentity, error) {
	users, err := d.users.FindByIDs(ctx, userIDs, projectID)
	if err != nil {
		return nil, fmt.Errorf("media: resolve user identities: %w", err)
	}
	out := make(map[uuid.UUID]*UserIdentity, len(users))
	for id, u := range users {
		out[id] = toUserIdentity(u)
	}
	return out, nil
}

// toUserIdentity projects an Auth-owned AuthUser onto Media's read-only
// UserIdentity view — the single translation point between the two models.
func toUserIdentity(u *authModel.AuthUser) *UserIdentity {
	return &UserIdentity{
		UserID:    u.ID,
		FullName:  u.FullName,
		Username:  u.Username,
		AvatarURL: u.AvatarURL,
		Email:     u.Email,
	}
}
