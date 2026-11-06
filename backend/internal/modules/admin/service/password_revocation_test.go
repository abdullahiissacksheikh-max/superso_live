package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/admin/dto"
	"superso.io/core/internal/modules/admin/model"
	"superso.io/core/internal/modules/admin/repository"
	"superso.io/core/pkg/auth"
	"superso.io/core/pkg/utils"
)

// Embedding the repository keeps this fixture focused on password-change calls.
type passwordRaceRepository struct {
	repository.AdminRepository
	account         model.Admin
	reads, writes   int
	updateErr       error
	observedVersion int64
}

func (r *passwordRaceRepository) FindByID(context.Context, uuid.UUID) (*model.Admin, error) {
	r.reads++
	copy := r.account
	return &copy, nil
}
func (r *passwordRaceRepository) UpdatePasswordIfVersion(_ context.Context, _ uuid.UUID, _ string, version int64) error {
	r.writes++
	r.observedVersion = version
	// Simulate a later revocation immediately after this operation commits.
	r.account.SessionVersion = 99
	return r.updateErr
}

func TestPasswordChangeCannotReviveRevokedSession(t *testing.T) {
	hash, err := utils.HashPassword("OldDisposablePassword42!")
	if err != nil {
		t.Fatal(err)
	}
	req := &dto.ChangePasswordRequest{CurrentPassword: "OldDisposablePassword42!", NewPassword: "NewDisposablePassword42!", ConfirmPassword: "NewDisposablePassword42!"}
	const secret = "independent-disposable-password-race-test"
	newRepo := func(version int64) *passwordRaceRepository {
		return &passwordRaceRepository{account: model.Admin{ID: uuid.New(), Email: "race@example.test", Role: model.RoleDeveloper, Status: model.StatusActive, PasswordHash: hash, SessionVersion: version}}
	}
	t.Run("revoked before service read", func(t *testing.T) {
		r := newRepo(2)
		_, err := NewAdminService(r, secret).ChangePassword(context.Background(), r.account.ID, req, 0)
		if err == nil || r.writes != 0 {
			t.Fatal("previously revoked request performed a password change")
		}
	})
	t.Run("revoked during password hashing", func(t *testing.T) {
		r := newRepo(0)
		r.updateErr = errors.New("version no longer matches")
		result, err := NewAdminService(r, secret).ChangePassword(context.Background(), r.account.ID, req, 0)
		if err == nil || result != nil || r.observedVersion != 0 {
			t.Fatal("failed compare-and-swap issued a replacement session")
		}
	})
	t.Run("never adopts later revocation version", func(t *testing.T) {
		r := newRepo(0)
		result, err := NewAdminService(r, secret).ChangePassword(context.Background(), r.account.ID, req, 0)
		if err != nil {
			t.Fatal(err)
		}
		claims, err := auth.ValidateToken(result.Token, secret)
		if err != nil {
			t.Fatal(err)
		}
		if r.reads != 1 || claims.SessionVersion != 1 || claims.SessionVersion == r.account.SessionVersion {
			t.Fatal("replacement token adopted a later revoked session version")
		}
	})
}
