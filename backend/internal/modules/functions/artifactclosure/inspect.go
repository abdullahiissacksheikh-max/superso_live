package artifactclosure

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path"
	"reflect"
	"sort"
	"strings"

	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbuild"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func canonical(raw []byte, v any, limit int) error {
	if len(raw) == 0 || len(raw) > limit || fnruntime.ValidateJSON(raw, limit) != nil {
		return ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return ErrInvalid
	}
	out, e := json.Marshal(v)
	if e != nil || !bytes.Equal(raw, out) {
		return ErrInvalid
	}
	return nil
}

// readZIP accepts the fixed builder's stored payload only. It never extracts
// files and bounds encoded bytes, declared/actual file totals and inventory.
func readZIP(raw []byte) (map[string][]byte, error) {
	if len(raw) < 22 || len(raw) > artifact.MaxArtifactBytes || !bytes.HasPrefix(raw, []byte{'P', 'K', 3, 4}) {
		return nil, ErrInvalid
	}
	// No ZIP comments, concatenated/trailing data or alternate trailing EOCD.
	if !bytes.Equal(raw[len(raw)-22:len(raw)-18], []byte{'P', 'K', 5, 6}) || raw[len(raw)-2] != 0 || raw[len(raw)-1] != 0 {
		return nil, ErrInvalid
	}
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil || len(z.File) == 0 || len(z.File) > artifact.MaxEntries {
		return nil, ErrInvalid
	}
	files := map[string][]byte{}
	seen := map[string]string{}
	var total uint64
	for _, f := range z.File {
		if !artifact.SafePath(f.Name) || f.Method != zip.Store || f.Flags&1 != 0 || !f.Mode().IsRegular() || f.Mode()&(os.ModeSymlink|os.ModeDevice|os.ModeNamedPipe|os.ModeSocket|os.ModeSetuid|os.ModeSetgid) != 0 || f.UncompressedSize64 > artifact.MaxArtifactBytes || f.CompressedSize64 != f.UncompressedSize64 {
			return nil, ErrInvalid
		}
		key := strings.ToLower(f.Name)
		if _, ok := seen[key]; ok {
			return nil, ErrInvalid
		}
		seen[key] = f.Name
		total += f.UncompressedSize64
		if total > artifact.MaxArtifactBytes {
			return nil, ErrInvalid
		}
		r, e := f.Open()
		if e != nil {
			return nil, ErrInvalid
		}
		n, re := io.Copy(io.Discard, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		ce := r.Close()
		// #nosec G115 -- size is rejected above MaxArtifactBytes before this conversion
		if re != nil || ce != nil || uint64(n) != f.UncompressedSize64 {
			return nil, ErrInvalid
		}
		offset, e := f.DataOffset()
		if e != nil || offset < 0 || uint64(offset) > uint64(len(raw)) || f.UncompressedSize64 > uint64(len(raw))-uint64(offset) {
			return nil, ErrInvalid
		}
		files[f.Name] = raw[offset : offset+int64(f.UncompressedSize64)]
	}
	for name := range files {
		for p := path.Dir(name); p != "."; p = path.Dir(p) {
			if _, ok := seen[strings.ToLower(p)]; ok {
				return nil, ErrInvalid
			}
		}
	}
	return files, nil
}

type provenance struct {
	Schema                                                                                               string `json:"schema"`
	SourceSHA256, ManifestSHA256, ProfileSHA256, EnginePolicySHA256, BuilderSHA256, CacheInventorySHA256 string
	Templates, Locks                                                                                     map[string]string
	Steps                                                                                                []guestbuild.StepObservation
	Request                                                                                              fnruntime.BuildRequest `json:"request"`
	ApplicationFiles                                                                                     []artifact.FileRecord
}
type sbom struct {
	Schema   string               `json:"schema"`
	Packages []guestbuild.Package `json:"packages"`
}

func inspect(raw, source []byte, sc Scope) (Inspection, error) {
	var out Inspection
	j, l := sc.Job, sc.Lease
	if j.Kind != "build" || j.BuildProfile == nil || j.SourceID == nil || j.BuildID == nil || j.SourceObjectID == nil {
		return out, ErrUnavailable
	}
	p := j.BuildProfile.Policy.Offline
	if buildpolicy.Validate(p) != nil || p.Schema != buildpolicy.PolicySchemaV2 {
		return out, ErrUnavailable
	}
	files, e := readZIP(raw)
	if e != nil {
		return out, e
	}
	var prov provenance
	if canonical(files["provenance.json"], &prov, 1<<20) != nil || prov.Schema != "superso.functions.build-provenance/1" {
		return out, ErrInvalid
	}
	var inventory sbom
	if canonical(files["sbom.json"], &inventory, 1<<20) != nil || inventory.Schema != "superso.functions.sbom/1" || inventory.Packages == nil || len(inventory.Packages) > 2000 {
		return out, ErrInvalid
	}
	r := prov.Request
	requestRaw, _ := json.Marshal(r)
	// Decode against original job time, then separately enforce live authority in
	// the surrounding transaction. No host-side request handler is executed.
	if _, e = fnruntime.DecodeBuildRequest(requestRaw, j.DeadlineAt.Add(-1)); e != nil {
		return out, ErrInvalid
	}
	profile, e := buildpolicy.ProfileSHA256(p)
	if e != nil || r.JobID != j.ID || r.LeaseID != l.LeaseID || r.ProjectID != j.ProjectID || r.Environment != j.Environment || r.FunctionID != j.FunctionID || r.BuildID != *j.BuildID || r.SourceID != *j.SourceID || r.RuntimeID != j.RuntimeKey || r.Language != j.Runtime.Language || !r.DeadlineAt.Equal(j.DeadlineAt) || r.BuildProfileSHA256 != profile || r.ImageSHA256 != p.TargetRuntimeImageSHA256 || r.AdapterSHA256 != p.TargetAdapterSHA256 || r.BudgetSchema != buildpolicy.BudgetV3 || int64(len(source)) != r.SourceSizeBytes || artifact.Digest(source) != r.SourceSHA256 || prov.SourceSHA256 != r.SourceSHA256 || prov.ManifestSHA256 != r.SourceManifestSHA256 || prov.ProfileSHA256 != profile || prov.EnginePolicySHA256 != p.EnginePolicySHA256 || prov.BuilderSHA256 != p.BuilderSHA256 || prov.CacheInventorySHA256 != p.CacheInventorySHA256 || !reflect.DeepEqual(prov.Templates, p.Templates) {
		return out, ErrInvalid
	}
	sourceFiles, e := artifact.ValidateZIP(source)
	if e != nil {
		return out, ErrInvalid
	}
	m, e := fnruntime.ValidateManifest(sourceFiles["manifest.json"], r.Language, r.RuntimeID)
	if e != nil {
		return out, ErrInvalid
	}
	mb, _ := json.Marshal(m)
	if artifact.Digest(mb) != r.SourceManifestSHA256 {
		return out, ErrInvalid
	}
	expectedLocks := map[string]string{}
	for _, name := range []string{m.DependencyManifest, m.Lockfile} {
		b, ok := sourceFiles[name]
		if !ok {
			return out, ErrInvalid
		}
		expectedLocks[name] = artifact.Digest(b)
	}
	if !reflect.DeepEqual(prov.Locks, expectedLocks) {
		return out, ErrInvalid
	}
	definitions, _ := buildpolicy.Steps(r.Language)
	if len(prov.Steps) != len(definitions) {
		return out, ErrInvalid
	}
	env, _ := json.Marshal(buildpolicy.Environment(r.Language, p.Arch))
	entry := m.EntryPoint
	switch r.Language {
	case "typescript":
		entry = "app/" + strings.TrimSuffix(entry, ".ts") + ".js"
	case "go", "dart":
		entry = "runner"
	}
	entryBytes, exists := files[entry]
	if !exists || len(entryBytes) == 0 {
		return out, ErrInvalid
	}
	if (r.Language == "javascript" || r.Language == "python") && !bytes.Equal(entryBytes, sourceFiles[m.EntryPoint]) {
		return out, ErrInvalid
	}
	if r.Language == "go" || r.Language == "dart" {
		executable, e := elf.NewFile(bytes.NewReader(entryBytes))
		if e != nil {
			return out, ErrInvalid
		}
		machine := elf.EM_X86_64
		if p.Arch == "arm64" {
			machine = elf.EM_AARCH64
		}
		valid := executable.Class == elf.ELFCLASS64 && executable.Machine == machine && (executable.Type == elf.ET_EXEC || executable.Type == elf.ET_DYN)
		executable.Close()
		if !valid {
			return out, ErrInvalid
		}
	}
	for i, step := range prov.Steps {
		def := definitions[i]
		argv := append([]string(nil), def.Argv...)
		for n, a := range argv {
			if a == "@SOURCE_ENTRY@" {
				argv[n] = "/workspace/source/" + m.EntryPoint
			}
			if a == "@ARTIFACT_ENTRY@" {
				argv[n] = "/workspace/output/payload/" + entry
			}
		}
		if step.Name != def.Name || !reflect.DeepEqual(step.Argv, argv) || step.EnvironmentSHA256 != artifact.Digest(env) || step.ToolSHA256 != p.Tools[argv[0]] || step.ExitCode != 0 || step.StartedAt.Before(p.NotBefore) || step.FinishedAt.Before(step.StartedAt) || step.FinishedAt.After(j.DeadlineAt) || (i > 0 && step.StartedAt.Before(prov.Steps[i-1].FinishedAt)) || (def.Capture && !validDigest(step.OutputSHA256)) || (!def.Capture && step.OutputSHA256 != "") {
			return out, ErrInvalid
		}
	}
	app := map[string][]byte{}
	for name, b := range files {
		if name != "sbom.json" && name != "provenance.json" {
			app[name] = b
		}
	}
	if len(app) != len(prov.ApplicationFiles) {
		return out, ErrInvalid
	}
	last := ""
	for _, f := range prov.ApplicationFiles {
		if f.Path <= last || f.Path == "sbom.json" || f.Path == "provenance.json" {
			return out, ErrInvalid
		}
		last = f.Path
		b, ok := app[f.Path]
		if !ok || int64(len(b)) != f.SizeBytes || artifact.Digest(b) != f.SHA256 {
			return out, ErrInvalid
		}
	}
	records := make([]artifact.FileRecord, 0, len(files))
	for name, b := range files {
		records = append(records, artifact.FileRecord{Path: name, SHA256: artifact.Digest(b), SizeBytes: int64(len(b))})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Path < records[j].Path })
	manifest := artifact.Manifest{Protocol: fnruntime.Protocol, ProjectID: j.ProjectID.String(), Environment: j.Environment, FunctionID: j.FunctionID.String(), SourceID: j.SourceID.String(), BuildID: j.BuildID.String(), RuntimeID: j.RuntimeKey, RuntimeImageDigest: p.TargetRuntimeImageSHA256, AdapterDigest: p.TargetAdapterSHA256, OS: p.OS, Arch: p.Arch, EntryPoint: entry, Files: records, SBOMSHA256: artifact.Digest(files["sbom.json"]), ProvenanceSHA256: artifact.Digest(files["provenance.json"])}
	manifestRaw, e := artifact.CanonicalManifest(manifest)
	if e != nil || artifact.VerifyFiles(manifest, files) != nil {
		return out, ErrInvalid
	}
	return Inspection{manifestRaw, manifest, files["sbom.json"], files["provenance.json"], files}, nil
}

// InspectImmutable applies the same bounded archive and source checks as the
// transactional verifier. It does not authorize a workload or sign a receipt.
func InspectImmutable(raw, source []byte, sc Scope) (Inspection, error) {
	return inspect(raw, source, sc)
}
