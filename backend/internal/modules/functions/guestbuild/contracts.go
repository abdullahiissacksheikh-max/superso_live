// Package guestbuild is an offline fixed-command builder for qualified Linux
// guests only. Output is unsigned quarantine, never a verified artifact/version.
package guestbuild

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"time"

	"superso.io/core/internal/modules/functions/buildpolicy"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

var (
	ErrUnavailable = errors.New("qualified offline guest build unavailable")
	ErrPolicy      = buildpolicy.ErrPolicy
	ErrSource      = errors.New("source or dependency lock rejected")
	ErrDependency  = errors.New("qualified offline dependency unavailable")
	ErrStep        = errors.New("isolated build step failed")
	ErrArtifact    = errors.New("runtime artifact rejected")
)

const PolicySchema = "superso.functions.offline-build-policy/1"
const profileSchema = "superso.functions.offline-build-profile/1"
const policyDomain = PolicySchema + "\x00"
const maxCacheBytes int64 = 512 << 20
const maxCacheFiles = 20000
const SourcePath = "/workspace/source.zip"
const OutputDirectory = "/workspace/output"
const ArtifactPath = OutputDirectory + "/artifact.zip"
const ManifestPath = OutputDirectory + "/manifest.json"

type Policy = buildpolicy.Policy
type SignedPolicy struct {
	Payload   json.RawMessage `json:"payload"`
	Signature []byte          `json:"signature"`
}
type Step = buildpolicy.Step
type StepObservation struct {
	Name              string    `json:"name"`
	Argv              []string  `json:"argv"`
	EnvironmentSHA256 string    `json:"environment_sha256"`
	ToolSHA256        string    `json:"tool_sha256"`
	StartedAt         time.Time `json:"started_at"`
	FinishedAt        time.Time `json:"finished_at"`
	ExitCode          int       `json:"exit_code"`
	OutputSHA256      string    `json:"captured_output_sha256,omitempty"`
}
type Package struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Integrity string `json:"integrity"`
	Ecosystem string `json:"ecosystem"`
	License   string `json:"license"`
}
type QuarantineResult struct {
	State              string `json:"state"`
	ArtifactSHA256     string `json:"artifact_sha256"`
	ArtifactSizeBytes  int64  `json:"artifact_size_bytes"`
	ManifestSHA256     string `json:"manifest_sha256"`
	ManifestSizeBytes  int64  `json:"manifest_size_bytes"`
	SBOMSHA256         string `json:"sbom_sha256"`
	ProvenanceSHA256   string `json:"provenance_sha256"`
	EnginePolicySHA256 string `json:"engine_policy_sha256"`
	Files              int    `json:"files"`
}
type cacheFile struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
}
type cacheInventory struct {
	Schema string      `json:"schema"`
	Files  []cacheFile `json:"files"`
}
type executor interface {
	run(context.Context, Step, string, []string, io.Writer, io.Writer) ([]byte, error)
}
type buildInput struct {
	Request              fnruntime.BuildRequest
	Policy               Policy
	Source               []byte
	Templates            map[string][]byte
	CacheRoot, Workspace string
	Executor             executor
	Stdout, Stderr       io.Writer
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
