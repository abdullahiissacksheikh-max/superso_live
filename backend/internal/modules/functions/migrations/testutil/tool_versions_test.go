package testutil

// AUTHORED NOT RUN. All version results are in-memory; no tool, cluster,
// provider, command helper or environment lookup is invoked.
import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFixturePG04ExactVersionAndDistributionSuffix(t *testing.T) {
	for _, name := range fixtureVersionTools {
		for _, suffix := range []string{"", " (Homebrew)", " (Ubuntu 16.13-1.pgdg24.04+1)"} {
			if !validFixtureToolVersion(name, []byte(name+" (PostgreSQL) 16.13"+suffix+"\n")) {
				t.Fatal("exact version denied", name, suffix)
			}
		}
	}
}
func TestFixturePG04RejectsDriftAndMalformedVersions(t *testing.T) {
	for _, name := range fixtureVersionTools {
		for _, text := range []string{
			name + " (PostgreSQL) 16.12\n", name + " (PostgreSQL) 16.14\n", name + " (PostgreSQL) 16.130\n", name + " (PostgreSQL) 17.13\n",
			name + " (PostgreSQL) 16.13beta1\n", name + " (PostgreSQL) 16.13 arbitrary\n", name + " (PostgreSQL) 16.13 ()\n",
			name + " (PostgreSQL) 16.13 (suffix)\nextra\n", name + " (PostgreSQL) 16.13\r\n", name + " (PostgreSQL) 16.13 (\x1b[0m)\n",
			name + " (PostgreSQL) 16.13 (" + strings.Repeat("x", 201) + ")\n", name + " (PostgreSQL) 16.13", name + " (PostgreSQL) 16.13 (nested(suffix))\n",
		} {
			if validFixtureToolVersion(name, []byte(text)) {
				t.Fatal("malformed/drifting version accepted", name)
			}
		}
		if validFixtureToolVersion(name, []byte("foreign (PostgreSQL) 16.13\n")) {
			t.Fatal("foreign tool accepted")
		}
	}
	if validFixtureToolVersion("unknown", []byte("unknown (PostgreSQL) 16.13\n")) {
		t.Fatal("unknown tool accepted")
	}
}
func strictSyntheticTools() map[string]string {
	tools := map[string]string{}
	for _, name := range fixtureVersionTools {
		tools[name] = filepath.Join(controlledPostgresBin(), name)
	}
	return tools
}
func TestFixturePG04ChecksAllToolsIncludingPostgres(t *testing.T) {
	tools := strictSyntheticTools()
	calls := []string{}
	err := verifyFixtureToolVersions(tools, func(path string) ([]byte, error) {
		name := filepath.Base(path)
		calls = append(calls, name)
		return []byte(name + " (PostgreSQL) 16.13 (synthetic)\n"), nil
	})
	if err != nil || !reflect.DeepEqual(calls, fixtureVersionTools[:]) {
		t.Fatal("all-tools version preflight", err, calls)
	}
}
func TestFixturePG04MissingOrWrongSelectionRunsNoTools(t *testing.T) {
	for _, kind := range []string{"missing-postgres", "extra", "foreign-path", "wrong-basename"} {
		t.Run(kind, func(t *testing.T) {
			tools := strictSyntheticTools()
			switch kind {
			case "missing-postgres":
				delete(tools, "postgres")
			case "extra":
				tools["foreign"] = "/synthetic/foreign"
			case "foreign-path":
				tools["psql"] = "/synthetic/psql"
			case "wrong-basename":
				tools["postgres"] = filepath.Join(controlledPostgresBin(), "pg_ctl")
			}
			calls := 0
			err := verifyFixtureToolVersions(tools, func(string) ([]byte, error) { calls++; return nil, nil })
			if err == nil || calls != 0 {
				t.Fatal("invalid selection invoked tool", err, calls)
			}
		})
	}
}
func TestFixturePG04FirstVersionFailureStopsBeforeLaterTools(t *testing.T) {
	for _, kind := range []string{"drift", "missing", "raw-diagnostic"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			err := verifyFixtureToolVersions(strictSyntheticTools(), func(path string) ([]byte, error) {
				calls++
				if calls == 2 {
					switch kind {
					case "drift":
						return []byte("pg_ctl (PostgreSQL) 16.12\n"), nil
					case "missing":
						return nil, errors.New("synthetic private failure")
					case "raw-diagnostic":
						return []byte("synthetic private diagnostic"), nil
					}
				}
				return []byte(filepath.Base(path) + " (PostgreSQL) 16.13\n"), nil
			})
			if err == nil || calls != 2 || strings.Contains(err.Error(), "private") {
				t.Fatal("failure did not stop/sanitize", err, calls)
			}
		})
	}
}
