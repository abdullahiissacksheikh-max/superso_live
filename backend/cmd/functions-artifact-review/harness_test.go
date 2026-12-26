//go:build linux

package main

// FULL-CHAIN HARNESS (disposable Linux VM only). Compiled on a machine with Go:
//   GOOS=linux GOARCH=<arch> CGO_ENABLED=0 go test -c -o review-harness.test ./cmd/functions-artifact-review
// then run in the VM, never on a live host:
//   HARNESS_MODE=keys    HARNESS_DIR=/root/h ./review-harness.test -test.run TestHarness
//   HARNESS_MODE=configs HARNESS_DIR=/root/h CLAMD_VERSION="$(printf 'zVERSION\0' | socat - UNIX:/run/clamav/clamd.ctl | tr -d '\0')" \
//        CLAMD_SOCKET=/run/clamav/clamd.ctl CLAMD_UID=<clamav uid> CORE_UID=<core uid> ./review-harness.test -test.run TestHarness
//   runuser -u <core user> -- env HARNESS_MODE=send HARNESS_CASE=valid|infected|many HARNESS_DIR=/root/h ./review-harness.test -test.run TestHarness
// "send" builds a FRESH request (live windows), acts as Core on the real intake
// socket and passes only if the outcome matches: valid → receipt id returned;
// infected and many → no receipt (refused). Everything here is synthetic.

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/buildplane"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbuild"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	"superso.io/core/internal/modules/functions/workerengine"
)

var _ = []any{zip.Store, buildplane.ErrIntegrity, sort.Strings, strings.Repeat, workerengine.ErrStale, guestbuild.Package{}, fnruntime.Protocol, buildpolicy.BudgetV3}

type harnessKeys struct {
	Deployment                                               uuid.UUID
	Scanner, Reviewer, Gateway, Verifier, Manifest, Observer []byte // seeds
}

func (k harnessKeys) pub(seed []byte) ed25519.PublicKey {
	return ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
}

func harnessDir(t *testing.T) string {
	d := os.Getenv("HARNESS_DIR")
	if d == "" || os.Getenv("HARNESS_MODE") == "" {
		t.Skip("SKIP, NOT A PASS: harness runs only in the disposable VM (HARNESS_MODE, HARNESS_DIR)")
	}
	return d
}

func harnessWrite(t *testing.T, path string, b []byte) {
	if e := os.MkdirAll(filepath.Dir(path), 0o700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, b, 0o400); e != nil {
		t.Fatal(e)
	}
}

func harnessConfig(t *testing.T, k harnessKeys) config {
	uid, _ := strconv.ParseUint(os.Getenv("CLAMD_UID"), 10, 32)
	now := time.Now().UTC()
	return config{"staging", k.Deployment, "harness-scanner", "harness-reviewer", k.pub(k.Scanner), k.pub(k.Reviewer),
		policy{os.Getenv("CLAMD_VERSION"), os.Getenv("CLAMD_SOCKET"), uint32(uid), now.Add(-time.Minute), now.Add(24 * time.Hour), []guestbuild.Package{}},
		"harness-gateway", "harness-verifier", "harness-manifest", k.pub(k.Gateway), k.pub(k.Verifier), k.pub(k.Manifest)}
}

