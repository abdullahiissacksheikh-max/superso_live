package custody

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"io"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbuild"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
)

// All qualification/scan/sealing/stop/meter hooks below are EXPLICIT simulated
// providers backed by throwaway test keys. The real encrypted gateway, native
// SQL lease engine and exact native ledger execute; no tenant/guest/tool does.
type artifactScanFixture struct {
	db     *sql.DB
	key    ed25519.PrivateKey
	policy string
	mode   string
}

func (s *artifactScanFixture) Database() *sql.DB { return s.db }
func signArtifactFixture(key ed25519.PrivateKey, id, domain string, v any) buildplane.Signed {
	raw, _ := json.Marshal(v)
	return buildplane.Signed{KeyID: id, Payload: raw, Signature: ed25519.Sign(key, append([]byte(domain+"\x00"), raw...))}
}
func (s *artifactScanFixture) Scan(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope, o accounting.Object, i artifactclosure.Inspection) (buildplane.Signed, error) {
	now := time.Now()
	r := artifactclosure.ScanReceipt{Schema: "superso.functions.artifact-scan/1", ProjectID: sc.Job.ProjectID, BuildID: *sc.Job.BuildID, JobID: sc.Job.ID, LeaseID: sc.Lease.LeaseID, ArtifactID: o.ID, Generation: sc.Lease.Generation, PolicyEpoch: sc.Job.PolicyEpoch, ArtifactSHA256: o.SHA256, ManifestSHA256: digest(i.Manifest), SBOMSHA256: i.Parsed.SBOMSHA256, ProvenanceSHA256: i.Parsed.ProvenanceSHA256, ProfileSHA256: sc.Job.BuildProfile.Policy.Runtime.ProfileSHA256, PolicySHA256: s.policy, EvidenceSHA256: digest([]byte("SIMULATED scan evidence")), IssuedAt: now, ExpiresAt: now.Add(20 * time.Second)}
	if sc.Lease.LeaseToken != "" {
		return buildplane.Signed{}, ErrUnavailable
	}
	switch s.mode {
	case "wrong-lease":
		r.LeaseID = uuid.New()
	case "expired":
		r.ExpiresAt = now.Add(-time.Second)
	case "revoke":
		if _, e := tx.ExecContext(ctx, `UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, sc.Peer.ID); e != nil {
			return buildplane.Signed{}, e
		}
	case "object-tamper":
		if _, e := tx.ExecContext(ctx, `UPDATE functions_objects SET state='rejected' WHERE id=$1`, o.ID); e != nil {
			return buildplane.Signed{}, e
		}
	}
	return signArtifactFixture(s.key, "fixture-scan", "superso.functions.artifact-scan/1", r), nil
}

type artifactSealFixture struct {
	verifier ed25519.PrivateKey
	db       *sql.DB
	key      ed25519.PrivateKey
}

func (s *artifactSealFixture) Database() *sql.DB { return s.db }
func (s *artifactSealFixture) Seal(_ context.Context, _ *sql.Tx, sc artifactclosure.Scope, o accounting.Object, i artifactclosure.Inspection, scan, receipt buildplane.Signed) (buildplane.ArtifactCandidate, error) {
	var provenance struct {
		Request fnruntime.BuildRequest `json:"request"`
	}
	if json.Unmarshal(i.Provenance, &provenance) != nil {
		return buildplane.ArtifactCandidate{}, ErrUnavailable
	}
	files, _ := json.Marshal(i.Parsed.Files)
	now := time.Now()
	v := buildplane.ArtifactVerification{BuildID: *sc.Job.BuildID, SourceID: *sc.Job.SourceID, FunctionID: sc.Job.FunctionID, ProjectID: sc.Job.ProjectID, JobID: sc.Job.ID, LeaseID: sc.Lease.LeaseID, WorkerID: sc.Peer.ID, Environment: sc.Job.Environment, Generation: sc.Lease.Generation, PolicyEpoch: sc.Job.PolicyEpoch, ArtifactID: o.ID, ArtifactSHA256: o.SHA256, ManifestSHA256: digest(i.Manifest), SourceSHA256: provenance.Request.SourceSHA256, SourceManifestSHA256: provenance.Request.SourceManifestSHA256, BuildProfileSHA256: sc.Job.BuildProfile.Policy.Runtime.ProfileSHA256, VerifiedFilesSHA256: digest(files), EvidenceSHA256: digest([]byte("SIMULATED native sealing evidence")), IssuedAt: now, ExpiresAt: now.Add(20 * time.Second)}
	sig, e := artifact.Sign(i.Manifest, o.SHA256, "fixture-artifact-seal", s.key)
	if e != nil {
		return buildplane.ArtifactCandidate{}, e
	}
	return buildplane.ArtifactCandidate{ObjectReceipt: receipt, Verification: signArtifactFixture(s.verifier, "fixture-verifier", "superso.functions.verified-build-artifact/1", v), Manifest: append([]byte(nil), i.Manifest...), ManifestKeyID: "fixture-artifact-seal", ManifestSignature: sig}, nil
}

type artifactPolicyFixture struct{ receipt buildplane.StoredPolicy }

func (p artifactPolicyFixture) Attest(context.Context, buildplane.Runtime) (buildplane.Signed, error) {
	return buildplane.Signed{KeyID: p.receipt.KeyID, Payload: p.receipt.Payload, Signature: p.receipt.Signature}, nil
}

type artifactMeterFixture struct{}

func (artifactMeterFixture) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}, nil
}

func artifactOutputFixture(t *testing.T, f artifactFixture) ([]byte, artifact.Manifest, artifactclosure.Scope) {
	t.Helper()
	ctx := context.Background()
	var sc artifactclosure.Scope
	var source []byte
	e := f.closure.Engine.WithArtifactAuthority(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		l.LeaseToken = ""
		sc = artifactclosure.Scope{Peer: f.peer, Job: j, Lease: l}
		var e error
		source, e = f.closure.Publisher.ReadSource(ctx, tx, sc)
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	sourceFiles, e := artifact.ValidateZIP(source)
	if e != nil {
		t.Fatal(e)
	}
	p := sc.Job.BuildProfile.Policy.Offline
	manifest, e := fnruntime.ValidateManifest(sourceFiles["manifest.json"], p.Language, p.RuntimeID)
	if e != nil {
		t.Fatal(e)
	}
	mb, _ := json.Marshal(manifest)
	r := fnruntime.BuildRequest{Protocol: fnruntime.Protocol, JobID: sc.Job.ID, LeaseID: sc.Lease.LeaseID, SourceID: *sc.Job.SourceID, BuildID: *sc.Job.BuildID, ProjectID: sc.Job.ProjectID, Environment: sc.Job.Environment, FunctionID: sc.Job.FunctionID, RuntimeID: p.RuntimeID, Language: p.Language, SourceSHA256: digest(source), SourceManifestSHA256: digest(mb), BuildProfileSHA256: sc.Job.BuildProfile.Policy.Runtime.ProfileSHA256, ImageSHA256: p.TargetRuntimeImageSHA256, AdapterSHA256: p.TargetAdapterSHA256, DeadlineAt: sc.Job.DeadlineAt, SourceSizeBytes: int64(len(source)), Manifest: mb, BudgetSchema: p.BudgetSchema, Resources: fnruntime.BuildResources{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128, TmpMiB: 64, ScratchMiB: 1024, DeadlineSeconds: 300, ArtifactBytes: 100 << 20, LogBytes: 1 << 20, StorageBytes: 101 << 20}}
	files := map[string][]byte{"handler.mjs": sourceFiles["handler.mjs"]}
	app := []artifact.FileRecord{{Path: "handler.mjs", SHA256: digest(files["handler.mjs"]), SizeBytes: int64(len(files["handler.mjs"]))}}
	steps, _ := buildpolicy.Steps(p.Language)
	observed := []guestbuild.StepObservation{}
	env, _ := json.Marshal(buildpolicy.Environment(p.Language, p.Arch))
	now := time.Now()
	for n, s := range steps {
		argv := append([]string(nil), s.Argv...)
		for x, a := range argv {
			if a == "@SOURCE_ENTRY@" {
				argv[x] = "/workspace/source/handler.mjs"
			}
		}
		at := now.Add(time.Duration(n) * time.Millisecond)
		observed = append(observed, guestbuild.StepObservation{Name: s.Name, Argv: argv, EnvironmentSHA256: digest(env), ToolSHA256: p.Tools[argv[0]], StartedAt: at, FinishedAt: at.Add(time.Millisecond), ExitCode: 0})
	}
	files["sbom.json"], _ = json.Marshal(struct {
		Schema   string               `json:"schema"`
		Packages []guestbuild.Package `json:"packages"`
	}{"superso.functions.sbom/1", []guestbuild.Package{}})
	files["provenance.json"], _ = json.Marshal(struct {
		Schema                                                                                               string `json:"schema"`
		SourceSHA256, ManifestSHA256, ProfileSHA256, EnginePolicySHA256, BuilderSHA256, CacheInventorySHA256 string
		Templates, Locks                                                                                     map[string]string
		Steps                                                                                                []guestbuild.StepObservation
		Request                                                                                              fnruntime.BuildRequest `json:"request"`
		ApplicationFiles                                                                                     []artifact.FileRecord
	}{"superso.functions.build-provenance/1", r.SourceSHA256, r.SourceManifestSHA256, r.BuildProfileSHA256, p.EnginePolicySHA256, p.BuilderSHA256, p.CacheInventorySHA256, p.Templates, map[string]string{"package.json": digest(sourceFiles["package.json"]), "package-lock.json": digest(sourceFiles["package-lock.json"])}, observed, r, app})
	names := []string{}
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	records := []artifact.FileRecord{}
	var output bytes.Buffer
	zw := zip.NewWriter(&output)
	for _, name := range names {
		b := files[name]
		records = append(records, artifact.FileRecord{Path: name, SHA256: digest(b), SizeBytes: int64(len(b))})
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0444)
		h.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
		w, _ := zw.CreateHeader(h)
		w.Write(b)
	}
	zw.Close()
	m := artifact.Manifest{Protocol: fnruntime.Protocol, ProjectID: r.ProjectID.String(), Environment: r.Environment, FunctionID: r.FunctionID.String(), SourceID: r.SourceID.String(), BuildID: r.BuildID.String(), RuntimeID: r.RuntimeID, RuntimeImageDigest: r.ImageSHA256, AdapterDigest: r.AdapterSHA256, OS: p.OS, Arch: p.Arch, EntryPoint: "handler.mjs", Files: records, SBOMSHA256: digest(files["sbom.json"]), ProvenanceSHA256: digest(files["provenance.json"])}
	return output.Bytes(), m, sc
}
func configureArtifactProviders(t *testing.T, f artifactFixture, sc artifactclosure.Scope) *artifactScanFixture {
	t.Helper()
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	scanPub, scanKey, _ := ed25519.GenerateKey(rand.Reader)
	verifierPublic, verifier, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	scanner := &artifactScanFixture{db: f.s.DB, key: scanKey, policy: digest([]byte("SIMULATED scanner policy"))}
	f.closure.Scanner = scanner
	f.closure.Sealer = &artifactSealFixture{db: f.s.DB, key: key, verifier: verifier}
	f.closure.ScanKeys = map[string]ed25519.PublicKey{"fixture-scan": scanPub}
	f.closure.ScanPolicySHA256 = scanner.policy
	f.closure.Buildplane = &buildplane.Store{DB: f.s.DB, Gateway: f.s.Objects.Gateway, GatewayKeys: f.s.Objects.ReceiptKeys, VerifierKeys: map[string]ed25519.PublicKey{"fixture-verifier": verifierPublic}, Policies: artifactPolicyFixture{receipt: sc.Job.BuildProfile.Receipt}, PolicyKeys: testutil.TestOfflineBuildKeys(), AdmissionPolicySHA256: testutil.TestOfflineAdmissionSHA256(), ArtifactKeys: map[string]ed25519.PublicKey{"fixture-artifact-seal": pub}}
	f.closure.Engine.Successes = f.closure
	f.closure.Engine.Teardown = resultStop{}
	f.closure.Engine.Metering = artifactMeterFixture{}
	return scanner
}
func TestArtifactRegisteredOutputNativeTerminalChargesExactIDOnce(t *testing.T) {
	f := setupArtifact(t)
	raw, m, sc := artifactOutputFixture(t, f)
	configureArtifactProviders(t, f, sc)
	ctx := context.Background()
	ack, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw)))
	if e != nil || !ack.Accepted {
		t.Fatal(e)
	}
	mb, _ := artifact.CanonicalManifest(m)
	registered, e := f.closure.Register(ctx, f.peer, f.lease.JobID, artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest(raw), SizeBytes: int64(len(raw)), ManifestSHA256: digest(mb), SBOMSHA256: m.SBOMSHA256})
	if e != nil || registered.State != "quarantined" {
		t.Fatal("register", e)
	}
	finish := workerengine.Finish{Proof: artifactLeaseProof(f.lease), Kind: "build", Outcome: "succeeded", DurationMS: 1, CPUMS: 1, PeakMemoryBytes: 1, LogsIncomplete: true, ArtifactID: &registered.ID}
	for i := 0; i < 2; i++ {
		ack, e := f.closure.Engine.Complete(ctx, f.peer, f.lease.JobID, finish)
		if e != nil || !ack.Accepted {
			t.Fatal("finish", i, e)
		}
	}
	var valid bool
	e = f.s.DB.QueryRow(`SELECT (SELECT count(*)=1 FROM functions_versions WHERE build_id=$2) AND (SELECT storage_charge_state='charged' AND storage_charged_bytes=$3 AND state='verified' FROM functions_objects WHERE id=$4) AND reserved_storage_bytes=0 AND (SELECT active_deployment_id=$5 FROM functions_functions WHERE id=$6) FROM functions_quotas WHERE project_id=$1`, sc.Job.ProjectID, f.build, len(raw), registered.ID, f.deployment, sc.Job.FunctionID).Scan(&valid)
	if e != nil || !valid {
		t.Fatal("native exact once accounting/pointer", valid, e)
	}
}
func TestArtifactBadScannerAndLateMetadataNeverRegister(t *testing.T) {
	for _, mode := range []string{"wrong-lease", "expired", "revoke", "object-tamper", "verifier-missing", "verifier-scan-overlap", "verifier-receipt-overlap", "verifier-manifest-substitution"} {
		t.Run(mode, func(t *testing.T) {
			f := setupArtifact(t)
			raw, m, sc := artifactOutputFixture(t, f)
			scanner := configureArtifactProviders(t, f, sc)
			scanner.mode = mode
			switch mode {
			case "verifier-missing":
				f.closure.Buildplane.VerifierKeys = nil
			case "verifier-scan-overlap":
				f.closure.Buildplane.VerifierKeys["alias"] = f.closure.ScanKeys["fixture-scan"]
			case "verifier-receipt-overlap":
				for _, k := range f.closure.Buildplane.GatewayKeys {
					f.closure.Buildplane.VerifierKeys["alias"] = k
					break
				}
			case "verifier-manifest-substitution":
				sealer := f.closure.Sealer.(*artifactSealFixture)
				sealer.verifier = sealer.key
			}
			ctx := context.Background()
			if _, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw))); e != nil {
				t.Fatal(e)
			}
			mb, _ := artifact.CanonicalManifest(m)
			if _, e := f.closure.Register(ctx, f.peer, f.lease.JobID, artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest(raw), SizeBytes: int64(len(raw)), ManifestSHA256: digest(mb), SBOMSHA256: m.SBOMSHA256}); e == nil {
				t.Fatal("bad scanner/callback registered")
			}
			var valid bool
			if e := f.s.DB.QueryRow(`SELECT (SELECT count(*)=0 FROM functions_versions WHERE build_id=$1) AND (SELECT active_deployment_id=$3 FROM functions_functions WHERE id=$2) AND (SELECT count(*)=0 FROM functions_objects WHERE state='rejected')`, f.build, sc.Job.FunctionID, f.deployment).Scan(&valid); e != nil || !valid {
				t.Fatal("failed qualification mutated prior state", e)
			}
		})
	}
}
