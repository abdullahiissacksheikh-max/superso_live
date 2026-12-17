package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extModel "superso.io/core/internal/modules/extauth/model"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	"superso.io/core/pkg/policy"
	"superso.io/core/pkg/ua"
)

// SessionService manages end-user sessions (refresh tokens).
type SessionService interface {
	// Create issues a new session, enforcing the project session policy.
	// Returns DEVICE_LIMIT_REACHED when the project session limit is exceeded.
	Create(ctx context.Context, user *authModel.AuthUser, ip, userAgent string) (accessToken, refreshToken string, expiresIn int, err error)
	// Refresh validates a refresh token and issues new access + refresh tokens (rotation).
	Refresh(ctx context.Context, projectID uuid.UUID, plainRefreshToken string) (accessToken, refreshToken string, expiresIn int, err error)
	// Revoke removes the session identified by the plaintext refresh token.
	Revoke(ctx context.Context, plainRefreshToken string) error
	// RevokeAll removes all sessions for a user in a project.
	RevokeAll(ctx context.Context, userID, projectID uuid.UUID) error
}

type sessionService struct {
	repo         extRepo.SessionRepository
	settings     authRepo.SettingsRepository
	masterSecret string
	tracking     TrackingService
	policyEngine policy.Engine
}

// NewSessionService constructs a SessionService.
//
// settings is the project auth_settings repository: every issued access token
// and every refresh-token session uses the project's persisted
// access_token_expiry_mode / jwt_expiration_minutes / refresh_token_days.
func NewSessionService(repo extRepo.SessionRepository, settings authRepo.SettingsRepository, masterSecret string, tracking TrackingService, policyEngine policy.Engine) SessionService {
	return &sessionService{repo: repo, settings: settings, masterSecret: masterSecret, tracking: tracking, policyEngine: policyEngine}
}

// tokenLifetimes is the project policy applied to one issuance.
//
// Zero means unlimited for both durations, matching the settings contract
// (jwt_expiration_minutes = 0, refresh_token_days = 0):
//   - unlimited: the access token carries no exp and is bound to its session.
//   - refreshTTL 0: the session row stores no expires_at.
type tokenLifetimes struct {
	unlimited  bool
	accessTTL  time.Duration // finite access-token lifetime
	refreshTTL time.Duration // refresh-token session lifetime; 0 = unlimited
}

// lifetimesFor reads the project's persisted settings. It fails rather than
// falling back to built-in defaults, so a configured policy is never silently
// replaced.
func (s *sessionService) lifetimesFor(ctx context.Context, projectID uuid.UUID) (tokenLifetimes, error) {
	st, err := s.settings.GetOrCreate(ctx, projectID)
	if err != nil {
		return tokenLifetimes{}, fmt.Errorf("load auth settings: %w", err)
	}
	lt := tokenLifetimes{
		// 0 minutes is the stored form of "unlimited"; the mode column is
		// kept in sync by the settings service and still honoured here so a
		// row written before that is read correctly.
		unlimited:  st.AccessTokenExpiryMode == authModel.AccessTokenExpiryUnlimited || st.JWTExpirationMinutes == 0,
		accessTTL:  time.Duration(st.JWTExpirationMinutes) * time.Minute,
		refreshTTL: time.Duration(st.RefreshTokenDays) * 24 * time.Hour,
	}
	if !lt.unlimited && lt.accessTTL <= 0 {
		return tokenLifetimes{}, fmt.Errorf("auth settings: invalid jwt_expiration_minutes %d", st.JWTExpirationMinutes)
	}
	if lt.refreshTTL < 0 {
		return tokenLifetimes{}, fmt.Errorf("auth settings: invalid refresh_token_days %d", st.RefreshTokenDays)
	}
	return lt, nil
}

