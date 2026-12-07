package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/model"
)

// OTPPolicyRepository manages project-level OTP policy.
type OTPPolicyRepository interface {
	// GetOrCreate returns the project's OTP policy, creating it with defaults if absent.
	GetOrCreate(ctx context.Context, projectID uuid.UUID) (*model.OTPPolicy, error)
	// Update persists changes to the OTP policy.
	Update(ctx context.Context, p *model.OTPPolicy) (*model.OTPPolicy, error)
}

type otpPolicyRepository struct {
	db *database.DB
}

// NewOTPPolicyRepository constructs an OTPPolicyRepository.
func NewOTPPolicyRepository(db *database.DB) OTPPolicyRepository {
	return &otpPolicyRepository{db: db}
}

const otpPolicyColumns = `
	id, project_id,
	otp_length, otp_format, otp_expiry_minutes,
	max_verification_attempts, lock_duration_minutes, permanent_lock_threshold,
	min_resend_interval_seconds, max_per_minute, max_per_hour, max_per_day,
	max_per_ip_per_hour, max_per_email_per_hour, max_per_phone_per_hour, max_per_device_per_hour,
	rate_limit_message, cooldown_message, lock_message, email_policy,
	created_at, updated_at`

func (r *otpPolicyRepository) scan(row *sql.Row) (*model.OTPPolicy, error) {
	p := &model.OTPPolicy{}
	var format string
	var emailPolicy []byte
	err := row.Scan(
		&p.ID, &p.ProjectID,
		&p.OTPLength, &format, &p.OTPExpiryMinutes,
		&p.MaxVerificationAttempts, &p.LockDurationMinutes, &p.PermanentLockThreshold,
		&p.MinResendIntervalSeconds, &p.MaxPerMinute, &p.MaxPerHour, &p.MaxPerDay,
		&p.MaxPerIPPerHour, &p.MaxPerEmailPerHour, &p.MaxPerPhonePerHour, &p.MaxPerDevicePerHour,
		&p.RateLimitMessage, &p.CooldownMessage, &p.LockMessage, &emailPolicy,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.OTPFormat = model.OTPFormat(format)
	if len(emailPolicy) != 0 {
		p.EmailPolicy = &model.EmailOTPPolicy{}
		if err := json.Unmarshal(emailPolicy, p.EmailPolicy); err != nil {
			return nil, fmt.Errorf("decode email OTP policy: %w", err)
		}
	}
	return p, nil
}

func (r *otpPolicyRepository) GetOrCreate(ctx context.Context, projectID uuid.UUID) (*model.OTPPolicy, error) {
	def := model.DefaultOTPPolicy(projectID)
	emailJSON, err := json.Marshal(def.EmailPolicy)
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf(`
		INSERT INTO auth_otp_policy
		    (project_id, otp_length, otp_format, otp_expiry_minutes,
		     max_verification_attempts, lock_duration_minutes, permanent_lock_threshold,
		     min_resend_interval_seconds, max_per_minute, max_per_hour, max_per_day,
		     max_per_ip_per_hour, max_per_email_per_hour, max_per_phone_per_hour, max_per_device_per_hour,
		     rate_limit_message, cooldown_message, lock_message, email_policy)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19::jsonb)
		ON CONFLICT (project_id) DO NOTHING
		RETURNING %s`, otpPolicyColumns)

	row := r.db.QueryRowContext(ctx, q,
		projectID,
		def.OTPLength, string(def.OTPFormat), def.OTPExpiryMinutes,
		def.MaxVerificationAttempts, def.LockDurationMinutes, def.PermanentLockThreshold,
		def.MinResendIntervalSeconds, def.MaxPerMinute, def.MaxPerHour, def.MaxPerDay,
		def.MaxPerIPPerHour, def.MaxPerEmailPerHour, def.MaxPerPhonePerHour, def.MaxPerDevicePerHour,
		def.RateLimitMessage, def.CooldownMessage, def.LockMessage, string(emailJSON),
	)
	p, err := r.scan(row)
	if err == nil {
		return p, nil
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("otpPolicyRepo.GetOrCreate insert: %w", err)
	}
	// Row already existed — fetch it.
	return r.findByProject(ctx, projectID)
}

func (r *otpPolicyRepository) findByProject(ctx context.Context, projectID uuid.UUID) (*model.OTPPolicy, error) {
	q := fmt.Sprintf(`SELECT %s FROM auth_otp_policy WHERE project_id = $1`, otpPolicyColumns)
	row := r.db.QueryRowContext(ctx, q, projectID)
	p, err := r.scan(row)
	if err != nil {
		return nil, fmt.Errorf("otpPolicyRepo.findByProject: %w", err)
	}
	return p, nil
}

func (r *otpPolicyRepository) Update(ctx context.Context, p *model.OTPPolicy) (*model.OTPPolicy, error) {
	var emailJSON interface{}
	if p.EmailPolicy != nil {
		encoded, err := json.Marshal(p.EmailPolicy)
		if err != nil {
			return nil, err
		}
		emailJSON = string(encoded)
	}
	q := fmt.Sprintf(`
		UPDATE auth_otp_policy SET
		    otp_length=$1, otp_format=$2, otp_expiry_minutes=$3,
		    max_verification_attempts=$4, lock_duration_minutes=$5, permanent_lock_threshold=$6,
		    min_resend_interval_seconds=$7, max_per_minute=$8, max_per_hour=$9, max_per_day=$10,
		    max_per_ip_per_hour=$11, max_per_email_per_hour=$12, max_per_phone_per_hour=$13,
		    max_per_device_per_hour=$14, rate_limit_message=$15, cooldown_message=$16,
		    lock_message=$17, updated_at=$18, email_policy=$20::jsonb
		WHERE project_id=$19
		RETURNING %s`, otpPolicyColumns)

	row := r.db.QueryRowContext(ctx, q,
		p.OTPLength, string(p.OTPFormat), p.OTPExpiryMinutes,
		p.MaxVerificationAttempts, p.LockDurationMinutes, p.PermanentLockThreshold,
		p.MinResendIntervalSeconds, p.MaxPerMinute, p.MaxPerHour, p.MaxPerDay,
		p.MaxPerIPPerHour, p.MaxPerEmailPerHour, p.MaxPerPhonePerHour, p.MaxPerDevicePerHour,
		p.RateLimitMessage, p.CooldownMessage, p.LockMessage,
		time.Now().UTC(), p.ProjectID, emailJSON,
	)
	updated, err := r.scan(row)
	if err != nil {
		return nil, fmt.Errorf("otpPolicyRepo.Update: %w", err)
	}
	return updated, nil
}
