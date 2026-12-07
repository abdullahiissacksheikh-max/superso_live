// Package policy is the central authentication policy engine.
// Every auth operation must pass through this engine before executing.
// The engine loads all project-level policies and returns typed decisions
// with standard error codes understood by every SDK.
//
// Architecture:
//
//	Auth Request → Policy Engine → Decision (allow / deny with code)
//	                ↑
//	          SecurityPolicy + OTPPolicy + NotificationPolicy + Settings
//
// The engine never blocks legitimate requests silently — every denial
// carries a machine-readable code and human message.
package policy

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extRepo "superso.io/core/internal/modules/extauth/repository"
)

// ── Decision types ────────────────────────────────────────────────────────────

// OTPDecision is the result of EvaluateOTPSend.
type OTPDecision struct {
	Allow       bool
	Error       *extErrors.AuthError // set when Allow=false
	OTPLength   int
	OTPFormat   authModel.OTPFormat
	OTPExpiry   time.Duration
	MaxAttempts int
}

// SessionDecision is the result of EvaluateSession.
type SessionDecision struct {
	// Allow is true when a new session can be created.
	Allow bool
	// LogoutOldestFirst is true when the oldest session should be revoked
	// to make room (session_limit_behavior = logout_oldest).
	LogoutOldestFirst bool
	// MaxDevices is the limit that was applied (0 = unlimited).
	MaxDevices int
	// Error is set when Allow=false (behaviour = reject).
	Error *extErrors.AuthError
}

// NotificationDecision tells the caller which channels to notify for an event.
type NotificationDecision struct {
	SendEmail   bool
	SendSMS     bool
	SendPush    bool
	SendWebhook bool
	// TemplateEmail and TemplateSMS are the resolved template types.
	TemplateEmail authModel.TemplateType
	TemplateSMS   authModel.TemplateType
}

// ── Engine interface ──────────────────────────────────────────────────────────

