package main

import "testing"

func TestCredentialDir(t *testing.T) {
	dir, stage, ok := credentialDir("")
	if !ok || dir != "/run/credentials/superso-artifact-scan.service" || stage != "" || dir+"/"+"config.json" != "/run/credentials/superso-artifact-scan.service/config.json" {
		t.Fatal("absent CREDENTIALS_DIRECTORY must keep the staging default path")
	}
	for _, bad := range []string{
		"/run/credentials/superso-artifact-verify.service",
		"/run/credentials/superso-artifact-scan-prod.service",
		"/run/credentials/superso-artifact-scan.service/",
		"/run/credentials/x/../superso-artifact-scan.service",
		"run/credentials/superso-artifact-scan.service",
		"/tmp/superso-artifact-scan.service",
	} {
		if _, _, ok := credentialDir(bad); ok {
			t.Fatalf("accepted %q", bad)
		}
	}
	if s, ok := scanUnit("/run/credentials/superso-artifact-scan-production.service"); !ok || s != "production" {
		t.Fatal("production-like unit name")
	}
	if s, ok := scanUnit("/run/credentials/superso-artifact-scan.service"); !ok || s != "" {
		t.Fatal("staging default unit name")
	}
	// A well-formed name is still refused when the directory does not resolve
	// to itself (missing or reached through a symlink).
	if _, _, ok := credentialDir("/run/credentials/superso-artifact-scan-production.service"); ok {
		t.Fatal("unresolved credentials directory accepted")
	}
	if !stageBound("", "staging") || stageBound("", "production") || stageBound("", "development") || !stageBound("production", "production") || stageBound("production", "staging") {
		t.Fatal("stage binding")
	}
}
