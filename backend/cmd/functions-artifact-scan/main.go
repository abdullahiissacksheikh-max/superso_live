// One-shot nonproduction scan authority. No guest, upload or RPC chooses a
// signing identity, policy, path, receipt field or executable.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"superso.io/core/internal/modules/functions/credfile"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbuild"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// defaultCredentials is the staging unit's directory, used unchanged when
// systemd does not set CREDENTIALS_DIRECTORY.
const defaultCredentials = "/run/credentials/superso-artifact-scan.service"
const workloadDomain = "superso.functions.artifact-scan-workload/1"
const scanDomain = "superso.functions.artifact-scan/1"

var denied = errors.New("artifact scan denied")

type policy struct {
	Version              string // exact ClamAV VERSION response, excluding NUL
	Socket               string
	UID                  uint32
	NotBefore, ExpiresAt time.Time
	Packages             []guestbuild.Package // exact approved inventory including integrity and license
}
type config struct {
	Stage                 string
	Deployment            uuid.UUID
	ScannerID, ReviewerID string
	Scanner, Reviewer     ed25519.PublicKey
	Policy                policy
}
type workload struct {
	Schema              string
	Deployment          uuid.UUID
	Identity            sp.ArtifactIdentity
	SourceObjectID      uuid.UUID
	SourceBytes         int64
	Offline             buildpolicy.Policy
	PolicySHA256        string
	IssuedAt, ExpiresAt time.Time
}

