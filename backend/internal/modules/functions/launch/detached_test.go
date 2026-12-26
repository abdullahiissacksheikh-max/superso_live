package launch

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	bp "superso.io/core/internal/modules/functions/buildpolicy"
	g "superso.io/core/internal/modules/functions/guestbridge"
	fn "superso.io/core/internal/modules/functions/runtime"
	s "superso.io/core/internal/modules/functions/supervisor"
)

func TestIssuerDetachedBuildRoundTrip(t *testing.T) {
	now := time.Now().UTC()
	pub, key, _ := ed25519.GenerateKey(nil)
	bootKey, offline, _ := ed25519.GenerateKey(nil)
	i := Issuer{KeyID: "synthetic", Key: key, BuildBootAuthority: bootKey}
	hash := func(part string) string { return strings.Repeat(part, 64) }
	engine, _ := bp.PolicySHA256("javascript", "amd64")
	p := bp.Policy{RuntimeID: "node-test", Language: "javascript", OS: "linux", Arch: "amd64", Schema: bp.PolicySchemaV2, BudgetSchema: bp.BudgetV3, EnginePolicySHA256: engine, BuilderSHA256: hash("1"), BuildRootSHA256: hash("2"), TargetAdapterSHA256: hash("3"), TargetRuntimeImageSHA256: hash("4"), EvidenceSHA256: hash("5"), CacheInventorySHA256: hash("6"), NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour), Templates: map[string]string{}, Tools: map[string]string{"/superso/bin/npm": hash("7"), "/superso/bin/node": hash("8")}}
	body, _ := json.Marshal(p)
	b := g.Binding{JobID: uuid.New(), LeaseID: uuid.New(), Generation: 1, ProjectID: uuid.New(), FunctionID: uuid.New(), Environment: "development", SourceID: uuid.New(), BuildID: uuid.New(), Kind: "build", RuntimeKey: p.RuntimeID, ImageSHA256: p.BuildRootSHA256, AdapterSHA256: p.TargetAdapterSHA256, BuilderSHA256: p.BuilderSHA256, Deadline: now.Add(time.Minute)}
	r := s.Request{JobID: b.JobID, LeaseID: b.LeaseID, Generation: b.Generation, ProjectID: b.ProjectID, FunctionID: b.FunctionID, Environment: b.Environment, SourceID: b.SourceID, BuildID: b.BuildID, Pool: b.Kind, RuntimeKey: b.RuntimeKey, Limits: s.Limits{Deadline: b.Deadline}}
	manifest, _ := json.Marshal(fn.SourceManifest{RuntimeID: b.RuntimeKey, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fn.Protocol})
	profile, _ := bp.ProfileSHA256(p)
	req := fn.BuildRequest{Protocol: fn.Protocol, JobID: b.JobID, LeaseID: b.LeaseID, SourceID: b.SourceID, BuildID: b.BuildID, ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, RuntimeID: b.RuntimeKey, Language: p.Language, SourceSHA256: hash("9"), SourceManifestSHA256: artifact.Digest(manifest), BuildProfileSHA256: profile, ImageSHA256: p.TargetRuntimeImageSHA256, AdapterSHA256: b.AdapterSHA256, DeadlineAt: b.Deadline, SourceSizeBytes: 100, Manifest: manifest, BudgetSchema: p.BudgetSchema, Resources: fn.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
	if _, e := i.signEnvelope(b, r, req, nil, &p, time.Now().Add(15*time.Second)); e == nil {
		t.Fatal("missing offline signature")
	}
	i.BuildPolicySignatures = map[string][]byte{artifact.Digest(body): ed25519.Sign(offline, append([]byte(p.Schema+"\x00"), body...))}
	packet, e := i.signEnvelope(b, r, req, nil, &p, time.Now().Add(15*time.Second))
	if e != nil {
		t.Fatal("sign", e)
	}
	fd5, _ := json.Marshal(packet.Signed)
	fd3, _ := json.Marshal(req)
	boot := g.BootProfile{Kind: b.Kind, RuntimeKey: b.RuntimeKey, BuilderSHA256: b.BuilderSHA256, AdapterSHA256: b.AdapterSHA256, NotBefore: p.NotBefore, ExpiresAt: p.ExpiresAt, AssignmentKeys: map[string][]byte{i.KeyID: pub}}
	if _, e := g.VerifyBuilderAssignment(fd5, fd3, boot, now); e != nil {
		t.Fatal("original binding", e)
	}
	var wire g.BuilderEnvelope
	var env bp.Detached
	if json.Unmarshal(packet.Signed.Payload, &wire) != nil || json.Unmarshal(wire.Policy, &env) != nil || !bytes.Equal(wire.Request, fd3) || !bytes.Equal(env.Payload, body) || !ed25519.Verify(bootKey, append([]byte(p.Schema+"\x00"), env.Payload...), env.Signature) {
		t.Fatal("transport")
	}
}
