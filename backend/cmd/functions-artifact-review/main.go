package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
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

const verifierUnit = "/run/credentials/superso-artifact-verify.service"
const manifestUnit = "/run/credentials/superso-artifact-manifest.service"
const objectDomain = "superso.functions.private-object/1"
const verificationDomain = "superso.functions.verified-build-artifact/1"
const workloadDomain = "superso.functions.artifact-scan-workload/1"
const scanDomain = "superso.functions.artifact-scan/1"

var denied = errors.New("artifact review denied")

// Wire-compatible with functions-artifact-scan. Both authorities verify
// the same independent workload and scan evidence from private custody.
type policy struct {
	Version              string // exact ClamAV VERSION response, excluding NUL
	Socket               string
	UID                  uint32
	NotBefore, ExpiresAt time.Time
	Packages             []guestbuild.Package // exact approved inventory including integrity and license
}
type config struct {
	Stage                             string
	Deployment                        uuid.UUID
	ScannerID, ReviewerID             string
	Scanner, Reviewer                 ed25519.PublicKey
	Policy                            policy
	GatewayID, VerifierID, ManifestID string
	Gateway, Verifier, Manifest       ed25519.PublicKey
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
	if !validKey(c.Reviewer) || s.KeyID != c.ReviewerID || !ed25519.Verify(c.Reviewer, append([]byte(workloadDomain+"\x00"), s.Payload...), s.Signature) || !exact(s.Payload, &a) || !c.validWorkload(a, now) {
		return workload{}, denied
	}
	return a, nil
}
func (c config) validWorkload(a workload, now time.Time) bool {
	p := c.Policy
	if (c.Stage != "staging" && c.Stage != "development" && c.Stage != "production") || c.Deployment == uuid.Nil ||
		!validKey(c.Reviewer) || !validKey(c.Scanner) || bytes.Equal(c.Scanner, c.Reviewer) ||
		c.ScannerID == "" || c.ReviewerID == "" || len(c.ScannerID) > 128 || len(c.ReviewerID) > 128 ||
		c.ReviewerID == c.ScannerID || a.Schema != workloadDomain || a.Deployment != c.Deployment ||
		a.SourceObjectID == uuid.Nil || a.SourceBytes < 1 || a.SourceBytes > artifact.MaxSourceBytes ||
		a.PolicySHA256 != digest(p) || !filepath.IsAbs(p.Socket) || filepath.Clean(p.Socket) != p.Socket ||
		p.UID == 0 || p.UID == uint32(os.Geteuid()) || !strings.HasPrefix(p.Version, "ClamAV ") || len(p.Version) > 512 ||
		p.Packages == nil || len(p.Packages) > 2000 || p.NotBefore.IsZero() || now.Before(p.NotBefore) || now.Before(a.Offline.NotBefore) || a.Offline.NotBefore.IsZero() ||
		a.IssuedAt.After(now) || a.ExpiresAt.Sub(a.IssuedAt) > time.Minute || !now.Before(a.ExpiresAt) ||
		a.ExpiresAt.After(a.Identity.Deadline) || a.ExpiresAt.After(p.ExpiresAt) || a.ExpiresAt.After(a.Offline.ExpiresAt) {
		return false
	}
	i := a.Identity
	for _, id := range []uuid.UUID{i.ProjectID, i.FunctionID, i.SourceID, i.BuildID, i.JobID, i.WorkerID, i.LeaseID, i.ArtifactID} {
		if id == uuid.Nil {
			return false
		}
	}
	h, e := buildpolicy.ProfileSHA256(a.Offline)
	if e != nil || h != i.ProfileSHA256 || i.Stage != c.Stage || !sp.StageEnvironment(i.Stage, i.Environment) || i.Generation < 1 || i.PolicyEpoch < 0 || i.SizeBytes < 1 || i.SizeBytes > artifact.MaxArtifactBytes {
		return false
	}
	for _, v := range p.Packages {
		for _, f := range []string{v.Name, v.Version, v.Ecosystem, v.Integrity, v.License} {
			if strings.TrimSpace(f) == "" || strings.EqualFold(f, "unknown") || strings.EqualFold(f, "NOASSERTION") {
				return false
			}
		}
	}
	return true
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

type inputs struct{ Workload, Scan, Object, Verification bp.Signed }
type pins struct {
	ScannerID, VerifierID, ManifestID, PolicySHA256 string
	Scanner, Verifier                               ed25519.PublicKey
}
type review struct {
	Identity sp.ArtifactIdentity
	Scan     bp.Signed
	Seal     sp.ArtifactSeal
}

// Exact input to the existing functions-authority prepareReview path.
type reviewInput struct {
	Deployment uuid.UUID
	Pins       pins
	Review     review
}

func (c config) separate() bool {
	ids := []string{c.ReviewerID, c.ScannerID, c.GatewayID, c.VerifierID, c.ManifestID}
	keys := []ed25519.PublicKey{c.Reviewer, c.Scanner, c.Gateway, c.Verifier, c.Manifest}
	for j, id := range ids {
		if id == "" || len(id) > 128 || strings.TrimSpace(id) != id || !validKey(keys[j]) {
			return false
		}
		for k := 0; k < j; k++ {
			if id == ids[k] || bytes.Equal(keys[j], keys[k]) {
				return false
			}
		}
	}
	return true
}
func signed(s bp.Signed, id, domain string, key ed25519.PublicKey, out any) bool {
	return s.KeyID == id && len(s.Payload) <= 16<<10 && ed25519.Verify(key, append([]byte(domain+"\x00"), s.Payload...), s.Signature) && exact(s.Payload, out)
}
func matchesObject(obj bp.ObjectReceipt, i sp.ArtifactIdentity, now time.Time) bool {
	storage := strings.Join([]string{"private", i.ProjectID.String(), i.Environment, "artifact", i.ArtifactSHA256, i.ArtifactID.String()}, "/")
	spec := bp.ObjectSpec{ID: i.ArtifactID, ProjectID: i.ProjectID, Environment: i.Environment, Kind: "artifact", SHA256: i.ArtifactSHA256, SizeBytes: i.SizeBytes, StorageKey: storage}
	h, e := hex.DecodeString(obj.EvidenceSHA256)
	if obj.Object != spec || obj.EncryptionProtocol != "superso.functions.envelope-aes256gcm/1" ||
		e != nil || !validKey(h) || hex.EncodeToString(h) != obj.EvidenceSHA256 ||
		obj.IssuedAt.After(now) || obj.ExpiresAt.Sub(obj.IssuedAt) > time.Hour || !now.Before(obj.ExpiresAt) {
		return false
	}
	return true
}
func assess(c config, in inputs, a workload, x ac.Inspection, now time.Time) (bp.ArtifactVerification, error) {
	var none bp.ArtifactVerification
	var scan ac.ScanReceipt
	var obj bp.ObjectReceipt
	i := a.Identity
	if !signed(in.Scan, c.ScannerID, scanDomain, c.Scanner, &scan) || !signed(in.Object, c.GatewayID, objectDomain, c.Gateway, &obj) {
		return none, denied
	}
	evidence := digest(struct {
		Approval bp.Signed
		Engine   string
		Streams  int
	}{in.Workload, c.Policy.Version, len(x.Parsed.Files) + 1})
	expected := ac.ScanReceipt{Schema: scanDomain, ProjectID: i.ProjectID, BuildID: i.BuildID, JobID: i.JobID, LeaseID: i.LeaseID, ArtifactID: i.ArtifactID, Generation: i.Generation, PolicyEpoch: i.PolicyEpoch, ArtifactSHA256: i.ArtifactSHA256, ManifestSHA256: i.ManifestSHA256, SBOMSHA256: i.SBOMSHA256, ProvenanceSHA256: i.ProvenanceSHA256, ProfileSHA256: i.ProfileSHA256, PolicySHA256: a.PolicySHA256, IssuedAt: scan.IssuedAt, ExpiresAt: a.ExpiresAt, EvidenceSHA256: evidence}
	if scan != expected || scan.IssuedAt.Before(a.IssuedAt) || scan.IssuedAt.After(now) ||
		!matchesObject(obj, i, now) {
		return none, denied
	}
	expires := a.ExpiresAt
	if obj.ExpiresAt.Before(expires) {
		expires = obj.ExpiresAt
	}
	if expires.Unix() <= now.Unix() {
		return none, denied
	}
	v := bp.ArtifactVerification{
		BuildID: i.BuildID, SourceID: i.SourceID, FunctionID: i.FunctionID, ProjectID: i.ProjectID, JobID: i.JobID, LeaseID: i.LeaseID, WorkerID: i.WorkerID, Environment: i.Environment, Generation: i.Generation, PolicyEpoch: i.PolicyEpoch, ArtifactID: i.ArtifactID,
		ArtifactSHA256: i.ArtifactSHA256, ManifestSHA256: i.ManifestSHA256, SourceSHA256: i.SourceSHA256, SourceManifestSHA256: i.SourceManifestSHA256, BuildProfileSHA256: i.ProfileSHA256, VerifiedFilesSHA256: i.FilesSHA256,
		EvidenceSHA256: digest(struct {
			Deployment             uuid.UUID
			Workload, Scan, Object bp.Signed
		}{c.Deployment, in.Workload, in.Scan, in.Object}),
		IssuedAt: now, ExpiresAt: expires}
	return v, nil
}
func produce(c config, in inputs, stream io.Reader, seed []byte, manifest bool) ([]byte, error) {
	return issue(c, in, stream, seed, manifest, nil)
}
func issue(c config, in inputs, stream io.Reader, seed []byte, manifest bool, obs *observation) ([]byte, error) {
	if !c.separate() || !validKey(seed) {
		return nil, denied
	}
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	want := c.Verifier
	if obs != nil {
		if manifest || !obs.distinct(c) {
			return nil, denied
		}
		want = obs.Observer
	} else if manifest {
		want = c.Manifest
	}
	if !bytes.Equal(key[32:], want) {
		return nil, denied
	}
	a, e := c.review(in.Workload, time.Now().UTC())
	if e != nil {
		return nil, denied
	}
	source := make([]byte, a.SourceBytes)
	defer clear(source)
	raw := make([]byte, a.Identity.SizeBytes)
	defer clear(raw)
	if _, e = io.ReadFull(stream, source); e != nil {
		return nil, denied
	}
	if _, e = io.ReadFull(stream, raw); e != nil {
		return nil, denied
	}
	if n, err := io.Copy(io.Discard, io.LimitReader(stream, 1)); n != 0 || err != nil {
		return nil, denied
	}
	x, e := inspect(a, source, raw)
	var inventory struct{ Packages []guestbuild.Package }
	if e != nil || json.Unmarshal(x.SBOM, &inventory) != nil || digest(inventory.Packages) != digest(c.Policy.Packages) {
		return nil, denied
	}
	now := time.Now().UTC()
	if _, err := c.review(in.Workload, now); err != nil {
		return nil, denied
	}
	v, e := assess(c, in, a, x, now)
	if e != nil {
		return nil, denied
	}
	if !manifest && obs == nil {
		body, e := json.Marshal(v)
		if e != nil {
			return nil, denied
		}
		return json.Marshal(bp.Signed{KeyID: c.VerifierID, Payload: body, Signature: ed25519.Sign(key, append([]byte(verificationDomain+"\x00"), body...))})
	}
	var got bp.ArtifactVerification
	var scan ac.ScanReceipt
	var obj bp.ObjectReceipt
	if !signed(in.Verification, c.VerifierID, verificationDomain, c.Verifier, &got) || !exact(in.Scan.Payload, &scan) || !exact(in.Object.Payload, &obj) || got.IssuedAt.After(now) || got.IssuedAt.Before(scan.IssuedAt) || got.IssuedAt.Before(obj.IssuedAt) {
		return nil, denied
	}
	v.IssuedAt = got.IssuedAt
	if got != v {
		return nil, denied
	}
	if obs != nil {
		return obs.receipt(c, in, a, x.Manifest, v.ExpiresAt, key)
	}
	sig, e := artifact.Sign(x.Manifest, a.Identity.ArtifactSHA256, c.ManifestID, key)
	if e != nil || artifact.Verify(x.Manifest, a.Identity.ArtifactSHA256, c.ManifestID, sig, c.Manifest) != nil {
		return nil, denied
	}
	return json.Marshal(reviewInput{c.Deployment, pins{c.ScannerID, c.VerifierID, c.ManifestID, a.PolicySHA256, c.Scanner, c.Verifier}, review{a.Identity, in.Scan, sp.ArtifactSeal{Verification: in.Verification, ManifestKeyID: c.ManifestID, ManifestSignature: sig}}})
}
func read(dir, name string, limit int64) []byte {
	path := filepath.Join(dir, name)
	st, e := os.Lstat(path)
	if e != nil || !credfile.Acceptable(path, st) || st.Size() < 1 || st.Size() > limit {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	fi, e := f.Stat()
	if e != nil || !os.SameFile(fi, st) {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(b)) != st.Size() {
		return nil
	}
	return b
}
func run() error {
	dir := os.Getenv("CREDENTIALS_DIRECTORY")
	manifest := dir == manifestUnit
	if runtime.GOOS != "linux" || os.Geteuid() == 0 || os.Geteuid() != os.Getuid() || len(os.Args) != 1 || (!manifest && dir != verifierUnit && dir != reviewerUnit && dir != intakeUnit && dir != observerUnit) {
		return denied
	}
	target, e := filepath.EvalSymlinks(dir)
	if e != nil || target != dir {
		return denied
	}
	if dir == intakeUnit {
		return intake()
	}
	if dir == reviewerUnit {
		return runWorkload(dir)
	}
	var c config
	var in inputs
	entries := map[string]any{"config.json": &c, "workload.json": &in.Workload, "scan.json": &in.Scan, "object.json": &in.Object}
	key := "verifier.seed"
	var obs *observation
	if dir == observerUnit {
		obs = &observation{}
		entries["observer.json"] = &obs.Observer
		entries["review.json"] = &obs.Input
		entries["verification.json"] = &in.Verification
		key = "observer.seed"
	} else if manifest {
		entries["verification.json"] = &in.Verification
		key = "manifest.seed"
	}
	files, e := os.ReadDir(dir)
	if e != nil || len(files) != len(entries)+1 {
		return denied
	}
	for name, out := range entries {
		if !exact(read(dir, name, 1<<20), out) {
			return denied
		}
	}
	seed := read(dir, key, 32)
	defer clear(seed)
	b, e := issue(c, in, os.Stdin, seed, manifest, obs)
	if e != nil {
		return denied
	}
	n, e := os.Stdout.Write(b)
	if e != nil || n != len(b) {
		return denied
	}
	return nil
}
func main() {
	if run() != nil {
		os.Exit(78)
	}
}
