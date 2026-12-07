package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extErrors "superso.io/core/internal/modules/extauth/errors"
)

func TestLoginLimitsFollowProjectSetting(t *testing.T) {
	for _, c := range []struct{ setting, pair, identity, ip int }{{0, 5, 50, 100}, {1, 1, 20, 100}, {5, 5, 50, 100}, {100, 100, 1000, 2000}} {
		l := loginLimits(c.setting)
		if l.Pair != c.pair || l.Identity != c.identity || l.IP != c.ip || l.Window != loginWindow {
			t.Errorf("setting %d: %+v", c.setting, l)
		}
	}
}

type reauthSessions struct {
	SessionService
	wantSession, wantUser, wantProject uuid.UUID
	recent                             bool
	err                                error
}

func (s reauthSessions) RecentlyAuthenticated(_ context.Context, sessionID, userID, projectID uuid.UUID, within time.Duration) (bool, error) {
	if sessionID != s.wantSession || userID != s.wantUser || projectID != s.wantProject || within != recentAuthWindow {
		return false, nil
	}
	return s.recent, s.err
}

func TestPasswordlessReauthUsesCallingSessionAndPropagatesStorageFailure(t *testing.T) {
	id, projectID, sessionID := uuid.New(), uuid.New(), uuid.New()
	email := "session@example.test"
	// A fresh account-wide login timestamp is deliberately insufficient.
	now := time.Now()
	u := &authModel.AuthUser{ID: id, Email: &email, LastLoginAt: &now}
	repo := reauthUsers{user: u}
	checker := reauthSessions{wantSession: sessionID, wantUser: id, wantProject: projectID, recent: true}
	if err := verifyContactChangeReauth(WithSessionID(context.Background(), sessionID.String()), repo, checker, u, projectID, ""); err != nil {
		t.Fatalf("calling session rejected: %v", err)
	}
	if err := verifyContactChangeReauth(WithSessionID(context.Background(), uuid.NewString()), repo, checker, u, projectID, ""); !errors.Is(err, extErrors.ErrReauthenticationRequired) {
		t.Fatalf("different session accepted: %v", err)
	}
	checker.recent = false
	if err := verifyContactChangeReauth(WithSessionID(context.Background(), sessionID.String()), repo, checker, u, projectID, ""); !errors.Is(err, extErrors.ErrReauthenticationRequired) {
		t.Fatalf("stale calling session accepted: %v", err)
	}
	storageErr := errors.New("session store unavailable")
	checker.err = storageErr
	if err := verifyContactChangeReauth(WithSessionID(context.Background(), sessionID.String()), repo, checker, u, projectID, ""); !errors.Is(err, storageErr) {
		t.Fatalf("storage failure lost: %v", err)
	}
}

func TestPasswordlessReauthFailsClosedWithoutSession(t *testing.T) {
	id, email := uuid.New(), "a@example.test"
	user := &authModel.AuthUser{ID: id, Email: &email}
	repo := reauthUsers{user: user}
	for _, ctx := range []context.Context{context.Background(), WithSessionID(context.Background(), uuid.NewString())} {
		// A nil session service cannot prove recent authentication.
		if err := verifyContactChangeReauth(ctx, repo, nil, user, uuid.New(), ""); !errors.Is(err, extErrors.ErrReauthenticationRequired) {
			t.Fatalf("got %v", err)
		}
	}
}

type reauthUsers struct {
	authRepo.UserRepository
	user *authModel.AuthUser
}

func (r reauthUsers) FindByEmailForAuth(context.Context, string, uuid.UUID) (*authModel.AuthUser, error) {
	return r.user, nil
}
