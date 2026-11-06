package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	"superso.io/core/internal/modules/extauth/model"
)

// SessionRepository manages end-user refresh token sessions.
type SessionRepository interface {
	// Create generates a new session, stores the hash, and returns the
	// plaintext token (once only). A ttl of 0 stores no expiry at
	// all — the project's refresh-token lifetime is unlimited.
	Create(ctx context.Context, userID, projectID uuid.UUID, ttl time.Duration, ip, ua, deviceName, browser, os string) (*model.AuthSession, string, error)
	// FindByToken looks up a non-expired, non-revoked session by the plaintext refresh token.
	FindByToken(ctx context.Context, plainToken string) (*model.AuthSession, error)
	// Delete removes a single session by its token hash (logout).
	Delete(ctx context.Context, plainToken string) error
	// DeleteAllForUser revokes all sessions for a user in a project (security: e.g. password change).
	DeleteAllForUser(ctx context.Context, userID, projectID uuid.UUID) error
	// DeleteOldestForUser deletes the single oldest active session for a user in a project.
	// Used when session_limit_behavior = logout_oldest.
	DeleteOldestForUser(ctx context.Context, userID, projectID uuid.UUID) error
	// CountActive returns the number of active (non-revoked, non-expired) sessions.
	CountActive(ctx context.Context, userID, projectID uuid.UUID) (int, error)
	// ListByUser returns all sessions for a user in a project, newest first.
	ListByUser(ctx context.Context, userID, projectID uuid.UUID) ([]*model.AuthSession, error)
	// RevokeByID marks a session as revoked by ID (without deleting it, so it appears in history).
	RevokeByID(ctx context.Context, sessionID, userID, projectID uuid.UUID) error
	// UpdateLastSeen bumps last_seen_at for a session by its token hash (best-effort: errors logged, not propagated).
	UpdateLastSeen(ctx context.Context, plainToken string) error
	// DeleteByID removes a session by ID (cleanup when token issuance fails after the session was created).
	DeleteByID(ctx context.Context, sessionID, projectID uuid.UUID) error
	// UnlimitedAccessState reports, in one read, everything needed to accept
	// an unlimited access token bound to sessionID. Found is false when no
	// session with that id exists for the user in the project (e.g. logged out).
	UnlimitedAccessState(ctx context.Context, sessionID, userID, projectID uuid.UUID) (*model.UnlimitedAccessState, error)
	// TouchActiveSession atomically renews activity only while a session is valid.
	TouchActiveSession(ctx context.Context, sessionID, userID, projectID uuid.UUID) error
}

type sessionRepository struct{ db *database.DB }

// NewSessionRepository constructs a PostgreSQL-backed SessionRepository.
func NewSessionRepository(db *database.DB) SessionRepository {
	return &sessionRepository{db: db}
}

// generateToken creates 32 cryptographically random bytes and returns both
// the plaintext (hex) and its SHA-256 hash (hex).
func generateToken() (plain, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("generateToken: %w", err)
	}
	plain = hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(plain))
	hash = hex.EncodeToString(sum[:])
	return plain, hash, nil
}

// hashToken returns the hex-encoded SHA-256 hash of a plaintext refresh
// token, for looking up an already-issued session by the token a caller
// presents (FindByToken, Delete, UpdateLastSeen). Must match the hash
// generateToken() computes and stores at Create() time.
//
// This used to live in otp_repository.go as a shared package-level helper
// (package repository). It was removed during the OTP-link-token cleanup
// under the mistaken assumption that it was only used by the now-retired
// link-based email verification flow — it was not; session token lookups
// depend on it too. Restored here, colocated with its only remaining caller,
// rather than back in otp_repository.go where it no longer has any use.
func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// scanSession scans all columns of auth_sessions (original + tracking fields).
func scanSession(row interface {
	Scan(dest ...any) error
}) (*model.AuthSession, error) {
	s := &model.AuthSession{}
	return s, row.Scan(
		&s.ID, &s.UserID, &s.ProjectID, &s.RefreshTokenHash,
		&s.IPAddress, &s.UserAgent,
		&s.DeviceName, &s.Browser, &s.OS, &s.Country,
		&s.LastSeenAt, &s.RevokedAt,
		&s.ExpiresAt, &s.CreatedAt,
	)
}

