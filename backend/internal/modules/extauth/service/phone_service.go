package service

import (
	"context"
	"fmt"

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
	userRepo     authRepo.UserRepository
	otpRepo      extRepo.OTPRepository
	sessionSvc   SessionService
	eventEngine  event.Engine
	tracking     TrackingService
	policyEngine policy.Engine
	webhookSvc   authSvc.WebhookService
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
) PhoneService {
	return &phoneService{
		userRepo:     userRepo,
		otpRepo:      otpRepo,
		sessionSvc:   sessionSvc,
		eventEngine:  eventEngine,
		tracking:     tracking,
		policyEngine: policyEngine,
		webhookSvc:   webhookSvc,
	}
}

func (s *phoneService) SendOTP(ctx context.Context, projectID uuid.UUID, phone, purpose, ip, fingerprint string) error {
	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, phone, ip, fingerprint)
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
	return s.eventEngine.DispatchOTP(ctx, projectID, "sms", authModel.TemplateOTPSMS, data)
}

func (s *phoneService) VerifyOTP(ctx context.Context, projectID uuid.UUID, phone, code, purpose string) error {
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
	otp, err := s.otpRepo.FindLatest(ctx, projectID, req.Phone, extModel.OTPPurposePhoneLogin)
	if err != nil {
		return nil, nil, extErrors.ErrOTPNotFound
	}

	var user *authModel.AuthUser

	err = s.consumePhoneOTP(ctx, otp, req.Code, func() error {
		// Find or create the user for this phone number.
		existing, err := s.userRepo.FindByPhone(ctx, req.Phone, projectID)
		if err == nil {
			user = existing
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
	go s.tracking.RecordDevice(bgCtx, user.ID, projectID, ua, hints)
	go s.tracking.RecordActivity(bgCtx, user.ID, projectID,
		authModel.EventLogin, ip, ua, map[string]string{"phone": req.Phone, "provider": "phone"})
	if deviceInfo.IsNewDevice {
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
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, meta, nil
}

func (s *phoneService) ChangePhone(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, req *extDto.ChangePhoneRequest, ip string) error {
	user, err := s.userRepo.FindByID(ctx, userID, projectID)
	if err != nil {
		return extErrors.ErrAccountNotFound
	}

	// Require current password to initiate phone change.
	var currentEmail string
	if user.Email != nil {
		currentEmail = *user.Email
	}
	if currentEmail != "" {
		userWithPwd, err := s.userRepo.FindByEmailForAuth(ctx, currentEmail, projectID)
		if err != nil {
			return extErrors.ErrInvalidCredentials
		}
		if err := bcrypt.CompareHashAndPassword([]byte(userWithPwd.PasswordHash), []byte(req.Password)); err != nil {
			return extErrors.ErrInvalidCredentials
		}
	}

	format, length, ttl, _, policyErr := evaluateOTPSend(ctx, s.policyEngine, projectID, req.NewPhone, ip, "")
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
	otp, err := s.otpRepo.FindLatest(ctx, projectID, req.NewPhone, extModel.OTPPurposeChangePhone)
	if err != nil {
		return extErrors.ErrOTPNotFound
	}

	return s.consumePhoneOTP(ctx, otp, req.Code, func() error {
		if err := s.userRepo.UpdatePhone(ctx, userID, projectID, req.NewPhone); err != nil {
			return err
		}
		bgCtx := context.Background()
		go s.tracking.RecordActivity(bgCtx, userID, projectID,
			authModel.EventPhoneChanged, "", "", map[string]string{"new_phone": req.NewPhone})
		return nil
	})
}

// ── OTP helper ────────────────────────────────────────────────────────────────

func (s *phoneService) consumePhoneOTP(ctx context.Context, otp *extModel.AuthOTP, code string, onSuccess func() error) error {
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
		return fmt.Errorf("consumePhoneOTP mark used: %w", err)
	}

	if onSuccess != nil {
		return onSuccess()
	}
	return nil
}
