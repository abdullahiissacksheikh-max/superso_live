package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	authModel "superso.io/core/internal/modules/auth/model"
	authRepo "superso.io/core/internal/modules/auth/repository"
	authSvc "superso.io/core/internal/modules/auth/service"
	extDto "superso.io/core/internal/modules/extauth/dto"
	extErrors "superso.io/core/internal/modules/extauth/errors"
	extModel "superso.io/core/internal/modules/extauth/model"
	extRepo "superso.io/core/internal/modules/extauth/repository"
	"superso.io/core/pkg/event"
	"superso.io/core/pkg/policy"
)

// Enterprise v0.3.1: email verification and password reset are OTP-only.
// The previous link-based verification flow (VerifyEmailLink, POST
// /v1/auth/email/verify-link, AuthSettings.VerificationMethod == "link")
// has been retired — see CHANGELOG.md. It was never reachable in practice:
// VerificationMethod defaulted to "otp" and was never exposed through the
// settings API, so no project could actually select link mode. Password
// reset was already OTP-only; there is no migration concern for it.

const (
	// defaultOTPLength and defaultOTPTTL are fallbacks when the policy engine
	// is unavailable. Policy-driven values always take precedence.
	defaultOTPLength      = 6
	defaultOTPMaxAttempts = 5
)

var defaultOTPTTL = 10 * time.Minute

// otpExpiry formats an OTP's actual TTL for display in the {{expiry}}
// template variable. Previously this was a hardcoded "10 minutes" regardless
// of the project's configured OTP Policy expiry, so a project running a
// 15-minute (or 60-second) policy would send an email/SMS that lied about
// when the code actually expired. Every OTP-dispatching call site already has
// its real ttl from evaluateOTPSend, so this takes it directly.
func otpExpiry(ttl time.Duration) string {
	switch {
	case ttl <= 0:
		return "a few minutes"
	case ttl%time.Hour == 0 && ttl >= time.Hour:
		hours := int(ttl / time.Hour)
		if hours == 1 {
			return "1 hour"
		}
		return fmt.Sprintf("%d hours", hours)
	case ttl >= time.Minute:
		minutes := int(ttl / time.Minute)
		if minutes == 1 {
			return "1 minute"
		}
		return fmt.Sprintf("%d minutes", minutes)
	default:
		seconds := int(ttl / time.Second)
		if seconds == 1 {
			return "1 second"
		}
		return fmt.Sprintf("%d seconds", seconds)
	}
}

// loginTimestamp returns a formatted UTC timestamp for login-alert templates.
func loginTimestamp() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05 UTC")
}

// EmailService handles all email-based authentication flows.
type EmailService interface {
	Register(ctx context.Context, projectID uuid.UUID, req *extDto.EmailRegisterRequest, ip, ua string) (*extDto.AuthResult, *event.Result, error)
	Login(ctx context.Context, projectID uuid.UUID, req *extDto.EmailLoginRequest, ip, ua string) (*extDto.AuthResult, *event.Result, error)
	// SendVerification re-sends a verification OTP. ip is used for OTP rate limiting.
	SendVerification(ctx context.Context, projectID uuid.UUID, email, ip string) error
	VerifyEmail(ctx context.Context, projectID uuid.UUID, email, code string) error
	// SendOTP sends a general-purpose OTP. ip and fingerprint are used for policy rate limiting.
	SendOTP(ctx context.Context, projectID uuid.UUID, email, purpose, ip, fingerprint string) error
	VerifyOTP(ctx context.Context, projectID uuid.UUID, email, code, purpose string) error
	// ForgotPassword initiates password reset. ip is used for OTP rate limiting.
	ForgotPassword(ctx context.Context, projectID uuid.UUID, req *extDto.ForgotPasswordRequest, ip string) (*event.Result, error)
	ResetPassword(ctx context.Context, projectID uuid.UUID, req *extDto.ResetPasswordRequest) error
	// SendEmailChange initiates an email change flow. ip is used for OTP rate limiting.
	SendEmailChange(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ChangeEmailRequest, ip string) error
	ConfirmEmailChange(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ConfirmEmailChangeRequest) error
}

type emailService struct {
	userRepo     authRepo.UserRepository
	settingsRepo authRepo.SettingsRepository
	otpRepo      extRepo.OTPRepository
	sessionSvc   SessionService
	eventEngine  event.Engine
	tracking     TrackingService
	policyEngine policy.Engine
	webhookSvc   authSvc.WebhookService
}

