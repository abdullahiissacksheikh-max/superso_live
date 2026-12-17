package testutil

// This helper is TEST-ONLY synthetic operator evidence. It neither qualifies
// an image/host/cache nor runs source, tools or tenant code. The deterministic
// key is public fixture material and must never configure a production Store.
import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildpolicy"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func fixtureDigest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func offlineFixtureKey() ed25519.PrivateKey {
	s := sha256.Sum256([]byte("SIMULATED offline-build operator key; never production"))
	return ed25519.NewKeyFromSeed(s[:])
}
func TestOfflineBuildKeys() map[string]ed25519.PublicKey {
	return map[string]ed25519.PublicKey{"offline-fixture": offlineFixtureKey().Public().(ed25519.PublicKey)}
}
func TestOfflineAdmissionSHA256() string {
	b, _ := json.Marshal(struct {
		Schema                                              string
		ProjectPending, GlobalPending                       int
		ArtifactStorageBytes, LogStorageBytes, StorageBytes int64
	}{"superso.functions.build-admission/2", 2, 20, 100 << 20, 1 << 20, 101 << 20})
	return fixtureDigest(b)
}

type fixtureRuntimePolicy struct {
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

func InstallOfflineBuild(t testing.TB, db *sql.DB, build uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	var r fixtureRuntimePolicy
	var source, project uuid.UUID
	var env, sourceSHA string
	var deadline time.Time
	var previous []byte
	var hasHistory bool
	e = tx.QueryRowContext(ctx, `SELECT b.source_id,b.project_id,b.environment,b.deadline_at,r.id,r.runtime_key,r.language,r.family,r.os,r.arch,r.image_digest,r.adapter_digest,o.sha256,rs.budget,EXISTS(SELECT 1 FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j.build_id=b.id)
 FROM functions_builds b JOIN functions_runtimes r ON r.id=b.runtime_id JOIN functions_sources s ON s.id=b.source_id JOIN functions_objects o ON o.id=s.object_id JOIN functions_reservations rs ON rs.build_id=b.id AND rs.kind='build' WHERE b.id=$1 AND b.state='queued' AND rs.settled_at IS NULL FOR UPDATE OF b,rs`, build).Scan(&source, &project, &env, &deadline, &r.RuntimeID, &r.RuntimeKey, &r.Language, &r.Family, &r.OS, &r.Arch, &r.ImageDigest, &r.AdapterDigest, &sourceSHA, &previous, &hasHistory)
	if e != nil || hasHistory {
		t.Fatalf("offline fixture requires pristine queued build: %v history=%v", e, hasHistory)
	}
	var old struct {
		Schema   string `json:"schema"`
		Artifact int64  `json:"artifact_storage_bytes"`
		Total    int64  `json:"storage_bytes"`
	}
	if json.Unmarshal(previous, &old) != nil {
		t.Fatal("fixture prior budget")
	}
	prior := old.Total
	if old.Schema == "superso.functions.build-reservation/1" {
		prior = old.Artifact
	}
	if prior != 100<<20 && prior != 101<<20 {
		t.Fatal("fixture prior hold unknown")
	}
	now := time.Now().UTC()
	r.IssuedAt = now.Add(-time.Second)
	r.ExpiresAt = now.Add(30 * time.Minute)
	r.MaxProjectPendingBuilds = 2
	r.MaxGlobalPendingBuilds = 20
	r.AdmissionPolicySHA256 = TestOfflineAdmissionSHA256()
	r.EvidenceSHA256 = fixtureDigest([]byte("SIMULATED operator host evidence"))
	engine, e := buildpolicy.PolicySHA256(r.Language, r.Arch)
	if e != nil {
		t.Fatal(e)
	}
	p := buildpolicy.Policy{Schema: buildpolicy.PolicySchemaV2, RuntimeID: r.RuntimeKey, Language: r.Language, OS: r.OS, Arch: r.Arch, BudgetSchema: buildpolicy.BudgetV3, EnginePolicySHA256: engine, TargetRuntimeImageSHA256: r.ImageDigest, TargetAdapterSHA256: r.AdapterDigest, BuildRootSHA256: fixtureDigest([]byte("SIMULATED build root")), BuilderSHA256: fixtureDigest([]byte("SIMULATED trusted builder")), Tools: map[string]string{}, Templates: map[string]string{}, CacheInventorySHA256: fixtureDigest([]byte("SIMULATED cache")), EvidenceSHA256: r.EvidenceSHA256, NotBefore: now.Add(-time.Minute), ExpiresAt: deadline.Add(time.Hour)}
	steps, _ := buildpolicy.Steps(r.Language)
	for _, s := range steps {
		p.Tools[s.Argv[0]] = fixtureDigest([]byte("SIMULATED tool " + s.Argv[0]))
	}
	for _, name := range buildpolicy.RequiredTemplates(r.Language) {
		p.Templates[name] = fixtureDigest([]byte("SIMULATED template " + name))
	}
	r.ProfileSHA256, e = buildpolicy.ProfileSHA256(p)
	if e != nil {
		t.Fatal(e)
	}
	payload, _ := json.Marshal(struct {
		Schema  string               `json:"schema"`
		Runtime fixtureRuntimePolicy `json:"runtime"`
		Offline buildpolicy.Policy   `json:"offline"`
	}{"superso.functions.build-policy/2", r, p})
	receipt := struct {
		KeyID     string `json:"key_id"`
		Payload   []byte `json:"payload"`
		Signature []byte `json:"signature"`
	}{"offline-fixture", payload, ed25519.Sign(offlineFixtureKey(), append([]byte("superso.functions.build-policy/2\x00"), payload...))}
	var manifest fnruntime.SourceManifest
	switch r.Language {
	case "javascript", "typescript":
		manifest = fnruntime.SourceManifest{RuntimeID: r.RuntimeKey, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol}
	case "go":
		manifest = fnruntime.SourceManifest{RuntimeID: r.RuntimeKey, EntryPoint: "function/handler.go", DependencyManifest: "go.mod", Lockfile: "go.sum", Protocol: fnruntime.Protocol}
	case "python":
		manifest = fnruntime.SourceManifest{RuntimeID: r.RuntimeKey, EntryPoint: "handler.py", DependencyManifest: "requirements.txt", Lockfile: "requirements.txt", Protocol: fnruntime.Protocol}
	case "dart":
		manifest = fnruntime.SourceManifest{RuntimeID: r.RuntimeKey, EntryPoint: "lib/handler.dart", DependencyManifest: "pubspec.yaml", Lockfile: "pubspec.lock", Protocol: fnruntime.Protocol}
	}
	if r.Language == "typescript" {
		manifest.EntryPoint = "handler.ts"
	}
	m, _ := json.Marshal(manifest)
	budget, _ := json.Marshal(map[string]any{"schema": buildpolicy.BudgetV3, "artifact_storage_bytes": 100 << 20, "log_storage_bytes": 1 << 20, "storage_bytes": 101 << 20, "build_slots": 1, "admission_policy_sha256": r.AdmissionPolicySHA256, "build_profile_sha256": r.ProfileSHA256, "runtime_image_sha256": r.ImageDigest, "adapter_sha256": r.AdapterDigest, "source_sha256": sourceSHA, "source_manifest_sha256": fixtureDigest(m), "offline_profile": receipt})
	for _, op := range []struct {
		q    string
		args []any
	}{{`UPDATE functions_sources SET manifest=$2 WHERE id=$1`, []any{source, m}}, {`UPDATE functions_reservations SET budget=$2 WHERE build_id=$1`, []any{build, budget}}, {`UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+$2 WHERE project_id=$1`, []any{project, (101 << 20) - prior}}} {
		if _, e = tx.ExecContext(ctx, op.q, op.args...); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_runtimes SET capabilities='[]' WHERE id=$1 AND capabilities='{}'::jsonb`, r.RuntimeID); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
}
