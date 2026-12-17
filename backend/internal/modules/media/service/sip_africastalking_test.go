package service_test

// AT Voice carrier integration test.
// Requires separately approved sandbox scope. Never print provider bodies,
// phone numbers or carrier session identifiers in test evidence.

import (
	"context"
	"flag"
	"os"
	"superso.io/core/internal/testsupport/providercheck"
	"testing"

	service "superso.io/core/internal/modules/media/service"
)

// TestMapATEventToSIPEvent covers the callSessionState → SIP event mapping.
func TestMapATEventToSIPEvent(t *testing.T) {
	cases := []struct {
		state string
		want  string
	}{
		{"Ringing", "ringing"},
		{"ringing", "ringing"},
		{"Active", "connected"},
		{"active", "connected"},
		{"Completed", "ended"},
		{"CallEnded", "ended"},
		{"callended", "ended"},
		{"Failed", "failed"},
		{"Rejected", "failed"},
		{"Busy", "failed"},
		{"NoAnswer", "failed"},
		{"unknown", ""},
		{"", ""},
	}
	for _, c := range cases {
		got := service.MapATEventToSIPEvent(c.state)
		if got != c.want {
			t.Errorf("MapATEventToSIPEvent(%q) = %q, want %q", c.state, got, c.want)
		}
	}
}

// TestATVoiceConfigIsConfigured verifies credential presence detection.
func TestATVoiceConfigIsConfigured(t *testing.T) {
	t.Setenv("AFRICAS_TALKING_API_KEY", "")
	t.Setenv("AFRICAS_TALKING_USERNAME", "")
	cfg := service.ATVoiceConfig{}
	if cfg.IsConfigured() {
		t.Error("empty config should not be configured")
	}

	t.Setenv("AFRICAS_TALKING_API_KEY", "key")
	t.Setenv("AFRICAS_TALKING_USERNAME", "user")
	cfg2 := service.ATVoiceConfig{APIKey: "key", Username: "user"}
	if !cfg2.IsConfigured() {
		t.Error("key+username config should be configured")
	}
}

var voiceApproval = flag.Bool("approved-voice-test", false, "separately authorized AT Voice sandbox dial")

// TestATVoiceSandboxDial makes a real call to the AT sandbox endpoint.
// Skipped when AFRICAS_TALKING_API_KEY or AFRICAS_TALKING_USERNAME is not set.
// Verify the named account and sandbox opt-in before calling the shared endpoint.
func TestATVoiceSandboxDial(t *testing.T) {
	if !*voiceApproval {
		t.Skip("requires separate AT Voice sandbox dial authorization and -approved-voice-test")
	}
	if !providercheck.ExactRun(*voiceApproval, "^TestATVoiceSandboxDial$") {
		t.Fatal("provider test requires the exact approved selector and -count=1")
	}
	apiKey := os.Getenv("AFRICAS_TALKING_API_KEY")
	username := os.Getenv("AFRICAS_TALKING_USERNAME")
	if apiKey == "" || username == "" {
		t.Fatal("AFRICAS_TALKING_API_KEY and AFRICAS_TALKING_USERNAME not set; run via infisical")
	}
	if os.Getenv("AFRICAS_TALKING_SANDBOX") != "true" {
		t.Fatal("AFRICAS_TALKING_SANDBOX not set to 'true'; refused")
	}

	if username != "sandbox" {
		t.Fatal("not the carrier's sandbox account; a dial would be a real, billable call")
	}

	cfg := service.ATVoiceConfig{
		APIKey:   apiKey,
		Username: username,
		CallerID: os.Getenv("AFRICAS_TALKING_CALLER_ID"),
		Sandbox:  true,
	}
	if !cfg.IsConfigured() {
		t.Fatal("AT config not configured")
	}

	ctx := context.Background()
	// AT sandbox with username "sandbox" is the standard test mode — the sandbox
	// endpoint returns test responses without initiating real calls.
	sessionID, err := service.DialViaAfricasTalkingExported(ctx, cfg, "+254711000001")
	if err != nil || sessionID == "" {
		t.Fatal("sandbox did not acknowledge the synthetic call")
	}
}