// NewEmailService constructs an EmailService.
func NewEmailService(
	userRepo authRepo.UserRepository,
	settingsRepo authRepo.SettingsRepository,
	otpRepo extRepo.OTPRepository,
	sessionSvc SessionService,
	eventEngine event.Engine,
	tracking TrackingService,
	policyEngine policy.Engine,
	webhookSvc authSvc.WebhookService,
) EmailService {
	return &emailService{
		userRepo:     userRepo,
		settingsRepo: settingsRepo,
		otpRepo:      otpRepo,
		sessionSvc:   sessionSvc,
		eventEngine:  eventEngine,
		tracking:     tracking,
		policyEngine: policyEngine,
		webhookSvc:   webhookSvc,
	}
}

// ── OTP policy helpers (package-level — shared by emailService and phoneService) ──

// evaluateOTPSend checks OTP send policy and returns the generation parameters.
// On policy engine failure it returns safe defaults so auth is not blocked.
func evaluateOTPSend(ctx context.Context, eng policy.Engine, projectID uuid.UUID, target, ip, fingerprint string) (format authModel.OTPFormat, length int, ttl time.Duration, maxAttempts int, err error) {
	if eng != nil {
		decision, pErr := eng.EvaluateOTPSend(ctx, projectID, target, ip, fingerprint)
		if pErr != nil {
			slog.Warn("policy: EvaluateOTPSend error, using defaults", "project_id", projectID, "error", pErr)
		} else if !decision.Allow {
			return authModel.OTPFormatNumeric, 0, 0, 0, decision.Error
		} else {
			return decision.OTPFormat, decision.OTPLength, decision.OTPExpiry, decision.MaxAttempts, nil
		}
	}
	return authModel.OTPFormatNumeric, defaultOTPLength, defaultOTPTTL, defaultOTPMaxAttempts, nil
}

// otpMaxAttempts loads the max verification attempts from policy for the given project.
// Falls back to defaultOTPMaxAttempts on any error.
func otpMaxAttempts(ctx context.Context, eng policy.Engine, projectID uuid.UUID) int {
	if eng != nil {
		p, err := eng.GetOTPPolicy(ctx, projectID)
		if err == nil {
			return p.MaxVerificationAttempts
		}
	}
	return defaultOTPMaxAttempts
}

// ── Register ──────────────────────────────────────────────────────────────────

