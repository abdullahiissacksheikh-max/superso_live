package observer

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type readyFixture struct {
	*fixture
	job     w.Job
	signer  ed25519.PrivateKey
	profile d.Profile
}

func signedProfile(t *testing.T, key ed25519.PrivateKey, p d.Profile) StoredProfile {
	payload, _ := json.Marshal(p)
	s := d.Signed{KeyID: "s9-readiness", Payload: payload, Signature: ed25519.Sign(key, append([]byte(d.ProfilePurpose+"\x00"), payload...))}
	raw, _ := json.Marshal(s)
	h := sha256.Sum256(raw)
	return StoredProfile{Raw: raw, Digest: hex.EncodeToString(h[:])}
}

func newReadyFixture(t *testing.T) *readyFixture {
	fx := newFixture(t)
	fx.worker.Pool = "readiness"
	fx.o.Manifest.Workers[0].Pool = "readiness"
	fx.o.Manifest.Purposes = []string{"readiness-job", "readiness-assignment"}
	pub, signer, _ := ed25519.GenerateKey(nil)
	fx.o.Manifest.ReadinessKeys = map[string]ed25519.PublicKey{"s9-readiness": pub}
	fx.o.Manifest.ArtifactKeyIDs = []string{"s9-sealer"}
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	rt := w.Runtime{ID: "python-v1", Language: "python", ToolchainVersion: "python3.12", ImageDigest: strings.Repeat("c", 64), AdapterDigest: strings.Repeat("d", 64), OS: "linux", Arch: "amd64", Protocol: "superso.functions/1", Status: "qualified", Capabilities: json.RawMessage("[]"), Family: "python"}
	j := w.Job{Runtime: rt, ProjectID: fx.o.Manifest.Projects[0], FunctionID: uuid.New(), RuntimeID: uuid.New(), Environment: "development", Kind: "readiness",
		RuntimeKey: "python-v1", PolicyEpoch: 4, BuildID: id(), SourceID: id(), ArtifactID: id(), ConfigurationID: id(), VersionID: id(), WorkerCapabilities: json.RawMessage("[]")}
	policy, _ := d.AdmissionPolicySHA256(4, 16)
	now := time.Now().UTC().Truncate(time.Second)
	c := d.Candidate{ProjectID: j.ProjectID, Environment: "development", FunctionID: j.FunctionID, DeploymentID: uuid.New(), JobID: uuid.New(), Generation: 7, PolicyEpoch: 4,
		VersionID: *j.VersionID, ConfigurationID: *j.ConfigurationID, ConfigurationHash: strings.Repeat("1", 64), ConfigurationSnapshotSHA256: strings.Repeat("2", 64),
		ArtifactID: *j.ArtifactID, ArtifactSHA256: strings.Repeat("3", 64), ManifestSHA256: strings.Repeat("4", 64), RuntimeID: j.RuntimeID, RuntimeKey: "python-v1",
		RuntimeImageSHA256: rt.ImageDigest, AdapterSHA256: rt.AdapterDigest, Language: "python", Family: "python", OS: "linux", Arch: "amd64",
		Resources: d.Resources{MemoryMiB: 256, CPUMillis: 500, PIDs: 64, TmpMiB: 64, DeadlineSeconds: 30, LogBytes: 1 << 20}, DeadlineAt: now.Add(30 * time.Second)}
	p := d.Profile{Schema: d.ProfilePurpose, Candidate: c, AdmissionPolicySHA256: policy, MaxProjectPending: 4, MaxGlobalPending: 16, Protocol: "superso.functions/1",
		SyntheticOnly: true, Network: "none", EvidenceSHA256: strings.Repeat("5", 64), IssuedAt: now, ExpiresAt: now.Add(4 * time.Minute)}
	template := p
	template.Candidate.JobID, template.Candidate.DeploymentID = uuid.Nil, uuid.Nil
	template.Candidate.DeadlineAt, template.IssuedAt, template.ExpiresAt = time.Time{}, time.Time{}, time.Time{}
	j.ReadinessProfile = &template
	fx.f.version = VersionTruth{PolicyEpoch: 4, Generation: 7, BuildID: *j.BuildID, SourceID: *j.SourceID, ArtifactID: *j.ArtifactID, RuntimeID: j.RuntimeID, Runtime: rt}
	fx.f.profiles = []StoredProfile{signedProfile(t, signer, p)}
	fx.f.caps, fx.f.artifactKey = json.RawMessage("[]"), "s9-sealer"
	return &readyFixture{fx, j, signer, p}
}

