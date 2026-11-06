package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
)

// SettingsRepository defines persistence operations for auth settings.
type SettingsRepository interface {
	// GetOrCreate returns the settings for a project, creating defaults if none exist.
	GetOrCreate(ctx context.Context, projectID uuid.UUID) (*model.AuthSettings, error)
	// Update replaces the settings for a project.
	Update(ctx context.Context, projectID uuid.UUID, s *model.AuthSettings) (*model.AuthSettings, error)
}

type settingsRepository struct {
	db *database.DB
}

// NewSettingsRepository constructs a PostgreSQL-backed SettingsRepository.
func NewSettingsRepository(db *database.DB) SettingsRepository {
	return &settingsRepository{db: db}
}

func scanSettings(row interface{ Scan(...interface{}) error }) (*model.AuthSettings, error) {
	s := &model.AuthSettings{}
	var originsJSON []byte
	err := row.Scan(
		&s.ID, &s.ProjectID,
		&s.AccessTokenExpiryMode, &s.JWTExpirationMinutes, &s.RefreshTokenDays,
		&s.RequireEmailVerification, &s.RequirePhoneVerification,
		&s.MinPasswordLength, &s.PasswordPolicy, &s.AllowPasswordReset,
		&s.SessionTimeoutMinutes, &s.RateLimitAttempts,
		&originsJSON,
		&s.VerificationMethod, &s.VerificationCallbackURL,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(originsJSON) > 0 {
		_ = json.Unmarshal(originsJSON, &s.AllowedOrigins)
	}
	if s.AllowedOrigins == nil {
		s.AllowedOrigins = []string{}
	}
	if s.VerificationMethod == "" {
		s.VerificationMethod = "otp"
	}
	return s, nil
}

func marshalOriginsJSON(origins []string) string {
	if origins == nil {
		return "[]"
	}
	b, _ := json.Marshal(origins)
	return string(b)
}

func (r *settingsRepository) GetOrCreate(ctx context.Context, projectID uuid.UUID) (*model.AuthSettings, error) {
	defaults := model.DefaultSettings(projectID)

	query := `
		INSERT INTO auth_settings (
			project_id,
			jwt_expiration_minutes, refresh_token_days,
			require_email_verification, require_phone_verification,
			min_password_length, password_policy, allow_password_reset,
			session_timeout_minutes, rate_limit_attempts, allowed_origins,
			verification_method, verification_callback_url,
			access_token_expiry_mode
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, $12, $13, $14)
		ON CONFLICT (project_id) DO NOTHING
		RETURNING id, project_id,
			access_token_expiry_mode, jwt_expiration_minutes, refresh_token_days,
			require_email_verification, require_phone_verification,
			min_password_length, password_policy, allow_password_reset,
			session_timeout_minutes, rate_limit_attempts,
			allowed_origins, verification_method, verification_callback_url,
			created_at, updated_at
	`

	row := r.db.QueryRowContext(ctx, query,
		projectID,
		defaults.JWTExpirationMinutes, defaults.RefreshTokenDays,
		defaults.RequireEmailVerification, defaults.RequirePhoneVerification,
		defaults.MinPasswordLength, defaults.PasswordPolicy, defaults.AllowPasswordReset,
		defaults.SessionTimeoutMinutes, defaults.RateLimitAttempts,
		marshalOriginsJSON(defaults.AllowedOrigins),
		defaults.VerificationMethod, defaults.VerificationCallbackURL,
		defaults.AccessTokenExpiryMode,
	)

	s, err := scanSettings(row)
	if err != nil {
		// ON CONFLICT DO NOTHING returns no rows — fetch the existing row.
		if errors.Is(err, sql.ErrNoRows) {
			return r.findByProject(ctx, projectID)
		}
		return nil, fmt.Errorf("repository.GetOrCreate settings: %w", err)
	}
	return s, nil
}

func (r *settingsRepository) findByProject(ctx context.Context, projectID uuid.UUID) (*model.AuthSettings, error) {
	query := `
		SELECT id, project_id,
			access_token_expiry_mode, jwt_expiration_minutes, refresh_token_days,
			require_email_verification, require_phone_verification,
			min_password_length, password_policy, allow_password_reset,
			session_timeout_minutes, rate_limit_attempts,
			allowed_origins, verification_method, verification_callback_url,
			created_at, updated_at
		FROM auth_settings
		WHERE project_id = $1
	`
	s, err := scanSettings(r.db.QueryRowContext(ctx, query, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrSettingsNotFound
		}
		return nil, fmt.Errorf("repository.findByProject settings: %w", err)
	}
	return s, nil
}

func (r *settingsRepository) Update(ctx context.Context, projectID uuid.UUID, s *model.AuthSettings) (*model.AuthSettings, error) {
	query := `
		UPDATE auth_settings SET
			jwt_expiration_minutes     = $1,
			refresh_token_days         = $2,
			require_email_verification = $3,
			require_phone_verification = $4,
			min_password_length        = $5,
			password_policy            = $6,
			allow_password_reset       = $7,
			session_timeout_minutes    = $8,
			rate_limit_attempts        = $9,
			allowed_origins            = $10::jsonb,
			verification_method        = $11,
			verification_callback_url  = $12,
			updated_at                 = $13,
			access_token_expiry_mode   = $15
		WHERE project_id = $14
		RETURNING id, project_id,
			access_token_expiry_mode, jwt_expiration_minutes, refresh_token_days,
			require_email_verification, require_phone_verification,
			min_password_length, password_policy, allow_password_reset,
			session_timeout_minutes, rate_limit_attempts,
			allowed_origins, verification_method, verification_callback_url,
			created_at, updated_at
	`

	updated, err := scanSettings(r.db.QueryRowContext(ctx, query,
		s.JWTExpirationMinutes, s.RefreshTokenDays,
		s.RequireEmailVerification, s.RequirePhoneVerification,
		s.MinPasswordLength, s.PasswordPolicy, s.AllowPasswordReset,
		s.SessionTimeoutMinutes, s.RateLimitAttempts,
		marshalOriginsJSON(s.AllowedOrigins),
		s.VerificationMethod, s.VerificationCallbackURL,
		time.Now().UTC(),
		projectID,
		s.AccessTokenExpiryMode,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrSettingsNotFound
		}
		return nil, fmt.Errorf("repository.Update settings: %w", err)
	}
	return updated, nil
}
