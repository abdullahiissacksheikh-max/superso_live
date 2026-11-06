// Package event provides a synchronous event engine that dispatches auth-triggered
// notifications (welcome emails, OTP SMS, login alerts, etc.) through the
// platform's template and messaging infrastructure.
//
// Architecture:
//
//	Auth Operation → Engine.Dispatch* → Template lookup → Render → MessageLogService → Provider → Gateway
//
// Rules enforced by the engine:
//   - Template.Enabled MUST be true AND the per-request SendOption MUST be true → send.
//   - Either condition false → skip silently.
//   - OTP delivery is mandatory: DispatchOTP returns an error on failure.
//   - All other dispatches are best-effort: failures are logged but not propagated.
package event

import (
	"strconv"
	"time"
)

// SendOptions contains per-request booleans that the developer includes in the
// API request body. Default is always false (opt-in, never automatic).
type SendOptions struct {
	// Registration
	SendWelcomeEmail      bool
	SendWelcomeSMS        bool
	SendVerificationEmail bool
	SendVerificationSMS   bool

	// Login
	SendLoginAlertEmail bool
	SendLoginAlertSMS   bool

	// Password reset
	SendPasswordResetEmail bool
	SendPasswordResetSMS   bool
}

// TemplateData carries every variable that the template renderer can substitute
// into a template body or subject. All fields are optional; any field whose key
// is present in the template but left empty here will render as an empty string
// (the renderer never leaves raw {{placeholder}} tokens in a delivered message).
//
// Mapping of struct fields to {{placeholder}} keys (used in DB templates):
//
//	Name             → {{name}}
//	Email            → {{email}}
//	Phone            → {{phone}}
//	CurrentEmail     → {{current_email}}
//	NewEmail         → {{new_email}}
//	Code             → {{otp}}  (also {{code}} for backwards compatibility)
//	LoginTime        → {{login_time}}
//	LoginIP          → {{login_ip}}
//	Device           → {{device}}
//	Location         → {{location}}   (combined "City, Country" fallback)
//	Expiry           → {{expiry}}
//	ProjectID        → {{project_id}}
//	ProjectName      → {{project_name}}
//	SupportEmail     → {{support_email}}
//	Company          → {{company}}
//	Provider         → {{provider}}
//	Year             → {{year}}
//
// Rich login-alert fields (Part 1 / Part 12):
//
//	Browser        → {{browser}}
//	BrowserVersion → {{browser_version}}
//	OS             → {{os}}
//	OSVersion      → {{os_version}}
//	Platform       → {{platform}}
//	Country        → {{country}}
//	City           → {{city}}
//	IP             → {{ip}}           (alias for login_ip)
//	Time           → {{time}}         (alias for login_time)
//	Trusted        → {{trusted}}      ("Yes" / "No")
//	CurrentDevice  → {{current_device}} ("Yes" / "No")
//	SessionID      → {{session_id}}   (first 8 chars of session UUID)
//	IsNewDevice    → {{is_new_device}} ("Yes" / "No")
type TemplateData struct {
	// ── User identity ─────────────────────────────────────────────────────────
	Name         string // user's display name
	Email        string // user's email address
	Phone        string // user's phone number (E.164)
	CurrentEmail string // user's current email (email change flow)
	NewEmail     string // user's requested new email (email change flow)

	// ── Codes ─────────────────────────────────────────────────────────────────
	// Enterprise v0.3.1: email verification, password reset, and email change
	// are all OTP-only. The magic-link fields that used to live here
	// (VerificationLink, ResetLink, ChangeEmailLink) were never populated by
	// any dispatch path and have been removed — see CHANGELOG.md.
	Code string // OTP code or short verification token

	// ── Login context (basic) ─────────────────────────────────────────────────
	LoginTime string // formatted timestamp, e.g. "2025-01-15 14:30 UTC"
	LoginIP   string // IP address from which the login occurred
	Device    string // User-Agent or parsed device string
	Location  string // combined "City, Country" or empty

	// ── Login context (rich — Part 1 / Part 12) ──────────────────────────────
	Browser        string // parsed browser family, e.g. "Chrome", "Safari"
	BrowserVersion string // browser version, e.g. "138.0"
	OS             string // OS family, e.g. "iOS", "macOS", "Android"
	OSVersion      string // OS version, e.g. "18.5", "15.0"
	Platform       string // "web" | "flutter" | "android" | "api_client"
	Country        string // geo country, e.g. "Kenya"
	City           string // geo city, e.g. "Nairobi"
	IP             string // alias for LoginIP (more readable in templates)
	Time           string // alias for LoginTime (shorter key)
	Trusted        string // "Yes" if device is trusted, "No" otherwise
	CurrentDevice  string // "Yes" if this is the device making the request
	SessionID      string // first 8 chars of session UUID for reference
	IsNewDevice    string // "Yes" if this device has never logged in before

	// ── Timing ───────────────────────────────────────────────────────────────
	Expiry string // human-readable expiry, e.g. "10 minutes" or "24 hours"

	// ── Project / brand ──────────────────────────────────────────────────────
	ProjectID    string // project UUID (always available)
	ProjectName  string // project display name
	SupportEmail string // support contact email
	Company      string // company / product name

	// ── OAuth ────────────────────────────────────────────────────────────────
	Provider string // OAuth provider name, e.g. "google", "facebook"

	// ── Internal ─────────────────────────────────────────────────────────────
	Year int // current year (auto-populated by Vars() if zero)
}

