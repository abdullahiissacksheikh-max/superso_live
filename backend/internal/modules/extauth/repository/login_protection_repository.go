package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

// LoginThrottle limits password guessing. The PostgreSQL session repository
// implements it, so every API instance shares the same counters.
type LoginThrottle interface {
	// ReserveLoginAttempt atomically counts one attempt before the password is
	// checked. A positive retryAfter means the attempt is refused and was not
	// counted, so a refused caller never extends a window.
	ReserveLoginAttempt(ctx context.Context, projectID uuid.UUID, email, ip string, limits LoginLimits) (retryAfter time.Duration, err error)
	// ReleaseLoginAttempt gives back a reservation whose password was correct
	// and clears the caller's own (identity, IP) failures.
	ReleaseLoginAttempt(ctx context.Context, projectID uuid.UUID, email, ip string) error
	// ClearLoginFailures forgets an identity's failures (after password reset).
	ClearLoginFailures(ctx context.Context, projectID uuid.UUID, email string) error
}

// WindowLimiter counts events per key in a fixed window shared by every
// API instance (auth_login_throttle, scope "ip", namespaced key).
type WindowLimiter interface {
	// ReserveWindow counts one event unless limit is already reached; a
	// positive retryAfter means refused (and not counted).
	ReserveWindow(ctx context.Context, projectID uuid.UUID, namespace, key string, limit int, window time.Duration) (retryAfter time.Duration, err error)
}

// NewWindowLimiter returns the PostgreSQL WindowLimiter.
func NewWindowLimiter(db *database.DB) WindowLimiter { return &sessionRepository{db: db} }

func (r *sessionRepository) ReserveWindow(ctx context.Context, projectID uuid.UUID, namespace, key string, limit int, window time.Duration) (time.Duration, error) {
	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("window limiter begin: %w", err)
	}
	defer tx.Rollback()
	var attempts int
	var started time.Time
	if err := tx.QueryRowContext(ctx, `INSERT INTO auth_login_throttle AS t
		(project_id,scope,key_hash,attempts,window_started_at) VALUES ($1,'ip',$2,1,$3)
		ON CONFLICT (project_id,scope,key_hash) DO UPDATE SET
		attempts = CASE WHEN t.window_started_at <= $4 THEN 1 ELSE t.attempts+1 END,
		window_started_at = CASE WHEN t.window_started_at <= $4 THEN $3 ELSE t.window_started_at END
		RETURNING attempts, window_started_at`,
		projectID, loginHash(namespace, key), now, now.Add(-window)).Scan(&attempts, &started); err != nil {
		return 0, fmt.Errorf("window limiter count: %w", err)
	}
	if attempts > limit {
		return started.Add(window).Sub(now), nil // rolled back: not counted
	}
	return 0, tx.Commit()
}

// LoginLimits are the failures allowed per Window.
type LoginLimits struct {
	Pair, IP, Identity int
	Window             time.Duration
	// KnownIP skips the identity-wide limit (not the others): the address of
	// the account's last successful sign-in, so strangers cannot lock the
	// owner out from it.
	KnownIP string
}

// SessionAuthTimes records when a session's user last authenticated.
type SessionAuthTimes interface {
	SetAuthenticatedAt(ctx context.Context, sessionID, projectID uuid.UUID, at time.Time) error
	// AuthenticatedAt returns the zero time when unknown or the session is gone.
	AuthenticatedAt(ctx context.Context, sessionID, userID, projectID uuid.UUID) (time.Time, error)
}

type loginKey struct {
	scope, hash string
	limit       int
}

func loginHash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

func loginIdentity(email string) string {
	return loginHash(strings.ToLower(strings.TrimSpace(email)))
}