const sessionColumns = `
	id, user_id, project_id, refresh_token_hash,
	ip_address, user_agent,
	device_name, browser, os, country,
	last_seen_at, revoked_at,
	expires_at, created_at`

func (r *sessionRepository) Create(
	ctx context.Context,
	userID, projectID uuid.UUID,
	ttl time.Duration,
	ip, ua, deviceName, browser, os string,
) (*model.AuthSession, string, error) {
	if ttl < 0 {
		return nil, "", fmt.Errorf("sessionRepository.Create: negative lifetime")
	}
	plain, hash, err := generateToken()
	if err != nil {
		return nil, "", err
	}

	now := time.Now().UTC()
	// ttl == 0 → unlimited lifetime: store NULL rather than a sentinel date,
	// so nothing reports a fake expiry to clients or to the admin UI.
	var expiresAt *time.Time
	if ttl > 0 {
		t := now.Add(ttl)
		expiresAt = &t
	}

	toNullStr := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}

	query := `
		INSERT INTO auth_sessions
			(user_id, project_id, refresh_token_hash, ip_address, user_agent,
			 device_name, browser, os, country,
			 last_seen_at, expires_at, created_at, idle_timeout_minutes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, NOW(), $9, $10,
                COALESCE((SELECT session_timeout_minutes FROM auth_settings WHERE project_id=$2), 1440))
		RETURNING ` + sessionColumns

	s, err := scanSession(r.db.QueryRowContext(ctx, query,
		userID, projectID, hash,
		toNullStr(ip), toNullStr(ua),
		toNullStr(deviceName), toNullStr(browser), toNullStr(os),
		expiresAt, now,
	))
	if err != nil {
		return nil, "", fmt.Errorf("sessionRepository.Create: %w", err)
	}
	return s, plain, nil
}

func (r *sessionRepository) FindByToken(ctx context.Context, plainToken string) (*model.AuthSession, error) {
	hash := hashToken(plainToken)
	s, err := scanSession(r.db.QueryRowContext(ctx,
		`SELECT `+sessionColumns+`
		 FROM auth_sessions
		 WHERE refresh_token_hash = $1
		   AND (expires_at IS NULL OR expires_at > NOW())
		   AND revoked_at IS NULL
           AND (idle_timeout_minutes = 0 OR last_seen_at + idle_timeout_minutes * INTERVAL '1 minute' > NOW())
           AND EXISTS (SELECT 1 FROM auth_users u WHERE u.id=auth_sessions.user_id AND u.project_id=auth_sessions.project_id AND NOT u.disabled)`, hash,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, extErrors.ErrSessionNotFound
		}
		return nil, fmt.Errorf("sessionRepository.FindByToken: %w", err)
	}
	return s, nil
}

func (r *sessionRepository) Delete(ctx context.Context, plainToken string) error {
	hash := hashToken(plainToken)
	_, err := r.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE refresh_token_hash = $1`, hash)
	return err
}

func (r *sessionRepository) DeleteAllForUser(ctx context.Context, userID, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM auth_sessions WHERE user_id = $1 AND project_id = $2`, userID, projectID)
	return err
}

func (r *sessionRepository) ListByUser(ctx context.Context, userID, projectID uuid.UUID) ([]*model.AuthSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+sessionColumns+`
		 FROM auth_sessions
		 WHERE user_id = $1 AND project_id = $2
		 ORDER BY created_at DESC
		 LIMIT 100`, userID, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("sessionRepository.ListByUser: %w", err)
	}
	defer rows.Close()

	var sessions []*model.AuthSession
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, fmt.Errorf("sessionRepository.ListByUser scan: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (r *sessionRepository) CountActive(ctx context.Context, userID, projectID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_sessions
		 WHERE user_id=$1 AND project_id=$2 AND revoked_at IS NULL
		   AND (expires_at IS NULL OR expires_at > NOW())
           AND (idle_timeout_minutes = 0 OR last_seen_at + idle_timeout_minutes * INTERVAL '1 minute' > NOW())`,
		userID, projectID,
	).Scan(&count)
	return count, err
}

func (r *sessionRepository) DeleteOldestForUser(ctx context.Context, userID, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM auth_sessions
		 WHERE id = (
		     SELECT id FROM auth_sessions
		     WHERE user_id=$1 AND project_id=$2 AND revoked_at IS NULL
		       AND (expires_at IS NULL OR expires_at > NOW())
             AND (idle_timeout_minutes = 0 OR last_seen_at + idle_timeout_minutes * INTERVAL '1 minute' > NOW())
		     ORDER BY created_at ASC
		     LIMIT 1
		 )`,
		userID, projectID,
	)
	return err
}

