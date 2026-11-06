// Package ua provides a production-quality user-agent parser that identifies
// browser, OS, device type, device name, platform, and emulator/simulator status
// from a raw User-Agent string. It uses string matching only — no external dependencies.
//
// Handles standard web browsers, Flutter/Dart apps, iOS Simulator, Android Emulator,
// OkHttp (Android native), and common API clients (curl, Postman, Python).
package ua

import "strings"

// Info holds all parsed components of a User-Agent string.
// DeviceName is always non-empty: it falls back to a generic label rather than "unknown".
type Info struct {
	// Browser name: "Chrome", "Safari", "Firefox", "Edge", "Brave", "Opera",
	// "Samsung Browser", "UC Browser", "Internet Explorer". Empty for non-browser clients.
	Browser string
	// BrowserVersion is the major.minor version string, e.g. "138.0", "17.4".
	BrowserVersion string

	// OS name: "iOS", "iPadOS", "Android", "macOS", "Windows", "Linux", "ChromeOS".
	OS string
	// OSVersion is the dot-separated version string, e.g. "18.5", "16", "15.0", "11".
	OSVersion string
	// OSCodename is the human-friendly OS release name when known (macOS only).
	// e.g. "Sequoia" for macOS 15, "Sonoma" for macOS 14, "Ventura" for macOS 13.
	OSCodename string

	// DeviceType: "mobile" | "tablet" | "desktop" | "unknown".
	DeviceType string
	// DeviceName is always non-empty. Examples: "iPhone", "iPad", "Samsung Galaxy",
	// "Google Pixel", "Mac", "Windows PC", "Linux PC", "Flutter App", "Android Phone".
	DeviceName string

	// Platform indicates the client platform: "web" | "flutter" | "api_client".
	Platform string
	// IsEmulator is true for iOS Simulator, Android Emulator, and Genymotion.
	IsEmulator bool
}

// Parse extracts device and platform information from a User-Agent string.
// The returned Info.DeviceName is always non-empty.
func Parse(uaStr string) Info {
	if uaStr == "" {
		return Info{
			DeviceType: "unknown",
			DeviceName: "Unknown Device",
			Platform:   "unknown",
		}
	}

	lower := strings.ToLower(uaStr)

	// ── Special clients (non-browser, non-Flutter) ────────────────────────────
	if info, ok := parseSpecialClient(uaStr, lower); ok {
		return info
	}

	// ── Flutter / Dart HTTP client ────────────────────────────────────────────
	if strings.HasPrefix(lower, "dart/") {
		return parseFlutterUA(uaStr, lower)
	}

	// ── Standard browser + OS parsing ─────────────────────────────────────────
	isEmu := isEmulator(lower)
	os, osVer, osCode := parseOSFields(uaStr, lower)
	devType := parseDeviceType(lower)
	devName := parseDeviceName(uaStr, lower, os, osVer, osCode, devType)
	browser, browserVer := parseBrowserFields(uaStr, lower)

	return Info{
		Browser:        browser,
		BrowserVersion: browserVer,
		OS:             os,
		OSVersion:      osVer,
		OSCodename:     osCode,
		DeviceType:     devType,
		DeviceName:     devName,
		Platform:       "web",
		IsEmulator:     isEmu,
	}
}

// ── Special clients ───────────────────────────────────────────────────────────

