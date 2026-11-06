package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/model"
)

// UserOverrideRepository manages per-user security overrides.
type UserOverrideRepository interface {
	// GetByUser returns the override for a user, or nil if none exists.
	GetByUser(ctx context.Context, userID, projectID uuid.UUID) (*model.UserSecurityOverride, error)
	// Upsert creates or replaces the override for a user.
	Upsert(ctx context.Context, o *model.UserSecurityOverride) (*model.UserSecurityOverride, error)
	// Delete removes the override, reverting to project defaults.
	Delete(ctx context.Context, userID, projectID uuid.UUID) error
}

type userOverrideRepository struct {
	db *database.DB
}

// NewUserOverrideRepository constructs a PostgreSQL-backed UserOverrideRepository.
func NewUserOverrideRepository(db *database.DB) UserOverrideRepository {
	return &userOverrideRepository{db: db}
}

const overrideColumns = `
	id, user_id, project_id,
	session_mode, session_max_devices,
	trusted_devices_enabled, trusted_devices_max,
	access_token_minutes, refresh_token_days, session_timeout_minutes,
	allow_bypass_otp, allow_multiple_sessions,
	expires_at, created_at, updated_at
`

func scanOverride(row interface{ Scan(...interface{}) error }) (*model.UserSecurityOverride, error) {
	o := &model.UserSecurityOverride{}
	err := row.Scan(
		&o.ID, &o.UserID, &o.ProjectID,
		&o.SessionMode, &o.SessionMaxDevices,
		&o.TrustedDevicesEnabled, &o.TrustedDevicesMax,
		&o.AccessTokenMinutes, &o.RefreshTokenDays, &o.SessionTimeoutMinutes,
		&o.AllowBypassOTP, &o.AllowMultipleSessions,
		&o.ExpiresAt, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return o, nil
}

func (r *userOverrideRepository) GetByUser(ctx context.Context, userID, projectID uuid.UUID) (*model.UserSecurityOverride, error) {
	query := fmt.Sprintf(`SELECT %s FROM auth_user_security_overrides WHERE user_id=$1 AND project_id=$2`, overrideColumns)
	o, err := scanOverride(r.db.QueryRowContext(ctx, query, userID, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // no override is valid
		}
		return nil, fmt.Errorf("userOverrideRepository.GetByUser: %w", err)
	}
	return o, nil
}

func (r *userOverrideRepository) Upsert(ctx context.Context, o *model.UserSecurityOverride) (*model.UserSecurityOverride, error) {
	query := fmt.Sprintf(`
		INSERT INTO auth_user_security_overrides (
			user_id, project_id,
			session_mode, session_max_devices,
			trusted_devices_enabled, trusted_devices_max,
			access_token_minutes, refresh_token_days, session_timeout_minutes,
			allow_bypass_otp, allow_multiple_sessions,
			expires_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (user_id, project_id) DO UPDATE SET
			session_mode             = EXCLUDED.session_mode,
			session_max_devices      = EXCLUDED.session_max_devices,
			trusted_devices_enabled  = EXCLUDED.trusted_devices_enabled,
			trusted_devices_max      = EXCLUDED.trusted_devices_max,
			access_token_minutes     = EXCLUDED.access_token_minutes,
			refresh_token_days       = EXCLUDED.refresh_token_days,
			session_timeout_minutes  = EXCLUDED.session_timeout_minutes,
			allow_bypass_otp         = EXCLUDED.allow_bypass_otp,
			allow_multiple_sessions  = EXCLUDED.allow_multiple_sessions,
			expires_at               = EXCLUDED.expires_at,
			updated_at               = NOW()
		RETURNING %s`, overrideColumns)

	result, err := scanOverride(r.db.QueryRowContext(ctx, query,
		o.UserID, o.ProjectID,
		o.SessionMode, o.SessionMaxDevices,
		o.TrustedDevicesEnabled, o.TrustedDevicesMax,
		o.AccessTokenMinutes, o.RefreshTokenDays, o.SessionTimeoutMinutes,
		o.AllowBypassOTP, o.AllowMultipleSessions,
		o.ExpiresAt,
	))
	if err != nil {
		return nil, fmt.Errorf("userOverrideRepository.Upsert: %w", err)
	}
	return result, nil
}

func (r *userOverrideRepository) Delete(ctx context.Context, userID, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM auth_user_security_overrides WHERE user_id=$1 AND project_id=$2`,
		userID, projectID,
	)
	if err != nil {
		return fmt.Errorf("userOverrideRepository.Delete: %w", err)
	}
	return nil
}

// ensure time package is used (ExpiresAt scanning)
var _ = time.Now
