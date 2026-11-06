package service

import (
	"context"

	"superso.io/core/pkg/auth"
)

// Logout is idempotent. An expired or already revoked token cannot revoke a
// newer session. Clearing the browser cookie happens only after DB success.
func (s *adminService) Logout(ctx context.Context, token string) error {
	claims, err := auth.ValidateToken(token, s.jwtSecret)
	if err != nil {
		return nil
	}
	return s.repo.RevokeSessions(ctx, claims.AdminID, claims.SessionVersion)
}
