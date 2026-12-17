// Package policy holds the API key enforcement rules shared by every
// component that authenticates an SDK request with a project API key
// (extauth APIKeyMiddleware and the realtime WebSocket upgrade).
//
// The rules, all evaluated server-side on every request:
//
//   - Expiry:      a key with expires_at is expired when now >= expires_at.
//   - Permission:  the documented hierarchical model (docs/auth.md
//     "hierarchical permission model"): delete ⊇ write ⊇ read. A key holding
//     "write" may call read routes; a key holding "delete" may call all routes.
//   - Project:     the key's project must be active (status 'active' and not
//     archived). Archived or suspended projects reject every key.
//   - Allowed IPs: when the list is non-empty, the request's client IP (as
//     resolved by Fiber, which honours a proxy header ONLY from configured
//     trusted proxies) must equal an entry or fall inside an entry's CIDR.
//     IPv4, IPv6 and IPv4-mapped IPv6 are supported.
//   - Allowed domains: when the list is non-empty, the browser's Origin
//     header (or, if absent, the Referer) must have a host that equals an
//     entry, or is a subdomain of a "*.example.com" entry. Scheme and port
//     are ignored. A request carrying neither header is rejected: a key with a
//     domain allowlist is a browser key. Origin is not authentication; it is
//     an extra control on top of the secret key.
//
// Empty allowlists mean "unrestricted" (the existing documented contract:
// "Leave empty to allow all domains / IPs").
package policy

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Rejection reasons (stable, safe to log and return).
const (
	ReasonExpired         = "expired"
	ReasonPermission      = "insufficient_permission"
	ReasonProjectInactive = "project_inactive"
	ReasonIPNotAllowed    = "ip_not_allowed"
	ReasonOriginNotAllow  = "origin_not_allowed"
)

// Limits on stored allowlists.
const (
	MaxAllowedDomains = 50
	MaxAllowedIPs     = 50
)

// Request is the request-side input to Evaluate.
type Request struct {
	ClientIP string // fiber c.IP()
	Origin   string // Origin header
	Referer  string // Referer header
	Now      time.Time
}

// Key is the key-side input to Evaluate.
type Key struct {
	Permissions    []string
	AllowedDomains []string
	AllowedIPs     []string
	ExpiresAt      *time.Time
	ProjectActive  bool
}

// Evaluate returns "" when the request is allowed, otherwise the first
// failing reason, checked in this order: expiry, project, permission, IP,
// origin.
func Evaluate(k Key, required string, r Request) string {
	if IsExpired(k.ExpiresAt, r.Now) {
		return ReasonExpired
	}
	if !k.ProjectActive {
		return ReasonProjectInactive
	}
	if !HasPermission(k.Permissions, required) {
		return ReasonPermission
	}
	if len(k.AllowedIPs) > 0 && !IPAllowed(k.AllowedIPs, r.ClientIP) {
		return ReasonIPNotAllowed
	}
	if len(k.AllowedDomains) > 0 && !OriginAllowed(k.AllowedDomains, r.Origin, r.Referer) {
		return ReasonOriginNotAllow
	}
	return ""
}

// IsExpired reports whether a key with the given expiry is expired at now.
// The boundary is inclusive: now >= expires_at is expired.
func IsExpired(expiresAt *time.Time, now time.Time) bool {
	return expiresAt != nil && !now.Before(*expiresAt)
}

// HasPermission applies the documented hierarchy delete ⊇ write ⊇ read.
func HasPermission(perms []string, required string) bool {
	// Functions scopes are exact and additive: legacy hierarchy alone never
	// authorizes execution, and a scope alone never replaces legacy access.
	legacy := ""
	switch required {
	case "functions:invoke":
		legacy = "write"
	case "functions:read-execution":
		legacy = "read"
	}
	if legacy != "" {
		for _, p := range perms {
			if p == required {
				return HasPermission(perms, legacy)
			}
		}
		return false
	}
	rank := map[string]int{"read": 1, "write": 2, "delete": 3}
	need, ok := rank[required]
	if !ok {
		return false
	}
	for _, p := range perms {
		if rank[p] >= need {
			return true
		}
	}
	return false
}

// IPAllowed reports whether ip matches any allowlist entry (exact address or
// CIDR). Unparseable inputs never match.
func IPAllowed(allowed []string, ip string) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, e := range allowed {
		if strings.Contains(e, "/") {
			p, err := netip.ParsePrefix(e)
			if err == nil && p.Masked().Contains(addr) {
				return true
			}
			continue
		}
		a, err := netip.ParseAddr(e)
		if err == nil && a.Unmap() == addr {
			return true
		}
	}
	return false
}

