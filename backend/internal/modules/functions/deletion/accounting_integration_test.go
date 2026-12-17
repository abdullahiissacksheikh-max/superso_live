package deletion

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"os"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/gateway"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"testing"
	"time"
)

// Authority fixtures are SIMULATED. Actual PostgreSQL charge/erase transactions,
// AEAD wrapping, encrypted filesystem publication, sync and old-ID journal run.
// No host, custodian, sandbox or public storage qualification follows from them.
type integrationKeyPolicy struct{}

func (integrationKeyPolicy) Allow(context.Context, string, buildplane.ObjectSpec, string) error {
	return nil
}

type integrationPhysicalQuota struct{}

func (integrationPhysicalQuota) Reserve(_ context.Context, s buildplane.ObjectSpec, _ int64) (string, error) {
	return s.ID.String(), nil
}
func (integrationPhysicalQuota) Published(context.Context, string, buildplane.ObjectSpec) error {
	return nil
}
func (integrationPhysicalQuota) Aborted(context.Context, string, buildplane.ObjectSpec) error {
	return nil
}
func (integrationPhysicalQuota) Erased(context.Context, buildplane.ObjectSpec) error { return nil }
func (integrationPhysicalQuota) Reconcile(context.Context, buildplane.ObjectSpec, bool) error {
	return nil
}

type integrationGatewayPolicy struct{ key ed25519.PrivateKey }

func (p integrationGatewayPolicy) Attest(_ context.Context, op string, s buildplane.ObjectSpec, host gateway.Host) (buildplane.Signed, error) {
	raw, _ := json.Marshal(s)
	now := time.Now()
	body, _ := json.Marshal(gateway.PolicyClaim{ObjectSHA256: digest(raw), Operation: op, Host: host, EvidenceSHA256: digest([]byte("SIMULATED fixture qualification")), IssuedAt: now, ExpiresAt: now.Add(time.Minute), MaxStoredBytes: 1 << 30, MinFreeBytes: 1, MaxObjects: 1000})
	return integrationSign(p.key, "fixture-host", "superso.functions.private-object-policy/1", body), nil
}
func integrationSign(key ed25519.PrivateKey, id, purpose string, body []byte) buildplane.Signed {
	return buildplane.Signed{KeyID: id, Payload: body, Signature: ed25519.Sign(key, append([]byte(purpose+"\x00"), body...))}
}

type integrationBuildPolicy struct {
	key       ed25519.PrivateKey
	admission string
}

func (p integrationBuildPolicy) Attest(_ context.Context, r buildplane.Runtime) (buildplane.Signed, error) {
	profile, e := buildplane.ProfileSHA256(r.Language)
	if e != nil {
		return buildplane.Signed{}, e
	}
	now := time.Now()
	body, _ := json.Marshal(buildplane.RuntimePolicy{RuntimeID: r.ID, RuntimeKey: r.Key, ImageDigest: r.ImageDigest, AdapterDigest: r.AdapterDigest, Language: r.Language, Family: r.Family, OS: r.OS, Arch: r.Arch, ProfileSHA256: profile, EvidenceSHA256: digest([]byte("SIMULATED build qualification")), AdmissionPolicySHA256: p.admission, IssuedAt: now.Add(-time.Second), ExpiresAt: now.Add(30 * time.Minute), MaxProjectPendingBuilds: 2, MaxGlobalPendingBuilds: 20})
	return integrationSign(p.key, "fixture-build", "superso.functions.build-policy/1", body), nil
}

type integrationFunctionSigner struct{ key ed25519.PrivateKey }

