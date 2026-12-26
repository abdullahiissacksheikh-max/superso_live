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
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

func fdigest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

type buildFixture struct {
	*fixture
	job     w.Job
	key     ed25519.PrivateKey
	payload func(mutate func(*buildpolicy.Policy)) buildplane.StoredPolicy
}

// Same construction as migrations/testutil InstallOfflineBuild, with a test key.
func newBuildFixture(t *testing.T) *buildFixture {
	fx := newFixture(t)
	fx.worker.Pool = "build"
	fx.o.Manifest.Workers[0].Pool = "build"
	fx.o.Manifest.Purposes = []string{"job"}
	pub, key, _ := ed25519.GenerateKey(nil)
	fx.o.Manifest.BuildKeys = map[string]ed25519.PublicKey{"build-policy": pub}
	now := time.Now().UTC()
	fx.now = now
	fx.o.Manifest.NotAfter = now.Add(time.Hour).Unix()
	runtimeID := uuid.New()
	rt := w.Runtime{ID: "python-v1", Language: "python", ToolchainVersion: "python3.12", ImageDigest: strings.Repeat("c", 64), AdapterDigest: strings.Repeat("d", 64), OS: "linux", Arch: "amd64", Protocol: "superso.functions/1", Status: "qualified", Capabilities: json.RawMessage("[]"), Family: "python"}
	engine, e := buildpolicy.PolicySHA256("python", "amd64")
	if e != nil {
		t.Fatal(e)
	}
	mk := func(mutate func(*buildpolicy.Policy)) buildplane.StoredPolicy {
		p := buildpolicy.Policy{Schema: buildpolicy.PolicySchemaV2, RuntimeID: "python-v1", Language: "python", OS: "linux", Arch: "amd64", BudgetSchema: buildpolicy.BudgetV3,
			EnginePolicySHA256: engine, TargetRuntimeImageSHA256: rt.ImageDigest, TargetAdapterSHA256: rt.AdapterDigest, BuildRootSHA256: fdigest("root"), BuilderSHA256: fdigest("builder"),
			Tools: map[string]string{}, Templates: map[string]string{}, CacheInventorySHA256: fdigest("cache"), EvidenceSHA256: fdigest("evidence"), NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(2 * time.Hour)}
		steps, _ := buildpolicy.Steps("python")
		for _, s := range steps {
			p.Tools[s.Argv[0]] = fdigest("tool " + s.Argv[0])
		}
		for _, n := range buildpolicy.RequiredTemplates("python") {
			p.Templates[n] = fdigest("template " + n)
		}
		if mutate != nil {
			mutate(&p)
		}
		profile, _ := buildpolicy.ProfileSHA256(p)
		admission, _ := buildplane.AdmissionPolicySHA256(2, 20)
		payload, _ := json.Marshal(map[string]any{"schema": "superso.functions.build-policy/2", "runtime": map[string]any{
			"runtime_registry_id": runtimeID, "runtime_id": "python-v1", "image_digest": rt.ImageDigest, "adapter_digest": rt.AdapterDigest, "language": "python", "family": "python",
			"os": "linux", "arch": "amd64", "profile_sha256": profile, "evidence_sha256": fdigest("host"), "admission_policy_sha256": admission,
			"issued_at": now.Add(-time.Second), "expires_at": now.Add(30 * time.Minute), "max_project_pending_builds": 2, "max_global_pending_builds": 20}, "offline": p})
		// canonical re-encode through the real types (map ordering differs)
		var canonical struct {
			Schema  string          `json:"schema"`
			Runtime json.RawMessage `json:"runtime"`
			Offline json.RawMessage `json:"offline"`
		}
		json.Unmarshal(payload, &canonical)
		var rp struct {
			RuntimeID               uuid.UUID `json:"runtime_registry_id"`
			RuntimeKey              string    `json:"runtime_id"`
			ImageDigest             string    `json:"image_digest"`
			AdapterDigest           string    `json:"adapter_digest"`
			Language                string    `json:"language"`
			Family                  string    `json:"family"`
			OS                      string    `json:"os"`
			Arch                    string    `json:"arch"`
			ProfileSHA256           string    `json:"profile_sha256"`
			EvidenceSHA256          string    `json:"evidence_sha256"`
			AdmissionPolicySHA256   string    `json:"admission_policy_sha256"`
			IssuedAt                time.Time `json:"issued_at"`
			ExpiresAt               time.Time `json:"expires_at"`
			MaxProjectPendingBuilds int       `json:"max_project_pending_builds"`
			MaxGlobalPendingBuilds  int       `json:"max_global_pending_builds"`
		}
		json.Unmarshal(canonical.Runtime, &rp)
		payload, _ = json.Marshal(struct {
			Schema  string             `json:"schema"`
			Runtime any                `json:"runtime"`
			Offline buildpolicy.Policy `json:"offline"`
		}{"superso.functions.build-policy/2", rp, p})
		return buildplane.StoredPolicy{KeyID: "build-policy", Payload: payload, Signature: ed25519.Sign(key, append([]byte("superso.functions.build-policy/2\x00"), payload...))}
	}
	receipt := mk(nil)
	rec, e := buildplane.ParseRecordedBuildProfile(mustJSON(receipt), fx.o.Manifest.BuildKeys)
	if e != nil {
		t.Fatal("fixture receipt invalid:", e)
	}
	profile, _ := buildpolicy.ProfileSHA256(rec.Policy.Offline)
	fx.o.Manifest.BuildProfiles = []string{profile}
	raw := mustJSON(receipt)
	h := sha256.Sum256(raw)
	sha := hex.EncodeToString(h[:])
	jobRuntime := rt
	jobRuntime.Capabilities = mustJSON([]string{buildProfilePrefix + rec.Policy.Runtime.ProfileSHA256, buildReceiptPrefix + sha})
	id := func() *uuid.UUID { x := uuid.New(); return &x }
	build := uuid.New()
	j := w.Job{ID: uuid.New(), ProjectID: fx.o.Manifest.Projects[0], FunctionID: uuid.New(), ResourceID: build, BuildID: &build, SourceID: id(), SourceObjectID: id(),
		RuntimeID: runtimeID, RuntimeKey: "python-v1", Runtime: jobRuntime, Environment: "development", Kind: "build", PolicyEpoch: 1,
		DeadlineAt: now.Add(4 * time.Minute).Truncate(time.Microsecond), BuildProfile: &rec, BuildProfileDigest: sha, WorkerCapabilities: json.RawMessage("[]")}
	fx.f.build = BuildTruth{PolicyEpoch: 1, JobDeadline: j.DeadlineAt, SourceID: *j.SourceID, SourceObjectID: *j.SourceObjectID, RuntimeID: runtimeID, Runtime: rt, Offline: raw}
	fx.f.caps = json.RawMessage("[]")
	return &buildFixture{fx, j, key, mk}
}

