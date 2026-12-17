package main

import (
	"strings"
	"testing"
)

func TestApplicationMigrationCatalogOrderAndUniqueness(t *testing.T) {
	catalog := applicationMigrations()
	seen := map[string]bool{}
	auth5, ext4 := -1, -1
	for i, m := range catalog {
		if m.Name == "" || m.SQL == "" || seen[m.Name] {
			t.Fatalf("invalid or duplicate canonical migration %q", m.Name)
		}
		seen[m.Name] = true
		if strings.HasPrefix(m.Name, "auth_005") {
			auth5 = i
		}
		if strings.HasPrefix(m.Name, "extauth_004") {
			ext4 = i
		}
	}
	if auth5 < 0 || ext4 < 0 || auth5 <= ext4 {
		t.Fatal("fresh database auth OTP dependency order changed")
	}
	positions := map[string]int{}
	for i, m := range catalog {
		positions[m.Name] = i
	}
	intent, hasIntent := positions["dashboardmanagement_001_owner_intents"]
	origin, hasOrigin := positions["managementauth_002_grant_origin"]
	coordinator, hasCoordinator := positions["management_002_physical_commit_fence"]
	if !hasIntent || !hasOrigin || !hasCoordinator || intent <= origin || intent <= coordinator {
		t.Fatal("dashboard intent dependency order missing")
	}
	if !seen["management_002_physical_commit_fence"] {
		t.Fatal("management physical commit fence missing")
	}
}

func TestStartupCatalogMatchesPreflight(t *testing.T) {
	t.Setenv("FUNCTIONS_CONTROL_PLANE_ENABLED", "false")
	base := startupMigrations(functionsControlEnabled())
	t.Setenv("FUNCTIONS_CONTROL_PLANE_ENABLED", "true")
	full := startupMigrations(functionsControlEnabled())
	if len(full) != len(base)+10 {
		t.Fatalf("review optional migrations before changing catalog: %d", len(full)-len(base))
	}
	seen := map[string]bool{}
	for i, m := range full {
		if seen[m.Name] || m.Name == "" || m.SQL == "" || strings.HasPrefix(m.Name, "functions_011") {
			t.Fatal(m.Name)
		}
		seen[m.Name] = true
		if i < len(base) && (base[i].Name != m.Name || base[i].SQL != m.SQL) {
			t.Fatal("core catalog drift")
		}
	}
	if !seen["storage_003_upload_intents"] || full[len(full)-1].Name != "functions_010_version_signed_identity" {
		t.Fatal("unexpected catalog")
	}
}
