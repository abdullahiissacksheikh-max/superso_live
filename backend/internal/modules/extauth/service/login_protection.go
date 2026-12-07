package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	authModel "superso.io/core/internal/modules/auth/model"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extRepo "superso.io/core/internal/modules/extauth/repository"
)

const loginWindow = 15 * time.Minute

// loginLimits derives the limits from the project's rate_limit_attempts
// setting (1-100, default 5): that many failures per (identity, IP), and
// looser ceilings per identity and per IP.
func loginLimits(attempts int) extRepo.LoginLimits {
	if attempts <= 0 {
		attempts = 5
	}
	return extRepo.LoginLimits{
		Pair:     attempts,
		Identity: max(attempts*10, 20),
		IP:       max(attempts*20, 100),
		Window:   loginWindow,
	}
}

// dummyPasswordHash gives unknown and passwordless accounts the same bcrypt
// cost as a real password check.
var dummyPasswordHash = sync.OnceValue(func() []byte {
	h, _ := bcrypt.GenerateFromPassword([]byte("no-such-account"), bcrypt.DefaultCost)
	return h
})

// reserveLogin counts this attempt, or refuses it. user is nil for unknown
// emails, which are limited exactly like known ones.
func (s *emailService) reserveLogin(ctx context.Context, projectID uuid.UUID, email, ip string, user *authModel.AuthUser) error {
	if s.throttle == nil {
		return nil
	}
	settings, err := s.settingsRepo.GetOrCreate(ctx, projectID)
	if err != nil {
		return fmt.Errorf("load auth settings: %w", err)
	}
	limits := loginLimits(settings.RateLimitAttempts)
	if user != nil && user.LastIP != nil {
		limits.KnownIP = *user.LastIP
	}
	wait, err := s.throttle.ReserveLoginAttempt(ctx, projectID, email, ip, limits)
	if err != nil {
		return err
	}
	if wait > 0 {
		return extErrors.NewLoginRateLimit(int((wait + time.Second - 1) / time.Second))
	}
	return nil
}

func (s *emailService) releaseLogin(ctx context.Context, projectID uuid.UUID, email, ip string) {
	if s.throttle == nil {
		return
	}
	if err := s.throttle.ReleaseLoginAttempt(ctx, projectID, email, ip); err != nil {
		slog.Warn("login throttle release failed", "project", projectID, "error", err)
	}
}

// deliverDetached sends account-dependent mail outside the request, so that
// neither latency nor delivery errors reveal whether an account exists.
func deliverDetached(projectID uuid.UUID, what string, send func(context.Context) error) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				slog.Error(what+" delivery panicked", "project", projectID)
			}
		}()
		if err := send(ctx); err != nil {
			slog.Error(what+" delivery failed", "project", projectID, "error", err)
		}
	}()
}
