package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/guestbuild"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestExactApprovalBytesAndReceipt(t *testing.T) {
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
	uid := uint32(76543)
	now := time.Now().UTC()
	c := config{"staging", uuid.New(), "scanner", "reviewer", pub, reviewer, policy{"ClamAV test", "/run/fixture.sock", uid, now.Add(-time.Minute), now.Add(time.Hour), []guestbuild.Package{}}}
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
	streams := map[string]bool{}
	scan := func(_ context.Context, _ policy, r io.Reader) error {
		v, err := io.ReadAll(r)
		streams[artifact.Digest(v)] = true
		return err
	}
	got, err := produce(c, s, bytes.NewReader(input), key.Seed(), scan)
	var proof ac.ScanReceipt
	if err != nil || !exact(got.Payload, &proof) || proof.Schema != scanDomain || proof.ArtifactID != i.ArtifactID || proof.PolicySHA256 != a.PolicySHA256 || proof.EvidenceSHA256 == "" || !ed25519.Verify(pub, append([]byte(scanDomain+"\x00"), got.Payload...), got.Signature) {
		t.Fatal("unverified scan", err)
	}
	if !streams[i.ArtifactSHA256] {
		t.Fatal("ZIP omitted")
	}
	for _, f := range x.Parsed.Files {
		if !streams[f.SHA256] {
			t.Fatal("file omitted")
		}
	}
	reject := func(name string, c config, s bp.Signed, data []byte, scan scanFunc) {
		t.Helper()
		out, e := produce(c, s, bytes.NewReader(data), key.Seed(), scan)
		if e == nil || len(out.Signature) != 0 || len(out.Payload) != 0 {
			t.Fatal(name)
		}
	}
	reject("missing scanner", c, s, input, nil)
	reject("malware", c, s, input, func(_ context.Context, _ policy, r io.Reader) error {
		b, _ := io.ReadAll(r)
		if bytes.Equal(b, files["handler.mjs"]) {
			return denied
		}
		return nil
	})
	reject("no authorization", c, bp.Signed{}, input, scan)
	reject("trailing", c, s, append(bytes.Clone(input), 1), scan)
	bad := bytes.Clone(input)
	bad[len(source)] ^= 1
	reject("changed", c, s, bad, scan)
	bad = bytes.Clone(input)
	bad[0] ^= 1
	reject("source", c, s, bad, scan)
	a2 := a
	a2.Identity.ManifestSHA256 = i.ArtifactSHA256
	reject("cross-manifest", c, sign(a2), input, scan)
	a2 = a
	a2.ExpiresAt = now
	reject("expired", c, sign(a2), input, scan)
	c2 := c
	c2.Deployment = uuid.New()
	reject("deployment", c2, s, input, scan)
	c2 = c
	c2.Scanner = reviewer
	reject("aliased scanner", c2, s, input, scan)
	c2 = c
	c2.Policy.Packages = []guestbuild.Package{{Name: "required", Version: "1", Integrity: "fixture", Ecosystem: "npm", License: "MIT"}}
	a2 = a
	a2.PolicySHA256 = digest(c2.Policy)
	reject("SBOM", c2, sign(a2), input, scan)
}
