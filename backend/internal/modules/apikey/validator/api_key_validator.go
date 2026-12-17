package validator

import (
	"net/netip"
	"os"
	"strings"
	"time"

	"superso.io/core/internal/modules/apikey/dto"
	"superso.io/core/internal/modules/apikey/policy"
)

// validPermissions is the complete set of supported permission values.
var validPermissions = map[string]bool{
	"functions:invoke":         true,
	"functions:read-execution": true,
	"read":                     true,
	"write":                    true,
	"delete":                   true,
	"users:admin":              true,
	// ARCH-07: exact server scope for merchant-side payment mutations.
	"payments:server": true,
}

// validExpiresIn is the complete set of supported expiration options.
var validExpiresIn = map[string]bool{
	"never":  true,
	"30d":    true,
	"90d":    true,
	"custom": true,
}

// ExpiresInKeep (update only) leaves the key's current expires_at unchanged.
// It is also the meaning of an omitted expires_in on update, so editing a
// key's metadata can never silently change (or clear) its expiry.
const ExpiresInKeep = "keep"

// normalizeLists validates and canonicalises permissions, allowed domains and
// allowed IPs in place (shared by create and update).
func normalizeLists(perms, domains, ips *[]string, errs ValidationErrors) {
	*perms = policy.NormalizePermissions(*perms)
	if len(*perms) == 0 {
		errs["permissions"] = "at least one permission is required"
	} else {
		for _, p := range *perms {
			if !validPermissions[p] {
				errs["permissions"] = "invalid permission: " + p
				break
			}
		}
	}
	if d, err := policy.NormalizeDomains(*domains); err != nil {
		errs["allowed_domains"] = err.Error()
	} else {
		*domains = d
	}
	if i, err := policy.NormalizeIPs(*ips); err != nil {
		errs["allowed_ips"] = err.Error()
	} else {
		*ips = i
	}
}

// ValidationErrors maps field names to error messages.
type ValidationErrors map[string]string

func (v ValidationErrors) HasErrors() bool {
	return len(v) > 0
}

// ValidateCreate validates a CreateAPIKeyRequest.
// Returns nil when the request is valid.
func ValidateCreate(req *dto.CreateAPIKeyRequest) ValidationErrors {
	errs := make(ValidationErrors)

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		errs["name"] = "name is required"
	} else if len(req.Name) > 100 {
		errs["name"] = "name must be 100 characters or fewer"
	}

	if len(req.Description) > 500 {
		errs["description"] = "description must be 500 characters or fewer"
	}

	normalizeLists(&req.Permissions, &req.AllowedDomains, &req.AllowedIPs, errs)

	req.ExpiresIn = strings.TrimSpace(req.ExpiresIn)
	if req.ExpiresIn == "" {
		req.ExpiresIn = "never"
	}
	if !validExpiresIn[req.ExpiresIn] {
		errs["expires_in"] = "must be one of: never, 30d, 90d, custom"
	} else if req.ExpiresIn == "custom" {
		if req.ExpiresAt == nil || strings.TrimSpace(*req.ExpiresAt) == "" {
			errs["expires_at"] = "expires_at is required when expires_in is custom"
		} else {
			t, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.ExpiresAt))
			if err != nil {
				errs["expires_at"] = "expires_at must be a valid RFC 3339 date-time"
			} else if t.UTC().Before(time.Now().UTC()) {
				errs["expires_at"] = "expires_at must be in the future"
			}
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ValidateUpdate validates an UpdateAPIKeyRequest.
// Returns nil when the request is valid.
func ValidateUpdate(req *dto.UpdateAPIKeyRequest) ValidationErrors {
	errs := make(ValidationErrors)

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		errs["name"] = "name is required"
	} else if len(req.Name) > 100 {
		errs["name"] = "name must be 100 characters or fewer"
	}

	if len(req.Description) > 500 {
		errs["description"] = "description must be 500 characters or fewer"
	}

	normalizeLists(&req.Permissions, &req.AllowedDomains, &req.AllowedIPs, errs)

	req.ExpiresIn = strings.TrimSpace(req.ExpiresIn)
	if req.ExpiresIn == "" {
		req.ExpiresIn = ExpiresInKeep
	}
	if req.ExpiresIn != ExpiresInKeep && !validExpiresIn[req.ExpiresIn] {
		errs["expires_in"] = "must be one of: keep, never, 30d, 90d, custom"
	} else if req.ExpiresIn == "custom" {
		if req.ExpiresAt == nil || strings.TrimSpace(*req.ExpiresAt) == "" {
			errs["expires_at"] = "expires_at is required when expires_in is custom"
		} else {
			t, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.ExpiresAt))
			if err != nil {
				errs["expires_at"] = "expires_at must be a valid RFC 3339 date-time"
			} else if t.UTC().Before(time.Now().UTC()) {
				errs["expires_at"] = "expires_at must be in the future"
			}
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ── Trusted server keys (ARCH-08) ────────────────────────────────────────────

