package validator

import (
	"fmt"
	"regexp"
	"strings"

	"superso.io/core/internal/modules/auth/dto"
	"superso.io/core/internal/modules/auth/model"
)

// ValidationErrors maps field names to error messages.
type ValidationErrors map[string]string

func (v ValidationErrors) HasErrors() bool { return len(v) > 0 }

// ── Integration validators ────────────────────────────────────────────────────

// ValidateResend validates a Resend integration upsert request.
func ValidateResend(req *dto.UpsertResendRequest) ValidationErrors {
	errs := make(ValidationErrors)
	req.APIKey = strings.TrimSpace(req.APIKey)
	req.FromEmail = strings.TrimSpace(req.FromEmail)
	if req.APIKey == "" {
		errs["api_key"] = "API key is required"
	}
	if req.FromEmail == "" {
		errs["from_email"] = "from email is required"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidateAfricasTalking validates an Africa's Talking integration upsert request.
func ValidateAfricasTalking(req *dto.UpsertAfricasTalkingRequest) ValidationErrors {
	errs := make(ValidationErrors)
	req.APIKey = strings.TrimSpace(req.APIKey)
	req.Username = strings.TrimSpace(req.Username)
	if req.APIKey == "" {
		errs["api_key"] = "API key is required"
	}
	if req.Username == "" {
		errs["username"] = "username is required"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidateGoogleIntegration validates a Google OAuth integration upsert request.
func ValidateGoogleIntegration(req *dto.UpsertGoogleIntegrationRequest) ValidationErrors {
	errs := make(ValidationErrors)
	req.ClientID = strings.TrimSpace(req.ClientID)
	req.ClientSecret = strings.TrimSpace(req.ClientSecret)
	if req.ClientID == "" {
		errs["client_id"] = "client ID is required"
	}
	if req.ClientSecret == "" {
		errs["client_secret"] = "client secret is required"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidateHormuud validates a Hormuud SMS integration upsert request.
var hormuudSender = regexp.MustCompile(`^[A-Za-z0-9 ]{1,11}$`)

func ValidateHormuud(req *dto.UpsertHormuudRequest) ValidationErrors {
	errs := make(ValidationErrors)
	req.Username = strings.TrimSpace(req.Username)
	req.SenderID = strings.TrimSpace(req.SenderID)
	if req.AuthType == "" {
		req.AuthType = "bearer_token"
	}
	if req.Username == "" {
		errs["username"] = "username is required"
	}
	// An empty password keeps the stored one; whitespace is never trimmed from it.
	if req.SenderID != "" && !hormuudSender.MatchString(req.SenderID) {
		errs["sender_id"] = "sender_id must be 1-11 letters, digits or spaces"
	}
	if req.AuthType != "bearer_token" && req.AuthType != "basic_auth" {
		errs["auth_type"] = "auth_type must be 'bearer_token' or 'basic_auth'"
	}
	if req.DefaultValidity < 0 {
		errs["default_validity"] = "default_validity must be non-negative"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidateFacebookIntegration validates a Facebook OAuth integration upsert request.
func ValidateFacebookIntegration(req *dto.UpsertFacebookIntegrationRequest) ValidationErrors {
	errs := make(ValidationErrors)
	req.AppID = strings.TrimSpace(req.AppID)
	req.AppSecret = strings.TrimSpace(req.AppSecret)
	if req.AppID == "" {
		errs["app_id"] = "app ID is required"
	}
	if req.AppSecret == "" {
		errs["app_secret"] = "app secret is required"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ── Provider validators ───────────────────────────────────────────────────────

// ValidateEmailProvider validates an email provider upsert request.
func ValidateEmailProvider(req *dto.UpsertEmailProviderRequest) ValidationErrors {
	errs := make(ValidationErrors)
	if req.MinPasswordLength < 6 {
		errs["min_password_length"] = "minimum password length must be at least 6"
	}
	if req.MinPasswordLength > 128 {
		errs["min_password_length"] = "minimum password length must be 128 or fewer"
	}
	if req.PasswordPolicy != "standard" && req.PasswordPolicy != "strong" {
		errs["password_policy"] = "password_policy must be 'standard' or 'strong'"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidatePhoneProvider validates a Phone provider upsert request.
// Credentials are validated separately via ValidateAfricasTalking (integration layer).
func ValidatePhoneProvider(req *dto.UpsertPhoneProviderRequest) ValidationErrors {
	errs := make(ValidationErrors)
	if req.OTPLength != 0 && (req.OTPLength < 4 || req.OTPLength > 8) {
		errs["otp_length"] = "OTP length must be between 4 and 8"
	}
	if req.OTPExpiry != 0 && (req.OTPExpiry < 60 || req.OTPExpiry > 3600) {
		errs["otp_expiry"] = "OTP expiry must be between 60 and 3600 seconds"
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ── Template validator ────────────────────────────────────────────────────────

var validTemplateTypes = map[model.TemplateType]bool{
	// Email templates
	model.TemplateEmailVerification: true,
	model.TemplatePasswordReset:     true,
	model.TemplateEmailChange:       true,
	model.TemplateWelcome:           true,
	model.TemplateLoginAlert:        true,
	model.TemplateOTPEmail:          true,
	// SMS templates
	model.TemplateOTPSMS:            true,
	model.TemplateForgotPasswordSMS: true,
	model.TemplatePhoneChangeSMS:    true,
	model.TemplateWelcomeSMS:        true,
	model.TemplateLoginAlertSMS:     true,
}

// ValidateTemplateType checks if a given string is a valid template type.
func ValidateTemplateType(t string) bool {
	return validTemplateTypes[model.TemplateType(t)]
}

// obsoleteLinkVariables are template placeholders from the retired link-based
// verification flow (Enterprise v0.3.1 — email verification and password
// reset are OTP-only, see CHANGELOG.md). Saving a template containing one of
// these is almost always a leftover from a copy-pasted old template, so it is
// rejected rather than silently rendering blank.
var obsoleteLinkVariables = []string{
	"{{verification_link}}",
	"{{reset_link}}",
	"{{change_email_link}}",
	"{{link}}",
}

// otpModeTemplateTypes are the template types for which OTP is the only
// supported delivery method, and so must not reference link variables.
var otpModeTemplateTypes = map[model.TemplateType]bool{
	model.TemplateEmailVerification: true,
	model.TemplatePasswordReset:     true,
}

// ValidateUpsertTemplate validates a template upsert request.
func ValidateUpsertTemplate(req *dto.UpsertTemplateRequest, templateType model.TemplateType) ValidationErrors {
	errs := make(ValidationErrors)
	if strings.TrimSpace(req.Body) == "" {
		errs["body"] = "template body is required"
	}
	// Subject is required for email templates only
	if model.TemplateChannel(templateType) == "email" {
		if req.Subject == nil || strings.TrimSpace(*req.Subject) == "" {
			errs["subject"] = "subject is required for email templates"
		}
	}
	// OTP-only template types must not reference retired link variables.
	if otpModeTemplateTypes[templateType] {
		for _, v := range obsoleteLinkVariables {
			if strings.Contains(req.Body, v) || (req.Subject != nil && strings.Contains(*req.Subject, v)) {
				errs["body"] = fmt.Sprintf("%s is no longer supported — this template is OTP-only; use {{otp}} and {{expiry}} instead", v)
				break
			}
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ── Settings validator ────────────────────────────────────────────────────────

// Access-token expiry bounds, in minutes, for a finite (non-zero) value.
const (
	MinAccessTokenMinutes = 5
	MaxAccessTokenMinutes = 43200 // 30 days
)

// Unlimited is the value every DURATION setting uses to mean "no time-based
// expiry": jwt_expiration_minutes, refresh_token_days and
// session_timeout_minutes. It is deliberately NOT accepted for the count
// settings (minimum password length, rate limit), where it has no meaning.
const Unlimited = 0

// validateDuration checks one duration setting. A nil pointer keeps the
// persisted value; 0 means unlimited; anything else must sit inside
// [min, max] (max 0 = no upper bound). Negative values are always rejected.
func validateDuration(v *int, field, unit string, min, max int, errs ValidationErrors) {
	if v == nil || *v == Unlimited {
		return
	}
	if *v < 0 {
		errs[field] = fmt.Sprintf("%s cannot be negative — use 0 for unlimited", unit)
		return
	}
	if *v < min {
		errs[field] = fmt.Sprintf("%s must be at least %d, or 0 for unlimited", unit, min)
		return
	}
	if max > 0 && *v > max {
		errs[field] = fmt.Sprintf("%s must be %d or fewer", unit, max)
	}
}

// validateCount checks one non-duration setting: nil keeps the persisted
// value, and the value must sit inside [min, max]. 0 is not special here.
func validateCount(v *int, field, label string, min, max int, errs ValidationErrors) {
	if v == nil {
		return
	}
	if *v < min {
		errs[field] = fmt.Sprintf("%s must be at least %d", label, min)
		return
	}
	if *v > max {
		errs[field] = fmt.Sprintf("%s must be %d or fewer", label, max)
	}
}

// ValidateSettings validates an auth settings update request.
//
// Duration fields (access-token expiry, refresh-token lifetime, session
// timeout) accept 0 = unlimited; count fields keep their existing bounds.
// Any field left out of the request is kept as persisted.
func ValidateSettings(req *dto.UpdateSettingsRequest) ValidationErrors {
	errs := make(ValidationErrors)

	// "" keeps the persisted mode (see dto.UpdateSettingsRequest).
	if req.AccessTokenExpiryMode != "" && !model.IsValidAccessTokenExpiryMode(req.AccessTokenExpiryMode) {
		errs["access_token_expiry_mode"] = "access_token_expiry_mode must be 'finite' or 'unlimited'"
	}

	validateDuration(req.JWTExpirationMinutes, "jwt_expiration_minutes",
		"access token expiry", MinAccessTokenMinutes, MaxAccessTokenMinutes, errs)
	validateDuration(req.RefreshTokenDays, "refresh_token_days",
		"refresh token lifetime", 1, 365, errs)
	validateDuration(req.SessionTimeoutMinutes, "session_timeout_minutes",
		"session timeout", 5, 100000, errs)

	validateCount(req.MinPasswordLength, "min_password_length", "minimum password length", 6, 128, errs)
	validateCount(req.RateLimitAttempts, "rate_limit_attempts", "rate limit attempts", 1, 100, errs)

	if req.PasswordPolicy != "standard" && req.PasswordPolicy != "strong" {
		errs["password_policy"] = "password_policy must be 'standard' or 'strong'"
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}