// Engine is the single authority for all auth policy decisions.
// Every extauth service must call it before performing auth operations.
type Engine interface {
	// EvaluateOTPSend decides whether an OTP can be sent to the given target.
	// It checks cooldown, per-target rate limits, and per-IP rate limits.
	// Returns a decision with OTP generation parameters when allowed.
	EvaluateOTPSend(ctx context.Context, projectID uuid.UUID, target, ip, fingerprint string) (*OTPDecision, error)
	EvaluateOTPSendChannel(ctx context.Context, projectID uuid.UUID, channel, target, ip, fingerprint string) (*OTPDecision, error)

	// EvaluateSession decides whether a new session can be created for the user.
	// It enforces the project's session limit policy.
	EvaluateSession(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (*SessionDecision, error)

	// GetNotificationDecision returns which channels should be notified for an event.
	GetNotificationDecision(ctx context.Context, projectID uuid.UUID, eventType string) (*NotificationDecision, error)

	// GetOTPPolicy returns the project's OTP policy (used by services for attempts/TTL).
	GetOTPPolicy(ctx context.Context, projectID uuid.UUID) (*authModel.OTPPolicy, error)

	// GetSecurityPolicy returns the project's security policy.
	GetSecurityPolicy(ctx context.Context, projectID uuid.UUID) (*authModel.SecurityPolicy, error)
}

// ── Implementation ────────────────────────────────────────────────────────────

type engine struct {
	otpPolicyRepo   authRepo.OTPPolicyRepository
	secPolicyRepo   authRepo.SecurityPolicyRepository
	notifPolicyRepo authRepo.NotificationPolicyRepository
	sessionRepo     extRepo.SessionRepository
	otpRepo         extRepo.OTPRepository
}

// New constructs a policy Engine.
func New(
	otpPolicyRepo authRepo.OTPPolicyRepository,
	secPolicyRepo authRepo.SecurityPolicyRepository,
	notifPolicyRepo authRepo.NotificationPolicyRepository,
	sessionRepo extRepo.SessionRepository,
	otpRepo extRepo.OTPRepository,
) Engine {
	return &engine{
		otpPolicyRepo:   otpPolicyRepo,
		secPolicyRepo:   secPolicyRepo,
		notifPolicyRepo: notifPolicyRepo,
		sessionRepo:     sessionRepo,
		otpRepo:         otpRepo,
	}
}

// ── EvaluateOTPSend ───────────────────────────────────────────────────────────

func (e *engine) EvaluateOTPSend(ctx context.Context, projectID uuid.UUID, target, ip, fingerprint string) (*OTPDecision, error) {
	return e.EvaluateOTPSendChannel(ctx, projectID, "sms", target, ip, fingerprint)
}

func (e *engine) EvaluateOTPSendChannel(ctx context.Context, projectID uuid.UUID, channel, target, ip, fingerprint string) (*OTPDecision, error) {
	policy, err := e.otpPolicyRepo.GetOrCreate(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("load OTP policy: %w", err)
	}
	policy = policy.ForChannel(channel)

	// ── 1. Cooldown check ─────────────────────────────────────────────────────
	// Reject if a code was sent to this target too recently.
	if policy.MinResendIntervalSeconds > 0 {
		recent, err := e.otpRepo.FindMostRecentSent(ctx, projectID, target)
		if err != nil {
			return nil, fmt.Errorf("check OTP cooldown: %w", err)
		}
		if recent != nil {
			elapsed := time.Since(recent.CreatedAt)
			cooldown := policy.ResendCooldown()
			if elapsed < cooldown {
				remaining := int(cooldown.Seconds()) - int(elapsed.Seconds())
				if remaining < 1 {
					remaining = 1
				}
				return &OTPDecision{
					Allow: false,
					Error: extErrors.NewCooldown(
						fmt.Sprintf("%s Retry in %d seconds.", policy.CooldownMessage, remaining),
						remaining,
					),
				}, nil
			}
		}
	}

	// ── 2. Per-target hour rate limit ─────────────────────────────────────────
	if policy.MaxPerHour > 0 {
		count, err := e.otpRepo.CountRecentByTarget(ctx, projectID, target, time.Hour)
		if err != nil {
			return nil, fmt.Errorf("check OTP hourly limit: %w", err)
		}
		if count >= policy.MaxPerHour {
			return &OTPDecision{
				Allow: false,
				Error: extErrors.NewRateLimit(policy.RateLimitMessage),
			}, nil
		}
	}

	// ── 3. Per-target day rate limit ──────────────────────────────────────────
	if policy.MaxPerDay > 0 {
		count, err := e.otpRepo.CountRecentByTarget(ctx, projectID, target, 24*time.Hour)
		if err != nil {
			return nil, fmt.Errorf("check OTP daily limit: %w", err)
		}
		if count >= policy.MaxPerDay {
			return &OTPDecision{
				Allow: false,
				Error: extErrors.NewRateLimit(policy.RateLimitMessage),
			}, nil
		}
	}

	// ── 4. Per-IP hour rate limit ─────────────────────────────────────────────
	if policy.MaxPerIPPerHour > 0 && ip != "" {
		count, err := e.otpRepo.CountRecentByIP(ctx, projectID, ip, time.Hour)
		if err != nil {
			return nil, fmt.Errorf("check OTP IP limit: %w", err)
		}
		if count >= policy.MaxPerIPPerHour {
			return &OTPDecision{
				Allow: false,
				Error: extErrors.NewRateLimit(policy.RateLimitMessage),
			}, nil
		}
	}

	// ── 5. Failed-attempts check (lock detection) ─────────────────────────────
	if policy.MaxVerificationAttempts > 0 {
		failCount, err := e.otpRepo.CountFailedAttempts(ctx, projectID, target, policy.LockDuration())
		if err != nil {
			return nil, fmt.Errorf("check OTP failed attempts: %w", err)
		}
		if failCount >= policy.MaxVerificationAttempts*policy.LockDurationMinutes {
			return &OTPDecision{
				Allow: false,
				Error: &extErrors.AuthError{
					Code:       extErrors.CodeOTPLocked,
					Message:    policy.LockMessage,
					RetryAfter: policy.LockDurationMinutes * 60,
				},
			}, nil
		}
	}

	return &OTPDecision{
		Allow:       true,
		OTPLength:   policy.OTPLength,
		OTPFormat:   policy.OTPFormat,
		OTPExpiry:   policy.ExpiryDuration(),
		MaxAttempts: policy.MaxVerificationAttempts,
	}, nil
}

// ── EvaluateSession ───────────────────────────────────────────────────────────

func (e *engine) EvaluateSession(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (*SessionDecision, error) {
	secPolicy, err := e.secPolicyRepo.GetOrCreate(ctx, projectID)
	if err != nil {
		slog.Warn("policy.EvaluateSession: failed to load security policy, allowing", "project_id", projectID, "error", err)
		return &SessionDecision{Allow: true}, nil
	}

	// Unlimited = always allow.
	if secPolicy.SessionMode == authModel.SessionModeUnlimited {
		return &SessionDecision{Allow: true}, nil
	}

	// Determine the effective max devices.
	maxDevices := 0
	switch secPolicy.SessionMode {
	case authModel.SessionModeSingle:
		maxDevices = 1
	case authModel.SessionModeMax2:
		maxDevices = 2
	case authModel.SessionModeMax3:
		maxDevices = 3
	case authModel.SessionModeCustom:
		if secPolicy.SessionMaxDevices != nil && *secPolicy.SessionMaxDevices > 0 {
			maxDevices = *secPolicy.SessionMaxDevices
		}
	}

	if maxDevices <= 0 {
		return &SessionDecision{Allow: true}, nil
	}

	// Count active sessions for this user.
	activeCount, err := e.sessionRepo.CountActive(ctx, userID, projectID)
	if err != nil {
		slog.Warn("policy.EvaluateSession: failed to count sessions, allowing", "user_id", userID, "error", err)
		return &SessionDecision{Allow: true}, nil
	}

	if activeCount < maxDevices {
		return &SessionDecision{Allow: true, MaxDevices: maxDevices}, nil
	}

	// Limit reached — apply configured behaviour.
	switch secPolicy.SessionLimitBehavior {
	case authModel.SessionLimitLogoutOldest:
		// Caller must revoke the oldest session before creating a new one.
		return &SessionDecision{
			Allow:             true,
			LogoutOldestFirst: true,
			MaxDevices:        maxDevices,
		}, nil

	case authModel.SessionLimitReject:
		fallthrough
	default:
		msg := secPolicy.SessionLimitMessage
		if msg == "" {
			msg = "Maximum devices reached."
		}
		return &SessionDecision{
			Allow:      false,
			MaxDevices: maxDevices,
			Error:      extErrors.NewDeviceLimit(msg, maxDevices),
		}, nil
	}
}

// ── GetNotificationDecision ───────────────────────────────────────────────────

func (e *engine) GetNotificationDecision(ctx context.Context, projectID uuid.UUID, eventType string) (*NotificationDecision, error) {
	p, err := e.notifPolicyRepo.GetByEvent(ctx, projectID, eventType)
	if err != nil {
		// Best-effort: if policy fetch fails, send nothing.
		return &NotificationDecision{}, nil
	}
	d := &NotificationDecision{
		SendEmail:   p.SendEmail,
		SendSMS:     p.SendSMS,
		SendPush:    p.SendPush,
		SendWebhook: p.SendWebhook,
	}
	if p.SendEmail {
		d.TemplateEmail = authModel.ResolveTemplate(eventType, "email")
	}
	if p.SendSMS {
		d.TemplateSMS = authModel.ResolveTemplate(eventType, "sms")
	}
	return d, nil
}

// ── GetOTPPolicy ──────────────────────────────────────────────────────────────

func (e *engine) GetOTPPolicy(ctx context.Context, projectID uuid.UUID) (*authModel.OTPPolicy, error) {
	p, err := e.otpPolicyRepo.GetOrCreate(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// ── GetSecurityPolicy ─────────────────────────────────────────────────────────

func (e *engine) GetSecurityPolicy(ctx context.Context, projectID uuid.UUID) (*authModel.SecurityPolicy, error) {
	p, err := e.secPolicyRepo.GetOrCreate(ctx, projectID)
	if err != nil {
		return authModel.DefaultSecurityPolicy(projectID), nil
	}
	return p, nil
}