func (r *sessionRepository) RevokeByID(ctx context.Context, sessionID, userID, projectID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_sessions
		 SET revoked_at = NOW()
		 WHERE id = $1 AND user_id = $2 AND project_id = $3 AND revoked_at IS NULL`,
		sessionID, userID, projectID,
	)
	if err != nil {
		return fmt.Errorf("sessionRepository.RevokeByID: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return extErrors.ErrSessionNotFound
	}
	return nil
}

func (r *sessionRepository) UpdateLastSeen(ctx context.Context, plainToken string) error {
	hash := hashToken(plainToken)
	_, err := r.db.ExecContext(ctx,
		`UPDATE auth_sessions SET last_seen_at = NOW() WHERE refresh_token_hash = $1`, hash)
	return err
}

func (r *sessionRepository) DeleteByID(ctx context.Context, sessionID, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM auth_sessions WHERE id = $1 AND project_id = $2`, sessionID, projectID)
	if err != nil {
		return fmt.Errorf("sessionRepository.DeleteByID: %w", err)
	}
	return nil
}

func (r *sessionRepository) UnlimitedAccessState(ctx context.Context, sessionID, userID, projectID uuid.UUID) (*model.UnlimitedAccessState, error) {
	st := &model.UnlimitedAccessState{}
	err := r.db.QueryRowContext(ctx,
		`SELECT s.revoked_at IS NOT NULL,
		        ((s.expires_at IS NOT NULL AND s.expires_at <= NOW()) OR
                 (s.idle_timeout_minutes > 0 AND s.last_seen_at + s.idle_timeout_minutes * INTERVAL '1 minute' <= NOW())),
		        u.disabled,
		        COALESCE(a.access_token_expiry_mode, 'finite')
		 FROM auth_sessions s
		 JOIN auth_users u ON u.id = s.user_id AND u.project_id = s.project_id
		 LEFT JOIN auth_settings a ON a.project_id = s.project_id
		 WHERE s.id = $1 AND s.user_id = $2 AND s.project_id = $3`,
		sessionID, userID, projectID,
	).Scan(&st.Revoked, &st.Expired, &st.UserDisabled, &st.ProjectExpiryMode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &model.UnlimitedAccessState{Found: false}, nil
		}
		return nil, fmt.Errorf("sessionRepository.UnlimitedAccessState: %w", err)
	}
	st.Found = true
	return st, nil
}

func (r *sessionRepository) TouchActiveSession(ctx context.Context, sessionID, userID, projectID uuid.UUID) error {
	// The condition prevents races from resurrecting an expired/revoked session.
	result, err := r.db.ExecContext(ctx, `UPDATE auth_sessions SET last_seen_at=NOW()
        WHERE id=$1 AND user_id=$2 AND project_id=$3 AND revoked_at IS NULL
          AND (expires_at IS NULL OR expires_at > NOW())
          AND (idle_timeout_minutes=0 OR last_seen_at + idle_timeout_minutes * INTERVAL '1 minute' > NOW())
          AND EXISTS (SELECT 1 FROM auth_users u WHERE u.id=auth_sessions.user_id AND u.project_id=auth_sessions.project_id AND NOT u.disabled)`, sessionID, userID, projectID)
	if err != nil {
		return fmt.Errorf("session activity: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return extErrors.ErrSessionExpired
	}
	return nil
}
