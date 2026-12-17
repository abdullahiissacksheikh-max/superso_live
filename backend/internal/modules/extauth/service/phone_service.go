package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	authErrors "superso.io/core/internal/modules/auth/errors"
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

// PhoneService handles all phone/SMS-based authentication flows.
type PhoneService interface {
	// SendOTP dispatches an OTP SMS to the given phone number for the stated purpose.
	// ip and fingerprint are used for policy rate limiting.
	SendOTP(ctx context.Context, projectID uuid.UUID, phone, purpose, ip, fingerprint string) error
	// VerifyOTP validates the OTP code for the given phone and purpose.
	VerifyOTP(ctx context.Context, projectID uuid.UUID, phone, code, purpose string) error
	// Login authenticates a user via phone + OTP (passwordless).
	// Step 1: SendOTP with purpose="phone_login" → Step 2: Login with the received code.
	Login(ctx context.Context, projectID uuid.UUID, req *extDto.PhoneLoginRequest, ip, ua string) (*extDto.AuthResult, *event.Result, error)
	// ChangePhone initiates a phone number change by sending OTP to the new number.
	// ip is used for OTP rate limiting.
	ChangePhone(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ChangePhoneRequest, ip string) error
	// ConfirmPhoneChange completes the phone change with the OTP code.
	ConfirmPhoneChange(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ConfirmPhoneChangeRequest) error
}

type phoneService struct {
	throttle     extRepo.LoginThrottle
	userRepo     authRepo.UserRepository
	otpRepo      extRepo.OTPRepository
	sessionSvc   SessionService
	eventEngine  event.Engine
	tracking     TrackingService
	policyEngine policy.Engine
	webhookSvc   authSvc.WebhookService
	providerRepo authRepo.ProviderRepository
	identity     authSvc.IdentityService
}

func providerConfigFlag(config authModel.ProviderConfigMap, key string) bool {
	value, exists := config[key]
	if !exists {
		return true // compatibility with provider rows created before this flag
	}
	flag, ok := value.(bool)
	return ok && flag
}

// New contacts require an unambiguous international number. Exact legacy
// national numbers remain usable for existing accounts, but cannot create a
// new account or paid OTP destination. No country is guessed from locale/IP.
func phoneInput(raw string) (string, bool, error) {
	if canonical, ok := authModel.CanonicalPhone(raw); ok {
		return canonical, true, nil
	}
	if raw == "" || len(raw) > 64 || strings.HasPrefix(raw, "+") || strings.TrimSpace(raw) != raw {
		return "", false, authErrors.ErrInvalidPhoneFormat
	}
	return raw, false, nil
}

// NewPhoneService constructs a PhoneService.
func NewPhoneService(
	userRepo authRepo.UserRepository,
	otpRepo extRepo.OTPRepository,
	sessionSvc SessionService,
	eventEngine event.Engine,
	tracking TrackingService,
	policyEngine policy.Engine,
	webhookSvc authSvc.WebhookService,
	providerRepo authRepo.ProviderRepository,
	identities ...authSvc.IdentityService,
) PhoneService {
	var identity authSvc.IdentityService
	if len(identities) != 0 {
		identity = identities[0]
	}
	return &phoneService{
		userRepo:     userRepo,
		otpRepo:      otpRepo,
		sessionSvc:   sessionSvc,
		eventEngine:  eventEngine,
		tracking:     tracking,
		policyEngine: policyEngine,
		webhookSvc:   webhookSvc,
		providerRepo: providerRepo,
		identity:     identity,
	}
}

func (s *phoneService) SendOTP(ctx context.Context, projectID uuid.UUID, phone, purpose, ip, fingerprint string) error {
	if purpose != string(extModel.OTPPurposePhoneLogin) && purpose != string(extModel.OTPPurposeVerifyPhone) {
		return extErrors.ErrInvalidOTPPurpose
	}
	resolved, international, err := phoneInput(phone)
	if err != nil {
		return err
	}
	if !international {
		if _, err := s.userRepo.FindByPhone(ctx, resolved, projectID); err != nil {
			if errors.Is(err, authErrors.ErrUserNotFound) {
				return authErrors.ErrInvalidPhoneFormat
			}
			return err
		}
	}
	phone = resolved
	closed, deliver, err := s.mayMessagePhone(ctx, projectID, phone, purpose)
	if err != nil {
		return err
	}
	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, "sms", phone, ip, fingerprint)
	if policyErr != nil {
		return policyErr
	}

	_, code, err := s.otpRepo.Create(ctx, projectID, nil, phone, extModel.OTPChannelSMS, extModel.OTPPurpose(purpose), format, length, ttl, ip, fingerprint)
	if err != nil {
		return fmt.Errorf("phoneService.SendOTP create: %w", err)
	}

	data := event.TemplateData{
		Phone:     phone,
		Code:      code,
		Expiry:    otpExpiry(ttl),
		ProjectID: projectID.String(),
	}
	if !closed {
		return s.eventEngine.DispatchOTP(ctx, projectID, "sms", authModel.TemplateOTPSMS, data)
	}
	// Registration closed: unknown and known numbers must behave alike. Both
	// passed the same policy, cooldown and challenge accounting above; delivery
	// is detached so neither its latency nor its errors reveal an account.
	if deliver {
		// A fresh context: the request context is pooled and reused by Fiber.
		// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
		go func() {
			send, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			defer func() {
				if r := recover(); r != nil {
					slog.Error("phone OTP delivery panicked", "project", projectID)
				}
			}()
			if err := s.eventEngine.DispatchOTP(send, projectID, "sms", authModel.TemplateOTPSMS, data); err != nil {
				slog.Error("phone OTP delivery failed", "project", projectID, "error", err)
			}
		}()
	}
	return nil
}

