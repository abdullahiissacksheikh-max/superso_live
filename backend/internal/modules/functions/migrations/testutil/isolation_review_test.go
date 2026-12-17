package testutil

import (
	"strings"
	"testing"
)

func TestReviewChildClientOverridesCredentialDefaults(t *testing.T) {
	t.Setenv("PGPASSWORD", "inherited-synthetic-value-never-use")
	t.Setenv("PGPASSFILE", "/nonexistent-inherited-functions-passfile")
	t.Setenv("PGSERVICE", "inherited-synthetic-profile-never-use")
	cmd := Command("psql", "--version") // Inspect argv/env only; no process or profile is opened.
	seen := map[string]string{}
	for _, entry := range cmd.Env {
		k, v, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(k), "PG") {
			seen[k] = v
		}
	}
	if len(seen) != 2 || seen["PGPASSWORD"] != "functions-disposable-trust-fixture" || seen["PGPASSFILE"] != "/dev/null" {
		t.Fatal("isolated child did not override inherited/default PostgreSQL credential selection")
	}
}

func TestReviewPSQLIgnoresStartupProfilesAndNeverPrompts(t *testing.T) {
	for _, name := range []string{"psql", "/review-fixture/bin/psql"} {
		cmd := Command(name, "--version") // No process starts or startup file opens.
		safe, noPrompt := false, false
		for _, arg := range cmd.Args[1:] {
			if arg == "-X" || arg == "--no-psqlrc" {
				safe = true
			}
			if arg == "--no-password" {
				noPrompt = true
			}
		}
		if !safe || !noPrompt {
			t.Fatal("psql child can load a startup profile or prompt")
		}
	}
}