func (s *emailService) Register(ctx context.Context, projectID uuid.UUID, req *extDto.EmailRegisterRequest, ip, ua string) (*extDto.AuthResult, *event.Result, error) {
	// Check for existing account (ErrUserNotFound means free to register).
	if _, err := s.userRepo.FindByEmail(ctx, req.Email, projectID); err == nil {
		return nil, nil, extErrors.ErrEmailAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("emailService.Register hash: %w", err)
	}

	email := req.Email
	u := &authModel.AuthUser{
		PublicID:     authModel.GeneratePublicID(),
		ProjectID:    projectID,
		Email:        &email,
		PasswordHash: string(hash),
		Provider:     "email",
		FullName:     req.Name,
	}

	saved, err := s.userRepo.Create(ctx, u)
	if err != nil {
		return nil, nil, fmt.Errorf("emailService.Register create: %w", err)
	}

	accessToken, refreshToken, expiresIn, err := s.sessionSvc.Create(ctx, saved, ip, ua)
	if err != nil {
		return nil, nil, fmt.Errorf("emailService.Register session: %w", err)
	}

	// Base template data available to all notifications in this registration.
	baseData := event.TemplateData{
		Name:      saved.FullName,
		Email:     email,
		ProjectID: projectID.String(),
	}

	// ── Welcome notification ───────────────────────────────────────────────────
	// Decision comes from the project's Notification Policy — no SDK opt-in.
	var meta event.Result
	if welcomeDecision, _ := s.policyEngine.GetNotificationDecision(ctx, projectID, authModel.NotifEventRegister); welcomeDecision != nil && (welcomeDecision.SendEmail || welcomeDecision.SendSMS) {
		wOpts := event.SendOptions{
			SendWelcomeEmail: welcomeDecision.SendEmail,
			SendWelcomeSMS:   welcomeDecision.SendSMS,
		}
		wResult := s.eventEngine.DispatchWelcome(ctx, projectID, wOpts, baseData)
		meta.WelcomeEmailSent = wResult.WelcomeEmailSent
		meta.WelcomeSmsSent = wResult.WelcomeSmsSent
	}

	// ── Verification notification ──────────────────────────────────────────────
	// Always dispatch — verification is a functional auth requirement, not a
	// developer opt-in. Always OTP (Enterprise v0.3.1).
	meta.VerificationEmailSent = s.dispatchVerificationEmail(ctx, projectID, saved.ID, email, saved.FullName, ip)

	// Record registration event + fire webhook.
	bgCtx := context.Background()
	go s.tracking.RecordActivity(bgCtx, saved.ID, projectID,
		authModel.EventRegister, ip, ua, map[string]string{"email": email})
	if s.webhookSvc != nil {
		s.webhookSvc.Dispatch(bgCtx, projectID, authModel.NotifEventRegister, map[string]interface{}{
			"user_id": saved.ID.String(), "email": email, "name": saved.FullName, "ip": ip,
		})
	}

	return &extDto.AuthResult{
		User:         saved,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, &meta, nil
}

// dispatchVerificationEmail sends the initial verification OTP on registration.
// Registration must never fail because a best-effort notification failed, so
// this adapts dispatchOTPVerification's error into the bool Register's meta
// expects. dispatchOTPVerification is the single implementation of "generate
// and send a verification OTP" — also used directly by SendVerification,
// which does propagate the error (a re-send request the developer explicitly
// triggered should surface a real failure, not silently no-op).
func (s *emailService) dispatchVerificationEmail(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, email, name, ip string) bool {
	return s.dispatchOTPVerification(ctx, projectID, userID, email, name, ip) == nil
}

// ── Login ─────────────────────────────────────────────────────────────────────

func (s *emailService) Login(ctx context.Context, projectID uuid.UUID, req *extDto.EmailLoginRequest, ip, uaStr string) (*extDto.AuthResult, *event.Result, error) {
	user, err := s.userRepo.FindByEmailForAuth(ctx, req.Email, projectID)
	if err != nil {
		return nil, nil, extErrors.ErrInvalidCredentials
	}
	if user.Disabled {
		return nil, nil, extErrors.ErrAccountDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, nil, extErrors.ErrInvalidCredentials
	}

	_ = s.userRepo.UpdateLastLogin(ctx, user.ID, ip)

	// ── Synchronous device inspection ────────────────────────────────────────
	// Performed before session creation so alert data is populated correctly.
	hints := DeviceHints{
		IP:         ip,
		AppVersion: req.Options.AppVersion,
		SDKVersion: req.Options.SDKVersion,
		Platform:   req.Options.Platform,
		AcceptLang: req.Options.AcceptLang,
	}
	deviceInfo := s.tracking.InspectDevice(ctx, user.ID, projectID, uaStr, hints)

	accessToken, refreshToken, expiresIn, err := s.sessionSvc.Create(ctx, user, ip, uaStr)
	if err != nil {
		return nil, nil, fmt.Errorf("emailService.Login session: %w", err)
	}

	email := ""
	if user.Email != nil {
		email = *user.Email
	}
	phone := ""
	if user.Phone != nil {
		phone = *user.Phone
	}

	// ── Login alert dispatch ──────────────────────────────────────────────────
	// Rules (policy-driven — no SDK opt-in):
	//   1. Trusted device → skip alert entirely.
	//   2. New device     → use NotifEventNewDevice policy.
	//   3. Known device   → use NotifEventLogin policy.
	trustedStr := "No"
	if deviceInfo.IsTrusted {
		trustedStr = "Yes"
	}
	isNewStr := "No"
	if deviceInfo.IsNewDevice {
		isNewStr = "Yes"
	}
	// First 8 chars of access token as a display-safe session ID.
	sessionRef := accessToken
	if len(sessionRef) > 8 {
		sessionRef = sessionRef[:8]
	}

	ts := loginTimestamp()
	data := event.TemplateData{
		Name:           user.FullName,
		Email:          email,
		Phone:          phone,
		LoginTime:      ts,
		Time:           ts,
		LoginIP:        ip,
		IP:             ip,
		Device:         deviceInfo.DeviceName,
		Browser:        deviceInfo.Browser,
		BrowserVersion: deviceInfo.BrowserVersion,
		OS:             deviceInfo.OS,
		OSVersion:      deviceInfo.OSVersion,
		Platform:       deviceInfo.Platform,
		Trusted:        trustedStr,
		IsNewDevice:    isNewStr,
		SessionID:      sessionRef,
		ProjectID:      projectID.String(),
	}

	var alertResult event.Result

	if !deviceInfo.IsTrusted {
		// Determine the notification event — new device has its own policy row.
		notifEvent := authModel.NotifEventLogin
		if deviceInfo.IsNewDevice {
			notifEvent = authModel.NotifEventNewDevice
		}
		if decision, _ := s.policyEngine.GetNotificationDecision(ctx, projectID, notifEvent); decision != nil && (decision.SendEmail || decision.SendSMS) {
			opts := event.SendOptions{
				SendLoginAlertEmail: decision.SendEmail && email != "",
				SendLoginAlertSMS:   decision.SendSMS && phone != "",
			}
			alertResult = s.eventEngine.DispatchLoginAlert(ctx, projectID, opts, data)
		}
	}

	meta := &event.Result{
		LoginAlertEmailSent: alertResult.LoginAlertEmailSent,
		LoginAlertSmsSent:   alertResult.LoginAlertSmsSent,
	}

	// ── Background tasks ─────────────────────────────────────────────────────
	bgCtx := context.Background()

	// Full device record with geo enrichment (async — includes ip-api.com call).
	go s.tracking.RecordDevice(bgCtx, user.ID, projectID, uaStr, hints)

	// Login activity log.
	go s.tracking.RecordActivity(bgCtx, user.ID, projectID,
		authModel.EventLogin, ip, uaStr, map[string]string{"email": email})

	// New-device activity log.
	if deviceInfo.IsNewDevice {
		go s.tracking.RecordActivity(bgCtx, user.ID, projectID,
			authModel.EventNewDevice, ip, uaStr,
			map[string]string{"browser": deviceInfo.Browser, "os": deviceInfo.OS, "platform": deviceInfo.Platform})
	}

	// Webhook dispatch — fire login or new_device event.
	if s.webhookSvc != nil {
		webhookEvent := authModel.NotifEventLogin
		if deviceInfo.IsNewDevice {
			webhookEvent = authModel.NotifEventNewDevice
		}
		webhookData := map[string]interface{}{
			"user_id": user.ID.String(), "email": email, "ip": ip,
			"is_new_device": deviceInfo.IsNewDevice, "is_trusted": deviceInfo.IsTrusted,
		}
		s.webhookSvc.Dispatch(bgCtx, projectID, webhookEvent, webhookData)
	}

	return &extDto.AuthResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, meta, nil
}

// ── Verification ──────────────────────────────────────────────────────────────

// SendVerification re-sends a verification OTP for an existing account.
func (s *emailService) SendVerification(ctx context.Context, projectID uuid.UUID, email, ip string) error {
	user, err := s.userRepo.FindByEmail(ctx, email, projectID)
	if err != nil {
		return extErrors.ErrAccountNotFound
	}
	return s.dispatchOTPVerification(ctx, projectID, user.ID, email, user.FullName, ip)
}

// dispatchOTPVerification generates and sends the verification OTP. Shared by
// Register (via dispatchVerificationEmail) and SendVerification.
func (s *emailService) dispatchOTPVerification(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, email, name, ip string) error {
	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, email, ip, "")
	if policyErr != nil {
		return policyErr
	}
	_, code, err := s.otpRepo.Create(ctx, projectID, &userID, email, extModel.OTPChannelEmail, extModel.OTPPurposeVerifyEmail, format, length, ttl, ip, "")
	if err != nil {
		return fmt.Errorf("emailService.SendVerification create OTP: %w", err)
	}
	data := event.TemplateData{
		Name:      name,
		Email:     email,
		Code:      code,
		Expiry:    otpExpiry(ttl),
		ProjectID: projectID.String(),
	}
	return s.eventEngine.DispatchOTP(ctx, projectID, "email", authModel.TemplateOTPEmail, data)
}