// mayMessagePhone reports whether the project has closed phone registration
// and, if so, whether this number belongs to a usable account. It stops paid SMS
// to unknown numbers (and sign-in SMS to disabled accounts). A missing provider
// row keeps legacy behaviour.
func (s *phoneService) mayMessagePhone(ctx context.Context, projectID uuid.UUID, phone, purpose string) (closed, deliver bool, err error) {
	if s.providerRepo == nil {
		return false, true, nil
	}
	cfg, err := s.providerRepo.FindByProvider(ctx, projectID, authModel.ProviderPhone)
	if errors.Is(err, authErrors.ErrProviderNotFound) {
		return false, true, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("load phone registration policy: %w", err)
	}
	if providerConfigFlag(cfg.Config, "allow_registration") {
		return false, true, nil
	}
	user, err := s.userRepo.FindByPhone(ctx, phone, projectID)
	if errors.Is(err, authErrors.ErrUserNotFound) {
		return true, false, nil
	}
	if err != nil {
		return false, false, err
	}
	// Login rejects disabled and unverified accounts, so do not pay to message them.
	blocked := purpose == string(extModel.OTPPurposePhoneLogin) && (user.Disabled || !user.PhoneVerified)
	return true, !blocked, nil
}

func (s *phoneService) VerifyOTP(ctx context.Context, projectID uuid.UUID, phone, code, purpose string) error {
	if purpose != string(extModel.OTPPurposePhoneLogin) && purpose != string(extModel.OTPPurposeVerifyPhone) {
		return extErrors.ErrInvalidOTPPurpose
	}
	resolved, _, err := phoneInput(phone)
	if err != nil {
		return err
	}
	phone = resolved
	otp, err := s.otpRepo.FindLatest(ctx, projectID, phone, extModel.OTPPurpose(purpose))
	if err != nil {
		return extErrors.ErrOTPNotFound
	}
	return s.consumePhoneOTP(ctx, otp, code, func() error {
		if otp.UserID != nil {
			bgCtx := context.Background()
			go s.tracking.RecordActivity(bgCtx, *otp.UserID, projectID,
				authModel.EventOTPVerified, "", "", map[string]string{"phone": phone, "purpose": purpose})
			// Fire phone_verified webhook only on verify_phone purpose.
			if purpose == string(extModel.OTPPurposeVerifyPhone) && s.webhookSvc != nil {
				s.webhookSvc.Dispatch(bgCtx, projectID, authModel.NotifEventPhoneVerified, map[string]interface{}{
					"user_id": otp.UserID.String(), "phone": phone,
				})
			}
		}
		return nil
	})
}

