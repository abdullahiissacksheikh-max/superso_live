package model

import "testing"

func TestCanonicalPhone(t *testing.T) {
	for input, want := range map[string]string{
		"+252611234567":      "+252611234567",
		"+252 (61) 123-4567": "+252611234567",
		"+1.415.555.0123":   "+14155550123",
		"+252611234567 ":     "+252611234567",
	} {
		got, ok := CanonicalPhone(input)
		if !ok || got != want {
			t.Fatalf("CanonicalPhone(%q) = %q, %v; want %q", input, got, ok, want)
		}
	}
	for _, input := range []string{"", "0611234567", "252611234567", "+0252611234567", "+1x23", " +252611234567", "+1234567890123456"} {
		if got, ok := CanonicalPhone(input); ok {
			t.Fatalf("CanonicalPhone(%q) unexpectedly accepted %q", input, got)
		}
	}
}