// VerifyEmail validates an OTP code sent to the given email address.
func (s *emailService) VerifyEmail(ctx context.Context, projectID uuid.UUID, email, code string) error {
	otp, err := s.otpRepo.FindLatest(ctx, projectID, email, extModel.OTPPurposeVerifyEmail)
	if err != nil {
		return extErrors.ErrOTPNotFound
	}
	return s.consumeOTP(ctx, otp, code, func() error {
		if otp.UserID == nil {
			return extErrors.ErrUserNotFound
		}
		if err := s.userRepo.SetVerified(ctx, *otp.UserID, projectID); err != nil {
			return err
		}
		bgCtx := context.Background()
		go s.tracking.RecordActivity(bgCtx, *otp.UserID, projectID,
			authModel.EventEmailVerified, "", "", map[string]string{"email": email})
		if s.webhookSvc != nil {
			s.webhookSvc.Dispatch(bgCtx, projectID, authModel.NotifEventEmailVerified, map[string]interface{}{
				"user_id": otp.UserID.String(), "email": email,
			})
		}
		return nil
	})
}

// ── OTP flows ─────────────────────────────────────────────────────────────────

func (s *emailService) SendOTP(ctx context.Context, projectID uuid.UUID, email, purpose, ip, fingerprint string) error {
	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, email, ip, fingerprint)
	if policyErr != nil {
		return policyErr
	}

	_, code, err := s.otpRepo.Create(ctx, projectID, nil, email, extModel.OTPChannelEmail, extModel.OTPPurpose(purpose), format, length, ttl, ip, fingerprint)
	if err != nil {
		return fmt.Errorf("emailService.SendOTP create: %w", err)
	}

	data := event.TemplateData{
		Email:     email,
		Code:      code,
		Expiry:    otpExpiry(ttl),
		ProjectID: projectID.String(),
	}
	if err := s.eventEngine.DispatchOTP(ctx, projectID, "email", authModel.TemplateOTPEmail, data); err != nil {
		return err
	}
	return nil
}

