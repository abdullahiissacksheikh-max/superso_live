package main

import (
	"bytes"

	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/guestbuild"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestTwoIsolatedRoles(t *testing.T) { testRoles(t) }
func testRoles(t *testing.T) (config, sp.ReviewRequest, []byte, review) {
	sc, source, files, prov := inspectionFixture(t)
	raw := zipFixture(t, files)
	x, e := ac.InspectImmutable(raw, source, sc)
	if e != nil {
		t.Fatal(e)
	}
	pub, key, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	reviewer, authority, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	gateway, gkey, _ := ed25519.GenerateKey(nil)
	verifier, vkey, _ := ed25519.GenerateKey(nil)
	manifest, mkey, _ := ed25519.GenerateKey(nil)
	uid := uint32(76543)
	now := time.Now().UTC()
	c := config{"staging", uuid.New(), "scanner", "reviewer", pub, reviewer, policy{"ClamAV test", "/run/fixture.sock", uid, now.Add(-time.Minute), now.Add(time.Hour), []guestbuild.Package{}}, "gateway", "verifier", "manifest", gateway, verifier, manifest}
	j := sc.Job
	i := sp.ArtifactIdentity{Stage: c.Stage, Environment: j.Environment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, SourceID: *j.SourceID, BuildID: *j.BuildID, JobID: j.ID, WorkerID: uuid.New(), LeaseID: sc.Lease.LeaseID, ArtifactID: uuid.New(), Generation: 1, PolicyEpoch: 1, SizeBytes: int64(len(raw)), Deadline: j.DeadlineAt, ArtifactSHA256: artifact.Digest(raw), ManifestSHA256: artifact.Digest(x.Manifest), SBOMSHA256: artifact.Digest(x.SBOM), ProvenanceSHA256: artifact.Digest(x.Provenance), SourceSHA256: artifact.Digest(source), SourceManifestSHA256: prov.ManifestSHA256, ProfileSHA256: prov.ProfileSHA256, FilesSHA256: digest(x.Parsed.Files)}
	a := workload{workloadDomain, c.Deployment, i, *j.SourceObjectID, int64(len(source)), j.BuildProfile.Policy.Offline, digest(c.Policy), now, now.Add(30 * time.Second)}
	sign := func(v workload) bp.Signed {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return bp.Signed{KeyID: c.ReviewerID, Payload: b, Signature: ed25519.Sign(authority, append([]byte(workloadDomain+"\x00"), b...))}
	}
	s := sign(a)
	input := append(bytes.Clone(source), raw...)
	seal := func(id, domain string, pk ed25519.PrivateKey, v any) bp.Signed {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return bp.Signed{KeyID: id, Payload: b, Signature: ed25519.Sign(pk, append([]byte(domain+"\x00"), b...))}
	}
	scan := ac.ScanReceipt{Schema: scanDomain, ProjectID: i.ProjectID, BuildID: i.BuildID, JobID: i.JobID, LeaseID: i.LeaseID, ArtifactID: i.ArtifactID, Generation: i.Generation, PolicyEpoch: i.PolicyEpoch, ArtifactSHA256: i.ArtifactSHA256, ManifestSHA256: i.ManifestSHA256, SBOMSHA256: i.SBOMSHA256, ProvenanceSHA256: i.ProvenanceSHA256, ProfileSHA256: i.ProfileSHA256, PolicySHA256: a.PolicySHA256, IssuedAt: now, ExpiresAt: a.ExpiresAt, EvidenceSHA256: digest(struct {
		Approval bp.Signed
		Engine   string
		Streams  int
	}{s, c.Policy.Version, len(x.Parsed.Files) + 1})}
	obj := bp.ObjectReceipt{Object: bp.ObjectSpec{ID: i.ArtifactID, ProjectID: i.ProjectID, Environment: i.Environment, Kind: "artifact", SHA256: i.ArtifactSHA256, SizeBytes: i.SizeBytes, StorageKey: strings.Join([]string{"private", i.ProjectID.String(), i.Environment, "artifact", i.ArtifactSHA256, i.ArtifactID.String()}, "/")}, EncryptionProtocol: "superso.functions.envelope-aes256gcm/1", EvidenceSHA256: artifact.Digest([]byte("synthetic receipt")), IssuedAt: now, ExpiresAt: now.Add(time.Minute)}
	in := inputs{Workload: s, Scan: seal(c.ScannerID, scanDomain, key, scan), Object: seal(c.GatewayID, objectDomain, gkey, obj)}
	req := sp.ReviewRequest{Schema: sp.ReviewProtocol, Deployment: c.Deployment, Identity: i, SourceObjectID: a.SourceObjectID, SourceBytes: a.SourceBytes, Offline: a.Offline, Object: in.Object}
	permit, e := authorizeWorkload(c, req, bytes.NewReader(input), authority.Seed())
	var approved bp.Signed
	if e != nil || !exact(permit, &approved) {
		t.Fatal("workload")
	}
	if _, e = c.review(approved, time.Now().UTC()); e != nil {
		t.Fatal("verify workload")
	}
	for _, mutate := range []func(*sp.ReviewRequest){
		func(r *sp.ReviewRequest) { r.Identity.ProjectID = uuid.New() },
		func(r *sp.ReviewRequest) { r.Identity.Environment = "production" },
		func(r *sp.ReviewRequest) { r.Deployment = uuid.New() },
		func(r *sp.ReviewRequest) { r.Identity.Stage = "production" },
		func(r *sp.ReviewRequest) { r.Object.KeyID = c.ManifestID },
	} {
		bad := req
		mutate(&bad)
		if _, err := authorizeWorkload(c, bad, bytes.NewReader(input), authority.Seed()); err == nil {
			t.Fatal("foreign grant")
		}
	}
	if _, err := authorizeWorkload(c, req, bytes.NewReader(input), vkey.Seed()); err == nil {
		t.Fatal("wrong role")
	}
	b, err := produce(c, in, bytes.NewReader(input), vkey.Seed(), false)
	var proof bp.ArtifactVerification
	if err != nil || !exact(b, &in.Verification) || !signed(in.Verification, c.VerifierID, verificationDomain, verifier, &proof) || proof.SourceID != i.SourceID || proof.ArtifactSHA256 != i.ArtifactSHA256 || proof.WorkerID != i.WorkerID || proof.BuildProfileSHA256 != i.ProfileSHA256 || proof.VerifiedFilesSHA256 != i.FilesSHA256 {
		t.Fatal("independent verification")
	}
	b, err = produce(c, in, bytes.NewReader(input), mkey.Seed(), true)
	var got reviewInput
	if err != nil || !exact(b, &got) || got.Deployment != c.Deployment || digest(got.Review.Identity) != digest(i) || digest(got.Review.Scan) != digest(in.Scan) || digest(got.Review.Seal.Verification) != digest(in.Verification) || got.Review.Seal.ManifestKeyID != c.ManifestID || artifact.Verify(x.Manifest, i.ArtifactSHA256, c.ManifestID, got.Review.Seal.ManifestSignature, manifest) != nil {
		t.Fatal("independent seal")
	}

	observer, obsKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	obs := observation{Observer: observer, Input: got}
	envelope, err := issue(c, in, bytes.NewReader(input), obsKey.Seed(), false, &obs)
	var witness sp.Envelope
	if err != nil || !exact(envelope, &witness) {
		t.Fatal("observer acceptance")
	}
	rawStatement, _ := json.Marshal(witness.Statement)
	if !ed25519.Verify(observer, append([]byte(sp.Domain), rawStatement...), witness.Signature) || witness.Statement.Purpose != "artifact-review" || witness.Statement.Binding != digest(i) || witness.Statement.Deployment != c.Deployment.String() || witness.Statement.Expires > i.Deadline.Unix() || witness.Statement.Expires <= witness.Statement.Issued {
		t.Fatal("observer binding")
	}
	denyObservation := func(o observation, seed []byte) {
		if body, err := issue(c, in, bytes.NewReader(input), seed, false, &o); err == nil || len(body) != 0 {
			t.Fatal("unqualified witness")
		}
	}
	denyObservation(obs, mkey.Seed())
	badObs := obs
	badObs.Observer = c.Manifest
	denyObservation(badObs, mkey.Seed())
	badObs = obs
	badObs.Input.Deployment = uuid.New()
	denyObservation(badObs, obsKey.Seed())
	badObs = obs
	badObs.Input.Review.Identity.LeaseID = uuid.New()
	denyObservation(badObs, obsKey.Seed())
	badObs = obs
	badObs.Input.Review.Seal.ManifestSignature = make([]byte, 64)
	denyObservation(badObs, obsKey.Seed())
	badObs = obs
	badObs.Input.Pins.PolicySHA256 = ""
	denyObservation(badObs, obsKey.Seed())

	reject := func(name string, c config, in inputs, seed, data []byte, manifest bool) {
		t.Helper()
		b, err := produce(c, in, bytes.NewReader(data), seed, manifest)
		if err == nil || b != nil {
			t.Fatal(name)
		}
	}
	reject("role swap", c, in, mkey.Seed(), input, false)
	reject("role swap", c, in, vkey.Seed(), input, true)
	invalid := c
	invalid.Gateway = invalid.Reviewer
	reject("shared authority", invalid, in, vkey.Seed(), input, false)
	invalid = c
	invalid.ManifestID = invalid.VerifierID
	reject("shared ID", invalid, in, mkey.Seed(), input, true)
	iv := in
	iv.Verification = bp.Signed{}
	reject("missing verifier", c, iv, mkey.Seed(), input, true)
	iv = in
	proof.LeaseID = uuid.New()
	iv.Verification = seal(c.VerifierID, verificationDomain, vkey, proof)
	reject("verifier lease", c, iv, mkey.Seed(), input, true)
	iv = in
	obj2 := obj
	obj2.EvidenceSHA256 = artifact.Digest([]byte("reread"))
	iv.Object = seal(c.GatewayID, objectDomain, gkey, obj2)
	reject("reread changes evidence", c, iv, mkey.Seed(), input, true)
	for _, manifest := range []bool{false, true} {
		seed := vkey.Seed()
		if manifest {
			seed = mkey.Seed()
		}
		reject("extra input", c, in, seed, append(bytes.Clone(input), 0), manifest)
		reject("truncation", c, in, seed, input[:len(input)-1], manifest)
		broken := bytes.Clone(input)
		broken[len(source)] ^= 1
		reject("artifact tamper", c, in, seed, broken, manifest)
		iv = in
		obj2 = obj
		obj2.Object.StorageKey += "x"
		iv.Object = seal(c.GatewayID, objectDomain, gkey, obj2)
		reject("wrong custody", c, iv, seed, input, manifest)
		iv = in
		obj2 = obj
		obj2.ExpiresAt = now
		iv.Object = seal(c.GatewayID, objectDomain, gkey, obj2)
		reject("expired", c, iv, seed, input, manifest)
		iv = in
		sc2 := scan
		sc2.Generation++
		iv.Scan = seal(c.ScannerID, scanDomain, key, sc2)
		reject("foreign scan", c, iv, seed, input, manifest)
		iv = in
		a2 := a
		a2.Identity.WorkerID = uuid.New()
		iv.Workload = sign(a2)
		reject("scan workload replay", c, iv, seed, input, manifest)
		iv = in
		iv.Object = seal(c.GatewayID, objectDomain, key, obj)
		reject("wrong gateway key", c, iv, seed, input, manifest)
		iv = in
		iv.Scan = seal(c.ScannerID, scanDomain, gkey, scan)
		reject("wrong scanner key", c, iv, seed, input, manifest)
	}
	return c, req, input, got.Review
}
