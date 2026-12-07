package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"superso.io/core/internal/database"
	authErrors "superso.io/core/internal/modules/auth/errors"
	authModel "superso.io/core/internal/modules/auth/model"
	extErrors "superso.io/core/internal/modules/extauth/errors"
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

	// VerifyAndConsume serializes verification, failed-attempt accounting, and
	// single-use consumption for one challenge across application instances.
	VerifyAndConsume(ctx context.Context, id uuid.UUID, projectID uuid.UUID, code string, maxAttempts int) error
	VerifyAndResetPassword(ctx context.Context, id, projectID, userID uuid.UUID, code, passwordHash string, maxAttempts int) error
	// VerifyAndLinkContact consumes a challenge and updates the verified contact
	// in one transaction. A uniqueness conflict leaves the challenge usable.
	VerifyAndLinkContact(ctx context.Context, id, projectID, userID uuid.UUID, target string, channel model.OTPChannel, code string, maxAttempts int) error

	// Verify applies the same expiry, attempt cap and wrong-code accounting as
	// VerifyAndConsume but leaves a correct challenge unused, so work that can
	// fail runs before the code is spent. VerifyAndConsume stays the
	// single-use gate.
	Verify(ctx context.Context, id uuid.UUID, projectID uuid.UUID, code string, maxAttempts int) error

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

// otpKey is the identity under which email challenges are stored and counted.
// Accounts are matched case-insensitively, so limits must be too: otherwise
// changing letter case yields a fresh cooldown, cap and live challenge. Phone
// targets are canonicalised by the phone service and are left unchanged.
func otpKey(target string) string {
	if strings.Contains(target, "@") {
		// ASCII letters only: full Unicode folding can map a different mailbox
		// onto the same key.
		return strings.Map(func(r rune) rune {
			if r >= 'A' && r <= 'Z' {
				return r + ('a' - 'A')
			}
			return r
		}, strings.TrimSpace(target))
	}
	return target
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
	target = otpKey(target)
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

	// Serialize admissions for the whole project. The policy engine's preliminary
	// read is useful for friendly errors, but cannot prevent two app instances
	// from racing through the same cooldown or send cap. This transaction is the
	// final admission gate, before a delivery adapter can be called.
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create begin: %w", err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('auth_otp_admission:' || $1::text, 0))`, projectID); err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create lock: %w", err)
	}
	if err = checkOTPSendAdmission(ctx, tx, projectID, target, channel, ip, fingerprint, now); err != nil {
		return nil, "", err
	}
	// A fresh challenge supersedes older unused challenges for the same purpose.
	// This also gives deterministic resend behavior across concurrent workers.
	if _, err = tx.ExecContext(ctx, `UPDATE auth_otps SET used_at=$1 WHERE project_id=$2 AND target=$3 AND channel=$4 AND purpose=$5 AND used_at IS NULL`, now, projectID, target, channel, purpose); err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create supersede: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO auth_otps (id, project_id, user_id, target, channel, code_hash, token_hash, purpose, expires_at, created_at, ip, fingerprint)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		otp.ID, otp.ProjectID, otp.UserID, otp.Target,
		string(otp.Channel), otp.CodeHash, otp.TokenHash, string(otp.Purpose),
		otp.ExpiresAt, otp.CreatedAt, ipPtr, fpPtr,
	)
	if err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, "", fmt.Errorf("otpRepository.Create commit: %w", err)
	}
	return otp, code, nil
}