func (x *readyFixture) offer(purpose, key string, j w.Job) Offer {
	raw, _ := json.Marshal(dispatchScope{Stage: x.o.Manifest.Stage, Deployment: x.o.Manifest.Deployment, Subject: struct {
		Peer w.Peer
		Job  w.Job
	}{x.peer(), j}, ArtifactKeyID: key})
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func TestReadinessTemplateRequiresSignedRecordedProfile(t *testing.T) {
	x := newReadyFixture(t)
	if _, e := x.o.Decide(context.Background(), x.offer("readiness-job", "", x.job)); e != nil {
		t.Fatal("valid readiness-job refused", e)
	}
	x.o.Manifest.Role = "policy"
	if _, e := x.o.Decide(context.Background(), x.offer("readiness-assignment", "s9-sealer", x.job)); e != nil {
		t.Fatal("valid readiness-assignment refused", e)
	}
	id := func() *uuid.UUID { v := uuid.New(); return &v }
	for name, mutate := range map[string]func(x *readyFixture, j *w.Job, purpose, key *string){
		"profile signed by unpinned key": func(x *readyFixture, j *w.Job, p, k *string) {
			_, other, _ := ed25519.GenerateKey(nil)
			x.f.profiles = []StoredProfile{signedProfile(t, other, x.profile)}
		},
		"profile not recorded": func(x *readyFixture, j *w.Job, p, k *string) { x.f.profiles = nil },
		"template resource drift": func(x *readyFixture, j *w.Job, p, k *string) {
			c := *j.ReadinessProfile
			c.Candidate.Resources.MemoryMiB = 4096
			j.ReadinessProfile = &c
		},
		"template snapshot drift": func(x *readyFixture, j *w.Job, p, k *string) {
			c := *j.ReadinessProfile
			c.Candidate.ConfigurationSnapshotSHA256 = strings.Repeat("9", 64)
			j.ReadinessProfile = &c
		},
		"generation moved on":   func(x *readyFixture, j *w.Job, p, k *string) { x.f.version.Generation = 8 },
		"epoch drift":           func(x *readyFixture, j *w.Job, p, k *string) { j.PolicyEpoch++ },
		"version build drift":   func(x *readyFixture, j *w.Job, p, k *string) { j.BuildID = id() },
		"deployment id kept":    func(x *readyFixture, j *w.Job, p, k *string) { j.DeploymentID = id() },
		"profile digest kept":   func(x *readyFixture, j *w.Job, p, k *string) { j.ReadinessProfileDigest = strings.Repeat("a", 64) },
		"actor set":             func(x *readyFixture, j *w.Job, p, k *string) { j.ActorType = "owner" },
		"unlisted project":      func(x *readyFixture, j *w.Job, p, k *string) { j.ProjectID = uuid.New() },
		"execution pool peer":   func(x *readyFixture, j *w.Job, p, k *string) { x.o.Manifest.Workers[0].Pool = "execution" },
		"no readiness keys":     func(x *readyFixture, j *w.Job, p, k *string) { x.o.Manifest.ReadinessKeys = nil },
		"job with artifact key": func(x *readyFixture, j *w.Job, p, k *string) { *k = "s9-sealer" },
		"assignment wrong role": func(x *readyFixture, j *w.Job, p, k *string) { *p, *k = "readiness-assignment", "s9-sealer" },
		"capabilities drift":    func(x *readyFixture, j *w.Job, p, k *string) { j.WorkerCapabilities = json.RawMessage(`["x"]`) },
	} {
		x := newReadyFixture(t)
		j, purpose, key := x.job, "readiness-job", ""
		mutate(x, &j, &purpose, &key)
		if _, e := x.o.Decide(context.Background(), x.offer(purpose, key, j)); e == nil {
			t.Fatal("readiness signed despite:", name)
		}
	}
	for name, mutate := range map[string]func(x *readyFixture, key *string){
		"unpinned artifact key": func(x *readyFixture, k *string) { *k = "other" },
		"recorded key differs":  func(x *readyFixture, k *string) { x.f.artifactKey = "other" },
	} {
		x := newReadyFixture(t)
		x.o.Manifest.Role = "policy"
		key := "s9-sealer"
		mutate(x, &key)
		if _, e := x.o.Decide(context.Background(), x.offer("readiness-assignment", key, x.job)); e == nil {
			t.Fatal("readiness-assignment signed despite:", name)
		}
	}
}
