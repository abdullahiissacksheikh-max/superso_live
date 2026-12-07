package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extRepo "superso.io/core/internal/modules/extauth/repository"
)

const recentAuthWindow = 10 * time.Minute

type sessionIDKey struct{}

// WithSessionID carries the calling access token's session id to the services.
func WithSessionID(ctx context.Context, sessionID string) context.Context {
	return context.WithValue(ctx, sessionIDKey{}, sessionID)
}

// sessionAuthChecker is implemented by the session service. Anything that does
// not implement it cannot prove recent authentication.
type sessionAuthChecker interface {
	RecentlyAuthenticated(ctx context.Context, sessionID, userID, projectID uuid.UUID, within time.Duration) (bool, error)
}

// Contact changes require the current password for password-backed users.
// Passwordless users prove they recently authenticated the calling session;
// signing in elsewhere, or refreshing, does not count.
func verifyContactChangeReauth(ctx context.Context, repo authRepo.UserRepository, sessions SessionService, user *authModel.AuthUser, projectID uuid.UUID, password string) error {
	return verifyContactChangeReauthLimited(ctx, repo, sessions, nil, "", user, projectID, password)
}

// reauthLimits bound password re-checks per user (across all of their
// sessions) and per client IP. Fixed windows: the owner is never locked out
// for longer than one window.
var reauthLimits = extRepo.LoginLimits{Pair: 5, Identity: 10, IP: 100, Window: loginWindow}

func reauthKey(userID uuid.UUID) string { return "reauth:" + userID.String() }

// verifyContactChangeReauthLimited is verifyContactChangeReauth with the
// password re-check counted against the shared login throttle.
func verifyContactChangeReauthLimited(ctx context.Context, repo authRepo.UserRepository, sessions SessionService, throttle extRepo.LoginThrottle, ip string, user *authModel.AuthUser, projectID uuid.UUID, password string) error {
	var authenticated *authModel.AuthUser
	var err error
	if user.Email != nil && *user.Email != "" {
		authenticated, err = repo.FindByEmailForAuth(ctx, *user.Email, projectID)
	} else if user.Phone != nil && *user.Phone != "" {
		authenticated, err = repo.FindByPhoneForAuth(ctx, *user.Phone, projectID)
	} else {
		return extErrors.ErrReauthenticationRequired
	}
	if err != nil || authenticated == nil || authenticated.ID != user.ID {
		return extErrors.ErrReauthenticationRequired
	}
	if authenticated.PasswordHash != "" {
		if throttle != nil {
			wait, err := throttle.ReserveLoginAttempt(ctx, projectID, reauthKey(user.ID), ip, reauthLimits)
			if err != nil {
				return err
			}
			if wait > 0 {
				return extErrors.NewLoginRateLimit(int((wait + time.Second - 1) / time.Second))
			}
		}
		if bcrypt.CompareHashAndPassword([]byte(authenticated.PasswordHash), []byte(password)) != nil {
			return extErrors.ErrInvalidCredentials
		}
		if throttle != nil {
			_ = throttle.ReleaseLoginAttempt(ctx, projectID, reauthKey(user.ID), ip)
		}
		return nil
	}
	raw, _ := ctx.Value(sessionIDKey{}).(string)
	sessionID, err := uuid.Parse(raw)
	checker, ok := sessions.(sessionAuthChecker)
	if err != nil || !ok {
		return extErrors.ErrReauthenticationRequired
	}
	recent, err := checker.RecentlyAuthenticated(ctx, sessionID, user.ID, projectID, recentAuthWindow)
	if err != nil {
		return err
	}
	if !recent {
		return extErrors.ErrReauthenticationRequired
	}
	return nil
}
