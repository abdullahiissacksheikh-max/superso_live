package guestbuild

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// Trusted cache/lock fixtures only; these tests never select RunGuest, a native
// executor, dependency manager, compiler, adapter, handler or VM.
func TestReviewOfflineCacheDoesNotRetainOneDescriptorPerFile(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	inv := cacheInventory{Schema: "superso.functions.offline-cache/1", Files: []cacheFile{}}
	for i := 0; i < 90; i++ {
		name := fmt.Sprintf("npm/fixture-%03d", i)
		data := []byte(fmt.Sprintf("trusted cache fixture %d", i))
		if e := exclusive(filepath.Join(src, filepath.FromSlash(name)), data, 0400); e != nil {
			t.Fatal(e)
		}
		inv.Files = append(inv.Files, cacheFile{Path: name, SHA256: digest(data), SizeBytes: int64(len(data))})
	}
	raw, _ := json.Marshal(inv)
	if e := exclusive(filepath.Join(src, "inventory.json"), raw, 0400); e != nil {
		t.Fatal(e)
	}
	// Only this owned Go test process changes its soft limit; restore unchanged
	// hard/original limits before returning. No other process is touched.
	var before unix.Rlimit
	if e := unix.Getrlimit(unix.RLIMIT_NOFILE, &before); e != nil {
		t.Fatal(e)
	}
	limited := before
	if limited.Cur > 64 {
		limited.Cur = 64
	}
	if e := unix.Setrlimit(unix.RLIMIT_NOFILE, &limited); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if e := unix.Setrlimit(unix.RLIMIT_NOFILE, &before); e != nil {
			t.Errorf("restore own descriptor limit: %v", e)
		}
	}()
	if e := verifyAndCopyCache(src, dst, digest(raw)); e != nil {
		t.Fatalf("valid90-file offline cache failed under guest-sized descriptor budget: %v", e)
	}
}
func TestReviewPythonLockDoesNotDiscardAllowedWheelHashes(t *testing.T) {
	root := t.TempDir()
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	if e := exclusive(filepath.Join(root, "requirements.txt"), []byte("fixture==1.2.3 --hash=sha256:"+a+" --hash=sha256:"+b+"\n"), 0400); e != nil {
		t.Fatal(e)
	}
	packages, e := requirements(root)
	if errors.Is(e, ErrDependency) {
		return
	}
	if e != nil || len(packages) != 1 {
		t.Fatal(packages, e)
	}
	if !strings.Contains(packages[0].Integrity, a) || !strings.Contains(packages[0].Integrity, b) {
		t.Fatal("accepted lock silently discarded allowed wheel integrity", packages[0].Integrity)
	}
}

var _ = os.ErrNotExist
