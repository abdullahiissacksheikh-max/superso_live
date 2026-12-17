package guestbuild

import (
	"archive/zip"
	"debug/elf"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func validateEntry(payload, entry, language, arch string) error {
	file := filepath.Join(payload, filepath.FromSlash(entry))
	st, e := os.Lstat(file)
	if e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return ErrArtifact
	}
	if language != "go" && language != "dart" {
		return nil
	}
	f, e := elf.Open(file)
	if e != nil {
		return ErrArtifact
	}
	defer f.Close()
	machine := elf.EM_X86_64
	if arch == "arm64" {
		machine = elf.EM_AARCH64
	}
	if f.Class != elf.ELFCLASS64 || f.Machine != machine || (f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) {
		return ErrArtifact
	}
	// #nosec G302 -- 0500 is owner read/execute only; the runner must be executable
	return os.Chmod(file, 0500)
}
func inventory(root, entry string) ([]artifact.FileRecord, error) {
	files := []artifact.FileRecord{}
	seen := map[string]bool{}
	canonical := map[string]string{}
	var total int64
	e := filepath.WalkDir(root, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if name == root {
			return nil
		}
		rel, _ := filepath.Rel(root, name)
		rel = filepath.ToSlash(rel)
		if !artifact.SafePath(rel) || d.Type()&os.ModeSymlink != 0 {
			return ErrArtifact
		}
		key := strings.ToLower(rel)
		if prior, ok := canonical[key]; ok && prior != rel {
			return ErrArtifact
		}
		canonical[key] = rel
		if d.IsDir() {
			return nil
		}
		st, e := d.Info()
		if e != nil || !st.Mode().IsRegular() || st.Size() > artifact.MaxArtifactBytes {
			return ErrArtifact
		}
		if seen[key] {
			return ErrArtifact
		}
		seen[key] = true
		total += st.Size()
		if total > artifact.MaxArtifactBytes || len(files) >= artifact.MaxEntries {
			return ErrArtifact
		}
		b, e := readFile(name, artifact.MaxArtifactBytes)
		if e != nil || (!(rel == entry && entry == "runner") && nativeFile(rel, b)) {
			return ErrArtifact
		}
		files = append(files, artifact.FileRecord{Path: rel, SHA256: digest(b), SizeBytes: st.Size()})
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, e
}
func packageOutput(in buildInput, payload, entry string, packages []Package, steps []StepObservation, locks map[string]string) (QuarantineResult, error) {
	var out QuarantineResult
	r := in.Request
	p := in.Policy
	appFiles, e := inventory(payload, entry)
	if e != nil {
		return out, e
	}
	sbom, _ := json.Marshal(struct {
		Schema   string    `json:"schema"`
		Packages []Package `json:"packages"`
	}{"superso.functions.sbom/1", packages})
	provenance, _ := json.Marshal(struct {
		Schema                                                                                               string `json:"schema"`
		SourceSHA256, ManifestSHA256, ProfileSHA256, EnginePolicySHA256, BuilderSHA256, CacheInventorySHA256 string
		Templates, Locks                                                                                     map[string]string
		Steps                                                                                                []StepObservation
		Request                                                                                              fnruntime.BuildRequest `json:"request"`
		ApplicationFiles                                                                                     []artifact.FileRecord
	}{"superso.functions.build-provenance/1", r.SourceSHA256, r.SourceManifestSHA256, r.BuildProfileSHA256, p.EnginePolicySHA256, p.BuilderSHA256, p.CacheInventorySHA256, p.Templates, locks, steps, r, appFiles})
	for name, b := range map[string][]byte{"sbom.json": sbom, "provenance.json": provenance} {
		if e = exclusive(filepath.Join(payload, name), b, 0400); e != nil {
			return out, e
		}
	}
	files, e := inventory(payload, entry)
	if e != nil {
		return out, e
	}
	m := artifact.Manifest{Protocol: r.Protocol, ProjectID: r.ProjectID.String(), Environment: r.Environment, FunctionID: r.FunctionID.String(), SourceID: r.SourceID.String(), BuildID: r.BuildID.String(), RuntimeID: r.RuntimeID, RuntimeImageDigest: r.ImageSHA256, AdapterDigest: r.AdapterSHA256, OS: p.OS, Arch: p.Arch, EntryPoint: entry, Files: files, SBOMSHA256: digest(sbom), ProvenanceSHA256: digest(provenance)}
	manifest, e := artifact.CanonicalManifest(m)
	if e != nil {
		return out, ErrArtifact
	}
	if e = exclusive(filepath.Join(in.Workspace, "output", "manifest.json"), manifest, 0400); e != nil {
		return out, e
	}
	target := filepath.Join(in.Workspace, "output", "artifact.zip")
	// #nosec G304 -- build-VM path from validated (SafePath) or constant names under the workspace
	file, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0400)
	if e != nil {
		return out, e
	}
	writer := zip.NewWriter(file)
	failed := func() error { writer.Close(); file.Close(); return ErrArtifact }
	for _, f := range files {
		header := &zip.FileHeader{Name: f.Path, Method: zip.Store}
		header.SetMode(0444)
		if f.Path == "runner" && (r.Language == "go" || r.Language == "dart") {
			header.SetMode(0555)
		}
		header.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
		dst, e := writer.CreateHeader(header)
		if e != nil {
			return out, failed()
		}
		// #nosec G304 -- build-VM path from validated (SafePath) or constant names under the workspace
		src, e := os.Open(filepath.Join(payload, filepath.FromSlash(f.Path)))
		if e != nil {
			return out, failed()
		}
		n, e := io.Copy(dst, io.LimitReader(src, f.SizeBytes+1))
		src.Close()
		if e != nil || n != f.SizeBytes {
			return out, failed()
		}
	}
	if e = writer.Close(); e != nil {
		file.Close()
		return out, e
	}
	if e = file.Sync(); e != nil {
		file.Close()
		return out, e
	}
	if e = file.Close(); e != nil {
		return out, e
	}
	st, e := os.Stat(target)
	if e != nil || st.Size() > artifact.MaxArtifactBytes {
		return out, ErrArtifact
	}
	archive, e := readFile(target, artifact.MaxArtifactBytes)
	if e != nil {
		return out, e
	}
	out = QuarantineResult{"quarantined", digest(archive), st.Size(), digest(manifest), int64(len(manifest)), digest(sbom), digest(provenance), p.EnginePolicySHA256, len(files)}
	return out, nil
}
