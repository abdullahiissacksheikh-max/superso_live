package artifact

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipFiles(t *testing.T, names []string, mode os.FileMode, body []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range names {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(mode)
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestRejectUnsafeArchive(t *testing.T) {
	for _, name := range []string{"../escape", "/escape", "C:/escape", "a\\b", "a/../b", "a//b", ".env", "nested/.env.local", "id_rsa", "x.pem", "a.zip", "superso/adapter.mjs", "a/" + strings.Repeat("b/", 20) + "c", "a\x00b"} {
		t.Run(name, func(t *testing.T) {
			if _, err := ValidateZIP(zipFiles(t, []string{name}, 0600, []byte("hello"))); !errors.Is(err, ErrArchive) {
				t.Fatalf("accepted unsafe path %q", name)
			}
		})
	}
	for _, names := range [][]string{{"a", "a"}, {"A", "a"}, {"a", "a/b"}, {"A", "a/b"}} {
		if _, err := ValidateZIP(zipFiles(t, names, 0600, []byte("x"))); err == nil {
			t.Fatalf("accepted collision %v", names)
		}
	}
	for _, mode := range []os.FileMode{os.ModeSymlink | 0600, os.ModeNamedPipe | 0600, os.ModeDevice | 0600, os.ModeSetuid | 0700} {
		if _, err := ValidateZIP(zipFiles(t, []string{"bad"}, mode, []byte("/host"))); err == nil {
			t.Fatalf("accepted special mode %v", mode)
		}
	}
	if _, err := ValidateZIP(zipFiles(t, []string{"handler.mjs"}, 0600, []byte("-----BEGIN PRIVATE KEY-----"))); err == nil {
		t.Fatal("accepted private key")
	}
}
func TestExtractionAndCorruption(t *testing.T) {
	src := zipFiles(t, []string{"src/handler.mjs", "package.json", "package-lock.json"}, 0600, []byte("fixture"))
	dir, err := ExtractSource(t.TempDir(), src)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	b, err := os.ReadFile(filepath.Join(dir, "src/handler.mjs"))
	if err != nil || string(b) != "fixture" {
		t.Fatalf("wrong extraction: %v", err)
	}
	info, _ := os.Stat(dir)
	if info.Mode().Perm() != 0700 {
		t.Fatal("source directory not private")
	}
	// Corrupt stored payload, leaving central-directory metadata unchanged.
	corrupt := bytes.Clone(src)
	at := bytes.Index(corrupt, []byte("fixture"))
	corrupt[at] ^= 1
	if _, err := ValidateZIP(corrupt); err == nil {
		t.Fatal("CRC corruption accepted")
	}
}
func TestBoundedExpansion(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("bomb.txt")
	w.Write(bytes.Repeat([]byte("a"), 1<<20))
	z.Close()
	if _, err := ValidateZIP(b.Bytes()); err == nil {
		t.Fatal("compression bomb accepted")
	}
	if _, err := ValidateZIP(make([]byte, MaxSourceBytes+1)); err == nil {
		t.Fatal("oversized upload accepted")
	}
}
func TestImmutableStoreAndSignature(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	b := []byte("private fixture artifact")
	digest := Digest(b)
	if err = s.Put(bytes.NewReader(b), digest); err != nil {
		t.Fatal(err)
	}
	if err = s.Put(bytes.NewReader(b), digest); err != nil {
		t.Fatal("idempotent put", err)
	}
	if err = s.Put(strings.NewReader("wrong"), digest); !errors.Is(err, ErrIntegrity) {
		t.Fatal("digest mismatch accepted")
	}
	got, err := s.Get(digest)
	if err != nil || !bytes.Equal(got, b) {
		t.Fatal("object unavailable", err)
	}
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	manifest := []byte(`{"protocol":"superso.functions/1"}`)
	sig, err := Sign(manifest, digest, "fixture-key", key)
	if err != nil {
		t.Fatal(err)
	}
	if err = Verify(manifest, digest, "fixture-key", sig, pub); err != nil {
		t.Fatal(err)
	}
	if Verify(manifest, digest, "other-key", sig, pub) == nil || Verify([]byte("tampered"), digest, "fixture-key", sig, pub) == nil {
		t.Fatal("signature binding bypass")
	}
	if err = os.WriteFile(filepath.Join(dir, digest), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(digest); !errors.Is(err, ErrIntegrity) {
		t.Fatal("corruption accepted")
	}
	if _, err = s.Get("../file"); err == nil {
		t.Fatal("unsafe key accepted")
	}
}
func TestStoreRejectsEscapingLink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "payload")
	b := []byte("outside")
	os.WriteFile(outside, b, 0600)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	digest := Digest(b)
	if err = os.Symlink(outside, filepath.Join(dir, digest)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(digest); err == nil {
		t.Fatal("symlink read accepted")
	}
	if err = s.Put(bytes.NewReader(b), digest); err == nil {
		t.Fatal("symlink collision accepted")
	}
}

type failingReader struct{}

func (failingReader) Read(b []byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func TestFailedUploadLeavesNoObject(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Put(failingReader{}, Digest(nil)) == nil {
		t.Fatal("failed stream accepted")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatal("quarantine orphaned by ordinary failure")
	}
}

func TestManifestExactFilesAndCanonicalEncoding(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000001"
	payload := []byte("fixture")
	m := Manifest{Protocol: "superso.functions/1", ProjectID: id, Environment: "development", FunctionID: id, SourceID: id, BuildID: id, RuntimeID: "node-js-qualified-v1-linux-arm64", RuntimeImageDigest: Digest(nil), AdapterDigest: Digest(nil), OS: "linux", Arch: "arm64", EntryPoint: "handler.mjs", Files: []FileRecord{{Path: "handler.mjs", SHA256: Digest(payload), SizeBytes: int64(len(payload))}}, SBOMSHA256: Digest(nil), ProvenanceSHA256: Digest(nil)}
	b, err := CanonicalManifest(m)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseManifest(b)
	if err != nil {
		t.Fatal(err)
	}
	if VerifyFiles(parsed, map[string][]byte{"handler.mjs": payload}) != nil {
		t.Fatal("valid file set rejected")
	}
	if VerifyFiles(parsed, map[string][]byte{"handler.mjs": []byte("changed")}) == nil {
		t.Fatal("modified file accepted")
	}
	if VerifyFiles(parsed, map[string][]byte{"handler.mjs": payload, "extra": nil}) == nil {
		t.Fatal("unlisted file accepted")
	}
	if _, err := ParseManifest(append(b, ' ')); err == nil {
		t.Fatal("noncanonical signed manifest accepted")
	}
	duplicate := bytes.Replace(b, []byte(`"protocol":`), []byte(`"protocol":"superso.functions/1","protocol":`), 1)
	if _, err := ParseManifest(duplicate); err == nil {
		t.Fatal("duplicate key accepted")
	}
	m.Environment = "staging"
	if _, err := CanonicalManifest(m); err == nil {
		t.Fatal("unsupported project label accepted")
	}
}