// issue creates the refresh-token session and then the access token bound to
// it. expiresIn is the access-token lifetime in seconds; for an unlimited token
// it is the remaining lifetime of its session, which bounds the token, or 0
// when that session itself never expires (0 = no expiry, the same convention
// the settings use).
func (s *sessionService) issue(ctx context.Context, user *authModel.AuthUser, lt tokenLifetimes, ip, userAgent string) (string, string, int, error) {
	parsed := ua.Parse(userAgent)
	session, plainRefresh, err := s.repo.Create(
		ctx, user.ID, user.ProjectID, lt.refreshTTL,
		ip, userAgent, parsed.DeviceName, parsed.Browser, parsed.OS,
	)
	if err != nil {
		return "", "", 0, fmt.Errorf("create session: %w", err)
	}

	pol := AccessTokenPolicy{TTL: lt.accessTTL, SessionID: session.ID}
	if lt.unlimited {
		pol = AccessTokenPolicy{Unlimited: true, SessionID: session.ID}
	}
	accessToken, expiresIn, err := NewJWTService(s.masterSecret, user.ProjectID).IssueAccessTokenWithPolicy(user, pol)
	if err != nil {
		if delErr := s.repo.DeleteByID(ctx, session.ID, user.ProjectID); delErr != nil {
			slog.Warn("sessionService: failed to remove session after token issuance error",
				"session_id", session.ID, "project_id", user.ProjectID, "error", delErr)
		}
		return "", "", 0, fmt.Errorf("issue access token: %w", err)
	}
	if lt.unlimited {
		expiresIn = 0 // no expiry at all
		if session.ExpiresAt != nil {
			expiresIn = int(time.Until(*session.ExpiresAt).Seconds())
		}
	}
	return accessToken, plainRefresh, expiresIn, nil
}

func (s *sessionService) Create(ctx context.Context, user *authModel.AuthUser, ip, userAgent string) (string, string, int, error) {
	// ── 1. Enforce session policy ─────────────────────────────────────────────
	decision, err := s.policyEngine.EvaluateSession(ctx, user.ProjectID, user.ID)
	if err != nil {
		slog.Error("sessionService.Create: policy evaluation failed", "user_id", user.ID, "error", err)
		// Best-effort: allow on policy engine failure so auth is not blocked by infra issues.
	} else if !decision.Allow {
		return "", "", 0, decision.Error
	} else if decision.LogoutOldestFirst {
		// Evict the oldest session to make room.
		if evictErr := s.repo.DeleteOldestForUser(ctx, user.ID, user.ProjectID); evictErr != nil {
			slog.Warn("sessionService.Create: failed to evict oldest session", "user_id", user.ID, "error", evictErr)
		}
	}

	// ── 2. Project token policy (persisted auth_settings) ────────────────────
	lt, err := s.lifetimesFor(ctx, user.ProjectID)
	if err != nil {
		return "", "", 0, fmt.Errorf("sessionService.Create: %w", err)
	}

	// ── 3. Refresh-token session, then the access token bound to it ──────────
	accessToken, plainRefresh, expiresIn, err := s.issue(ctx, user, lt, ip, userAgent)
	if err != nil {
		return "", "", 0, fmt.Errorf("sessionService.Create: %w", err)
	}

	// A sign-in (not a refresh) proves identity on this session. A failure
	// leaves it unmarked, which only means a later reauthentication prompt.
	s.markAuthenticated(ctx, accessToken, user.ProjectID, time.Now())

	// ── 4. Background device tracking ────────────────────────────────────────
	bgCtx := context.Background()
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go s.tracking.RecordDevice(bgCtx, user.ID, user.ProjectID, userAgent, DeviceHints{IP: ip})

	return accessToken, plainRefresh, expiresIn, nil
}

func (s *sessionService) Refresh(ctx context.Context, projectID uuid.UUID, plainRefreshToken string) (string, string, int, error) {
	session, err := s.repo.FindByToken(ctx, plainRefreshToken)
	if err != nil {
		return "", "", 0, extErrors.ErrSessionNotFound
	}

	if session.IsExpired() {
		_ = s.repo.Delete(ctx, plainRefreshToken)
		return "", "", 0, extErrors.ErrSessionExpired
	}

	if session.IsRevoked() {
		return "", "", 0, extErrors.ErrSessionRevoked
	}

	if session.ProjectID != projectID {
		return "", "", 0, extErrors.ErrSessionNotFound
	}

	lt, err := s.lifetimesFor(ctx, projectID)
	if err != nil {
		return "", "", 0, fmt.Errorf("sessionService.Refresh: %w", err)
	}

	var authenticatedAt time.Time
	if times, ok := s.repo.(extRepo.SessionAuthTimes); ok {
		if authenticatedAt, err = times.AuthenticatedAt(ctx, session.ID, session.UserID, projectID); err != nil {
			return "", "", 0, fmt.Errorf("sessionService.Refresh: %w", err)
		}
	}

	// Rotate: remove the old session first, so the presented refresh token —
	// and any unlimited access token bound to it — stops working.
	if err := s.repo.Delete(ctx, plainRefreshToken); err != nil {
		return "", "", 0, fmt.Errorf("sessionService.Refresh revoke old: %w", err)
	}

	ip := ipFromSession(session)
	uaStr := uaFromSession(session)
	user := &authModel.AuthUser{ID: session.UserID, ProjectID: session.ProjectID}

	accessToken, newRefresh, expiresIn, err := s.issue(ctx, user, lt, ip, uaStr)
	if err != nil {
		return "", "", 0, fmt.Errorf("sessionService.Refresh: %w", err)
	}

	if !authenticatedAt.IsZero() {
		s.markAuthenticated(ctx, accessToken, projectID, authenticatedAt)
	}

	bgCtx := context.Background()
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go s.tracking.UpdateDeviceActivity(bgCtx, session.UserID, session.ProjectID, uaStr, ip)
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go s.tracking.RecordActivity(bgCtx, session.UserID, session.ProjectID,
		authModel.EventRefreshToken, ip, uaStr, nil)

	return accessToken, newRefresh, expiresIn, nil
}

