// Package template provides a lightweight {{placeholder}} renderer for auth
// notification templates. It is intentionally decoupled from Go's text/template
// package because auth templates are stored in the database with mustache-style
// placeholders ({{name}}, {{otp}}, {{expiry}}, …) and are authored
// by developers through the dashboard, not compiled into the binary.
//
// Replacement rules:
//  1. Every {{key}} whose key exists in vars is replaced with its value.
//  2. Every {{key}} whose key is MISSING from vars is replaced with an empty
//     string — never left as a raw placeholder.
//  3. Keys are case-sensitive and match the documented variable list exactly.
//
// The renderer is intentionally simple (O(n) regexp scan, one allocation per
// match). Auth templates are short strings; performance is not a concern here.
package template

import (
	"regexp"
	"strings"
)

// placeholderRe matches any {{word}} pattern, where word is one or more
// word characters (letters, digits, underscores). This covers every variable
// in the documented set: {{name}}, {{otp}}, {{verification_link}}, etc.
var placeholderRe = regexp.MustCompile(`\{\{(\w+)\}\}`)

// Render replaces every {{key}} in body with the corresponding value from vars.
// Unresolved placeholders (keys not in vars) are replaced with empty strings.
// The rendered string is always fully resolved — no raw placeholders survive.
func Render(body string, vars map[string]string) string {
	return placeholderRe.ReplaceAllStringFunc(body, func(match string) string {
		// match is "{{key}}" — extract key by stripping the two-char delimiters.
		key := match[2 : len(match)-2]
		if v, ok := vars[key]; ok {
			return v
		}
		return "" // missing variable → empty string, never expose raw placeholder
	})
}

// HasUnresolved returns true when body contains at least one {{placeholder}}
// that is not present in vars. Use this for pre-send validation in mandatory
// delivery paths (e.g. OTP) where an incomplete message must not be sent.
func HasUnresolved(body string, vars map[string]string) bool {
	for _, match := range placeholderRe.FindAllString(body, -1) {
		key := match[2 : len(match)-2]
		if _, ok := vars[key]; !ok {
			return true
		}
	}
	return false
}

// UnresolvedList returns the distinct unresolved placeholder names found in
// body. The names are returned without the {{ }} delimiters for readable error
// messages, e.g. ["name", "otp"] rather than ["{{name}}", "{{otp}}"].
func UnresolvedList(body string, vars map[string]string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, match := range placeholderRe.FindAllString(body, -1) {
		key := match[2 : len(match)-2]
		if _, ok := vars[key]; !ok {
			if _, dup := seen[key]; !dup {
				seen[key] = struct{}{}
				out = append(out, key)
			}
		}
	}
	return out
}

// RenderSubject renders a template subject line. Functionally identical to
// Render — provided as a named alias for call-site clarity.
func RenderSubject(subject string, vars map[string]string) string {
	return Render(subject, vars)
}

// StripUnresolved removes any remaining {{placeholder}} tokens from a rendered
// string. Call this as a last-resort safety net before delivery.
func StripUnresolved(body string) string {
	return strings.TrimSpace(placeholderRe.ReplaceAllString(body, ""))
}