// checkOTPSendAdmission reads the persisted policy and counters while the
// project advisory lock is held. Every Create uses this path, so changing OTP
// purpose, request handler or application instance cannot bypass the budget.
// The OTP row itself is the durable counter. A failed dispatch still counts
// conservatively until a dedicated delivery ledger can distinguish failures.
func checkOTPSendAdmission(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, target string, channel model.OTPChannel, ip, fingerprint string, now time.Time) error {
	p := authModel.DefaultOTPPolicy(projectID)
	var emailPolicy []byte
	err := tx.QueryRowContext(ctx, `SELECT min_resend_interval_seconds,max_per_minute,max_per_hour,max_per_day,max_per_ip_per_hour,max_per_email_per_hour,max_per_phone_per_hour,max_per_device_per_hour,email_policy FROM auth_otp_policy WHERE project_id=$1`, projectID).Scan(
		&p.MinResendIntervalSeconds, &p.MaxPerMinute, &p.MaxPerHour, &p.MaxPerDay, &p.MaxPerIPPerHour,
		&p.MaxPerEmailPerHour, &p.MaxPerPhonePerHour, &p.MaxPerDevicePerHour, &emailPolicy)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("otpRepository.Create policy: %w", err)
	}
	if err == nil {
		p.EmailPolicy = nil // NULL retains existing project limits.
		if len(emailPolicy) != 0 {
			p.EmailPolicy = &authModel.EmailOTPPolicy{}
			if err := json.Unmarshal(emailPolicy, p.EmailPolicy); err != nil {
				return fmt.Errorf("otpRepository.Create email policy: %w", err)
			}
		}
	}
	p = p.ForChannel(string(channel))
	if channel == model.OTPChannelEmail && p.EmailPolicy != nil {
		for _, cap := range []struct {
			max    int
			window time.Duration
		}{
			{p.EmailPolicy.ProjectHourCap, time.Hour}, {p.EmailPolicy.ProjectDayCap, 24 * time.Hour}, {p.EmailPolicy.ProjectMonthCap, 30 * 24 * time.Hour},
		} {
			if cap.max == 0 {
				continue
			}
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND channel='email' AND created_at >= $2`, projectID, now.Add(-cap.window)).Scan(&n); err != nil {
				return fmt.Errorf("email project quota: %w", err)
			}
			if n >= cap.max {
				return extErrors.NewRateLimit("Too many requests. Please try again later.")
			}
		}
	}
	var last sql.NullTime
	if err = tx.QueryRowContext(ctx, `SELECT MAX(created_at) FROM auth_otps WHERE project_id=$1 AND target=$2 AND channel=$3`, projectID, target, channel).Scan(&last); err != nil {
		return fmt.Errorf("otpRepository.Create cooldown: %w", err)
	}
	if last.Valid && p.MinResendIntervalSeconds > 0 {
		wait := time.Duration(p.MinResendIntervalSeconds)*time.Second - now.Sub(last.Time)
		if wait > 0 {
			seconds := int((wait + time.Second - 1) / time.Second)
			return extErrors.NewCooldown("Please wait before requesting a new code.", seconds)
		}
	}
	count := func(query string, args ...any) (int, error) {
		var n int
		err := tx.QueryRowContext(ctx, query, args...).Scan(&n)
		return n, err
	}
	for _, limit := range []struct {
		max   int
		query string
		args  []any
	}{
		{p.MaxPerMinute, `SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND target=$2 AND created_at >= $3`, []any{projectID, target, now.Add(-time.Minute)}},
		{p.MaxPerHour, `SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND target=$2 AND created_at >= $3`, []any{projectID, target, now.Add(-time.Hour)}},
		{p.MaxPerDay, `SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND target=$2 AND created_at >= $3`, []any{projectID, target, now.Add(-24 * time.Hour)}},
	} {
		if limit.max <= 0 {
			continue
		}
		n, err := count(limit.query, limit.args...)
		if err != nil {
			return fmt.Errorf("otpRepository.Create target limit: %w", err)
		}
		if n >= limit.max {
			return extErrors.NewRateLimit("Too many requests. Please try again later.")
		}
	}
	channelMax := p.MaxPerEmailPerHour
	if channel == model.OTPChannelSMS {
		channelMax = p.MaxPerPhonePerHour
	}
	if channelMax > 0 {
		n, err := count(`SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND target=$2 AND channel=$3 AND created_at >= $4`, projectID, target, channel, now.Add(-time.Hour))
		if err != nil {
			return fmt.Errorf("otpRepository.Create channel limit: %w", err)
		}
		if n >= channelMax {
			return extErrors.NewRateLimit("Too many requests. Please try again later.")
		}
	}
	if ip != "" && p.MaxPerIPPerHour > 0 {
		n, err := count(`SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND ip=$2 AND created_at >= $3`, projectID, ip, now.Add(-time.Hour))
		if err != nil {
			return fmt.Errorf("otpRepository.Create IP limit: %w", err)
		}
		if n >= p.MaxPerIPPerHour {
			return extErrors.NewRateLimit("Too many requests. Please try again later.")
		}
	}
	if fingerprint != "" && p.MaxPerDevicePerHour > 0 {
		n, err := count(`SELECT COUNT(*) FROM auth_otps WHERE project_id=$1 AND fingerprint=$2 AND created_at >= $3`, projectID, fingerprint, now.Add(-time.Hour))
		if err != nil {
			return fmt.Errorf("otpRepository.Create device limit: %w", err)
		}
		if n >= p.MaxPerDevicePerHour {
			return extErrors.NewRateLimit("Too many requests. Please try again later.")
		}
	}
	return nil
}

func (r *otpRepository) FindMostRecentSent(ctx context.Context, projectID uuid.UUID, target string) (*model.AuthOTP, error) {
	target = otpKey(target)
	row := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, user_id, target, channel, code_hash, token_hash, purpose, attempts, expires_at, used_at, created_at
		 FROM auth_otps
		 WHERE project_id = $1 AND target = $2
		 ORDER BY created_at DESC LIMIT 1`,
		projectID, target,
	)
	otp, err := r.scanOTP(row)
	if errors.Is(err, extErrors.ErrOTPNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return otp, nil
}

func (r *otpRepository) CountRecentByTarget(ctx context.Context, projectID uuid.UUID, target string, window time.Duration) (int, error) {
	target = otpKey(target)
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
	target = otpKey(target)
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
	target = otpKey(target)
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
	_, err := r.db.ExecContext(ctx, `UPDATE auth_otps SET attempts = attempts + 1 WHERE id = $1 AND used_at IS NULL AND expires_at > NOW()`, id)
	return err
}

func (r *otpRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	var consumed uuid.UUID
	err := r.db.QueryRowContext(ctx, `UPDATE auth_otps SET used_at=NOW() WHERE id=$1 AND used_at IS NULL AND expires_at > NOW() RETURNING id`, id).Scan(&consumed)
	if errors.Is(err, sql.ErrNoRows) {
		return extErrors.ErrOTPNotFound
	}
	return err
}

func (r *otpRepository) VerifyAndConsume(ctx context.Context, id uuid.UUID, projectID uuid.UUID, code string, maxAttempts int) error {
	return r.verify(ctx, id, projectID, code, maxAttempts, true)
}

func (r *otpRepository) Verify(ctx context.Context, id uuid.UUID, projectID uuid.UUID, code string, maxAttempts int) error {
	return r.verify(ctx, id, projectID, code, maxAttempts, false)
}

func (r *otpRepository) VerifyAndResetPassword(ctx context.Context, id, projectID, userID uuid.UUID, code, passwordHash string, maxAttempts int) error {
	if userID == uuid.Nil || passwordHash == "" {
		return fmt.Errorf("invalid password reset input")
	}
	return r.verify(ctx, id, projectID, code, maxAttempts, true, func(tx *sql.Tx) error {
		var actor uuid.NullUUID
		var purpose, target, channel string
		if err := tx.QueryRowContext(ctx, `SELECT user_id,purpose,target,channel FROM auth_otps WHERE id=$1 AND project_id=$2`, id, projectID).Scan(&actor, &purpose, &target, &channel); err != nil {
			return err
		}
		if (actor.Valid && actor.UUID != userID) || purpose != string(model.OTPPurposeResetPassword) || channel != "email" {
			return extErrors.ErrOTPNotFound
		}
		result, err := tx.ExecContext(ctx, `UPDATE auth_users SET password_hash=$1,updated_at=NOW() WHERE id=$2 AND project_id=$3 AND lower(btrim(email))=lower(btrim($4)) AND deleted_at IS NULL AND disabled=FALSE`, passwordHash, userID, projectID, target)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return extErrors.ErrAccountNotFound
		}
		_, err = tx.ExecContext(ctx, `UPDATE auth_sessions SET revoked_at=NOW() WHERE user_id=$1 AND project_id=$2 AND revoked_at IS NULL`, userID, projectID)
		return err
	})
}

