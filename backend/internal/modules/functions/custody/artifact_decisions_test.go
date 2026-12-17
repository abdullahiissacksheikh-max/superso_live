package custody_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/custody"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestDetachedArtifactReviewExecutable(t *testing.T) {
	// No provider or production keys. The scanner and sealer signatures are
	// synthetic. The binary, socket, DB, ledger and native W05 are exercised.
	dir, e := os.MkdirTemp("/tmp", "w05-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	exe := filepath.Join(dir, "authority")
	cmd := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", exe, "../../../../cmd/functions-authority")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "GOPROXY=off", "TMPDIR=/tmp", "GOENV=off"}
	if e = cmd.Run(); e != nil {
		t.Fatal("build", e)
	}
	encode := func(v any) []byte {
		raw, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	f := custody.NewReviewFixture(t)
	observer, signer, _ := ed25519.GenerateKey(nil)
	challenge, key, _ := ed25519.GenerateKey(nil)
	deployment := uuid.New()
	socket := filepath.Join(dir, "policy")
	folder := filepath.Join(dir, "grants")
	if os.Mkdir(folder, 0700) != nil {
		t.Fatal("directory")
	}
	pins := struct {
		ScannerID, VerifierID, ManifestID, PolicySHA256 string
		Scanner, Verifier                               ed25519.PublicKey
	}{f.Scan.KeyID, f.Candidate.Verification.KeyID, f.Candidate.ManifestKeyID, f.Store.ScanPolicySHA256, f.Scanner, f.Verifier}
	cfg := encode(struct {
		Artifacts                      any
		Stage, Role, Socket, Directory string
		Deployment                     uuid.UUID
		Observer                       ed25519.PublicKey
		Seed                           []byte
	}{pins, "staging", "policy", socket, folder, deployment, observer, key.Seed()})
	path := filepath.Join(dir, "profile")
	if os.WriteFile(path, cfg, 0600) != nil {
		t.Fatal("profile")
	}
	server := exec.CommandContext(ctx, exe, "run", path, artifact.Digest(cfg))
	server.Env = []string{}
	if e = server.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { cancel(); _ = server.Wait() }()
	var proof *sp.Authority
	for n := 0; n < 100; n++ {
		proof, e = sp.Connect(folder, socket, deployment, challenge)
		if e == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if e != nil {
		t.Fatal("listen", e)
	}
	defer proof.Close()
	policy := &sp.Policy{Proof: proof, DB: f.Store.DB, Stage: "staging", ArtifactReviews: true}
	f.Store.Scanner = policy
	f.Store.Sealer = policy
	var a ac.ScanReceipt
	var b bp.ArtifactVerification
	if json.Unmarshal(f.Scan.Payload, &a) != nil || json.Unmarshal(f.Candidate.Verification.Payload, &b) != nil {
		t.Fatal("proof")
	}
	identity := sp.ArtifactIdentity{Stage: "staging", Environment: b.Environment, ProjectID: a.ProjectID, FunctionID: b.FunctionID, SourceID: b.SourceID, BuildID: a.BuildID, JobID: a.JobID, WorkerID: b.WorkerID, LeaseID: a.LeaseID, ArtifactID: a.ArtifactID, Generation: a.Generation, PolicyEpoch: a.PolicyEpoch, SizeBytes: f.Size, Deadline: f.Scope.Job.DeadlineAt.UTC(), ArtifactSHA256: a.ArtifactSHA256, ManifestSHA256: a.ManifestSHA256, SBOMSHA256: a.SBOMSHA256, ProvenanceSHA256: a.ProvenanceSHA256, ProfileSHA256: a.ProfileSHA256, SourceSHA256: b.SourceSHA256, SourceManifestSHA256: b.SourceManifestSHA256, FilesSHA256: b.VerifiedFilesSHA256}
	review := struct {
		Identity sp.ArtifactIdentity
		Scan     bp.Signed
		Seal     sp.ArtifactSeal
	}{identity, f.Scan, sp.ArtifactSeal{Verification: f.Candidate.Verification, ManifestKeyID: f.Candidate.ManifestKeyID, ManifestSignature: f.Candidate.ManifestSignature}}
	prepare := func() ([]byte, error) {
		raw := encode(struct {
			Deployment   uuid.UUID
			Pins, Review any
		}{deployment, pins, review})
		cmd := exec.CommandContext(ctx, exe, "prepare", "artifact-review")
		cmd.Env = []string{}
		cmd.Stdin = bytes.NewReader(raw)
		return cmd.Output()
	}
	review.Identity.LeaseID = uuid.New()
	if _, e = prepare(); e == nil {
		t.Fatal("lease drift")
	}
	review.Identity = identity
	review.Identity.ManifestSHA256 = artifact.Digest([]byte("drift"))
	if _, e = prepare(); e == nil {
		t.Fatal("manifest drift")
	}
	review.Identity = identity
	review.Scan.Signature[0] ^= 1
	if _, e = prepare(); e == nil {
		t.Fatal("scanner signature")
	}
	review.Scan.Signature[0] ^= 1
	message, e := prepare()
	if e != nil {
		t.Fatal("prepare", e)
	}
	cmd = exec.CommandContext(ctx, exe, "assemble")
	cmd.Env = []string{}
	cmd.Stdin = bytes.NewReader(encode(struct {
		Message, Signature []byte
		Observer           ed25519.PublicKey
	}{message, ed25519.Sign(signer, message), observer}))
	grant, e := cmd.Output()
	if e != nil {
		t.Fatal("assemble", e)
	}
	name := filepath.Join(folder, "artifact-review-"+artifact.Digest(encode(identity))+".json")
	install := func(raw []byte) {
		if os.WriteFile(name, raw, 0600) != nil {
			t.Fatal("write")
		}
	}
	if _, e = f.Register(); e == nil {
		t.Fatal("unapproved")
	}
	var expired sp.Envelope
	if json.Unmarshal(grant, &expired) != nil {
		t.Fatal("grant")
	}
	expired.Statement.Issued = time.Now().Unix() - 10
	expired.Statement.Expires = time.Now().Unix() - 1
	expired.Signature = ed25519.Sign(signer, append([]byte(sp.Domain), encode(expired.Statement)...))
	install(encode(expired))
	if _, e = f.Register(); e == nil {
		t.Fatal("stale approval")
	}
	install(grant)
	reg, e := f.Register()
	if e != nil || reg.ID != a.ArtifactID || reg.State != "quarantined" {
		t.Fatal("register", e)
	}
	if os.Remove(name) != nil {
		t.Fatal("withdraw")
	}
	if _, e = f.Register(); e == nil {
		t.Fatal("revoked approval")
	}
	install(grant)
	f.Complete()
}