func (x *buildFixture) offer(j w.Job) Offer {
	raw, _ := json.Marshal(sp.QualifiedJob{Peer: x.peer(), Job: j})
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: "job", Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func TestBuildJobRequiresPinnedSignedRecordedReceipt(t *testing.T) {
	x := newBuildFixture(t)
	if _, e := x.o.Decide(context.Background(), x.offer(x.job)); e != nil {
		t.Fatal("valid build job refused", e)
	}
	id := func() *uuid.UUID { v := uuid.New(); return &v }
	for name, mutate := range map[string]func(x *buildFixture, j *w.Job){
		"receipt signed by unpinned key": func(x *buildFixture, j *w.Job) {
			_, other, _ := ed25519.GenerateKey(nil)
			r := j.BuildProfile.Receipt
			r.Signature = ed25519.Sign(other, append([]byte("superso.functions.build-policy/2\x00"), r.Payload...))
			c := *j.BuildProfile
			c.Receipt = r
			j.BuildProfile = &c
		},
		"profile not pinned":          func(x *buildFixture, j *w.Job) { x.o.Manifest.BuildProfiles = []string{strings.Repeat("0", 64)} },
		"receipt not on reservation":  func(x *buildFixture, j *w.Job) { x.f.build.Offline = json.RawMessage(`{}`) },
		"digest mismatch":             func(x *buildFixture, j *w.Job) { j.BuildProfileDigest = strings.Repeat("f", 64) },
		"runtime image drift":         func(x *buildFixture, j *w.Job) { j.Runtime.ImageDigest = strings.Repeat("e", 64) },
		"capabilities without prefix": func(x *buildFixture, j *w.Job) { j.Runtime.Capabilities = json.RawMessage("[]") },
		"deadline differs from row":   func(x *buildFixture, j *w.Job) { j.DeadlineAt = j.DeadlineAt.Add(time.Second) },
		"deadline too far": func(x *buildFixture, j *w.Job) {
			x.f.build.JobDeadline = time.Now().Add(time.Hour)
			j.DeadlineAt = x.f.build.JobDeadline
		},
		"source drift":        func(x *buildFixture, j *w.Job) { j.SourceID = id() },
		"source object drift": func(x *buildFixture, j *w.Job) { j.SourceObjectID = id() },
		"resource not build":  func(x *buildFixture, j *w.Job) { j.ResourceID = uuid.New() },
		"epoch drift":         func(x *buildFixture, j *w.Job) { j.PolicyEpoch++ },
		"version set":         func(x *buildFixture, j *w.Job) { j.VersionID = id() },
		"actor set":           func(x *buildFixture, j *w.Job) { j.ActorType = "owner" },
		"unlisted project":    func(x *buildFixture, j *w.Job) { j.ProjectID = uuid.New() },
		"no build keys":       func(x *buildFixture, j *w.Job) { x.o.Manifest.BuildKeys = nil },
		"execution pool peer": func(x *buildFixture, j *w.Job) { x.o.Manifest.Workers[0].Pool = "execution" },
		"policy role":         func(x *buildFixture, j *w.Job) { x.o.Manifest.Role = "policy" },
		"kind execution":      func(x *buildFixture, j *w.Job) { j.Kind = "execution" },
		"db doubt":            func(x *buildFixture, j *w.Job) { x.f.err = context.DeadlineExceeded },
		"worker capabilities": func(x *buildFixture, j *w.Job) { j.WorkerCapabilities = json.RawMessage(`["x"]`) },
	} {
		x := newBuildFixture(t)
		j := x.job
		mutate(x, &j)
		if _, e := x.o.Decide(context.Background(), x.offer(j)); e == nil {
			t.Fatal("build job signed despite:", name)
		}
	}
}
