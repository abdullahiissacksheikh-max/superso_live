package model

import "testing"

func TestValidRedirectURL(t *testing.T) {
	for _, ok := range []string{"https://app.example.com/auth/callback", "http://localhost:3000/cb", "http://127.0.0.1/cb", "com.example.app://callback"} {
		if !ValidRedirectURL(ok) {
			t.Errorf("rejected %q", ok)
		}
	}
	for _, bad := range []string{"", "http://example.com/cb", "https://*.example.com", "https://a@example.com", "https://example.com/cb#x", "javascript:alert(1)", "data:text/html,x", "file:///etc/passwd", "myapp://cb", "//example.com", "https://"} {
		if ValidRedirectURL(bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}
