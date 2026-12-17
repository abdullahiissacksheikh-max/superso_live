package custody

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func recoverySDKArchive(raw []byte, prefix string, allowed map[string]bool) (map[string]string, error) {
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	if e != nil {
		return nil, e
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	out := map[string]string{}
	seen := map[string]bool{}
	var total int64
	for {
		h, e := reader.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		name := strings.TrimSuffix(h.Name, "/")
		if prefix != "" {
			if name == prefix && h.Typeflag == tar.TypeDir {
				continue
			}
			if !strings.HasPrefix(name, prefix+"/") {
				return nil, errors.New("archive root escape")
			}
			name = strings.TrimPrefix(name, prefix+"/")
		}
		if name == "" || path.IsAbs(name) || path.Clean(name) != name || strings.Contains(name, "\\") {
			return nil, errors.New("noncanonical archive path")
		}
		for _, part := range strings.Split(name, "/") {
			if part == ".." || strings.HasPrefix(part, "._") {
				return nil, errors.New("unexpected archive path or AppleDouble metadata")
			}
		}
		if !allowed[strings.Split(name, "/")[0]] || seen[strings.ToLower(name)] {
			return nil, errors.New("archive allowlist or duplicate violation")
		}
		seen[strings.ToLower(name)] = true
		if h.Typeflag == tar.TypeDir {
			continue
		}
		if len(h.Xattrs) != 0 {
			return nil, errors.New("unexpected archive xattrs")
		}
		for key := range h.PAXRecords {
			if strings.Contains(key, "xattr") {
				return nil, errors.New("unexpected archive xattrs")
			}
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			return nil, errors.New("nonregular archive member")
		}
		if h.Size < 0 || h.Size > 16<<20 || total+h.Size > 128<<20 {
			return nil, errors.New("archive audit bound")
		}
		total += h.Size
		sum := sha256.New()
		if n, e := io.Copy(sum, io.LimitReader(reader, h.Size+1)); e != nil || n != h.Size {
			return nil, errors.New("archive member truncated")
		}
		out[name] = hex.EncodeToString(sum.Sum(nil))
	}
	if _, e = io.Copy(io.Discard, gz); e != nil {
		return nil, e
	}
	return out, nil
}

func TestDualSDKRecoveryArchiveAuditRejectsUnexpectedMaterial(t *testing.T) {
	for _, name := range []string{"._lib", "lib/._a.dart", "../outside", ".env", "lib/link"} {
		t.Run(name, func(t *testing.T) {
			var raw bytes.Buffer
			gz := gzip.NewWriter(&raw)
			tw := tar.NewWriter(gz)
			h := &tar.Header{Name: name, Mode: 0600, Size: 1, Typeflag: tar.TypeReg}
			if name == "lib/link" {
				h.Typeflag = tar.TypeSymlink
				h.Size = 0
				h.Linkname = "outside"
			}
			if e := tw.WriteHeader(h); e != nil {
				t.Fatal(e)
			}
			if h.Size > 0 {
				tw.Write([]byte("x"))
			}
			tw.Close()
			gz.Close()
			if _, e := recoverySDKArchive(raw.Bytes(), "", map[string]bool{"lib": true}); e == nil {
				t.Fatal("unexpected archive material accepted")
			}
		})
	}
}

func TestDualSDKRecoveryFrozenPackagesAndExternalBindings(t *testing.T) {
	root, e := filepath.Abs("../../../../../")
	if e != nil {
		t.Fatal(e)
	}
	var record struct {
		ReportPath string `json:"report_path"`
		Artifacts  struct {
			NPM     string `json:"artifact_sha256"`
			Flutter string `json:"flutter_artifact_sha256"`
		} `json:"package_artifacts"`
	}
	raw, e := os.ReadFile(filepath.Join(root, "work/initiatives/SUPERSO-FUNCTIONS/DUAL_SDK_NATIVE_PIPELINE.json"))
	if e != nil || json.Unmarshal(raw, &record) != nil {
		t.Fatal("invalid frozen SDK record")
	}
	work := filepath.Dir(filepath.Join(root, record.ReportPath))
	rel, e := filepath.Rel(filepath.Join(root, ".run/functions"), work)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		t.Fatal("candidate evidence escaped owned parent")
	}
	if st, e := os.Stat(work); e != nil || st.Mode().Perm()&0077 != 0 {
		t.Fatal("candidate parent is not private")
	}
	npm, e := filepath.Glob(filepath.Join(work, "candidate", "*.tgz"))
	if e != nil || len(npm) != 1 {
		t.Fatal("ambiguous npm artifact")
	}
	check := func(file, prefix, expected, installed string, allowed map[string]bool) map[string]string {
		t.Helper()
		b, e := os.ReadFile(file)
		if e != nil || digest(b) != expected {
			t.Fatal("frozen package digest mismatch")
		}
		files, e := recoverySDKArchive(b, prefix, allowed)
		if e != nil {
			t.Fatal("candidate archive custody", e)
		}
		for name, want := range files {
			p := filepath.Join(installed, filepath.FromSlash(name))
			st, e := os.Lstat(p)
			if e != nil || !st.Mode().IsRegular() {
				t.Fatal("external installed candidate file missing/nonregular")
			}
			b, e := os.ReadFile(p)
			if e != nil || digest(b) != want {
				t.Fatal("external package differs from frozen candidate")
			}
		}
		return files
	}
	check(npm[0], "package", record.Artifacts.NPM, filepath.Join(work, "external/node_modules/supersosdk"), map[string]bool{"dist": true, "package.json": true})
	flutterFiles := check(filepath.Join(work, "superso_flutter_sdk-candidate.tar.gz"), "", record.Artifacts.Flutter, filepath.Join(work, "flutter-candidate"), map[string]bool{"lib": true, "pubspec.yaml": true, "README.md": true, "CHANGELOG.md": true, "LICENSE": true})
	for name, want := range flutterFiles {
		p := filepath.Join(root, "superso_flutter_sdk", filepath.FromSlash(name))
		st, e := os.Lstat(p)
		if e != nil || !st.Mode().IsRegular() {
			t.Fatal("Flutter source was not regular authoritative package input")
		}
		b, e := os.ReadFile(p)
		if e != nil || digest(b) != want {
			t.Fatal("Flutter archive differs from authoritative package source")
		}
	}
	config := filepath.Join(work, "flutter-external/.dart_tool/package_config.json")
	var packages struct {
		Packages []struct{ Name, RootURI string }
	}
	b, e := os.ReadFile(config)
	if e != nil || json.Unmarshal(b, &packages) != nil {
		t.Fatal("invalid external Flutter package configuration")
	}
	found := false
	for _, p := range packages.Packages {
		if p.Name != "superso_flutter_sdk" {
			continue
		}
		u, e := url.Parse(p.RootURI)
		if e != nil {
			t.Fatal(e)
		}
		resolved := u.Path
		if u.Scheme == "" {
			resolved = filepath.Join(filepath.Dir(config), filepath.FromSlash(u.Path))
		} else if u.Scheme != "file" {
			t.Fatal("nonlocal Flutter SDK binding")
		}
		if filepath.Clean(resolved) != filepath.Join(work, "flutter-candidate") {
			t.Fatal("Flutter runtime resolved workspace/other SDK instead of installed candidate")
		}
		found = true
	}
	if !found {
		t.Fatal("external Flutter SDK binding absent")
	}
}

