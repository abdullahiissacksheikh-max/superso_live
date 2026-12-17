// Package artifact implements untrusted source validation and private immutable objects.
// It does not execute source or establish a qualified execution sandbox.
package artifact

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxSourceBytes = 10 << 20
const MaxExtractedBytes = 50 << 20
const MaxEntries = 2000

var ErrArchive = errors.New("invalid or unsafe source archive")

// SafePath deliberately accepts only canonical portable archive names.
func SafePath(name string) bool {
	if name == "" || len(name) > 200 || !utf8.ValidString(name) || path.Clean(name) != name || strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\:") || len(strings.Split(name, "/")) > 20 {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	for _, p := range strings.Split(name, "/") {
		if p == "." || p == ".." || p == "" || strings.TrimSpace(p) != p || strings.HasSuffix(p, ".") {
			return false
		}
	}
	return true
}

func reserved(name string) bool {
	s := strings.ToLower(name)
	b := path.Base(s)
	if b == ".env" || strings.HasPrefix(b, ".env.") || b == "id_rsa" || b == "id_ed25519" || strings.HasPrefix(s, "superso/") || strings.HasPrefix(s, ".superso/") {
		return true
	}
	for _, ext := range []string{".zip", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar", ".pem", ".key", ".p12", ".pfx"} {
		if strings.HasSuffix(s, ext) {
			return true
		}
	}
	return false
}

// ValidateZIP validates all bytes before returning any files. Compressed input,
// expanded bytes, entries and expansion ratio are independently bounded.
func ValidateZIP(src []byte) (map[string][]byte, error) {
	if len(src) == 0 || len(src) > MaxSourceBytes {
		return nil, ErrArchive
	}
	z, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil || len(z.File) > MaxEntries {
		return nil, ErrArchive
	}
	result := make(map[string][]byte)
	seen := make(map[string]bool)
	canonical := make(map[string]string)
	var total int64
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		mode := f.Mode()
		if !SafePath(name) || reserved(name) || f.Flags&1 != 0 || mode&(os.ModeSymlink|os.ModeDevice|os.ModeNamedPipe|os.ModeSocket|os.ModeSetuid|os.ModeSetgid) != 0 || (!mode.IsRegular() && !mode.IsDir()) {
			return nil, ErrArchive
		}
		lower := strings.ToLower(name)
		if seen[lower] {
			return nil, ErrArchive
		}
		seen[lower] = true
		for p := name; p != "."; p = path.Dir(p) {
			key := strings.ToLower(p)
			if prior, ok := canonical[key]; ok && prior != p {
				return nil, ErrArchive
			}
			canonical[key] = p
		}
		if mode.IsDir() {
			continue
		}
		if f.UncompressedSize64 > MaxExtractedBytes || (f.UncompressedSize64 > 0 && (f.CompressedSize64 == 0 || f.UncompressedSize64 > f.CompressedSize64*100)) {
			return nil, ErrArchive
		}
		r, err := f.Open()
		if err != nil {
			return nil, ErrArchive
		}
		b, readErr := io.ReadAll(io.LimitReader(r, MaxExtractedBytes-total+1))
		closeErr := r.Close()
		total += int64(len(b))
		if readErr != nil || closeErr != nil || total > MaxExtractedBytes || total > int64(len(src))*100 {
			return nil, ErrArchive
		}
		// Reject common private key content without claiming complete secret detection.
		if bytes.Contains(b, []byte("PRIVATE KEY-----")) || nestedArchive(b) {
			return nil, ErrArchive
		}
		result[name] = b
	}
	if len(result) == 0 {
		return nil, ErrArchive
	}
	// Reject file/directory collisions including case-insensitive parent names.
	for name := range result {
		for p := path.Dir(name); p != "."; p = path.Dir(p) {
			if _, ok := result[canonical[strings.ToLower(p)]]; ok {
				return nil, ErrArchive
			}
		}
	}
	return result, nil
}

func nestedArchive(b []byte) bool {
	for _, magic := range [][]byte{{'P', 'K', 3, 4}, {'P', 'K', 5, 6}, {0x1f, 0x8b}, {'B', 'Z', 'h'}, {0xfd, '7', 'z', 'X', 'Z', 0}, {'7', 'z', 0xbc, 0xaf, 0x27, 0x1c}, {'R', 'a', 'r', '!'}} {
		if bytes.HasPrefix(b, magic) {
			return true
		}
	}
	return len(b) > 262 && string(b[257:262]) == "ustar"
}

// ExtractSource creates a fresh 0700 directory under a trusted, private parent.
// Call only within a qualified sandbox filesystem. No returned content is run.
func ExtractSource(parent string, src []byte) (dir string, err error) {
	files, err := ValidateZIP(src)
	if err != nil {
		return "", err
	}
	dir, err = os.MkdirTemp(parent, "functions-source-")
	if err != nil {
		return "", err
	}
	created := dir
	defer func() {
		if err != nil {
			os.RemoveAll(created)
		}
	}()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	for name, b := range files {
		if err = root.MkdirAll(path.Dir(name), 0700); err != nil {
			return "", err
		}
		var f *os.File
		f, err = root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		closeErr := f.Close()
		if err != nil {
			return "", err
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	return dir, nil
}