func (s *sessionService) Revoke(ctx context.Context, plainRefreshToken string) error {
	return s.repo.Delete(ctx, plainRefreshToken)
}

func (s *sessionService) RevokeAll(ctx context.Context, userID, projectID uuid.UUID) error {
	return s.repo.DeleteAllForUser(ctx, userID, projectID)
}

// markAuthenticated stamps the session named by the token just issued here.
func (s *sessionService) markAuthenticated(ctx context.Context, accessToken string, projectID uuid.UUID, at time.Time) {
	times, ok := s.repo.(extRepo.SessionAuthTimes)
	if !ok {
		return
	}
	claims := &EndUserClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(accessToken, claims); err != nil {
		return
	}
	sid, err := uuid.Parse(claims.SessionID)
	if err != nil {
		return
	}
	if err := times.SetAuthenticatedAt(ctx, sid, projectID, at); err != nil {
		slog.Warn("sessionService: failed to record authentication time", "session_id", sid, "error", err)
	}
}

// RecentlyAuthenticated reports whether this session's user signed in on it
// within the window.
func (s *sessionService) RecentlyAuthenticated(ctx context.Context, sessionID, userID, projectID uuid.UUID, within time.Duration) (bool, error) {
	times, ok := s.repo.(extRepo.SessionAuthTimes)
	if !ok {
		return false, nil
	}
	at, err := times.AuthenticatedAt(ctx, sessionID, userID, projectID)
	if err != nil || at.IsZero() {
		return false, err
	}
	age := time.Since(at)
	// A minute of tolerance for clock differences between instances.
	return age > -time.Minute && age <= within, nil
}

func ipFromSession(s *extModel.AuthSession) string {
	if s.IPAddress != nil {
		return *s.IPAddress
	}
	return ""
}

func uaFromSession(s *extModel.AuthSession) string {
	if s.UserAgent != nil {
		return *s.UserAgent
	}
	return ""
}

// unlimitedSessionVerifier implements UnlimitedSessionVerifier against
// auth_sessions / auth_users / auth_settings.
type unlimitedSessionVerifier struct {
	repo extRepo.SessionRepository
}

// NewUnlimitedSessionVerifier constructs the verifier installed with
// SetUnlimitedSessionVerifier.
func NewUnlimitedSessionVerifier(repo extRepo.SessionRepository) UnlimitedSessionVerifier {
	return &unlimitedSessionVerifier{repo: repo}
}

func (v *unlimitedSessionVerifier) VerifySessionAccess(ctx context.Context, sessionID, userID, projectID uuid.UUID) error {
	return v.verify(ctx, sessionID, userID, projectID, false)
}

func (v *unlimitedSessionVerifier) VerifyUnlimitedAccess(ctx context.Context, sessionID, userID, projectID uuid.UUID) error {
	return v.verify(ctx, sessionID, userID, projectID, true)
}

func (v *unlimitedSessionVerifier) verify(ctx context.Context, sessionID, userID, projectID uuid.UUID, unlimited bool) error {
	st, err := v.repo.UnlimitedAccessState(ctx, sessionID, userID, projectID)
	if err != nil {
		return err
	}
	if !st.Found || st.Revoked || st.Expired || st.UserDisabled {
		return ErrAccessTokenSessionEnded
	}
	if unlimited && st.ProjectExpiryMode != authModel.AccessTokenExpiryUnlimited {
		return ErrAccessTokenPolicyChanged
	}
	if err := v.repo.TouchActiveSession(ctx, sessionID, userID, projectID); err != nil {
		return ErrAccessTokenSessionEnded
	}
	return nil
}