func parseSpecialClient(uaStr, lower string) (Info, bool) {
	switch {
	case strings.HasPrefix(lower, "okhttp/"):
		// Android native HTTP client — typically a mobile app built on OkHttp.
		ver := extractVersion(uaStr, lower, "okhttp/")
		return Info{
			Browser: "OkHttp", BrowserVersion: ver,
			OS: "Android", DeviceType: "mobile",
			DeviceName: "Android App", Platform: "android",
		}, true

	case strings.HasPrefix(lower, "postmanruntime/"):
		ver := extractVersion(uaStr, lower, "postmanruntime/")
		return Info{
			Browser: "Postman", BrowserVersion: ver,
			DeviceType: "desktop", DeviceName: "Postman Client", Platform: "api_client",
		}, true

	case strings.HasPrefix(lower, "curl/"):
		ver := extractVersion(uaStr, lower, "curl/")
		return Info{
			Browser: "curl", BrowserVersion: ver,
			DeviceType: "desktop", DeviceName: "CLI Client", Platform: "api_client",
		}, true

	case strings.HasPrefix(lower, "python-requests/"):
		ver := extractVersion(uaStr, lower, "python-requests/")
		return Info{
			Browser: "python-requests", BrowserVersion: ver,
			DeviceType: "desktop", DeviceName: "Python Client", Platform: "api_client",
		}, true

	case strings.HasPrefix(lower, "python-httpx/") || strings.HasPrefix(lower, "python/"):
		return Info{
			DeviceType: "desktop", DeviceName: "Python Client", Platform: "api_client",
		}, true

	case strings.HasPrefix(lower, "axios/"):
		ver := extractVersion(uaStr, lower, "axios/")
		return Info{
			Browser: "Axios", BrowserVersion: ver,
			DeviceType: "desktop", DeviceName: "Node.js Client", Platform: "api_client",
		}, true

	case strings.HasPrefix(lower, "go-http-client/"):
		return Info{
			DeviceType: "desktop", DeviceName: "Go HTTP Client", Platform: "api_client",
		}, true
	}
	return Info{}, false
}

// ── Flutter / Dart ────────────────────────────────────────────────────────────

func parseFlutterUA(uaStr, lower string) Info {
	dartVer := extractVersion(uaStr, lower, "dart/")

	// Determine device type from subsequent tokens if present.
	// Many Flutter apps append a platform hint in a custom UA like:
	// "Dart/3.3.4 (dart:io) AppName/1.0 (Android 14; SM-S921B)"
	devType := "unknown"
	devName := "Flutter App"
	os, osVer, osCode := "", "", ""
	isEmu := false

	if contains(lower, "android") {
		os, osVer, osCode = parseOSFields(uaStr, lower)
		devType = "mobile"
		devName = "Flutter Android"
		isEmu = isEmulator(lower)
		// Try to get a better name from Android brands.
		if brand := detectAndroidBrand(lower); brand != "" {
			devName = brand
		}
	} else if contains(lower, "iphone") || contains(lower, "ipad") || contains(lower, "ios") {
		os, osVer, osCode = parseOSFields(uaStr, lower)
		isEmu = isEmulator(lower)
		if contains(lower, "ipad") {
			devType = "tablet"
			devName = "iPad (Flutter)"
			if isEmu {
				devName = "iPad Simulator"
			}
		} else {
			devType = "mobile"
			devName = "iPhone (Flutter)"
			if isEmu {
				devName = "iOS Simulator"
			}
		}
	} else if contains(lower, "macos") || contains(lower, "mac os") {
		os, osVer, osCode = parseOSFields(uaStr, lower)
		devType = "desktop"
		devName = "Mac (Flutter)"
	} else if contains(lower, "windows") {
		os, osVer, _ = parseOSFields(uaStr, lower)
		devType = "desktop"
		devName = "Windows (Flutter)"
	} else if contains(lower, "linux") {
		os = "Linux"
		devType = "desktop"
		devName = "Linux (Flutter)"
	}

	return Info{
		Browser:        "Dart",
		BrowserVersion: dartVer,
		OS:             os,
		OSVersion:      osVer,
		OSCodename:     osCode,
		DeviceType:     devType,
		DeviceName:     devName,
		Platform:       "flutter",
		IsEmulator:     isEmu,
	}
}

// ── Emulator / Simulator detection ───────────────────────────────────────────

func isEmulator(lower string) bool {
	emulatorMarkers := []string{
		"simulator",      // iOS Simulator
		"sdk_gphone",     // Android Emulator (Google APIs)
		"sdk_built_for_x86", // Android SDK (x86)
		"android sdk built for x86",
		"genymotion",     // Genymotion Android emulator
		"emulator",
		"bluestacks",     // BlueStacks Android emulator
		"nox",            // Nox App Player
		"droid4x",        // Droid4X
		"ldplayer",       // LDPlayer
	}
	for _, m := range emulatorMarkers {
		if contains(lower, m) {
			return true
		}
	}
	return false
}