// Error codes returned (422) when a trusted server key is not acceptable.
const (
	CodeTrustedIPsRequired          = "TRUSTED_KEY_IPS_REQUIRED"
	CodeTrustedDomainsNotAllowed    = "TRUSTED_KEY_DOMAINS_NOT_ALLOWED"
	CodeTrustedIPNotPublic          = "TRUSTED_KEY_IP_NOT_PUBLIC"
	CodeTrustedProxiesNotConfigured = "TRUSTED_PROXIES_NOT_CONFIGURED"
)

// TrustedKeyError is a rejected trusted-server-key configuration. Field
// names the request field; no allowlist values are echoed.
type TrustedKeyError struct {
	Code    string
	Field   string
	Message string
}

func (e *TrustedKeyError) Error() string { return e.Code + ": " + e.Message }

// TrustedProxiesConfigured reports whether the server honours a trusted
// reverse-proxy header (TRUSTED_PROXIES, validated by internal/config at
// startup). Without it every client behind the proxy appears as the proxy's
// loopback address, so an IP allowlist would not identify the caller.
// Replaceable for tests.
var TrustedProxiesConfigured = func() bool {
	for _, v := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

// nonPublicRanges are loopback, private, link-local and unspecified ranges.
var nonPublicRanges = func() []netip.Prefix {
	var out []netip.Prefix
	for _, s := range []string{
		"0.0.0.0/8", "127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16",
		"100.64.0.0/10", // carrier-grade NAT (shared by many subscribers)
		"::/128", "::1/128", "fc00::/7", "fe80::/10",
	} {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}()

// publicEntry reports whether a normalized Allowed IPs entry (address or
// CIDR) identifies public addresses only.
func publicEntry(entry string) bool {
	var p netip.Prefix
	if strings.Contains(entry, "/") {
		var err error
		if p, err = netip.ParsePrefix(entry); err != nil {
			return false
		}
	} else {
		a, err := netip.ParseAddr(entry)
		if err != nil {
			return false
		}
		p = netip.PrefixFrom(a, a.BitLen())
	}
	if p.Bits() == 0 {
		return false // 0.0.0.0/0 or ::/0 — anyone
	}
	// A server allowlist names specific hosts or small networks: very broad
	// ranges defeat its purpose.
	if (p.Addr().Unmap().Is4() && p.Bits() < 16) || (!p.Addr().Unmap().Is4() && p.Bits() < 32) {
		return false
	}
	addr := p.Masked().Addr().Unmap()
	for _, r := range nonPublicRanges {
		if r.Addr().Is4() != addr.Is4() {
			continue
		}
		// The entry overlaps a non-public range: it lies inside it, or it
		// contains it.
		if r.Contains(addr) || (p.Bits() <= r.Bits() && p.Contains(r.Addr())) {
			return false
		}
	}
	return true
}

// ValidateTrustedServer checks the effective configuration of a key that
// is (or becomes) a trusted server key: Allowed IPs required and public,
// no Allowed Domains (a trusted key never runs in a browser), and the server
// must resolve client IPs through TRUSTED_PROXIES. domains and ips must be
// normalized. Returns nil when acceptable or when trusted is false.
func ValidateTrustedServer(trusted bool, domains, ips []string) *TrustedKeyError {
	if !trusted {
		return nil
	}
	if len(ips) == 0 {
		return &TrustedKeyError{Code: CodeTrustedIPsRequired, Field: "allowed_ips",
			Message: "a trusted server key requires at least one allowed IP"}
	}
	if len(domains) != 0 {
		return &TrustedKeyError{Code: CodeTrustedDomainsNotAllowed, Field: "allowed_domains",
			Message: "a trusted server key must not have allowed domains"}
	}
	for _, ip := range ips {
		if !publicEntry(ip) {
			return &TrustedKeyError{Code: CodeTrustedIPNotPublic, Field: "allowed_ips",
				Message: "trusted server key IPs must be public addresses (no loopback, private, link-local or catch-all ranges)"}
		}
	}
	if !TrustedProxiesConfigured() {
		return &TrustedKeyError{Code: CodeTrustedProxiesNotConfigured, Field: "trusted_server",
			Message: "trusted server keys require TRUSTED_PROXIES to be configured on the server"}
	}
	return nil
}