func (s *emailService) VerifyOTP(ctx context.Context, projectID uuid.UUID, email, code, purpose string) error {
	otp, err := s.otpRepo.FindLatest(ctx, projectID, email, extModel.OTPPurpose(purpose))
	if err != nil {
		return extErrors.ErrOTPNotFound
	}
	return s.consumeOTP(ctx, otp, code, func() error {
		if otp.UserID != nil {
			bgCtx := context.Background()
			go s.tracking.RecordActivity(bgCtx, *otp.UserID, projectID,
				authModel.EventOTPVerified, "", "", map[string]string{"email": email, "purpose": purpose})
		}
		return nil
	})
}

// ── Password reset ────────────────────────────────────────────────────────────

func (s *emailService) ForgotPassword(ctx context.Context, projectID uuid.UUID, req *extDto.ForgotPasswordRequest, ip string) (*event.Result, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email, projectID)
	if err != nil {
		// Prevent user enumeration: return empty result as if sent.
		return &event.Result{}, nil
	}

	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, req.Email, ip, "")
	if policyErr != nil {
		return nil, policyErr
	}

	_, code, err := s.otpRepo.Create(ctx, projectID, &user.ID, req.Email, extModel.OTPChannelEmail, extModel.OTPPurposeResetPassword, format, length, ttl, ip, "")
	if err != nil {
		return nil, fmt.Errorf("emailService.ForgotPassword create OTP: %w", err)
	}

	data := event.TemplateData{
		Name:      user.FullName,
		Email:     req.Email,
		Code:      code,
		Expiry:    otpExpiry(ttl),
		ProjectID: projectID.String(),
	}

	// Email delivery is always true — the caller needs the reset code.
	// SMS is governed by the project's Notification Policy.
	opts := event.SendOptions{
		SendPasswordResetEmail: true,
	}
	if smsDecision, _ := s.policyEngine.GetNotificationDecision(ctx, projectID, authModel.NotifEventPasswordReset); smsDecision != nil {
		opts.SendPasswordResetSMS = smsDecision.SendSMS
	}

	result := s.eventEngine.DispatchPasswordReset(ctx, projectID, opts, data)
	return &result, nil
}