// ── Browser ───────────────────────────────────────────────────────────────────

func parseBrowserFields(uaStr, lower string) (name, version string) {
	// Order matters: more-specific checks must come before generic ones.
	switch {
	case contains(lower, "edg/") || contains(lower, "edge/"):
		v := extractVersion(uaStr, lower, "edg/", "edge/")
		return "Edge", v

	case contains(lower, "brave/"):
		v := extractVersion(uaStr, lower, "brave/")
		return "Brave", v

	case contains(lower, "opr/") || contains(lower, "opera/"):
		v := extractVersion(uaStr, lower, "opr/", "opera/")
		return "Opera", v

	case contains(lower, "samsungbrowser/"):
		v := extractVersion(uaStr, lower, "samsungbrowser/")
		return "Samsung Browser", v

	case contains(lower, "ucbrowser/"):
		v := extractVersion(uaStr, lower, "ucbrowser/")
		return "UC Browser", v

	case contains(lower, "firefox/") || contains(lower, "fxios/"):
		v := extractVersion(uaStr, lower, "firefox/", "fxios/")
		return "Firefox", v

	case contains(lower, "crios/"):
		// Chrome for iOS.
		v := extractVersion(uaStr, lower, "crios/")
		return "Chrome", v

	case contains(lower, "chrome/") && !contains(lower, "chromium/"):
		v := extractVersion(uaStr, lower, "chrome/")
		return "Chrome", v

	case contains(lower, "chromium/"):
		v := extractVersion(uaStr, lower, "chromium/")
		return "Chromium", v

	case contains(lower, "safari/") && contains(lower, "version/"):
		v := extractVersion(uaStr, lower, "version/")
		return "Safari", v

	case contains(lower, "safari/"):
		return "Safari", ""

	case contains(lower, "msie "):
		v := extractVersion(uaStr, lower, "msie ")
		return "Internet Explorer", v

	case contains(lower, "trident/"):
		return "Internet Explorer", "11"

	default:
		return "", ""
	}
}

// ── OS ────────────────────────────────────────────────────────────────────────

// parseOSFields returns (name, version, codename).
func parseOSFields(uaStr, lower string) (name, version, codename string) {
	switch {
	case contains(lower, "iphone os ") || contains(lower, "cpu iphone os "):
		v := extractParenVersion(uaStr, lower, "iphone os ", "cpu iphone os ")
		v = strings.ReplaceAll(v, "_", ".")
		return "iOS", v, ""

	case contains(lower, "ipad; cpu os ") || contains(lower, "cpu os "):
		v := extractParenVersion(uaStr, lower, "cpu os ", "ipad; cpu os ")
		v = strings.ReplaceAll(v, "_", ".")
		return "iPadOS", v, ""

	case contains(lower, "android "):
		v := extractVersion(uaStr, lower, "android ")
		return "Android", v, ""

	case contains(lower, "windows nt "):
		return parseWindowsOS(lower)

	case contains(lower, "windows"):
		return "Windows", "", ""

	case contains(lower, "mac os x ") || contains(lower, "macintosh"):
		return parseMacOS(uaStr, lower)

	case contains(lower, "cros"):
		return "ChromeOS", "", ""

	case contains(lower, "linux"):
		return "Linux", "", ""

	default:
		return "", "", ""
	}
}

func parseWindowsOS(lower string) (name, version, codename string) {
	switch {
	case contains(lower, "windows nt 10.0"):
		// Both Windows 10 and 11 report "Windows NT 10.0".
		return "Windows", "10/11", ""
	case contains(lower, "windows nt 6.3"):
		return "Windows", "8.1", ""
	case contains(lower, "windows nt 6.2"):
		return "Windows", "8", ""
	case contains(lower, "windows nt 6.1"):
		return "Windows", "7", ""
	case contains(lower, "windows nt 5.1") || contains(lower, "windows nt 5.2"):
		return "Windows", "XP", ""
	default:
		return "Windows", "", ""
	}
}