// fallback returns val if non-empty, otherwise returns def.
func fallback(val, def string) string {
	if val != "" {
		return val
	}
	return def
}

// Vars converts TemplateData into the flat map[string]string used by the
// pkg/template renderer. Every documented {{placeholder}} key is present in
// the returned map; missing fields resolve to safe fallbacks for login-alert
// variables (never empty for device/location), empty strings for everything else.
func (d TemplateData) Vars() map[string]string {
	if d.Year == 0 {
		d.Year = time.Now().Year()
	}

	// Populate IP and Time aliases if not explicitly set.
	ip := d.IP
	if ip == "" {
		ip = d.LoginIP
	}
	ts := d.Time
	if ts == "" {
		ts = d.LoginTime
	}

	// Build combined location fallback ("City, Country" or either alone).
	location := d.Location
	if location == "" {
		switch {
		case d.City != "" && d.Country != "":
			location = d.City + ", " + d.Country
		case d.Country != "":
			location = d.Country
		case d.City != "":
			location = d.City
		}
	}

	// Safe display fallbacks for login-alert fields (Part 1 requirement:
	// "Never send blank values — show Unknown X instead").
	displayDevice  := fallback(d.Device, "Unknown Device")
	displayBrowser := fallback(d.Browser, "Unknown Browser")
	displayOS      := fallback(d.OS, "Unknown OS")
	displayCountry := fallback(d.Country, "Unknown Location")
	displayCity    := fallback(d.City, "Unknown Location")
	displayLoc     := fallback(location, "Unknown Location")

	return map[string]string{
		// User identity
		"name":          d.Name,
		"email":         d.Email,
		"phone":         d.Phone,
		"current_email": d.CurrentEmail,
		"new_email":     d.NewEmail,

		// Codes — {{otp}} is canonical; {{code}} is a backwards-compat alias
		"otp":  d.Code,
		"code": d.Code,

		// Login context (basic)
		"login_time": fallback(ts, "Unknown Time"),
		"login_ip":   fallback(ip, "Unknown IP"),
		"device":     displayDevice,
		"location":   displayLoc,

		// Login context (rich)
		"browser":         displayBrowser,
		"browser_version": d.BrowserVersion,
		"os":              displayOS,
		"os_version":      d.OSVersion,
		"platform":        fallback(d.Platform, "web"),
		"country":         displayCountry,
		"city":            displayCity,
		"ip":              fallback(ip, "Unknown IP"),
		"time":            fallback(ts, "Unknown Time"),
		"trusted":         fallback(d.Trusted, "No"),
		"current_device":  fallback(d.CurrentDevice, "No"),
		"session_id":      d.SessionID,
		"is_new_device":   fallback(d.IsNewDevice, "No"),

		// Timing
		"expiry": d.Expiry,

		// Project / brand
		"project_id":    d.ProjectID,
		"project_name":  d.ProjectName,
		"support_email": d.SupportEmail,
		"company":       d.Company,

		// OAuth
		"provider": d.Provider,

		// Misc
		"year": strconv.Itoa(d.Year),
	}
}

// Result captures which messages were successfully dispatched.
// This struct is returned in the API response "meta" field.
type Result struct {
	WelcomeEmailSent       bool   `json:"welcomeEmailSent"`
	WelcomeSmsSent         bool   `json:"welcomeSmsSent"`
	VerificationEmailSent  bool   `json:"verificationEmailSent"`
	VerificationSmsSent    bool   `json:"verificationSmsSent"`
	LoginAlertEmailSent    bool   `json:"loginAlertEmailSent"`
	LoginAlertSmsSent      bool   `json:"loginAlertSmsSent"`
	PasswordResetEmailSent bool   `json:"passwordResetEmailSent"`
	PasswordResetSmsSent   bool   `json:"passwordResetSmsSent"`
	OTPSent                bool   `json:"otpSent"`
	OTPChannel             string `json:"otpChannel,omitempty"` // "email" | "sms"
}
