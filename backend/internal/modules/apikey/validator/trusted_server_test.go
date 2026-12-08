package validator

import "testing"

func TestValidateTrustedServer(t *testing.T) {
	orig := TrustedProxiesConfigured
	defer func() { TrustedProxiesConfigured = orig }()
	proxies := true
	TrustedProxiesConfigured = func() bool { return proxies }

	cases := []struct {
		name         string
		trusted      bool
		ips, domains []string
		want         string
	}{
		{"not trusted", false, nil, []string{"a.example.com"}, ""},
		{"public v4", true, []string{"203.0.113.7"}, nil, ""},
		{"public v6 range", true, []string{"2001:db8::/32"}, nil, ""},
		{"no ips", true, nil, nil, CodeTrustedIPsRequired},
		{"domains", true, []string{"203.0.113.7"}, []string{"a.example.com"}, CodeTrustedDomainsNotAllowed},
		{"10/8", true, []string{"10.0.0.1"}, nil, CodeTrustedIPNotPublic},
		{"172.16/12", true, []string{"172.20.0.0/16"}, nil, CodeTrustedIPNotPublic},
		{"192.168/16", true, []string{"192.168.1.1"}, nil, CodeTrustedIPNotPublic},
		{"loopback", true, []string{"127.0.0.1"}, nil, CodeTrustedIPNotPublic},
		{"link-local", true, []string{"169.254.1.1"}, nil, CodeTrustedIPNotPublic},
		{"v6 loopback", true, []string{"::1"}, nil, CodeTrustedIPNotPublic},
		{"ula", true, []string{"fd12::1"}, nil, CodeTrustedIPNotPublic},
		{"v6 link-local", true, []string{"fe80::/64"}, nil, CodeTrustedIPNotPublic},
		{"any v4", true, []string{"0.0.0.0/0"}, nil, CodeTrustedIPNotPublic},
		{"any v6", true, []string{"::/0"}, nil, CodeTrustedIPNotPublic},
		{"broad range containing private", true, []string{"8.0.0.0/4"}, nil, CodeTrustedIPNotPublic},
	}
	for _, c := range cases {
		got := ""
		if err := ValidateTrustedServer(c.trusted, c.domains, c.ips); err != nil {
			got = err.Code
		}
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
	proxies = false
	if err := ValidateTrustedServer(true, nil, []string{"203.0.113.7"}); err == nil || err.Code != CodeTrustedProxiesNotConfigured {
		t.Fatalf("proxies unset: got %v", err)
	}
}