func parseMacOS(uaStr, lower string) (name, version, codename string) {
	v := extractParenVersion(uaStr, lower, "mac os x ", "intel mac os x ")
	v = strings.ReplaceAll(v, "_", ".")
	code := macOSCodename(v)
	return "macOS", v, code
}

// macOSCodename returns the friendly release name for a macOS version string.
func macOSCodename(version string) string {
	if version == "" {
		return ""
	}
	// Match on major version (or "10.x" for legacy).
	major := version
	if idx := strings.Index(version, "."); idx >= 0 {
		// For 10.x, use "10.x" as the key; for 11+, use the major number.
		if strings.HasPrefix(version, "10.") {
			// Get "10.N"
			rest := version[3:]
			end := strings.Index(rest, ".")
			if end >= 0 {
				major = "10." + rest[:end]
			} else {
				major = "10." + rest
			}
		} else {
			major = version[:idx]
		}
	}
	names := map[string]string{
		"10.15": "Catalina",
		"11":    "Big Sur",
		"12":    "Monterey",
		"13":    "Ventura",
		"14":    "Sonoma",
		"15":    "Sequoia",
	}
	return names[major]
}

// ── Device type ───────────────────────────────────────────────────────────────

func parseDeviceType(lower string) string {
	switch {
	case contains(lower, "ipad") ||
		(contains(lower, "android") && !contains(lower, "mobile")):
		return "tablet"

	case contains(lower, "mobile") || contains(lower, "iphone") ||
		contains(lower, "ipod") || contains(lower, "blackberry") ||
		contains(lower, "windows phone"):
		return "mobile"

	case contains(lower, "windows") || contains(lower, "macintosh") ||
		contains(lower, "mac os x") || contains(lower, "linux") ||
		contains(lower, "cros"):
		return "desktop"

	default:
		return "unknown"
	}
}

// ── Device name ───────────────────────────────────────────────────────────────

func parseDeviceName(uaStr, lower, os, osVer, osCode, devType string) string {
	// ── iOS / iPadOS ──────────────────────────────────────────────────────────
	if contains(lower, "iphone") {
		if isEmulator(lower) {
			return "iOS Simulator"
		}
		return "iPhone"
	}
	if contains(lower, "ipad") {
		if isEmulator(lower) {
			return "iPad Simulator"
		}
		return "iPad"
	}
	if contains(lower, "ipod") {
		return "iPod Touch"
	}

	// ── Android ───────────────────────────────────────────────────────────────
	if contains(lower, "android") {
		if isEmulator(lower) {
			return "Android Emulator"
		}
		if brand := detectAndroidBrand(lower); brand != "" {
			return brand
		}
		if devType == "tablet" {
			return "Android Tablet"
		}
		return "Android Phone"
	}

	// ── macOS ─────────────────────────────────────────────────────────────────
	if contains(lower, "macintosh") || contains(lower, "mac os x") {
		if osCode != "" {
			return "Mac (" + osCode + ")"
		}
		if osVer != "" {
			return "Mac (macOS " + osVer + ")"
		}
		return "Mac"
	}

	// ── Windows ───────────────────────────────────────────────────────────────
	if contains(lower, "windows") {
		if osVer != "" {
			return "Windows " + osVer + " PC"
		}
		return "Windows PC"
	}

	// ── ChromeOS ──────────────────────────────────────────────────────────────
	if contains(lower, "cros") {
		return "Chromebook"
	}

	// ── Linux ─────────────────────────────────────────────────────────────────
	if contains(lower, "linux") {
		return "Linux PC"
	}

	// ── Windows Phone ─────────────────────────────────────────────────────────
	if contains(lower, "windows phone") {
		return "Windows Phone"
	}

	// ── BlackBerry ────────────────────────────────────────────────────────────
	if contains(lower, "blackberry") {
		return "BlackBerry"
	}

	// ── Amazon Kindle / Fire ──────────────────────────────────────────────────
	if contains(lower, "silk") || (contains(lower, "kf") && contains(lower, "android")) {
		return "Amazon Fire Tablet"
	}

	// Generic fallback — never return empty.
	switch devType {
	case "mobile":
		return "Mobile Device"
	case "tablet":
		return "Tablet"
	case "desktop":
		return "Desktop"
	default:
		return "Unknown Device"
	}
}

