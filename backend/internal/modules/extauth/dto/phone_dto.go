package dto

// ── Phone OTP ─────────────────────────────────────────────────────────────────

// PhoneLoginOptions carries device enrichment hints. Login alert decisions are
// controlled by the project's Notification Policy — no SDK opt-in required.
type PhoneLoginOptions struct {
	AppVersion string `json:"appVersion,omitempty"`
	SDKVersion string `json:"sdkVersion,omitempty"`
	Platform   string `json:"platform,omitempty"`
	AcceptLang string `json:"acceptLang,omitempty"`
}

// SendPhoneOTPRequest triggers an OTP send to the given phone number.
type SendPhoneOTPRequest struct {
	Phone   string `json:"phone"`
	Purpose string `json:"purpose"` // "verify_phone" | "phone_login" | "reset_password"
}

// VerifyPhoneOTPRequest completes OTP verification for a phone number.
type VerifyPhoneOTPRequest struct {
	Phone   string `json:"phone"`
	Code    string `json:"code"`
	Purpose string `json:"purpose"`
}

// PhoneLoginRequest authenticates via phone OTP in a single step.
// Step 1: SendPhoneOTP → Step 2: PhoneLogin (with the received code).
type PhoneLoginRequest struct {
	Phone    string                 `json:"phone"`
	Code     string                 `json:"code"`
	Options  PhoneLoginOptions      `json:"options"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ChangePhoneRequest initiates a phone number change (sends OTP to new number).
type ChangePhoneRequest struct {
	NewPhone string `json:"new_phone"`
	Password string `json:"password"` // require current password for security
}

// ConfirmPhoneChangeRequest completes the phone change with the OTP code.
type ConfirmPhoneChangeRequest struct {
	NewPhone string `json:"new_phone"`
	Code     string `json:"code"`
}
