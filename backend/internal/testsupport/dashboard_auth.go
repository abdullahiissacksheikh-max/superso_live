// Package testsupport provides real-database setup shared by integration tests.
package testsupport

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/admin/repository"
)

// ConfigureDashboardAuth installs the same identity lookup used in main.go.
// Tests must create disposable admins; authentication is never bypassed.
func ConfigureDashboardAuth(db *database.DB) {
	repo := repository.NewAdminRepository(db)
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		a, err := repo.FindByID(ctx, id)
		if err != nil {
			return middleware.AccountState{}, err
		}
		return middleware.AccountState{Role: string(a.Role), Email: a.Email, Status: string(a.Status), SessionVersion: a.SessionVersion, Deactivated: a.DeactivatedAt != nil, MustChangePassword: a.MustChangePassword}, nil
	})
}
