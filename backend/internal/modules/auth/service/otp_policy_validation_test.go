package service

import (
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
)

func TestValidateOTPPolicyRejectsUnlimitedAndInvalidValues(t *testing.T) {
	base := model.DefaultOTPPolicy(uuid.New())
	if err := ValidateOTPPolicy(base); err != nil {
		t.Fatalf("default policy rejected: %v", err)
	}
	tests := []struct {
		name string
		edit func(*model.OTPPolicy)
	}{
		{"zero resend", func(p *model.OTPPolicy) { p.MinResendIntervalSeconds = 0 }},
		{"zero hourly cap", func(p *model.OTPPolicy) { p.MaxPerHour = 0 }},
		{"zero destination cap", func(p *model.OTPPolicy) { p.MaxPerPhonePerHour = 0 }},
		{"negative expiry", func(p *model.OTPPolicy) { p.OTPExpiryMinutes = -1 }},
		{"oversized code", func(p *model.OTPPolicy) { p.OTPLength = 9 }},
		{"unsupported format", func(p *model.OTPPolicy) { p.OTPFormat = "unsupported" }},
		{"zero email cooldown", func(p *model.OTPPolicy) { e := *p.EmailPolicy; e.MinResendIntervalSeconds = 0; p.EmailPolicy = &e }},
		{"unbounded email attempts", func(p *model.OTPPolicy) { e := *p.EmailPolicy; e.MaxVerificationAttempts = 0; p.EmailPolicy = &e }},
		{"negative email project quota", func(p *model.OTPPolicy) { e := *p.EmailPolicy; e.ProjectDayCap = -1; p.EmailPolicy = &e }},
		{"oversized email project quota", func(p *model.OTPPolicy) { e := *p.EmailPolicy; e.ProjectMonthCap = 1000001; p.EmailPolicy = &e }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := *base
			tt.edit(&p)
			if err := ValidateOTPPolicy(&p); err == nil {
				t.Fatal("invalid policy accepted")
			}
		})
	}
	legacy := *base
	legacy.EmailPolicy = nil
	if legacy.ForChannel("email").MinResendIntervalSeconds != legacy.MinResendIntervalSeconds {
		t.Fatal("legacy email policy changed without owner action")
	}
	if base.ForChannel("email").MinResendIntervalSeconds == base.ForChannel("sms").MinResendIntervalSeconds {
		t.Fatal("new-project email policy not independent")
	}
}
