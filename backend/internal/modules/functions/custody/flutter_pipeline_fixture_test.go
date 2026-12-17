package custody

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// runFlutterCandidate installs ONLY an archive built from the authoritative
// local package allowlist into an external app. Offline resolution reuses the
// already installed toolkit cache; no pub.dev publication/provider call occurs.
func runFlutterCandidate(t *testing.T, ctx context.Context, root, work string, input []byte) string {
	t.Helper()
	userHome, e := os.UserHomeDir()
	if e != nil {
		t.Fatal(e)
	}
	stage := filepath.Join(work, "flutter-stage")
	if e := os.MkdirAll(stage, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.CopyFS(filepath.Join(stage, "lib"), os.DirFS(filepath.Join(root, "superso_flutter_sdk", "lib"))); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"pubspec.yaml", "README.md", "CHANGELOG.md", "LICENSE"} {
		b, e := os.ReadFile(filepath.Join(root, "superso_flutter_sdk", name))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(stage, name), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	run := func(dir string, inject bool, name string, args ...string) []byte {
		t.Helper()
		c := exec.CommandContext(ctx, name, args...)
		c.Dir = dir
		c.Env = []string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + work, "PUB_CACHE=" + filepath.Join(userHome, ".pub-cache"), "COPYFILE_DISABLE=1", "CI=true", "FLUTTER_SUPPRESS_ANALYTICS=true", "DART_DISABLE_ANALYTICS=true"}
		if inject {
			c.Env = append(c.Env, "FUNCTIONS_FIXTURE_INPUT="+string(input))
		}
		out, e := c.CombinedOutput()
		if e != nil {
			// Configuration is injected only after static package resolution/analyzer.
			// Never persist runtime output, which could contain unexpected SDK details.
			if !inject {
				os.WriteFile(filepath.Join(work, "flutter-preflight-failure.log"), out, 0600)
			}
			if inject {
				var values map[string]string
				json.Unmarshal(input, &values)
				for _, line := range splitFixtureLines(out) {
					var event map[string]any
					if json.Unmarshal(line, &event) == nil && event["type"] == "error" {
						message, _ := event["error"].(string)
						for _, value := range values {
							if value != "" {
								message = strings.ReplaceAll(message, value, "[fixture value redacted]")
							}
						}
						if len(message) > 1000 {
							message = message[:1000]
						}
						t.Log("sanitized external Flutter failure:", message)
					}
				}
			}
			t.Fatalf("trusted external Flutter fixture failed at %s (runtime output suppressed): %v", name, e)
		}
		return out
	}
	archive := filepath.Join(work, "superso_flutter_sdk-candidate.tar.gz")
	run(stage, false, "tar", "-czf", archive, "--format=ustar", "--no-xattrs", "--no-acls", "lib", "pubspec.yaml", "README.md", "CHANGELOG.md", "LICENSE")
	candidate := filepath.Join(work, "flutter-candidate")
	external := filepath.Join(work, "flutter-external")
	for _, dir := range []string{candidate, filepath.Join(external, "test")} {
		if e := os.MkdirAll(dir, 0700); e != nil {
			t.Fatal(e)
		}
	}
	// This is our own just-created allowlisted archive, never an untrusted upload.
	packed, e := os.ReadFile(archive)
	if e != nil {
		t.Fatal(e)
	}
	if e = validateFlutterCandidateArchive(packed); e != nil {
		t.Fatal("candidate archive is outside exact source allowlist", e)
	}
	run(candidate, false, "tar", "-xzf", archive)
	pubspec := "name: functions_external_candidate\npublish_to: none\nenvironment:\n  sdk: '>=3.3.0 <4.0.0'\ndependencies:\n  flutter:\n    sdk: flutter\n  superso_flutter_sdk:\n    path: ../flutter-candidate\ndev_dependencies:\n  flutter_test:\n    sdk: flutter\n"
	if e := os.WriteFile(filepath.Join(external, "pubspec.yaml"), []byte(pubspec), 0600); e != nil {
		t.Fatal(e)
	}
	source, e := os.ReadFile(filepath.Join(root, "local", "engineering-tools", "functions-flutter-candidate.dart"))
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(external, "test", "functions_native_test.dart"), source, 0600); e != nil {
		t.Fatal(e)
	}
	run(external, false, "flutter", "--no-version-check", "pub", "get", "--offline")
	run(external, false, "flutter", "--no-version-check", "analyze", "--no-pub")
	out := run(external, true, "flutter", "--no-version-check", "test", "--no-pub", "--reporter", "json")
	// Exit0 alone is not a verified test result: require the framework's done event.
	done := false
	for _, line := range splitFixtureLines(out) {
		var event struct {
			Type    string `json:"type"`
			Success bool   `json:"success"`
		}
		if json.Unmarshal(line, &event) == nil && event.Type == "done" && event.Success {
			done = true
		}
	}
	if !done {
		t.Fatal("Flutter fixture returned no successful framework completion")
	}
	b, e := os.ReadFile(archive)
	if e != nil {
		t.Fatal(e)
	}
	return digest(b)
}
func splitFixtureLines(raw []byte) [][]byte {
	var out [][]byte
	start := 0
	for i, b := range raw {
		if b == '\n' {
			out = append(out, raw[start:i])
			start = i + 1
		}
	}
	if start < len(raw) {
		out = append(out, raw[start:])
	}
	return out
}

// Verify the exact local candidate archive BEFORE invoking extraction. This
// rejects macOS resource-fork sidecars, links and unrelated package material.
func validateFlutterCandidateArchive(raw []byte) error {
	invalid := errors.New("invalid candidate package archive")
	if len(raw) < 1 || len(raw) > 32<<20 {
		return invalid
	}
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	if e != nil {
		return invalid
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	seen := map[string]bool{}
	var total int64
	allowed := map[string]bool{"pubspec.yaml": true, "README.md": true, "CHANGELOG.md": true, "LICENSE": true}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return invalid
		}
		name := strings.TrimSuffix(h.Name, "/")
		if name == "" || path.Clean(name) != name || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || seen[name] {
			return invalid
		}
		seen[name] = true
		for _, part := range strings.Split(name, "/") {
			if strings.HasPrefix(part, ".") {
				return invalid
			}
		}
		if len(h.Xattrs) != 0 {
			return invalid
		}
		for key := range h.PAXRecords {
			if strings.Contains(key, "xattr") {
				return invalid
			}
		}
		if h.Typeflag == tar.TypeDir {
			if name != "lib" && !strings.HasPrefix(name, "lib/") {
				return invalid
			}
			continue
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			return invalid
		}
		if !allowed[name] && !(strings.HasPrefix(name, "lib/") && strings.HasSuffix(name, ".dart")) {
			return invalid
		}
		if h.Size < 0 || h.Size > 16<<20 || total > 64<<20-h.Size {
			return invalid
		}
		total += h.Size
		if _, e = io.Copy(io.Discard, tr); e != nil {
			return invalid
		}
	}
	if !seen["lib/superso_flutter_sdk.dart"] {
		return invalid
	}
	for name := range allowed {
		if !seen[name] {
			return invalid
		}
	}
	return nil
}
