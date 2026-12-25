package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"testing"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestSelectRole(t *testing.T) {
	// The previous fixed staging unit directories select the same roles.
	for dir, want := range map[string]string{
		"/run/credentials/superso-artifact-verify.service":   roleVerify,
		"/run/credentials/superso-artifact-manifest.service": roleManifest,
		"/run/credentials/superso-artifact-workload.service": roleWorkload,
		"/run/credentials/superso-artifact-intake.service":   roleIntake,
		"/run/credentials/superso-artifact-observe.service":  roleObserve,
	} {
		role, stage, ok := selectRole(dir)
		if !ok || role != want || stage != "" {
			t.Fatalf("legacy %s: %q %q %v", dir, role, stage, ok)
		}
	}
	role, stage, ok := selectRole("/run/credentials/superso-artifact-intake-production.service")
	if !ok || role != roleIntake || stage != "production" {
		t.Fatal("production intake unit")
	}
	for _, dir := range []string{
		"",
		"/run/credentials/superso-artifact-scan.service",
		"/run/credentials/superso-artifact-verify-prod.service",
		"/run/credentials/superso-artifact-verify.service/",
		"/run/credentials/x/../superso-artifact-verify.service",
		"run/credentials/superso-artifact-verify.service",
		"/etc/credentials/superso-artifact-verify.service",
	} {
		if _, _, ok := selectRole(dir); ok {
			t.Fatalf("accepted %q", dir)
		}
	}
	if !unitScope("", "staging") || unitScope("", "production") || unitScope("", "development") || !unitScope("production", "production") || unitScope("production", "staging") || !unitScope("staging", "staging") {
		t.Fatal("unit scope")
	}
}

func TestIntakeRuntimeRoot(t *testing.T) {
	c, _, _, _ := testRoles(t)
	pub, _, _ := ed25519.GenerateKey(nil)
	base := intakeConfig{Public: c, CoreUID: uint32(os.Geteuid() + 1), Observer: pub}
	if !base.valid() {
		t.Fatal("fixture")
	}
	if r, ok := base.root(); !ok || r != "/run/superso-artifact-review" || sp.ReviewSocketPath(r) != "/run/superso-artifact-review/request.sock" {
		t.Fatal("absent RuntimeRoot must keep the staging default")
	}
	// Byte compatibility: an existing intake.json without the field still
	// round-trips exactly, and the field is never emitted when absent.
	raw, e := json.Marshal(base)
	if e != nil || bytes.Contains(raw, []byte("RuntimeRoot")) {
		t.Fatal("RuntimeRoot emitted when absent")
	}
	var back intakeConfig
	if !exact(raw, &back) || !back.valid() {
		t.Fatal("legacy intake.json no longer exact")
	}
	prod := base
	prod.Public.Stage = "production"
	// Production without RuntimeRoot fails closed instead of using the
	// staging runtime root.
	if prod.valid() {
		t.Fatal("production accepted the unscoped staging root by default")
	}
	prod.RuntimeRoot = "/run/superso-artifact-review-production"
	if !prod.valid() {
		t.Fatal("production-like configuration refused")
	}
	if r, _ := prod.root(); sp.ReviewSocketPath(r) != "/run/superso-artifact-review-production/request.sock" {
		t.Fatal("production socket")
	}
	raw, _ = json.Marshal(prod)
	if !exact(raw, &back) || back.RuntimeRoot != prod.RuntimeRoot {
		t.Fatal("production round trip")
	}
	for _, bad := range []string{
		"run/superso-artifact-review-production",
		"/run/superso-artifact-review-production/../superso-artifact-review",
		"/run/superso-artifact-review-production/",
		"/tmp/superso-artifact-review-production",
		"/run/superso-artifact-review-prod",
		"/run/superso-artifact-review-staging",
		"/run/other",
	} {
		q := prod
		q.RuntimeRoot = bad
		if q.valid() {
			t.Fatalf("accepted %q", bad)
		}
	}
	// The unscoped root serves only staging.
	q := prod
	q.RuntimeRoot = "/run/superso-artifact-review"
	if q.valid() {
		t.Fatal("production accepted the unscoped root")
	}
	q = base
	q.RuntimeRoot = "/run/superso-artifact-review"
	if !q.valid() {
		t.Fatal("explicit staging default root")
	}
}