func exact(b []byte, v any) bool {
	if json.Unmarshal(b, v) != nil {
		return false
	}
	raw, e := json.Marshal(v)
	return e == nil && bytes.Equal(raw, b)
}
func digest(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	return artifact.Digest(b)
}
func validKey(k []byte) bool { return len(k) == 32 && !bytes.Equal(k, make([]byte, 32)) }
func (c config) review(s bp.Signed, now time.Time) (workload, error) {
	var a workload
	p := c.Policy
	if (c.Stage != "staging" && c.Stage != "development" && c.Stage != "production") || c.Deployment == uuid.Nil ||
		!validKey(c.Reviewer) || !validKey(c.Scanner) || bytes.Equal(c.Scanner, c.Reviewer) ||
		c.ScannerID == "" || c.ReviewerID == "" || len(c.ScannerID) > 128 || len(c.ReviewerID) > 128 ||
		c.ReviewerID == c.ScannerID || s.KeyID != c.ReviewerID ||
		!ed25519.Verify(c.Reviewer, append([]byte(workloadDomain+"\x00"), s.Payload...), s.Signature) ||
		!exact(s.Payload, &a) || a.Schema != workloadDomain || a.Deployment != c.Deployment ||
		a.SourceObjectID == uuid.Nil || a.SourceBytes < 1 || a.SourceBytes > artifact.MaxSourceBytes ||
		a.PolicySHA256 != digest(p) || !filepath.IsAbs(p.Socket) || filepath.Clean(p.Socket) != p.Socket ||
		p.UID == 0 || p.UID == uint32(os.Geteuid()) || !strings.HasPrefix(p.Version, "ClamAV ") || len(p.Version) > 512 ||
		p.Packages == nil || len(p.Packages) > 2000 || p.NotBefore.IsZero() || now.Before(p.NotBefore) || now.Before(a.Offline.NotBefore) || a.Offline.NotBefore.IsZero() ||
		a.IssuedAt.After(now) || a.ExpiresAt.Sub(a.IssuedAt) > time.Minute || !now.Before(a.ExpiresAt) ||
		a.ExpiresAt.After(a.Identity.Deadline) || a.ExpiresAt.After(p.ExpiresAt) || a.ExpiresAt.After(a.Offline.ExpiresAt) {
		return workload{}, denied
	}
	i := a.Identity
	for _, id := range []uuid.UUID{i.ProjectID, i.FunctionID, i.SourceID, i.BuildID, i.JobID, i.WorkerID, i.LeaseID, i.ArtifactID} {
		if id == uuid.Nil {
			return workload{}, denied
		}
	}
	h, e := buildpolicy.ProfileSHA256(a.Offline)
	if e != nil || h != i.ProfileSHA256 || i.Stage != c.Stage || !sp.StageEnvironment(i.Stage, i.Environment) || i.Generation < 1 || i.PolicyEpoch < 0 || i.SizeBytes < 1 || i.SizeBytes > artifact.MaxArtifactBytes {
		return workload{}, denied
	}
	for _, v := range p.Packages {
		for _, f := range []string{v.Name, v.Version, v.Ecosystem, v.Integrity, v.License} {
			if strings.TrimSpace(f) == "" || strings.EqualFold(f, "unknown") || strings.EqualFold(f, "NOASSERTION") {
				return workload{}, denied
			}
		}
	}
	return a, nil
}
func inspect(a workload, source, raw []byte) (ac.Inspection, error) {
	i := a.Identity
	if artifact.Digest(source) != i.SourceSHA256 || artifact.Digest(raw) != i.ArtifactSHA256 {
		return ac.Inspection{}, denied
	}
	j := w.Job{Kind: "build", ID: i.JobID, ProjectID: i.ProjectID, FunctionID: i.FunctionID, Environment: i.Environment, BuildID: &i.BuildID, SourceID: &i.SourceID, SourceObjectID: &a.SourceObjectID, RuntimeKey: a.Offline.RuntimeID, Runtime: w.Runtime{Language: a.Offline.Language}, DeadlineAt: i.Deadline, PolicyEpoch: i.PolicyEpoch, BuildProfile: &bp.RecordedBuildProfile{Policy: bp.OfflineRuntimePolicy{Offline: a.Offline, Runtime: bp.RuntimePolicy{ProfileSHA256: i.ProfileSHA256}}}}
	sc := ac.Scope{Job: j, Lease: w.Lease{LeaseID: i.LeaseID, Generation: i.Generation}}
	x, e := ac.InspectImmutable(raw, source, sc)
	var origin struct{ Request fnruntime.BuildRequest }
	if e != nil || json.Unmarshal(x.Provenance, &origin) != nil || origin.Request.SourceManifestSHA256 != i.SourceManifestSHA256 ||
		artifact.Digest(x.Manifest) != i.ManifestSHA256 || artifact.Digest(x.SBOM) != i.SBOMSHA256 || artifact.Digest(x.Provenance) != i.ProvenanceSHA256 || digest(x.Parsed.Files) != i.FilesSHA256 {
		return ac.Inspection{}, denied
	}
	return x, nil
}

type scanFunc func(context.Context, policy, io.Reader) error

