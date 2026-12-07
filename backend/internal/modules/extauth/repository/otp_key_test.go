package repository

import "testing"

func TestOTPKeyFoldsEmailCaseOnly(t *testing.T) {
	for in, want := range map[string]string{
		"A.User@Example.TEST":   "a.user@example.test",
		" a.user@example.test ": "a.user@example.test",
		"+252615000001":         "+252615000001",
	} {
		if got := otpKey(in); got != want {
			t.Fatalf("otpKey(%q) = %q, want %q", in, got, want)
		}
	}
}