func TestHarness(t *testing.T) {
	dir := harnessDir(t)
	switch os.Getenv("HARNESS_MODE") {
	case "keys":
		k := harnessKeys{Deployment: uuid.New()}
		for _, s := range []*[]byte{&k.Scanner, &k.Reviewer, &k.Gateway, &k.Verifier, &k.Manifest, &k.Observer} {
			_, priv, _ := ed25519.GenerateKey(nil)
			*s = priv.Seed()
		}
		b, _ := json.Marshal(k)
		harnessWrite(t, filepath.Join(dir, "keys.json"), b)
		for n, s := range map[string][]byte{"workload/reviewer.seed": k.Reviewer, "scan/scanner.seed": k.Scanner, "verify/verifier.seed": k.Verifier, "manifest/manifest.seed": k.Manifest, "observe/observer.seed": k.Observer} {
			harnessWrite(t, filepath.Join(dir, "static", n), s)
		}
	case "configs":
		k := harnessLoad(t, dir)
		if !strings.HasPrefix(os.Getenv("CLAMD_VERSION"), "ClamAV ") {
			t.Fatal("CLAMD_VERSION must be the exact live zVERSION reply")
		}
		c := harnessConfig(t, k)
		cb, _ := json.Marshal(c)
		scan := struct {
			Stage                 string
			Deployment            uuid.UUID
			ScannerID, ReviewerID string
			Scanner, Reviewer     ed25519.PublicKey
			Policy                policy
		}{c.Stage, c.Deployment, c.ScannerID, c.ReviewerID, c.Scanner, c.Reviewer, c.Policy}
		sb, _ := json.Marshal(scan)
		core, _ := strconv.ParseUint(os.Getenv("CORE_UID"), 10, 32)
		ib, _ := json.Marshal(intakeConfig{Public: c, CoreUID: uint32(core), Observer: k.pub(k.Observer)})
		ob, _ := json.Marshal(k.pub(k.Observer))
		for _, role := range []string{"workload", "verify", "manifest", "observe"} {
			harnessWrite(t, filepath.Join(dir, "static", role, "config.json"), cb)
		}
		harnessWrite(t, filepath.Join(dir, "static", "scan", "config.json"), sb)
		harnessWrite(t, filepath.Join(dir, "static", "observe", "observer.json"), ob)
		harnessWrite(t, filepath.Join(dir, "intake", "intake.json"), ib)
		fmt.Printf("observer public %x\n", []byte(k.pub(k.Observer)))
	case "send":
		k := harnessLoad(t, dir)
		var handler []byte
		extra, wantAccepted := 0, false
		switch os.Getenv("HARNESS_CASE") {
		case "valid":
			handler, wantAccepted = []byte("// trusted inert fixture, never imported"), true
		case "infected": // the standard, harmless EICAR test string
			handler = []byte(`X5O!P%@AP[4\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`)
		case "many":
			handler, extra = []byte("// inert"), 2500
		default:
			t.Fatal("HARNESS_CASE")
		}
		req, input := harnessRequest(t, k, handler, extra)
		accepted := harnessSend(t, req, input)
		fmt.Printf("case %s accepted=%v\n", os.Getenv("HARNESS_CASE"), accepted)
		if accepted != wantAccepted {
			t.Fatalf("case %s: accepted=%v, want %v", os.Getenv("HARNESS_CASE"), accepted, wantAccepted)
		}
	default:
		t.Fatal("HARNESS_MODE")
	}
}

func harnessLoad(t *testing.T, dir string) harnessKeys {
	var k harnessKeys
	b, e := os.ReadFile(filepath.Join(dir, "keys.json"))
	if e != nil || json.Unmarshal(b, &k) != nil {
		t.Fatal("keys.json (run HARNESS_MODE=keys first)")
	}
	return k
}

