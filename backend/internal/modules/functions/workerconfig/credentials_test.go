//go:build linux || darwin

package workerconfig

// AUTHORED NOT RUN. Every payload is synthetic; no actual role credentials,
// provider, process, network, module/compiler or external tool is used.
import (
	"bytes"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func syntheticCredentialRoot(t *testing.T) (*os.Root, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root, dir
}

func TestRoleCredentialExactBoundsAndOwnedBytes(t *testing.T) {
	for _, mode := range []os.FileMode{0400, 0600} {
		root, dir := syntheticCredentialRoot(t)
		raw := bytes.Repeat([]byte{'x'}, roleCredentialMaxBytes)
		path := filepath.Join(dir, "worker.key")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		got, err := readRoleCredential(root, "worker.key", uint32(os.Geteuid()), len(raw))
		if err != nil || !bytes.Equal(got, raw) || cap(got) != len(got) {
			t.Fatal("synthetic exact bound denied")
		}
		clear(got)
		if raw[0] != 'x' {
			t.Fatal("borrowed source bytes")
		}
	}
}

func TestRoleCredentialRejectsUnsafeNamesAndConfiguration(t *testing.T) {
	root, _ := syntheticCredentialRoot(t)
	for _, name := range []string{"", ".", "..", "../outside", "/absolute", "a/b", "a\\b", "line\nname", "nul\x00name", "é", string(bytes.Repeat([]byte{'a'}, 65))} {
		if got, err := readRoleCredential(root, name, uint32(os.Geteuid()), 1); err != errRoleCredential || got != nil {
			t.Fatal("unsafe name accepted")
		}
	}
	for _, limit := range []int{0, -1, roleCredentialMaxBytes + 1, int(^uint(0) >> 1)} {
		if got, err := readRoleCredential(root, "key", uint32(os.Geteuid()), limit); err != errRoleCredential || got != nil {
			t.Fatal("invalid bound accepted")
		}
	}
	if got, err := readRoleCredential(nil, "key", uint32(os.Geteuid()), 1); err != errRoleCredential || got != nil {
		t.Fatal("nil root")
	}
	if got, err := readRoleCredential(root, "key", uint32(os.Geteuid())^1, 1); err != errRoleCredential || got != nil {
		t.Fatal("wrong expected owner")
	}
}

func TestRoleCredentialDeniesSpecialAliasesAndPublicModes(t *testing.T) {
	for _, kind := range []string{"symlink", "fifo", "directory", "hardlink", "public", "group", "executable", "empty", "oversize", "missing"} {
		t.Run(kind, func(t *testing.T) {
			root, dir := syntheticCredentialRoot(t)
			path := filepath.Join(dir, "credential")
			var err error
			switch kind {
			case "symlink":
				target := filepath.Join(t.TempDir(), "synthetic-target")
				if err = os.WriteFile(target, []byte("synthetic"), 0600); err == nil {
					err = os.Symlink(target, path)
				}
			case "fifo":
				err = syscall.Mkfifo(path, 0600)
			case "directory":
				err = os.Mkdir(path, 0700)
			case "hardlink":
				target := filepath.Join(dir, "synthetic-original")
				if err = os.WriteFile(target, []byte("synthetic"), 0600); err == nil {
					err = os.Link(target, path)
				}
			case "public", "group", "executable":
				err = os.WriteFile(path, []byte("synthetic"), 0600)
				mode := os.FileMode(0644)
				if kind == "group" {
					mode = 0640
				}
				if kind == "executable" {
					mode = 0700
				}
				if err == nil {
					err = os.Chmod(path, mode)
				}
			case "empty":
				err = os.WriteFile(path, nil, 0600)
			case "oversize":
				err = os.WriteFile(path, bytes.Repeat([]byte{'x'}, 9), 0600)
			}
			if err != nil {
				t.Fatal("synthetic setup failed")
			}
			got, readErr := readRoleCredential(root, "credential", uint32(os.Geteuid()), 8)
			if got != nil || readErr != errRoleCredential || readErr.Error() != "role credential unavailable" {
				t.Fatal("unsafe synthetic file accepted or error disclosed")
			}
		})
	}
}

func TestRoleCredentialPrivateRootAndClosedRootDeny(t *testing.T) {
	root, dir := syntheticCredentialRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "credential"), []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if got, err := readRoleCredential(root, "credential", uint32(os.Geteuid()), 16); err != errRoleCredential || got != nil {
		t.Fatal("public root accepted")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := readRoleCredential(root, "credential", uint32(os.Geteuid()), 16); err != errRoleCredential || got != nil {
		t.Fatal("closed root accepted")
	}
}

type syntheticCredentialInfo struct {
	os.FileInfo
	stat syscall.Stat_t
}

func (s syntheticCredentialInfo) Sys() any { return &s.stat }

func TestRoleCredentialDescriptorOwnerAndLinkChecks(t *testing.T) {
	root, dir := syntheticCredentialRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "credential"), []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := root.Lstat("credential")
	if err != nil {
		t.Fatal(err)
	}
	original := *info.Sys().(*syscall.Stat_t)
	forged := syntheticCredentialInfo{info, original}
	forged.stat.Uid ^= 1
	if privateCredentialFile(forged, uint32(os.Geteuid()), 16) {
		t.Fatal("foreign file owner")
	}
	forged.stat = original
	forged.stat.Nlink = 2
	if privateCredentialFile(forged, uint32(os.Geteuid()), 16) {
		t.Fatal("multiply linked file")
	}
	directory, err := root.Stat(".")
	if err != nil {
		t.Fatal(err)
	}
	forged = syntheticCredentialInfo{directory, *directory.Sys().(*syscall.Stat_t)}
	forged.stat.Uid ^= 1
	if privateCredentialDirectory(forged, uint32(os.Geteuid())) {
		t.Fatal("foreign directory owner")
	}
}
