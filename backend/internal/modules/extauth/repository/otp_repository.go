package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"superso.io/core/internal/database"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/extauth/model"
)

// OTPRepository manages one-time password records.
type OTPRepository interface {
	// Create generates an OTP with the given format, stores its bcrypt hash, and returns the plaintext code.
	// format controls the character set: numeric (0–9), alphanumeric (A-Z+0-9), or alpha (A–Z only).
	// ip and fingerprint are optional; used for rate-limiting queries.
	Create(ctx context.Context, projectID uuid.UUID, userID *uuid.UUID, target string, channel model.OTPChannel, purpose model.OTPPurpose, format authModel.OTPFormat, length int, ttl time.Duration, ip, fingerprint string) (*model.AuthOTP, string, error)

	// FindLatest returns the most recent unused, non-expired OTP for the given target+purpose.
	FindLatest(ctx context.Context, projectID uuid.UUID, target string, purpose model.OTPPurpose) (*model.AuthOTP, error)

	// FindMostRecentSent returns the most recently created OTP for the target (used or not)
	// to check resend cooldown. Returns nil (no error) if none exists.
	FindMostRecentSent(ctx context.Context, projectID uuid.UUID, target string) (*model.AuthOTP, error)

	// CountRecentByTarget counts OTPs sent to the same target within the window.
	CountRecentByTarget(ctx context.Context, projectID uuid.UUID, target string, window time.Duration) (int, error)

	// CountRecentByIP counts OTPs sent from the same IP within the window.
	// Returns 0 if ip is empty.
	CountRecentByIP(ctx context.Context, projectID uuid.UUID, ip string, window time.Duration) (int, error)

	// CountFailedAttempts counts failed OTP verifications for the target within the window.
	CountFailedAttempts(ctx context.Context, projectID uuid.UUID, target string, window time.Duration) (int, error)

	// IncrementAttempts bumps the attempt counter on an OTP record.
	IncrementAttempts(ctx context.Context, id uuid.UUID) error

	// MarkUsed stamps the used_at timestamp, consuming the OTP.
	MarkUsed(ctx context.Context, id uuid.UUID) error

	// DeleteExpired removes all expired OTPs (for cleanup jobs).
	DeleteExpired(ctx context.Context) error
}

type otpRepository struct{ db *database.DB }

// NewOTPRepository constructs a PostgreSQL-backed OTPRepository.
func NewOTPRepository(db *database.DB) OTPRepository {
	return &otpRepository{db: db}
}

// ── token generation helpers ──────────────────────────────────────────────────

// generateOTPCode creates a cryptographically secure OTP of the given length and format.
//   - numeric:      digits 0–9 (zero-padded, always exactly `length` digits)
//   - alpha:        uppercase letters A–Z
//   - alphanumeric: uppercase letters A–Z and digits 0–9
func generateOTPCode(format authModel.OTPFormat, length int) (string, error) {
	if length < 4 {
		length = 6
	}

	switch format {
	case authModel.OTPFormatAlpha:
		const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		return pickChars(charset, length)

	case authModel.OTPFormatAlphanumeric:
		const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		return pickChars(charset, length)

	default: // numeric
		max := big.NewInt(1)
		for i := 0; i < length; i++ {
			max.Mul(max, big.NewInt(10))
		}
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generateOTPCode: %w", err)
		}
		return fmt.Sprintf("%0*d", length, n.Int64()), nil
	}
}

// pickChars selects `n` characters from charset using crypto/rand.
func pickChars(charset string, n int) (string, error) {
	max := big.NewInt(int64(len(charset)))
	var sb strings.Builder
	sb.Grow(n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generateOTPCode: %w", err)
		}
		sb.WriteByte(charset[idx.Int64()])
	}
	return sb.String(), nil
}

// ── repository methods ────────────────────────────────────────────────────────