func produce(c config, s bp.Signed, in io.Reader, seed []byte, scan scanFunc) (bp.Signed, error) {
	var none bp.Signed
	a, e := c.review(s, time.Now().UTC())
	if e != nil || scan == nil || !validKey(seed) {
		return none, denied
	}
	ctx, cancel := context.WithDeadline(context.Background(), a.ExpiresAt)
	defer cancel()
	i := a.Identity
	source := make([]byte, a.SourceBytes)
	defer clear(source)
	raw := make([]byte, i.SizeBytes)
	defer clear(raw)
	if _, e = io.ReadFull(in, source); e != nil {
		return none, denied
	}
	if _, e = io.ReadFull(in, raw); e != nil {
		return none, denied
	}
	if n, e := io.Copy(io.Discard, io.LimitReader(in, 1)); n != 0 || e != nil {
		return none, denied
	}
	x, e := inspect(a, source, raw)
	var inv struct{ Packages []guestbuild.Package }
	if e != nil || json.Unmarshal(x.SBOM, &inv) != nil || digest(inv.Packages) != digest(c.Policy.Packages) {
		return none, denied
	}
	if scan(ctx, c.Policy, bytes.NewReader(raw)) != nil {
		return none, denied
	}
	for _, f := range x.Parsed.Files {
		r, e := x.OpenFile(f.Path)
		if e != nil {
			return none, denied
		}
		e = scan(ctx, c.Policy, r)
		if r.Close() != nil || e != nil {
			return none, denied
		}
	}
	now := time.Now().UTC()
	if _, e = c.review(s, now); e != nil || ctx.Err() != nil {
		return none, denied
	}
	proof := ac.ScanReceipt{Schema: scanDomain, ProjectID: i.ProjectID, BuildID: i.BuildID, JobID: i.JobID, LeaseID: i.LeaseID, ArtifactID: i.ArtifactID, Generation: i.Generation, PolicyEpoch: i.PolicyEpoch, ArtifactSHA256: i.ArtifactSHA256, ManifestSHA256: i.ManifestSHA256, SBOMSHA256: i.SBOMSHA256, ProvenanceSHA256: i.ProvenanceSHA256, ProfileSHA256: i.ProfileSHA256, PolicySHA256: a.PolicySHA256, IssuedAt: now, ExpiresAt: a.ExpiresAt, EvidenceSHA256: digest(struct {
		Approval bp.Signed
		Engine   string
		Streams  int
	}{s, c.Policy.Version, len(x.Parsed.Files) + 1})}
	body, e := json.Marshal(proof)
	if e != nil {
		return none, denied
	}
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	if !bytes.Equal(key[32:], c.Scanner) {
		return none, denied
	}
	return bp.Signed{KeyID: c.ScannerID, Payload: body, Signature: ed25519.Sign(key, append([]byte(scanDomain+"\x00"), body...))}, nil
}

// credentialDir selects the credentials directory. A systemd-provided
// CREDENTIALS_DIRECTORY must be exactly
// /run/credentials/superso-artifact-scan[-<stage>].service; it returns the
// unit stage suffix ("" for the unscoped staging-default unit).
func credentialDir(env string) (dir, unitStage string, ok bool) {
	if env == "" {
		return defaultCredentials, "", true
	}
	unitStage, ok = scanUnit(env)
	if !ok {
		return "", "", false
	}
	if target, e := filepath.EvalSymlinks(env); e != nil || target != env {
		return "", "", false
	}
	return env, unitStage, true
}

// stageBound binds the unit to the signed config Stage. The unscoped
// (previous) unit name and default path serve only staging.
func stageBound(unitStage, stage string) bool {
	return unitStage == stage || (unitStage == "" && stage == "staging")
}
func scanUnit(dir string) (unitStage string, ok bool) {
	role, unitStage, ok := credfile.Unit(dir)
	return unitStage, ok && role == "scan"
}
func read(dir, name string, limit int64) []byte {
	path := dir + "/" + name
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	st, e := f.Stat()
	lst, le := os.Lstat(path)
	if e != nil || le != nil || !os.SameFile(st, lst) || !credfile.Acceptable(path, lst) || st.Size() < 1 || st.Size() > limit {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(b)) != st.Size() {
		return nil
	}
	return b
}
func run() error {
	if os.Geteuid() == 0 || len(os.Args) != 1 {
		return denied
	}
	dir, unitStage, ok := credentialDir(os.Getenv("CREDENTIALS_DIRECTORY"))
	if !ok {
		return denied
	}
	var c config
	var s bp.Signed
	if !exact(read(dir, "config.json", 1<<20), &c) || !exact(read(dir, "workload.json", 1<<20), &s) || !stageBound(unitStage, c.Stage) {
		return denied
	}
	seed := read(dir, "scanner.seed", 32)
	defer clear(seed)
	out, e := produce(c, s, os.Stdin, seed, clamScan)
	if e != nil {
		return denied
	}
	data, e := json.Marshal(out)
	if e != nil {
		return denied
	}
	_, e = os.Stdout.Write(data)
	return e
}
func main() {
	if run() != nil {
		os.Exit(78)
	}
}