func (s *phoneService) Login(ctx context.Context, projectID uuid.UUID, req *extDto.PhoneLoginRequest, ip, ua string) (*extDto.AuthResult, *event.Result, error) {
	resolved, international, err := phoneInput(req.Phone)
	if err != nil {
		return nil, nil, err
	}
	req.Phone = resolved
	otp, err := s.otpRepo.FindLatest(ctx, projectID, req.Phone, extModel.OTPPurposePhoneLogin)
	if err != nil {
		return nil, nil, extErrors.ErrOTPNotFound
	}
	// Nothing about the account or the registration policy is looked at until
	// the code is correct on a live, uncapped challenge.
	maxAttempts, err := otpMaxAttempts(ctx, s.policyEngine, projectID, "sms")
	if err != nil {
		return nil, nil, err
	}
	if err := s.otpRepo.Verify(ctx, otp.ID, projectID, req.Code, maxAttempts); err != nil {
		return nil, nil, err
	}
	existingUser, lookupErr := s.userRepo.FindByPhone(ctx, req.Phone, projectID)
	if lookupErr != nil && !errors.Is(lookupErr, authErrors.ErrUserNotFound) {
		return nil, nil, fmt.Errorf("phoneService.Login lookup: %w", lookupErr)
	}
	if existingUser != nil {
		if len(req.Metadata) != 0 {
			return nil, nil, authSvc.ErrInvalidMetadata
		}
		if existingUser.Disabled {
			return nil, nil, extErrors.ErrAccountDisabled
		}
		if !existingUser.PhoneVerified {
			return nil, nil, extErrors.ErrPhoneNotVerified
		}
	}
	if existingUser == nil && !international {
		return nil, nil, authErrors.ErrInvalidPhoneFormat
	}
	var metadata map[string]interface{}
	if existingUser == nil {
		metadata, err = validateIdentityCreate(ctx, s.identity, projectID, req.Metadata)
		if err != nil {
			return nil, nil, err
		}
	}
	if s.providerRepo != nil {
		if errors.Is(lookupErr, authErrors.ErrUserNotFound) {
			cfg, cfgErr := s.providerRepo.FindByProvider(ctx, projectID, authModel.ProviderPhone)
			if cfgErr != nil && !errors.Is(cfgErr, authErrors.ErrProviderNotFound) {
				return nil, nil, fmt.Errorf("load phone registration policy: %w", cfgErr)
			}
			if cfgErr == nil && !providerConfigFlag(cfg.Config, "allow_registration") {
				return nil, nil, extErrors.ErrRegistrationDisabled
			}
		}
	}

	// A full device limit must not cost the user their code.
	if existingUser != nil && s.policyEngine != nil {
		if decision, err := s.policyEngine.EvaluateSession(ctx, projectID, existingUser.ID); err == nil && decision != nil && !decision.Allow {
			return nil, nil, decision.Error
		}
	}

	var user *authModel.AuthUser

	err = s.consumePhoneOTP(ctx, otp, req.Code, func() error {
		// The lookup above distinguished not-found from a database failure
		// before consuming the challenge. A real account cannot fall through
		// into auto-registration on a transient lookup error.
		if existingUser != nil {
			user = existingUser
			return nil
		}
		// First-time phone login: auto-create account.
		phone := req.Phone
		created, err := s.userRepo.Create(ctx, &authModel.AuthUser{
			PublicID:      authModel.GeneratePublicID(),
			ProjectID:     projectID,
			Phone:         &phone,
			Provider:      "phone",
			FullName:      "",
			PhoneVerified: true,
			Metadata:      metadata,
		})
		if err != nil {
			return fmt.Errorf("phoneService.Login create user: %w", err)
		}
		user = created
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	if user.Disabled {
		return nil, nil, extErrors.ErrAccountDisabled
	}

	_ = s.userRepo.UpdateLastLogin(ctx, user.ID, ip)

	// ── Synchronous device inspection ────────────────────────────────────────
	hints := DeviceHints{
		IP:         ip,
		AppVersion: req.Options.AppVersion,
		SDKVersion: req.Options.SDKVersion,
		Platform:   req.Options.Platform,
		AcceptLang: req.Options.AcceptLang,
	}
	deviceInfo := s.tracking.InspectDevice(ctx, user.ID, projectID, ua, hints)

	accessToken, refreshToken, expiresIn, err := s.sessionSvc.Create(ctx, user, ip, ua)
	if err != nil {
		return nil, nil, fmt.Errorf("phoneService.Login session: %w", err)
	}

	name := user.FullName

	trustedStr := "No"
	if deviceInfo.IsTrusted {
		trustedStr = "Yes"
	}
	isNewStr := "No"
	if deviceInfo.IsNewDevice {
		isNewStr = "Yes"
	}
	sessionRef := accessToken
	if len(sessionRef) > 8 {
		sessionRef = sessionRef[:8]
	}
	ts := loginTimestamp()
	data := event.TemplateData{
		Name:           name,
		Phone:          req.Phone,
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

	// ── Login alert dispatch (policy-driven — no SDK opt-in) ─────────────────
	var alertResult event.Result
	if !deviceInfo.IsTrusted {
		notifEvent := authModel.NotifEventLogin
		if deviceInfo.IsNewDevice {
			notifEvent = authModel.NotifEventNewDevice
		}
		if decision, _ := s.policyEngine.GetNotificationDecision(ctx, projectID, notifEvent); decision != nil && decision.SendSMS {
			opts := event.SendOptions{SendLoginAlertSMS: true}
			alertResult = s.eventEngine.DispatchLoginAlert(ctx, projectID, opts, data)
		}
	}

	meta := &event.Result{LoginAlertSmsSent: alertResult.LoginAlertSmsSent}

	// Record login + new-device events.
	bgCtx := context.Background()
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go s.tracking.RecordDevice(bgCtx, user.ID, projectID, ua, hints)
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go s.tracking.RecordActivity(bgCtx, user.ID, projectID,
		authModel.EventLogin, ip, ua, map[string]string{"phone": req.Phone, "provider": "phone"})
	if deviceInfo.IsNewDevice {
		// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
		go s.tracking.RecordActivity(bgCtx, user.ID, projectID,
			authModel.EventNewDevice, ip, ua,
			map[string]string{"browser": deviceInfo.Browser, "os": deviceInfo.OS, "platform": deviceInfo.Platform})
	}

	// Webhook dispatch — login or new_device event.
	if s.webhookSvc != nil {
		webhookEvent := authModel.NotifEventLogin
		if deviceInfo.IsNewDevice {
			webhookEvent = authModel.NotifEventNewDevice
		}
		s.webhookSvc.Dispatch(bgCtx, projectID, webhookEvent, map[string]interface{}{
			"user_id": user.ID.String(), "phone": req.Phone, "ip": ip,
			"is_new_device": deviceInfo.IsNewDevice, "is_trusted": deviceInfo.IsTrusted,
		})
	}

	return &extDto.AuthResult{
		User:         publicIdentity(ctx, s.identity, user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, meta, nil
}

func (s *phoneService) ChangePhone(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ChangePhoneRequest, ip string) error {
	canonical, international, err := phoneInput(req.NewPhone)
	if err != nil {
		return err
	}
	if !international {
		return authErrors.ErrInvalidPhoneFormat
	}
	req.NewPhone = canonical
	user, err := s.userRepo.FindByID(ctx, userID, projectID)
	if err != nil {
		return extErrors.ErrAccountNotFound
	}

	if err := verifyContactChangeReauthLimited(ctx, s.userRepo, s.sessionSvc, s.throttle, ip, user, projectID, req.Password); err != nil {
		return err
	}

	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, "sms", req.NewPhone, ip, "")
	if policyErr != nil {
		return policyErr
	}

	_, code, err := s.otpRepo.Create(ctx, projectID, &userID, req.NewPhone, extModel.OTPChannelSMS, extModel.OTPPurposeChangePhone, format, length, ttl, ip, "")
	if err != nil {
		return fmt.Errorf("phoneService.ChangePhone create OTP: %w", err)
	}

	data := event.TemplateData{
		Name:      user.FullName,
		Phone:     req.NewPhone,
		Code:      code,
		Expiry:    otpExpiry(ttl),
		ProjectID: projectID.String(),
	}
	return s.eventEngine.DispatchOTP(ctx, projectID, "sms", authModel.TemplatePhoneChangeSMS, data)
}

func (s *phoneService) ConfirmPhoneChange(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ConfirmPhoneChangeRequest) error {
	canonical, international, err := phoneInput(req.NewPhone)
	if err != nil {
		return err
	}
	if !international {
		return authErrors.ErrInvalidPhoneFormat
	}
	req.NewPhone = canonical
	otp, err := s.otpRepo.FindLatest(ctx, projectID, req.NewPhone, extModel.OTPPurposeChangePhone)
	if err != nil {
		return extErrors.ErrOTPNotFound
	}
	if otp.UserID == nil || *otp.UserID != userID {
		return extErrors.ErrOTPNotFound
	}

	maxAttempts, err := otpMaxAttempts(ctx, s.policyEngine, projectID, "sms")
	if err != nil {
		return err
	}
	if err := s.otpRepo.VerifyAndLinkContact(ctx, otp.ID, projectID, userID, req.NewPhone, extModel.OTPChannelSMS, req.Code, maxAttempts); err != nil {
		return err
	}
	bgCtx := context.Background()
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go s.tracking.RecordActivity(bgCtx, userID, projectID,
		authModel.EventPhoneChanged, "", "", map[string]string{"new_phone": req.NewPhone})
	return nil
}

// ── OTP helper ────────────────────────────────────────────────────────────────

func (s *phoneService) consumePhoneOTP(ctx context.Context, otp *extModel.AuthOTP, code string, onSuccess func() error) error {
	if otp.IsExpired() {
		return extErrors.ErrOTPExpired
	}
	maxAttempts, err := otpMaxAttempts(ctx, s.policyEngine, otp.ProjectID, "sms")
	if err != nil {
		return err
	}
	if err := s.otpRepo.VerifyAndConsume(ctx, otp.ID, otp.ProjectID, code, maxAttempts); err != nil {
		return err
	}

	if onSuccess != nil {
		return onSuccess()
	}
	return nil
}
