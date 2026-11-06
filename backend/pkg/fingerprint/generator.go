// Package fingerprint generates stable device fingerprints for authentication
// tracking. The fingerprint is derived from device characteristics that remain
// constant between sessions (browser family, OS family, device type, platform)
// and deliberately excludes version numbers so minor browser/OS updates do not
// create phantom "new device" events.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Generate returns a 16-character hex fingerprint that is stable across logins
// from the same device even after browser or OS minor-version updates.
//
// Inputs:
//   - browserName:  browser family, e.g. "Chrome", "Safari" (no version)
//   - osName:       OS family, e.g. "iOS", "macOS", "Android", "Windows"
//   - deviceType:   "mobile" | "tablet" | "desktop" | "unknown"
//   - platform:     "web" | "flutter" | "android" | "api_client" | ""
//   - sdkVersion:   SDK version string from X-SDK-Version header; included
//                   because a new SDK major release typically means a new app
//                   build, but minor SDK updates are absorbed by the caller
//                   passing only the major component (e.g. "2" not "2.3.1").
//   - acceptLang:   Accept-Language header value; stable per device locale and
//                   helps differentiate two browsers on the same OS.
//
// The result is the first 8 bytes (16 hex chars) of SHA-256(canonical string).
// 16 hex chars give 2^64 values — negligible collision probability in practice.
func Generate(browserName, osName, deviceType, platform, sdkVersion, acceptLang string) string {
	parts := []string{
		normalize(browserName),
		normalize(osName),
		normalize(deviceType),
		normalize(platform),
		normalize(sdkVersion),
		normalizeAcceptLang(acceptLang),
	}
	data := strings.Join(parts, "|")
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:8]) // 16 hex characters
}

// normalize lowercases and trims a field value so casing differences don't
// produce different fingerprints for the same logical device.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// normalizeAcceptLang normalises an Accept-Language header to its primary
// language tag only (e.g. "en-US,en;q=0.9" → "en-us") to avoid noise from
// quality-value changes across browser versions.
func normalizeAcceptLang(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Take only the first comma-delimited entry.
	if idx := strings.IndexByte(s, ','); idx != -1 {
		s = s[:idx]
	}
	// Strip the quality suffix (;q=0.9).
	if idx := strings.IndexByte(s, ';'); idx != -1 {
		s = s[:idx]
	}
	return strings.ToLower(strings.TrimSpace(s))
}
