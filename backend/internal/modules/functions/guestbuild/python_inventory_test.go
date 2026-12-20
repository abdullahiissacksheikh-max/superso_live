package guestbuild

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pip --target may create an empty deps directory even with no dependencies.
// The SBOM consumer requires an array and rejects null as unknown inventory.
func TestPythonEmptyInventory(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	lock := filepath.Join(src, "requirements.txt")
	put := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(lock, "# No dependencies.\n")
	check := func() {
		t.Helper()
		packages, err := afterPython(src, dst)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(sortedPackages(packages))
		if err != nil || string(raw) != "[]" {
			t.Fatalf("empty inventory = %s, error %v", raw, err)
		}
	}
	check()
	deps := filepath.Join(dst, "deps")
	if err := os.Mkdir(deps, 0700); err != nil {
		t.Fatal(err)
	}
	check()
	put(lock, "example==1.0 --hash=sha256:"+strings.Repeat("a", 64)+"\n")
	if _, err := afterPython(src, dst); !errors.Is(err, ErrDependency) {
		t.Fatal("missing package was accepted")
	}
	put(lock, "")
	dist := filepath.Join(deps, "example-1.0.dist-info")
	if err := os.Mkdir(dist, 0700); err != nil {
		t.Fatal(err)
	}
	put(filepath.Join(dist, "METADATA"), "Name: example\nVersion: 1.0\n")
	if _, err := afterPython(src, dst); !errors.Is(err, ErrDependency) {
		t.Fatal("unexpected package was accepted")
	}
}