func (s integrationFunctionSigner) Sign(_ context.Context, purpose string, body []byte) (buildplane.Signed, error) {
	if purpose != "superso.functions.function-erased/1" || len(body) > 2048 {
		return buildplane.Signed{}, ErrPending
	}
	return integrationSign(s.key, "fixture-function-erasure", purpose, body), nil
}
func integrationPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	return pub, key
}
func TestNativeSourceLedgerGatewayEraseAndFreshDigestIncarnation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	data, journal := t.TempDir(), t.TempDir()
	for _, dir := range []string{data, journal} {
		if e := os.Chmod(dir, 0700); e != nil {
			t.Fatal(e)
		}
	}
	objectPub, objectKey := integrationPair(t)
	journalPub, journalKey := integrationPair(t)
	hostPub, hostKey := integrationPair(t)
	buildPub, buildKey := integrationPair(t)
	erasePub, eraseKey := integrationPair(t)
	wrap := make([]byte, 32)
	if _, e := rand.Read(wrap); e != nil {
		t.Fatal(e)
	}
	policy := integrationKeyPolicy{}
	vault, e := gateway.NewAESVault("fixture-wrap", map[string][]byte{"fixture-wrap": wrap}, policy)
	clear(wrap)
	if e != nil {
		t.Fatal(e)
	}
	objectSigner, e := gateway.NewEdSigner("fixture-object", objectKey, policy)
	if e != nil {
		t.Fatal(e)
	}
	journalSigner, e := gateway.NewEdSigner("fixture-journal", journalKey, policy)
	if e != nil {
		t.Fatal(e)
	}
	options := gateway.Options{Directory: data, RevocationDirectory: journal, Policy: integrationGatewayPolicy{hostKey}, PolicyKeys: map[string]ed25519.PublicKey{"fixture-host": hostPub}, Vault: vault, Signer: objectSigner, SignerKeys: map[string]ed25519.PublicKey{"fixture-object": objectPub}, Quota: integrationPhysicalQuota{}, JournalSigner: journalSigner, JournalKeys: map[string]ed25519.PublicKey{"fixture-journal": journalPub}}
	custody, e := gateway.New(options)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { custody.Close() }()
	admission, e := buildplane.AdmissionPolicySHA256(2, 20)
	if e != nil {
		t.Fatal(e)
	}
	service := buildplane.Store{DB: f.s.DB, Gateway: custody, GatewayKeys: map[string]ed25519.PublicKey{"fixture-object": objectPub}, Policies: integrationBuildPolicy{buildKey, admission}, PolicyKeys: map[string]ed25519.PublicKey{"fixture-build": buildPub}, AdmissionPolicySHA256: admission}
	f.exec(`UPDATE functions_runtimes SET status='qualified' WHERE id=$1`, f.runtime)
	var runtimeKey string
	if e = f.s.DB.QueryRow(`SELECT runtime_key FROM functions_runtimes WHERE id=$1`, f.runtime).Scan(&runtimeKey); e != nil {
		t.Fatal(e)
	}
	manifest := fnruntime.SourceManifest{RuntimeID: runtimeKey, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol}
	manifestBytes, _ := json.Marshal(manifest)
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, file := range []struct{ name, body string }{{"manifest.json", string(manifestBytes)}, {"handler.mjs", "export async function handler(){return {fixture:true}}"}, {"package.json", "{}"}, {"package-lock.json", "{}"}} {
		entry, e := writer.Create(file.name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = entry.Write([]byte(file.body)); e != nil {
			t.Fatal(e)
		}
	}
	if e = writer.Close(); e != nil {
		t.Fatal(e)
	}
	owner := buildplane.Principal{ProjectID: f.p.ProjectID, DeveloperID: f.p.DeveloperID}
	body := archive.Bytes()
	source, e := service.UploadSource(ctx, owner, f.function, uuid.New(), manifest, body, digest(body))
	if e != nil {
		t.Fatal(e)
	}
	objectSpec := func(sourceID uuid.UUID) buildplane.ObjectSpec {
		var s buildplane.ObjectSpec
		if e := f.s.DB.QueryRow(`SELECT o.id,o.project_id,o.environment,o.kind,o.sha256,o.size_bytes,o.storage_key FROM functions_objects o JOIN functions_sources s ON s.object_id=o.id WHERE s.id=$1`, sourceID).Scan(&s.ID, &s.ProjectID, &s.Environment, &s.Kind, &s.SHA256, &s.SizeBytes, &s.StorageKey); e != nil {
			t.Fatal(e)
		}
		return s
	}
	old := objectSpec(source.ID)
	var used int64
	f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&used)
	if used != int64(len(body)) {
		t.Fatal("source not logically charged once", used, len(body))
	}
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	drain, _ := proofs(t, f.s)
	f.s.Drainer = drain
	f.s.Eraser = GatewayErasureProvider{Gateway: custody, Signer: integrationFunctionSigner{eraseKey}}
	f.s.ErasureKeys = map[string]ed25519.PublicKey{"fixture-function-erasure": erasePub}
	done, e := f.s.Cleanup(ctx, f.p, op.ID)
	if e != nil || done.State != "succeeded" {
		t.Fatal(done, e)
	}
	var rows int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_objects WHERE id=$1`, old.ID).Scan(&rows)
	f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&used)
	if rows != 0 || used != 0 {
		t.Fatal("old incarnation/refund incomplete", rows, used)
	}
	if _, e = custody.Stat(ctx, old); !errors.Is(e, gateway.ErrErased) {
		t.Fatal("old ciphertext revocation missing", e)
	}
	freshFunction := f.id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fresh-source-function',$2,'draft') RETURNING id`, f.p.ProjectID, f.runtime)
	freshSource, e := service.UploadSource(ctx, owner, freshFunction, uuid.New(), manifest, body, digest(body))
	if e != nil {
		t.Fatal("sameSHA fresh source rejected", e)
	}
	fresh := objectSpec(freshSource.ID)
	if fresh.ID == old.ID || fresh.StorageKey == old.StorageKey || fresh.SHA256 != old.SHA256 {
		t.Fatal("incarnation identity or digest incorrect")
	}
	if e = custody.Delete(ctx, old); e != nil {
		t.Fatal("delayed old deletion not idempotent", e)
	}
	restored, e := gateway.New(options)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close()
	if _, e = restored.Stat(ctx, old); !errors.Is(e, gateway.ErrErased) {
		t.Fatal("durable old journal missing", e)
	}
	service.Gateway = restored
	original, _, e := service.DownloadSource(ctx, owner, freshFunction, freshSource.ID)
	if e != nil || !bytes.Equal(original, body) {
		t.Fatal("old deletion corrupted new source", e)
	}
	f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&used)
	if used != int64(len(body)) {
		t.Fatal("fresh source mischarged", used)
	}
}

type invalidDrainProof struct{ inner simulatedProof }

func (p invalidDrainProof) Prove(ctx context.Context, s Snapshot) (SignedProof, error) {
	s.Generation++
	return p.inner.Prove(ctx, s)
}

type countedErasureProof struct {
	inner simulatedProof
	calls *int
}

func (p countedErasureProof) Prove(ctx context.Context, s Snapshot) (SignedProof, error) {
	*p.calls++
	return p.inner.Prove(ctx, s)
}
func TestInvalidDrainProofNeverStartsIrreversibleErasure(t *testing.T) {
	f := setup(t)
	_, _ = f.source()
	op, e := f.s.DeleteFunction(context.Background(), f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	d, a := proofs(t, f.s)
	calls := 0
	f.s.Drainer = invalidDrainProof{d}
	f.s.Eraser = countedErasureProof{a, &calls}
	if _, e = f.s.Cleanup(context.Background(), f.p, op.ID); !errors.Is(e, ErrPending) || calls != 0 {
		t.Fatal("unverified drain reached erasure provider", calls, e)
	}
}