// harnessRequest builds a live request exactly as the review package's own
// end-to-end test does, signed by the synthetic gateway.
func harnessRequest(t *testing.T, k harnessKeys, handler []byte, extra int) ([]byte, []byte) {
	sc, source, files, prov := harnessFixture(t, handler, extra)
	raw := zipFixture(t, files)
	c := harnessConfig(t, k)
	j := sc.Job
	var x struct {
		Manifest, SBOM, Provenance []byte
		Files                      any
	}
	if extra == 0 {
		in, e := ac.InspectImmutable(raw, source, sc)
		if e != nil {
			t.Fatal("fixture inspection:", e)
		}
		x.Manifest, x.SBOM, x.Provenance, x.Files = in.Manifest, in.SBOM, in.Provenance, in.Parsed.Files
	} else { // refused by entry count before any role; digests only need to be well-formed
		x.Manifest, x.SBOM, x.Provenance, x.Files = files["manifest.json"], files["sbom.json"], files["provenance.json"], []string{}
	}
	i := sp.ArtifactIdentity{Stage: c.Stage, Environment: j.Environment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, SourceID: *j.SourceID, BuildID: *j.BuildID, JobID: j.ID, WorkerID: uuid.New(), LeaseID: sc.Lease.LeaseID, ArtifactID: uuid.New(), Generation: 1, PolicyEpoch: 1, SizeBytes: int64(len(raw)), Deadline: j.DeadlineAt, ArtifactSHA256: artifact.Digest(raw), ManifestSHA256: artifact.Digest(x.Manifest), SBOMSHA256: artifact.Digest(x.SBOM), ProvenanceSHA256: artifact.Digest(x.Provenance), SourceSHA256: artifact.Digest(source), SourceManifestSHA256: prov.ManifestSHA256, ProfileSHA256: prov.ProfileSHA256, FilesSHA256: digest(x.Files)}
	now := time.Now().UTC()
	obj := bp.ObjectReceipt{Object: bp.ObjectSpec{ID: i.ArtifactID, ProjectID: i.ProjectID, Environment: i.Environment, Kind: "artifact", SHA256: i.ArtifactSHA256, SizeBytes: i.SizeBytes, StorageKey: strings.Join([]string{"private", i.ProjectID.String(), i.Environment, "artifact", i.ArtifactSHA256, i.ArtifactID.String()}, "/")},
		EncryptionProtocol: "superso.functions.envelope-aes256gcm/1", EvidenceSHA256: artifact.Digest([]byte("synthetic harness receipt")), IssuedAt: now, ExpiresAt: now.Add(time.Minute)}
	ob, _ := json.Marshal(obj)
	gkey := ed25519.NewKeyFromSeed(k.Gateway)
	object := bp.Signed{KeyID: c.GatewayID, Payload: ob, Signature: ed25519.Sign(gkey, append([]byte(objectDomain+"\x00"), ob...))}
	req := sp.ReviewRequest{Schema: sp.ReviewProtocol, Deployment: c.Deployment, Identity: i, SourceObjectID: *j.SourceObjectID, SourceBytes: int64(len(source)), Offline: j.BuildProfile.Policy.Offline, Object: object}
	rb, _ := json.Marshal(req)
	return rb, append(bytes.Clone(source), raw...)
}

// harnessSend acts as Core on the real intake socket (4-byte length, request
// JSON, source then artifact, close write) and waits ≤40 s for the id line.
func harnessSend(t *testing.T, req, input []byte) bool {
	c, e := net.Dial("unix", sp.ReviewSocket)
	if e != nil {
		t.Fatal("intake socket:", e)
	}
	defer c.Close()
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(req)))
	if _, e := c.Write(append(append(n[:], req...), input...)); e != nil {
		t.Fatal(e)
	}
	c.(*net.UnixConn).CloseWrite()
	c.SetReadDeadline(time.Now().Add(40 * time.Second))
	line, e := bufio.NewReader(c).ReadString('\n')
	return e == nil && len(strings.TrimSpace(line)) == 64
}