func (r *otpRepository) verify(ctx context.Context, id uuid.UUID, projectID uuid.UUID, code string, maxAttempts int, consume bool, effects ...func(*sql.Tx) error) error {
	if maxAttempts <= 0 {
		return fmt.Errorf("otpRepository.VerifyAndConsume: invalid max attempts")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("otpRepository.VerifyAndConsume begin: %w", err)
	}
	defer tx.Rollback()

	var hash string
	var attempts int
	var expiresAt time.Time
	var usedAt sql.NullTime
	err = tx.QueryRowContext(ctx,
		`SELECT code_hash, attempts, expires_at, used_at FROM auth_otps WHERE id=$1 AND project_id=$2 FOR UPDATE`,
		id, projectID,
	).Scan(&hash, &attempts, &expiresAt, &usedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return extErrors.ErrOTPNotFound
	}
	if err != nil {
		return fmt.Errorf("otpRepository.VerifyAndConsume select: %w", err)
	}
	if usedAt.Valid {
		return extErrors.ErrOTPNotFound
	}
	if !time.Now().UTC().Before(expiresAt) {
		return extErrors.ErrOTPExpired
	}
	if attempts >= maxAttempts {
		return extErrors.ErrOTPMaxAttempts
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(code)) != nil {
		if _, err = tx.ExecContext(ctx, `UPDATE auth_otps SET attempts=attempts+1 WHERE id=$1`, id); err != nil {
			return fmt.Errorf("otpRepository.VerifyAndConsume increment: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("otpRepository.VerifyAndConsume commit attempt: %w", err)
		}
		return extErrors.ErrOTPInvalid
	}
	if !consume {
		return nil
	}
	for _, effect := range effects {
		if err := effect(tx); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE auth_otps SET used_at=NOW() WHERE id=$1`, id); err != nil {
		return fmt.Errorf("otpRepository.VerifyAndConsume consume: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("otpRepository.VerifyAndConsume commit consume: %w", err)
	}
	return nil
}

func (r *otpRepository) VerifyAndLinkContact(ctx context.Context, id, projectID, userID uuid.UUID, target string, channel model.OTPChannel, code string, maxAttempts int) error {
	if maxAttempts <= 0 || userID == uuid.Nil || target == "" {
		return fmt.Errorf("otpRepository.VerifyAndLinkContact: invalid input")
	}
	var purpose model.OTPPurpose
	var update string
	switch channel {
	case model.OTPChannelEmail:
		purpose = model.OTPPurposeChangeEmail
		update = `UPDATE auth_users SET email=$1, verified=TRUE, updated_at=NOW() WHERE id=$2 AND project_id=$3 AND deleted_at IS NULL`
	case model.OTPChannelSMS:
		// The challenge target and the persisted identity must be the same
		// canonical destination. PhoneService creates and looks up challenges
		// under this key; reject callers that bypass it.
		canonical, ok := authModel.CanonicalPhone(target)
		if !ok || canonical != target {
			return authErrors.ErrInvalidPhoneFormat
		}
		purpose = model.OTPPurposeChangePhone
		update = `UPDATE auth_users SET phone=$1, phone_verified=TRUE, updated_at=NOW() WHERE id=$2 AND project_id=$3 AND deleted_at IS NULL`
	default:
		return fmt.Errorf("otpRepository.VerifyAndLinkContact: invalid channel")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("otpRepository.VerifyAndLinkContact begin: %w", err)
	}
	defer tx.Rollback()
	var hash, storedTarget, storedChannel, storedPurpose string
	var attempts int
	var expiresAt time.Time
	var usedAt sql.NullTime
	var actor uuid.NullUUID
	err = tx.QueryRowContext(ctx, `SELECT code_hash,attempts,expires_at,used_at,user_id,target,channel,purpose FROM auth_otps WHERE id=$1 AND project_id=$2 FOR UPDATE`, id, projectID).Scan(&hash, &attempts, &expiresAt, &usedAt, &actor, &storedTarget, &storedChannel, &storedPurpose)
	if errors.Is(err, sql.ErrNoRows) {
		return extErrors.ErrOTPNotFound
	}
	if err != nil {
		return fmt.Errorf("otpRepository.VerifyAndLinkContact select: %w", err)
	}
	if !actor.Valid || actor.UUID != userID || storedTarget != otpKey(target) || storedChannel != string(channel) || storedPurpose != string(purpose) || usedAt.Valid {
		return extErrors.ErrOTPNotFound
	}
	if !time.Now().UTC().Before(expiresAt) {
		return extErrors.ErrOTPExpired
	}
	if attempts >= maxAttempts {
		return extErrors.ErrOTPMaxAttempts
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(code)) != nil {
		if _, err = tx.ExecContext(ctx, `UPDATE auth_otps SET attempts=attempts+1 WHERE id=$1`, id); err != nil {
			return fmt.Errorf("otpRepository.VerifyAndLinkContact increment: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("otpRepository.VerifyAndLinkContact commit attempt: %w", err)
		}
		return extErrors.ErrOTPInvalid
	}
	result, err := tx.ExecContext(ctx, update, target, userID, projectID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return authErrors.ErrUserAlreadyExists
		}
		return fmt.Errorf("otpRepository.VerifyAndLinkContact update: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows != 1 {
		return authErrors.ErrUserNotFound
	}
	if _, err = tx.ExecContext(ctx, `UPDATE auth_otps SET used_at=NOW() WHERE id=$1`, id); err != nil {
		return fmt.Errorf("otpRepository.VerifyAndLinkContact consume: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("otpRepository.VerifyAndLinkContact commit: %w", err)
	}
	return nil
}

func (r *otpRepository) DeleteExpired(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM auth_otps WHERE expires_at < NOW()`)
	return err
}