func (r *otpRepository) Create(
	ctx context.Context,
	projectID uuid.UUID,
	userID *uuid.UUID,
	target string,
	channel model.OTPChannel,
	purpose model.OTPPurpose,
	format authModel.OTPFormat,
	length int,
	ttl time.Duration,
	ip, fingerprint string,
) (*model.AuthOTP, string, error) {
	code, err := generateOTPCode(format, length)
	if err != nil {
		return nil, "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create hash: %w", err)
	}

	now := time.Now().UTC()
	otp := &model.AuthOTP{
		ID:        uuid.New(),
		ProjectID: projectID,
		UserID:    userID,
		Target:    target,
		Channel:   channel,
		CodeHash:  string(hash),
		TokenHash: nil,
		Purpose:   purpose,
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}

	var ipPtr, fpPtr *string
	if ip != "" {
		ipPtr = &ip
	}
	if fingerprint != "" {
		fpPtr = &fingerprint
	}

	_, err = r.db.ExecContext(ctx,
		`INSERT INTO auth_otps (id, project_id, user_id, target, channel, code_hash, token_hash, purpose, expires_at, created_at, ip, fingerprint)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		otp.ID, otp.ProjectID, otp.UserID, otp.Target,
		string(otp.Channel), otp.CodeHash, otp.TokenHash, string(otp.Purpose),
		otp.ExpiresAt, otp.CreatedAt, ipPtr, fpPtr,
	)
	if err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create: %w", err)
	}
	return otp, code, nil
}

func (r *otpRepository) FindMostRecentSent(ctx context.Context, projectID uuid.UUID, target string) (*model.AuthOTP, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, user_id, target, channel, code_hash, token_hash, purpose, attempts, expires_at, used_at, created_at
		 FROM auth_otps
		 WHERE project_id = $1 AND target = $2
		 ORDER BY created_at DESC LIMIT 1`,
		projectID, target,
	)
	otp, err := r.scanOTP(row)
	if err != nil {
		return nil, nil // not finding one is not an error for cooldown checks
	}
	return otp, nil
}

func (r *otpRepository) CountRecentByTarget(ctx context.Context, projectID uuid.UUID, target string, window time.Duration) (int, error) {
	since := time.Now().UTC().Add(-window)
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND target=$2 AND created_at >= $3`,
		projectID, target, since,
	).Scan(&count)
	return count, err
}

func (r *otpRepository) CountRecentByIP(ctx context.Context, projectID uuid.UUID, ip string, window time.Duration) (int, error) {
	if ip == "" {
		return 0, nil
	}
	since := time.Now().UTC().Add(-window)
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND ip=$2 AND created_at >= $3`,
		projectID, ip, since,
	).Scan(&count)
	return count, err
}

func (r *otpRepository) CountFailedAttempts(ctx context.Context, projectID uuid.UUID, target string, window time.Duration) (int, error) {
	since := time.Now().UTC().Add(-window)
	// Count OTPs that were created for this target and have >= 1 failed attempt.
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(attempts), 0) FROM auth_otps WHERE project_id=$1 AND target=$2 AND created_at >= $3`,
		projectID, target, since,
	).Scan(&count)
	return count, err
}

func (r *otpRepository) FindLatest(ctx context.Context, projectID uuid.UUID, target string, purpose model.OTPPurpose) (*model.AuthOTP, error) {
	return r.scanOTP(r.db.QueryRowContext(ctx,
		`SELECT id, project_id, user_id, target, channel, code_hash, token_hash, purpose, attempts, expires_at, used_at, created_at
		 FROM auth_otps
		 WHERE project_id = $1 AND target = $2 AND purpose = $3 AND used_at IS NULL
		 ORDER BY created_at DESC LIMIT 1`,
		projectID, target, string(purpose),
	))
}

// scanOTP scans a single auth_otps row into an AuthOTP struct.
func (r *otpRepository) scanOTP(row *sql.Row) (*model.AuthOTP, error) {
	o := &model.AuthOTP{}
	var userID sql.NullString
	var tokenHash sql.NullString

	err := row.Scan(
		&o.ID, &o.ProjectID, &userID, &o.Target, &o.Channel, &o.CodeHash,
		&tokenHash, &o.Purpose, &o.Attempts, &o.ExpiresAt, &o.UsedAt, &o.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, extErrors.ErrOTPNotFound
		}
		return nil, fmt.Errorf("otpRepository.scanOTP: %w", err)
	}
	if userID.Valid {
		id, _ := uuid.Parse(userID.String)
		o.UserID = &id
	}
	if tokenHash.Valid {
		o.TokenHash = &tokenHash.String
	}
	return o, nil
}

func (r *otpRepository) IncrementAttempts(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `UPDATE auth_otps SET attempts = attempts + 1 WHERE id = $1`, id)
	return err
}

func (r *otpRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, `UPDATE auth_otps SET used_at = $1 WHERE id = $2`, now, id)
	return err
}

func (r *otpRepository) DeleteExpired(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM auth_otps WHERE expires_at < NOW()`)
	return err
}