func (s *emailService) ResetPassword(ctx context.Context, projectID uuid.UUID, req *extDto.ResetPasswordRequest) error {
	otp, err := s.otpRepo.FindLatest(ctx, projectID, req.Email, extModel.OTPPurposeResetPassword)
	if err != nil {
		return extErrors.ErrOTPNotFound
	}

	return s.consumeOTP(ctx, otp, req.Code, func() error {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user, err := s.userRepo.FindByEmail(ctx, req.Email, projectID)
		if err != nil {
			return extErrors.ErrAccountNotFound
		}
		_ = s.sessionSvc.RevokeAll(ctx, user.ID, projectID)
		if err := s.userRepo.SetPassword(ctx, user.ID, projectID, string(hash)); err != nil {
			return err
		}
		bgCtx := context.Background()
		go s.tracking.RecordActivity(bgCtx, user.ID, projectID,
			authModel.EventPasswordReset, "", "", map[string]string{"email": req.Email})
		if s.webhookSvc != nil {
			s.webhookSvc.Dispatch(bgCtx, projectID, authModel.NotifEventPasswordReset, map[string]interface{}{
				"user_id": user.ID.String(), "email": req.Email,
			})
		}
		return nil
	})
}

// ── Email change ──────────────────────────────────────────────────────────────

func (s *emailService) SendEmailChange(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ChangeEmailRequest, ip string) error {
	user, err := s.userRepo.FindByID(ctx, userID, projectID)
	if err != nil {
		return extErrors.ErrAccountNotFound
	}

	var currentEmail string
	if user.Email != nil {
		currentEmail = *user.Email
	}
	userWithPwd, err := s.userRepo.FindByEmailForAuth(ctx, currentEmail, projectID)
	if err != nil {
		return extErrors.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(userWithPwd.PasswordHash), []byte(req.Password)); err != nil {
		return extErrors.ErrInvalidCredentials
	}

	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, req.NewEmail, ip, "")
	if policyErr != nil {
		return policyErr
	}

	_, code, err := s.otpRepo.Create(ctx, projectID, &userID, req.NewEmail, extModel.OTPChannelEmail, extModel.OTPPurposeChangeEmail, format, length, ttl, ip, "")
	if err != nil {
		return fmt.Errorf("emailService.SendEmailChange create OTP: %w", err)
	}

	data := event.TemplateData{
		Name:         user.FullName,
		Email:        req.NewEmail,
		CurrentEmail: currentEmail,
		NewEmail:     req.NewEmail,
		Code:         code,
		Expiry:       otpExpiry(ttl),
		ProjectID:    projectID.String(),
	}
	return s.eventEngine.DispatchOTP(ctx, projectID, "email", authModel.TemplateEmailChange, data)
}

func (s *emailService) ConfirmEmailChange(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ConfirmEmailChangeRequest) error {
	otp, err := s.otpRepo.FindLatest(ctx, projectID, req.NewEmail, extModel.OTPPurposeChangeEmail)
	if err != nil {
		return extErrors.ErrOTPNotFound
	}

	return s.consumeOTP(ctx, otp, req.Code, func() error {
		if err := s.userRepo.UpdateEmail(ctx, userID, projectID, req.NewEmail); err != nil {
			return err
		}
		bgCtx := context.Background()
		go s.tracking.RecordActivity(bgCtx, userID, projectID,
			authModel.EventEmailChanged, "", "", map[string]string{"new_email": req.NewEmail})
		return nil
	})
}

// ── OTP helper ────────────────────────────────────────────────────────────────

// consumeOTP validates a bcrypt-hashed OTP code, enforces attempt limits and
// expiry, marks it used on success, then calls onSuccess (if non-nil).
func (s *emailService) consumeOTP(ctx context.Context, otp *extModel.AuthOTP, code string, onSuccess func() error) error {
	if otp.IsExpired() {
		return extErrors.ErrOTPExpired
	}
	maxAttempts := otpMaxAttempts(ctx, s.policyEngine, otp.ProjectID)
	if otp.Attempts >= maxAttempts {
		return extErrors.ErrOTPMaxAttempts
	}

	if err := bcrypt.CompareHashAndPassword([]byte(otp.CodeHash), []byte(code)); err != nil {
		_ = s.otpRepo.IncrementAttempts(ctx, otp.ID)
		return extErrors.ErrOTPInvalid
	}

	if err := s.otpRepo.MarkUsed(ctx, otp.ID); err != nil {
		return fmt.Errorf("consumeOTP mark used: %w", err)
	}

	if onSuccess != nil {
		return onSuccess()
	}
	return nil
}
