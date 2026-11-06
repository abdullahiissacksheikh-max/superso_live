package policy

import (
	"testing"
	"time"
)

func TestPermissionMatrixFollowsDocumentedHierarchy(t *testing.T) {
	// docs/auth.md: write includes read; delete includes write and read.
	cases := []struct {
		perms                   []string
		read, write, deleteAllw bool
	}{
		{[]string{"read"}, true, false, false},
		{[]string{"write"}, true, true, false},
		{[]string{"delete"}, true, true, true},
		{[]string{"read", "write"}, true, true, false},
		{[]string{"read", "delete"}, true, true, true},
		{[]string{"write", "delete"}, true, true, true},
		{[]string{"read", "write", "delete"}, true, true, true},
		{[]string{}, false, false, false},
		{[]string{"admin"}, false, false, false},
	}
	for _, c := range cases {
		got := [3]bool{HasPermission(c.perms, "read"), HasPermission(c.perms, "write"), HasPermission(c.perms, "delete")}
		if got != [3]bool{c.read, c.write, c.deleteAllw} {
			t.Errorf("%v: got %v", c.perms, got)
		}
	}
	if HasPermission([]string{"delete"}, "superuser") {
		t.Error("unknown required permission must be denied")
	}
}

func TestExpiryBoundaryWithControlledClock(t *testing.T) {
	exp := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	if IsExpired(&exp, exp.Add(-time.Nanosecond)) {
		t.Error("just before expiry must be valid")
	}
	if !IsExpired(&exp, exp) {
		t.Error("exactly at expiry must be expired (now >= expires_at)")
	}
	if !IsExpired(&exp, exp.Add(time.Second)) {
		t.Error("after expiry must be expired")
	}
	if IsExpired(nil, exp.AddDate(100, 0, 0)) {
		t.Error("never-expiring key must stay valid")
	}
}

func TestIPAllowlist(t *testing.T) {
	allowed := []string{"203.0.113.7", "192.168.1.0/24", "2001:db8::/32"}
	for ip, want := range map[string]bool{
		"203.0.113.7":         true,  // exact
		"203.0.113.8":         false, // neighbour
		"192.168.1.0":         true,  // CIDR start
		"192.168.1.255":       true,  // CIDR end
		"192.168.2.1":         false, // out of range
		"::ffff:192.168.1.10": true,  // IPv4-mapped IPv6
		"2001:db8::1":         true,  // IPv6 CIDR
		"2001:db9::1":         false,
		"":                    false,
		"not-an-ip":           false,
	} {
		if got := IPAllowed(allowed, ip); got != want {
			t.Errorf("%q: got %v want %v", ip, got, want)
		}
	}
}

func TestOriginAllowlist(t *testing.T) {
	allowed := []string{"app.example.com", "*.example.org", "localhost"}
	for _, c := range []struct {
		origin, referer string
		want            bool
	}{
		{"https://app.example.com", "", true},
		{"http://app.example.com:8080", "", true}, // scheme and port ignored
		{"https://APP.example.com", "", true},     // case-insensitive
		{"https://evil.app.example.com", "", false},
		{"https://app.example.com.evil.com", "", false},
		{"https://example.com", "", false},
		{"https://a.example.org", "", true}, // wildcard subdomain
		{"https://x.y.example.org", "", true},
		{"https://example.org", "", false},          // wildcard does not include apex
		{"https://badexample.org", "", false},       // suffix without dot
		{"http://localhost:5173", "", true},         // dev origin
		{"", "https://app.example.com/page", true},  // referer fallback
		{"null", "", false},                         // opaque origin
		{"null", "https://app.example.com/", false}, // opaque origin never falls back to Referer
		{"https://.example.org", "", false},
		{"", "", false}, // no browser context → denied
		{"file:///x", "", false},
		{"ftp://app.example.com", "", false},
	} {
		if got := OriginAllowed(allowed, c.origin, c.referer); got != c.want {
			t.Errorf("origin=%q referer=%q: got %v want %v", c.origin, c.referer, got, c.want)
		}
	}
}

func TestNormalizeDomains(t *testing.T) {
	got, err := NormalizeDomains([]string{" https://App.Example.com/ ", "app.example.com", "*.example.org", "", "localhost"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"app.example.com", "*.example.org", "localhost"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%v", got)
		}
	}
	for _, bad := range []string{"*", "*.com", "app.example.com:8080", "app.example.com/path", "a.*.example.com", "exa mple.com", "user@example.com", "-bad.com", "*.localhost", "nodots"} {
		if _, err := NormalizeDomains([]string{bad}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestNormalizeIPs(t *testing.T) {
	got, err := NormalizeIPs([]string{" 192.168.1.7/24 ", "192.168.1.0/24", "::ffff:10.0.0.1", "2001:DB8::/32", ""})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"192.168.1.0/24", "10.0.0.1", "2001:db8::/32"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%v", got)
		}
	}
	for _, bad := range []string{"300.1.1.1", "192.168.1.0/33", "192.168.1", "abc", "10.0.0.1/abc", "fe80::1%eth0"} {
		if _, err := NormalizeIPs([]string{bad}); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestEvaluateOrderAndEmptyRestrictions(t *testing.T) {
	now := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	open := Key{Permissions: []string{"read"}, ProjectActive: true}
	if r := Evaluate(open, "read", Request{Now: now}); r != "" {
		t.Fatalf("empty restrictions = unrestricted, got %q", r)
	}
	if r := Evaluate(Key{Permissions: []string{"read"}, ExpiresAt: &past, ProjectActive: true}, "read", Request{Now: now}); r != ReasonExpired {
		t.Fatal(r)
	}
	if r := Evaluate(Key{Permissions: []string{"delete"}, ProjectActive: false}, "read", Request{Now: now}); r != ReasonProjectInactive {
		t.Fatal(r)
	}
	if r := Evaluate(open, "write", Request{Now: now}); r != ReasonPermission {
		t.Fatal(r)
	}
	ipKey := Key{Permissions: []string{"read"}, AllowedIPs: []string{"10.0.0.0/8"}, ProjectActive: true}
	if r := Evaluate(ipKey, "read", Request{ClientIP: "11.0.0.1", Now: now}); r != ReasonIPNotAllowed {
		t.Fatal(r)
	}
	domKey := Key{Permissions: []string{"read"}, AllowedDomains: []string{"app.example.com"}, ProjectActive: true}
	if r := Evaluate(domKey, "read", Request{Origin: "https://other.com", Now: now}); r != ReasonOriginNotAllow {
		t.Fatal(r)
	}
}
