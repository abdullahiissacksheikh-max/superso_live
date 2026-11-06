package model

import (
	"time"

	"github.com/google/uuid"
)

// AuthDevice represents a unique device that a user has authenticated from.
// Devices are deduplicated by (user_id, project_id, fingerprint) when a
// fingerprint is available, falling back to (user_id, project_id, user_agent).
type AuthDevice struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	ProjectID uuid.UUID `json:"project_id"`

	// Core device classification (always populated — never empty string).
	DeviceName string `json:"device_name"` // e.g. "iPhone", "Mac (Sequoia)", "Windows 11 PC"
	DeviceType string `json:"device_type"` // "desktop" | "mobile" | "tablet" | "unknown"

	// Browser info.
	Browser        string  `json:"browser"`         // e.g. "Chrome", "Safari", "Firefox"
	BrowserVersion *string `json:"browser_version"` // e.g. "138.0"

	// OS info.
	OS        string  `json:"os"`         // e.g. "iOS", "macOS", "Android", "Windows"
	OSVersion *string `json:"os_version"` // e.g. "18.5", "15.0", "16"

	// Raw User-Agent string.
	UserAgent string `json:"user_agent"`

	// Platform: "web" | "flutter" | "android" | "api_client"
	Platform *string `json:"platform"`

	// App / SDK version — populated from X-App-Version and X-SDK-Version headers.
	AppVersion *string `json:"app_version"`
	SDKVersion *string `json:"sdk_version"`

	// Network.
	LastIP *string `json:"last_ip"`

	// Geolocation (best-effort, populated by ip-api.com).
	Country  *string `json:"country"`
	City     *string `json:"city"`
	Timezone *string `json:"timezone"`
	Region   *string `json:"region"`
	ASN      *string `json:"asn"`
	ISP      *string `json:"isp"`

	// IsEmulator is true for iOS Simulator, Android Emulator, Genymotion, etc.
	IsEmulator bool `json:"is_emulator"`

	// Trust management.
	Trusted   bool       `json:"trusted"`
	TrustedAt *time.Time `json:"trusted_at"`

	// Stable fingerprint derived from browser+OS+device_type+platform+sdk (no versions).
	// NULL if the device pre-dates fingerprint support.
	Fingerprint *string `json:"fingerprint"`

	// Login statistics.
	LoginCount  int  `json:"login_count"`
	IsNewDevice bool `json:"is_new_device"`

	FirstSeenAt time.Time `json:"first_seen_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
}