// detectAndroidBrand returns a friendly name for known Android OEM signatures.
func detectAndroidBrand(lower string) string {
	for _, b := range androidBrands {
		if contains(lower, b.sig) {
			return b.name
		}
	}
	return ""
}

// androidBrands maps lowercase UA substrings to friendly device names.
// Ordered: more-specific (SM- model codes) before generic brand names.
var androidBrands = []struct{ sig, name string }{
	{"sm-s9", "Samsung Galaxy S"},    // Galaxy S series (SM-S9xx)
	{"sm-s8", "Samsung Galaxy S"},    // Galaxy S series (SM-S8xx)
	{"sm-a5", "Samsung Galaxy A"},    // Galaxy A series (SM-A5xx)
	{"sm-a3", "Samsung Galaxy A"},    // Galaxy A series (SM-A3xx)
	{"sm-g9", "Samsung Galaxy S"},    // Galaxy S series older (SM-G9xx)
	{"sm-n", "Samsung Galaxy Note"},  // Galaxy Note (SM-N)
	{"sm-t", "Samsung Galaxy Tab"},   // Galaxy Tab (SM-T)
	{"sm-", "Samsung Galaxy"},        // other Samsung (SM-*)
	{"samsung", "Samsung Galaxy"},
	{"pixel 8 pro", "Google Pixel 8 Pro"},
	{"pixel 8", "Google Pixel 8"},
	{"pixel 7 pro", "Google Pixel 7 Pro"},
	{"pixel 7", "Google Pixel 7"},
	{"pixel 6 pro", "Google Pixel 6 Pro"},
	{"pixel 6", "Google Pixel 6"},
	{"pixel", "Google Pixel"},
	{"nexus", "Google Nexus"},
	{"huawei", "Huawei"},
	{"oneplus", "OnePlus"},
	{"xiaomi", "Xiaomi"},
	{"redmi", "Redmi"},
	{"mi ", "Xiaomi Mi"},
	{"oppo", "OPPO"},
	{"vivo", "Vivo"},
	{"motorola", "Motorola"},
	{"moto g", "Motorola Moto G"},
	{"moto", "Motorola"},
	{"nokia", "Nokia"},
	{"lg-", "LG"},
	{"htc", "HTC"},
	{"sony", "Sony Xperia"},
	{"realme", "Realme"},
	{"infinix", "Infinix"},
	{"tecno", "TECNO"},
	{"itel", "Itel"},
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func contains(s, substr string) bool { return strings.Contains(s, substr) }

// extractVersion finds the version string immediately following one of the
// given token strings (case-insensitive). Returns the full version (not truncated).
func extractVersion(uaStr, lower string, tokens ...string) string {
	for _, tok := range tokens {
		idx := strings.Index(lower, tok)
		if idx < 0 {
			continue
		}
		rest := uaStr[idx+len(tok):]
		// Read until whitespace, ";", ")", "/".
		end := strings.IndexAny(rest, " ;)/")
		if end < 0 {
			end = len(rest)
		}
		v := strings.TrimRight(rest[:end], ".")
		if v != "" {
			return v
		}
	}
	return ""
}

// extractParenVersion finds a version string embedded inside parentheses that
// follows one of the given tokens (underscore-separated iOS/macOS style).
func extractParenVersion(uaStr, lower string, tokens ...string) string {
	for _, tok := range tokens {
		idx := strings.Index(lower, tok)
		if idx < 0 {
			continue
		}
		rest := uaStr[idx+len(tok):]
		end := strings.IndexAny(rest, " ;)")
		if end < 0 {
			end = len(rest)
		}
		v := strings.TrimRight(rest[:end], ".")
		if v != "" {
			return v
		}
	}
	return ""
}