func harnessFixture(t *testing.T, handler []byte, extra int) (ac.Scope, []byte, map[string][]byte, provenance) {
	t.Helper()
	now := time.Now().UTC()
	id := func() *uuid.UUID { v := uuid.New(); return &v }
	build, source, sourceObject := id(), id(), id()
	job, lease, project, function := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	engine, _ := buildpolicy.PolicySHA256("javascript", "amd64")
	p := buildpolicy.Policy{Schema: buildpolicy.PolicySchemaV2, RuntimeID: "closure-fixture", Language: "javascript", OS: "linux", Arch: "amd64", BudgetSchema: buildpolicy.BudgetV3, EnginePolicySHA256: engine, TargetRuntimeImageSHA256: strings.Repeat("1", 64), TargetAdapterSHA256: strings.Repeat("2", 64), BuilderSHA256: strings.Repeat("3", 64), BuildRootSHA256: strings.Repeat("4", 64), Tools: map[string]string{"/superso/bin/npm": strings.Repeat("5", 64), "/superso/bin/node": strings.Repeat("6", 64)}, Templates: map[string]string{}, CacheInventorySHA256: strings.Repeat("7", 64), EvidenceSHA256: strings.Repeat("8", 64), NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	profile, e := buildpolicy.ProfileSHA256(p)
	if e != nil {
		t.Fatal(e)
	}
	m := fnruntime.SourceManifest{RuntimeID: p.RuntimeID, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol}
	mb, _ := json.Marshal(m)
	sourceFiles := map[string][]byte{"manifest.json": mb, "handler.mjs": handler, "package.json": []byte(`{"name":"fixture","version":"1.0.0"}`), "package-lock.json": []byte(`{"lockfileVersion":3,"packages":{}}`)}
	src := zipFixture(t, sourceFiles)
	r := fnruntime.BuildRequest{Protocol: fnruntime.Protocol, JobID: job, LeaseID: lease, SourceID: *source, BuildID: *build, ProjectID: project, Environment: "development", FunctionID: function, RuntimeID: p.RuntimeID, Language: p.Language, SourceSHA256: artifact.Digest(src), SourceManifestSHA256: artifact.Digest(mb), BuildProfileSHA256: profile, ImageSHA256: p.TargetRuntimeImageSHA256, AdapterSHA256: p.TargetAdapterSHA256, DeadlineAt: now.Add(time.Minute), SourceSizeBytes: int64(len(src)), Manifest: mb, BudgetSchema: buildpolicy.BudgetV3, Resources: fnruntime.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
	j := workerengine.Job{ID: job, Kind: "build", ProjectID: project, Environment: "development", FunctionID: function, ResourceID: *build, RuntimeKey: p.RuntimeID, Runtime: workerengine.Runtime{Language: p.Language}, BuildID: build, SourceID: source, SourceObjectID: sourceObject, DeadlineAt: r.DeadlineAt, BuildProfile: &buildplane.RecordedBuildProfile{Policy: buildplane.OfflineRuntimePolicy{Offline: p, Runtime: buildplane.RuntimePolicy{ProfileSHA256: profile}}}}
	l := workerengine.Lease{JobID: job, LeaseID: lease, Kind: "build", ProjectID: project, Environment: j.Environment, FunctionID: function, ResourceID: *build, Generation: 1, DeadlineAt: r.DeadlineAt}
	sc := ac.Scope{Job: j, Lease: l}
	app := map[string][]byte{"handler.mjs": sourceFiles["handler.mjs"]}
	for n := 0; n < extra; n++ { // the many-files case: only the entry count matters (refused before any role)
		app[fmt.Sprintf("pad/%05d.txt", n)] = []byte("x")
	}
	records := []artifact.FileRecord{{Path: "handler.mjs", SHA256: artifact.Digest(app["handler.mjs"]), SizeBytes: int64(len(app["handler.mjs"]))}}
	prov := provenance{Schema: "superso.functions.build-provenance/1", SourceSHA256: r.SourceSHA256, ManifestSHA256: r.SourceManifestSHA256, ProfileSHA256: profile, EnginePolicySHA256: p.EnginePolicySHA256, BuilderSHA256: p.BuilderSHA256, CacheInventorySHA256: p.CacheInventorySHA256, Templates: p.Templates, Locks: map[string]string{"package.json": artifact.Digest(sourceFiles["package.json"]), "package-lock.json": artifact.Digest(sourceFiles["package-lock.json"])}, Request: r, ApplicationFiles: records}
	steps, _ := buildpolicy.Steps(p.Language)
	env, _ := json.Marshal(buildpolicy.Environment(p.Language, p.Arch))
	for i, s := range steps {
		argv := append([]string(nil), s.Argv...)
		for n, a := range argv {
			if a == "@SOURCE_ENTRY@" {
				argv[n] = "/workspace/source/handler.mjs"
			}
		}
		start := now.Add(time.Duration(i) * time.Millisecond)
		prov.Steps = append(prov.Steps, guestbuild.StepObservation{Name: s.Name, Argv: argv, EnvironmentSHA256: artifact.Digest(env), ToolSHA256: p.Tools[argv[0]], StartedAt: start, FinishedAt: start.Add(time.Millisecond), ExitCode: 0})
	}
	app["sbom.json"], _ = json.Marshal(sbom{Schema: "superso.functions.sbom/1", Packages: []guestbuild.Package{}})
	app["provenance.json"], _ = json.Marshal(prov)
	return sc, src, app, prov
}
