package guestbuild

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"superso.io/core/internal/modules/functions/artifact"
)

func readFile(name string, max int64) ([]byte, error) {
	st, e := os.Lstat(name)
	if e != nil || !st.Mode().IsRegular() || st.Size() > max {
		return nil, ErrPolicy
	}
	// #nosec G304 -- build-VM path from validated (SafePath) or constant names under the workspace
	f, e := os.Open(name)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil || int64(len(b)) > max {
		return nil, ErrPolicy
	}
	return b, nil
}
func exclusive(name string, b []byte, mode fs.FileMode) error {
	if e := os.MkdirAll(filepath.Dir(name), 0700); e != nil {
		return e
	}
	// #nosec G304 -- build-VM path from validated (SafePath) or constant names under the workspace
	f, e := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	c := f.Close()
	if e != nil {
		return e
	}
	return c
}
func verifyAndCopyCache(src, dst, want string) error {
	raw, e := readFile(filepath.Join(src, "inventory.json"), 8<<20)
	if e != nil || digest(raw) != want {
		return ErrPolicy
	}
	var inv cacheInventory
	if json.Unmarshal(raw, &inv) != nil || inv.Schema != "superso.functions.offline-cache/1" || inv.Files == nil || len(inv.Files) > maxCacheFiles {
		return ErrPolicy
	}
	seen := map[string]cacheFile{}
	var total int64
	for _, f := range inv.Files {
		if !artifact.SafePath(f.Path) || !validDigest(f.SHA256) || f.SizeBytes < 0 || seen[strings.ToLower(f.Path)].Path != "" {
			return ErrPolicy
		}
		prefix := strings.Split(f.Path, "/")[0]
		if prefix != "npm" && prefix != "go-proxy" && prefix != "go-sumdb" && prefix != "gomod" && prefix != "dart" && prefix != "wheels" {
			return ErrPolicy
		}
		total += f.SizeBytes
		if total > maxCacheBytes {
			return ErrPolicy
		}
		seen[strings.ToLower(f.Path)] = f
	}
	found := 0
	e = filepath.WalkDir(src, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if name == src {
			return nil
		}
		rel, e := filepath.Rel(src, name)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if d.Type()&os.ModeSymlink != 0 {
			return ErrPolicy
		}
		if d.IsDir() {
			return nil
		}
		if rel == "inventory.json" {
			return nil
		}
		f, ok := seen[strings.ToLower(rel)]
		if !ok || f.Path != rel {
			return ErrPolicy
		}
		st, e := d.Info()
		if e != nil || !st.Mode().IsRegular() || st.Size() != f.SizeBytes {
			return ErrPolicy
		}
		// #nosec G122 G304 -- walk rejects symlinks and verifies each copy against its pinned SHA-256
		input, e := os.Open(name)
		if e != nil {
			return e
		}
		defer input.Close()
		outName := filepath.Join(dst, filepath.FromSlash(rel))
		if e = os.MkdirAll(filepath.Dir(outName), 0700); e != nil {
			return e
		}
		// #nosec G304 -- build-VM path from validated (SafePath) or constant names under the workspace
		out, e := os.OpenFile(outName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		h := sha256.New()
		n, e := io.Copy(io.MultiWriter(out, h), io.LimitReader(input, f.SizeBytes+1))
		if e == nil {
			e = out.Sync()
		}
		c := out.Close()
		if e != nil || c != nil || n != f.SizeBytes || hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
			return ErrPolicy
		}
		found++
		return nil
	})
	if e != nil || found != len(inv.Files) {
		return ErrPolicy
	}
	return nil
}
func nativeFile(name string, b []byte) bool {
	s := strings.ToLower(name)
	for _, ext := range []string{".so", ".node", ".dll", ".dylib", ".exe", ".a", ".o", ".lib", ".pth"} {
		if strings.HasSuffix(s, ext) {
			return true
		}
	}
	return len(b) >= 4 && (string(b[:4]) == "\x7fELF" || string(b[:2]) == "MZ" || string(b[:4]) == "\xcf\xfa\xed\xfe" || string(b[:4]) == "\xfe\xed\xfa\xcf")
}
func copyRuntimeTree(src, dst string, skip func(string) bool) error {
	var count int
	var total int64
	return filepath.WalkDir(src, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if name == src {
			return nil
		}
		rel, e := filepath.Rel(src, name)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if skip != nil && skip(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !artifact.SafePath(rel) || d.Type()&os.ModeSymlink != 0 {
			return ErrArtifact
		}
		if d.IsDir() {
			return nil
		}
		st, e := d.Info()
		if e != nil || !st.Mode().IsRegular() || st.Size() > artifact.MaxArtifactBytes {
			return ErrArtifact
		}
		count++
		total += st.Size()
		if count > artifact.MaxEntries || total > artifact.MaxArtifactBytes {
			return ErrArtifact
		}
		b, e := readFile(name, artifact.MaxArtifactBytes)
		if e != nil || nativeFile(rel, b) {
			return ErrArtifact
		}
		return exclusive(filepath.Join(dst, filepath.FromSlash(rel)), b, 0400)
	})
}
func skipSource(name string) bool {
	for _, part := range strings.Split(name, "/") {
		switch part {
		case ".git", ".run", ".dart_tool", "__pycache__", ".pytest_cache", ".mypy_cache", "node_modules":
			return true
		}
	}
	switch name {
	case "manifest.json", "package-lock.json", "requirements.txt", "pubspec.lock", "pubspec.yaml", "go.mod", "go.sum", "tsconfig.json", ".npmrc":
		return true
	}
	return false
}
