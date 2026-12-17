package testutil

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
)

var fixtureVersionTools = [...]string{"initdb", "pg_ctl", "pg_dump", "psql", "createdb", "postgres"}

// Exact patch release, not a major-version directory assumption. Distribution
// suffixes are bounded single parenthesized ASCII descriptions, never a second
// version token, additional line, control sequence or raw diagnostic.
func validFixtureToolVersion(tool string, raw []byte) bool {
	known := false
	for _, name := range fixtureVersionTools {
		if tool == name {
			known = true
			break
		}
	}
	if !known || len(raw) == 0 || len(raw) > 512 || !bytes.HasSuffix(raw, []byte("\n")) || bytes.Count(raw, []byte("\n")) != 1 {
		return false
	}
	text := string(raw[:len(raw)-1])
	for _, c := range []byte(text) {
		if c < 0x20 || c > 0x7e {
			return false
		}
	}
	prefix := tool + " (PostgreSQL) 16.13"
	if text == prefix {
		return true
	}
	if !strings.HasPrefix(text, prefix+" (") || !strings.HasSuffix(text, ")") {
		return false
	}
	suffix := strings.TrimSuffix(strings.TrimPrefix(text, prefix+" ("), ")")
	return len(suffix) > 0 && len(suffix) <= 200 && strings.TrimSpace(suffix) == suffix && !strings.ContainsAny(suffix, "()")
}

// The caller supplies only explicitly selected strict-mode paths. An injected
// function makes pure tests possible without invoking tools or creating clusters.
func verifyFixtureToolVersions(tools map[string]string, version func(string) ([]byte, error)) error {
	if len(tools) != len(fixtureVersionTools) || version == nil {
		return errors.New("fixture tool selection unavailable")
	}
	for _, name := range fixtureVersionTools {
		path := tools[name]
		if !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Dir(path) != controlledPostgresBin() || filepath.Base(path) != name {
			return errors.New("fixture tool selection mismatch")
		}
	}
	for _, name := range fixtureVersionTools {
		raw, err := version(tools[name])
		if err != nil || !validFixtureToolVersion(name, raw) {
			return errors.New("fixture tool version mismatch")
		}
	}
	return nil
}
