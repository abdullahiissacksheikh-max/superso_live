package artifact

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

type FileRecord struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
}
type Manifest struct {
	Protocol           string       `json:"protocol"`
	ProjectID          string       `json:"project_id"`
	Environment        string       `json:"environment"`
	FunctionID         string       `json:"function_id"`
	SourceID           string       `json:"source_id"`
	BuildID            string       `json:"build_id"`
	RuntimeID          string       `json:"runtime_id"`
	RuntimeImageDigest string       `json:"runtime_image_digest"`
	AdapterDigest      string       `json:"adapter_digest"`
	OS                 string       `json:"os"`
	Arch               string       `json:"arch"`
	EntryPoint         string       `json:"entry_point"`
	Files              []FileRecord `json:"files"`
	SBOMSHA256         string       `json:"sbom_sha256"`
	ProvenanceSHA256   string       `json:"provenance_sha256"`
}

var runtimeKey = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)

// CanonicalManifest validates the exact wire schema and emits stable bytes for
// signing. Environment is the project's current label; Staging infrastructure
// still hosts development-labelled projects, per the existing project contract.
func CanonicalManifest(m Manifest) ([]byte, error) {
	if m.Protocol != "superso.functions/1" || (m.Environment != "development" && m.Environment != "production") || m.OS != "linux" || (m.Arch != "amd64" && m.Arch != "arm64") || !runtimeKey.MatchString(m.RuntimeID) || !SafePath(m.EntryPoint) || len(m.Files) == 0 || len(m.Files) > MaxEntries {
		return nil, ErrIntegrity
	}
	for _, s := range []string{m.ProjectID, m.FunctionID, m.SourceID, m.BuildID} {
		if _, err := uuid.Parse(s); err != nil {
			return nil, ErrIntegrity
		}
	}
	for _, s := range []string{m.RuntimeImageDigest, m.AdapterDigest, m.SBOMSHA256, m.ProvenanceSHA256} {
		if !validDigest(s) {
			return nil, ErrIntegrity
		}
	}
	seen := map[string]bool{}
	var total int64
	entryFound := false
	for _, f := range m.Files {
		key := strings.ToLower(f.Path)
		if !SafePath(f.Path) || seen[key] || !validDigest(f.SHA256) || f.SizeBytes < 0 || f.SizeBytes > MaxArtifactBytes {
			return nil, ErrIntegrity
		}
		seen[key] = true
		total += f.SizeBytes
		if total > MaxArtifactBytes {
			return nil, ErrIntegrity
		}
		if f.Path == m.EntryPoint {
			entryFound = true
		}
	}
	if !entryFound {
		return nil, ErrIntegrity
	}
	b, err := json.Marshal(m)
	if err != nil || len(b) > MaxManifestBytes {
		return nil, ErrIntegrity
	}
	return b, nil
}

// ParseManifest accepts only this gateway's canonical encoding. Duplicate or
// unknown keys and alternate encodings cannot create ambiguous signed meanings.
func ParseManifest(b []byte) (Manifest, error) {
	var m Manifest
	if len(b) == 0 || len(b) > MaxManifestBytes {
		return m, ErrIntegrity
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil {
		return m, ErrIntegrity
	}
	canonical, err := CanonicalManifest(m)
	if err != nil || !bytes.Equal(canonical, b) {
		return m, ErrIntegrity
	}
	return m, nil
}

// VerifyFiles checks the exact extracted file set against signed records. Bundle
// extraction and signature verification must precede this call; it never runs files.
func VerifyFiles(m Manifest, files map[string][]byte) error {
	if _, err := CanonicalManifest(m); err != nil {
		return err
	}
	if len(files) != len(m.Files) {
		return ErrIntegrity
	}
	for _, f := range m.Files {
		b, ok := files[f.Path]
		if !ok || int64(len(b)) != f.SizeBytes || Digest(b) != f.SHA256 {
			return ErrIntegrity
		}
	}
	return nil
}