// loginKeys is ordered the same way for every transaction, which keeps the row
// locks deadlock-free.
func loginKeys(identity, ip string, l LoginLimits) []loginKey {
	var keys []loginKey
	if ip != "" {
		keys = append(keys, loginKey{"pair", loginHash(identity, ip), l.Pair}, loginKey{"ip", loginHash(ip), l.IP})
	}
	if ip == "" || ip != l.KnownIP {
		keys = append(keys, loginKey{"identity", identity, l.Identity})
	}
	return keys
}

func (r *sessionRepository) ReserveLoginAttempt(ctx context.Context, projectID uuid.UUID, email, ip string, l LoginLimits) (time.Duration, error) {
	identity := loginIdentity(email)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("login throttle begin: %w", err)
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	cutoff := now.Add(-l.Window)
	var retry time.Duration
	for _, k := range loginKeys(identity, ip, l) {
		stored := ""
		if k.scope != "ip" {
			stored = identity
		}
		var attempts int
		var started time.Time
		if err := tx.QueryRowContext(ctx, `INSERT INTO auth_login_throttle AS t
			(project_id,scope,key_hash,identity_hash,attempts,window_started_at) VALUES ($1,$2,$3,$4,1,$5)
			ON CONFLICT (project_id,scope,key_hash) DO UPDATE SET
			attempts = CASE WHEN t.window_started_at <= $6 THEN 1 ELSE t.attempts+1 END,
			window_started_at = CASE WHEN t.window_started_at <= $6 THEN $5 ELSE t.window_started_at END
			RETURNING attempts, window_started_at`,
			projectID, k.scope, k.hash, stored, now, cutoff).Scan(&attempts, &started); err != nil {
			return 0, fmt.Errorf("login throttle count: %w", err)
		}
		if attempts > k.limit {
			if wait := started.Add(l.Window).Sub(now); wait > retry {
				retry = wait
			}
		}
	}
	if retry > 0 {
		return retry, nil // rolled back
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("login throttle commit: %w", err)
	}
	// Bounded table growth; losing a cleanup is harmless.
	_, _ = r.db.ExecContext(ctx, `DELETE FROM auth_login_throttle WHERE project_id=$1 AND window_started_at < $2`, projectID, now.Add(-24*time.Hour))
	return 0, nil
}

func (r *sessionRepository) ReleaseLoginAttempt(ctx context.Context, projectID uuid.UUID, email, ip string) error {
	identity := loginIdentity(email)
	if _, err := r.db.ExecContext(ctx, `DELETE FROM auth_login_throttle WHERE project_id=$1 AND scope='pair' AND key_hash=$2`,
		projectID, loginHash(identity, ip)); err != nil {
		return err
	}
	for _, k := range []loginKey{{scope: "ip", hash: loginHash(ip)}, {scope: "identity", hash: identity}} {
		if k.scope == "ip" && ip == "" {
			continue
		}
		if _, err := r.db.ExecContext(ctx, `UPDATE auth_login_throttle SET attempts=GREATEST(attempts-1,0)
			WHERE project_id=$1 AND scope=$2 AND key_hash=$3`, projectID, k.scope, k.hash); err != nil {
			return err
		}
	}
	return nil
}

func (r *sessionRepository) ClearLoginFailures(ctx context.Context, projectID uuid.UUID, email string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM auth_login_throttle WHERE project_id=$1 AND identity_hash=$2`,
		projectID, loginIdentity(email))
	return err
}

func (r *sessionRepository) SetAuthenticatedAt(ctx context.Context, sessionID, projectID uuid.UUID, at time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE auth_sessions SET authenticated_at=$1 WHERE id=$2 AND project_id=$3`,
		at.UTC(), sessionID, projectID)
	return err
}

func (r *sessionRepository) AuthenticatedAt(ctx context.Context, sessionID, userID, projectID uuid.UUID) (time.Time, error) {
	var at sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT authenticated_at FROM auth_sessions
		WHERE id=$1 AND user_id=$2 AND project_id=$3 AND revoked_at IS NULL`, sessionID, userID, projectID).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	return at.Time, err
}