// OriginAllowed reports whether the request's Origin (or Referer when Origin
// is absent) host matches an allowlist entry.
func OriginAllowed(allowed []string, origin, referer string) bool {
	src := strings.TrimSpace(origin)
	if src == "null" {
		return false // opaque origin (sandboxed frame, file:): never matches
	}
	if src == "" {
		src = strings.TrimSpace(referer)
	}
	if src == "" || src == "null" {
		return false
	}
	u, err := url.Parse(src)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" || strings.HasPrefix(host, ".") {
		return false
	}
	for _, e := range allowed {
		if strings.HasPrefix(e, "*.") {
			base := e[2:]
			if strings.HasSuffix(host, "."+base) {
				return true
			}
			continue
		}
		if host == e {
			return true
		}
	}
	return false
}

var hostLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func validHostname(h string) bool {
	if len(h) == 0 || len(h) > 253 {
		return false
	}
	if h == "localhost" {
		return true
	}
	if _, err := netip.ParseAddr(h); err == nil {
		return true // literal IP hosts (e.g. 127.0.0.1) are matched exactly
	}
	labels := strings.Split(h, ".")
	if len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if !hostLabel.MatchString(l) {
			return false
		}
	}
	return true
}

// NormalizeDomains validates and canonicalises allowlist entries.
//
// Accepted forms: "example.com", "app.example.com", "*.example.com",
// "localhost", and the same with a leading "http://" or "https://" and/or a
// trailing "/" (both stripped). Rejected: ports, paths, query strings,
// wildcards other than a single leading "*.", bare "*" and empty entries.
// Output is lower-cased and de-duplicated, preserving order.
func NormalizeDomains(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, raw := range in {
		e := strings.ToLower(strings.TrimSpace(raw))
		if e == "" {
			continue
		}
		for _, s := range []string{"https://", "http://"} {
			e = strings.TrimPrefix(e, s)
		}
		e = strings.TrimSuffix(e, "/")
		e = strings.TrimSuffix(e, ".")
		if strings.ContainsAny(e, "/?#@: ") {
			return nil, fmt.Errorf("invalid domain %q: use a host name only, e.g. app.example.com or *.example.com (no port or path)", raw)
		}
		host := e
		if strings.HasPrefix(e, "*.") {
			host = e[2:]
		}
		if strings.Contains(host, "*") || !validHostname(host) || (strings.HasPrefix(e, "*.") && host == "localhost") {
			return nil, fmt.Errorf("invalid domain %q", raw)
		}
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	if len(out) > MaxAllowedDomains {
		return nil, fmt.Errorf("at most %d allowed domains", MaxAllowedDomains)
	}
	return out, nil
}

// NormalizeIPs validates and canonicalises IP / CIDR allowlist entries.
// Accepted: single IPv4/IPv6 addresses and IPv4/IPv6 CIDR prefixes. CIDRs are
// stored in masked form (192.168.1.7/24 → 192.168.1.0/24); IPv4-mapped IPv6
// addresses are stored as IPv4. Output is de-duplicated, preserving order.
func NormalizeIPs(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, raw := range in {
		e := strings.TrimSpace(raw)
		if e == "" {
			continue
		}
		var canon string
		if strings.Contains(e, "/") {
			p, err := netip.ParsePrefix(e)
			if err != nil {
				return nil, fmt.Errorf("invalid IP range %q (expected CIDR such as 192.168.1.0/24)", raw)
			}
			if p.Addr().Is4In6() {
				return nil, fmt.Errorf("invalid IP range %q: use IPv4 CIDR notation", raw)
			}
			canon = p.Masked().String()
		} else {
			a, err := netip.ParseAddr(e)
			if err != nil || a.Zone() != "" {
				return nil, fmt.Errorf("invalid IP address %q", raw)
			}
			canon = a.Unmap().String()
		}
		if !seen[canon] {
			seen[canon] = true
			out = append(out, canon)
		}
	}
	if len(out) > MaxAllowedIPs {
		return nil, fmt.Errorf("at most %d allowed IPs", MaxAllowedIPs)
	}
	return out, nil
}

// NormalizePermissions de-duplicates permissions, preserving order. Values
// are validated by the validator.
func NormalizePermissions(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, p := range in {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
