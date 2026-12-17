package testutil

import (
	"os"
	"strings"
	"testing"
)

func TestCommandPinsPrivatePostgresLocale(t *testing.T) {
	for _, inherited := range []string{"", "invalid_fixture_locale"} {
		name := "invalid"
		if inherited == "" {
			name = "unset"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("LC_ALL", inherited)
			if inherited == "" {
				if err := os.Unsetenv("LC_ALL"); err != nil {
					t.Fatal("fixture could not unset child test locale")
				}
			}
			// Inspect the command only; do not start a database or shell.
			cmd := Command("pg_ctl", "--version")
			count := 0
			for _, entry := range cmd.Env {
				key, value, _ := strings.Cut(entry, "=")
				if strings.EqualFold(key, "LC_ALL") {
					count++
					if value != "C" {
						t.Fatal("owned child inherited a nondeterministic locale")
					}
				}
			}
			if count != 1 {
				t.Fatal("owned child must have exactly one locale selection")
			}
			if value, present := os.LookupEnv("LC_ALL"); present != (inherited != "") || present && value != inherited {
				t.Fatal("constructing the child changed its parent environment")
			}
		})
	}
}