func TestDualSDKRecoveryAuthorArchiveGuardRejectsUnexpectedMetadata(t *testing.T) {
	for _, mode := range []string{"valid", "AppleDouble", "xattr", "link", "traversal", "duplicate", "missing-entry", "non-dart"} {
		t.Run(mode, func(t *testing.T) {
			var raw bytes.Buffer
			gz := gzip.NewWriter(&raw)
			tw := tar.NewWriter(gz)
			names := []string{"pubspec.yaml", "README.md", "CHANGELOG.md", "LICENSE", "lib/superso_flutter_sdk.dart"}
			if mode == "missing-entry" {
				names = names[:4]
			}
			switch mode {
			case "AppleDouble":
				names = append(names, "lib/._source.dart")
			case "link":
				names = append(names, "lib/link.dart")
			case "traversal":
				names = append(names, "lib/../outside")
			case "duplicate":
				names = append(names, "README.md")
			case "non-dart":
				names = append(names, "lib/environment.json")
			}
			for _, name := range names {
				h := &tar.Header{Name: name, Mode: 0600, Size: 1, Typeflag: tar.TypeReg}
				if mode == "xattr" && name == "README.md" {
					h.Format = tar.FormatPAX
					h.PAXRecords = map[string]string{"SCHILY.xattr.review.synthetic": "metadata-only"}
				}
				if mode == "link" && name == "lib/link.dart" {
					h.Typeflag = tar.TypeSymlink
					h.Size = 0
					h.Linkname = "outside"
				}
				if e := tw.WriteHeader(h); e != nil {
					t.Fatal(e)
				}
				if h.Size > 0 {
					if _, e := tw.Write([]byte("x")); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e := tw.Close(); e != nil {
				t.Fatal(e)
			}
			if e := gz.Close(); e != nil {
				t.Fatal(e)
			}
			e := validateFlutterCandidateArchive(raw.Bytes())
			if (mode == "valid") != (e == nil) {
				t.Fatal("pre-extraction archive guard outcome", mode, e)
			}
		})
	}
}
