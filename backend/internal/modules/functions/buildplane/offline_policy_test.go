package buildplane

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"testing"
	"time"
)

type legacyPolicyFixture struct{ base *fakePolicy }

func (p legacyPolicyFixture) Attest(_ context.Context, r Runtime) (Signed, error) {
	h, _ := ProfileSHA256(r.Language)
	q := RuntimePolicy{RuntimeID: r.ID, RuntimeKey: r.Key, ImageDigest: r.ImageDigest, AdapterDigest: r.AdapterDigest, Language: r.Language, Family: r.Family, OS: r.OS, Arch: r.Arch, ProfileSHA256: h, EvidenceSHA256: digest([]byte("SIMULATED old policy")), AdmissionPolicySHA256: p.base.admission, IssuedAt: time.Now().Add(-time.Second), ExpiresAt: time.Now().Add(30 * time.Minute), MaxProjectPendingBuilds: p.base.projectMax, MaxGlobalPendingBuilds: p.base.globalMax}
	raw, _ := json.Marshal(q)
	return Signed{"fixture-key", raw, ed25519.Sign(p.base.key, append([]byte("superso.functions.build-policy/1\x00"), raw...))}, nil
}
func TestNewAdmissionNeverFallsBackToLegacyPolicy(t *testing.T) {
	f := setup(t)
	source := f.validated(t)
	f.s.Policies = legacyPolicyFixture{f.policy}
	if _, e := f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrRuntimeUnsupported) {
		t.Fatal("legacy policy authorized new build", e)
	}
	var count int
	if e := f.s.DB.QueryRow(`SELECT count(*) FROM functions_builds WHERE project_id=$1`, f.p.ProjectID).Scan(&count); e != nil || count != 0 {
		t.Fatal("denied admission wrote build", count, e)
	}
}
func TestV3SignedSnapshotSurvivesJSONBAndMissingCurrentQualification(t *testing.T) {
	f := setup(t)
	s := f.validated(t)
	b, e := f.s.CreateBuild(context.Background(), f.p, f.function, s.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	tx, e := f.s.DB.Begin()
	if e != nil {
		t.Fatal(e)
	}
	p, sha, e := RecordedProfile(context.Background(), tx, b.ID, f.s.PolicyKeys)
	tx.Rollback()
	if e != nil || !validDigest(sha) || p.Policy.Offline.Schema != buildpolicy.PolicySchemaV2 || p.Policy.Offline.BuildRootSHA256 == p.Policy.Offline.TargetRuntimeImageSHA256 {
		t.Fatal("snapshot corrupted or image domains blended", e)
	}
	if _, e = ParseRecordedBuildProfile(mustJSON(t, p.Receipt), nil); e == nil {
		t.Fatal("untrusted receipt accepted")
	}
	// Emergency release uses pinned structural allocation, not current custody,
	// runtime status, signature freshness or operational qualification.
	f.s.Policies = nil
	f.s.Gateway = nil
	f.s.PolicyKeys = nil
	if _, e = f.s.DB.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	out, e := f.s.CancelBuild(context.Background(), f.p, f.function, b.ID, uuid.New(), "cancel v3 without current qualification")
	if e != nil || out.State != "canceled" {
		t.Fatal(out, e)
	}
	var held int64
	f.s.DB.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&held)
	if held != 0 {
		t.Fatal("v3 hold leaked", held)
	}
}
func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestRecordedV3RejectsCorruptSignatureSourceAndDomain(t *testing.T) {
	f := setup(t)
	s := f.validated(t)
	b, e := f.s.CreateBuild(context.Background(), f.p, f.function, s.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	var raw []byte
	f.s.DB.QueryRow(`SELECT budget FROM functions_reservations WHERE build_id=$1`, b.ID).Scan(&raw)
	parsed, e := parseBuildBudget(raw)
	if e != nil {
		t.Fatal(e)
	}
	copy := *parsed.Offline
	copy.Signature = append([]byte(nil), copy.Signature...)
	copy.Signature[0] ^= 1
	if _, e = ParseRecordedBuildProfile(mustJSON(t, copy), f.s.PolicyKeys); e == nil {
		t.Fatal("forged receipt accepted")
	}
	fields := map[string]json.RawMessage{}
	json.Unmarshal(raw, &fields)
	fields["source_sha256"] = mustJSON(t, digest([]byte("changed source")))
	corrupt := mustJSON(t, fields)
	if _, e = f.s.DB.Exec(`UPDATE functions_reservations SET budget=$2 WHERE build_id=$1`, b.ID, corrupt); e != nil {
		t.Fatal(e)
	}
	tx, _ := f.s.DB.Begin()
	_, _, e = RecordedProfile(context.Background(), tx, b.ID, f.s.PolicyKeys)
	tx.Rollback()
	if e == nil {
		t.Fatal("native source binding ignored")
	}
}
func TestCloneRecordedProfileDetachesMapsBytesAndNilShapes(t *testing.T) {
	zero := RecordedBuildProfile{}
	clone := CloneRecordedBuildProfile(zero)
	if clone.Policy.Offline.Tools != nil || clone.Policy.Offline.Templates != nil {
		t.Fatal("nil profile became valid-looking maps")
	}
	p := RecordedBuildProfile{Receipt: StoredPolicy{Payload: []byte("signed"), Signature: []byte("signature")}, Policy: OfflineRuntimePolicy{Offline: buildpolicy.Policy{Tools: map[string]string{"tool": "digest"}, Templates: map[string]string{"template": "digest"}}}}
	clone = CloneRecordedBuildProfile(p)
	clone.Receipt.Payload[0] = 'X'
	clone.Receipt.Signature[0] = 'X'
	clone.Policy.Offline.Tools["tool"] = "wrong"
	clone.Policy.Offline.Templates["template"] = "wrong"
	if string(p.Receipt.Payload) != "signed" || string(p.Receipt.Signature) != "signature" || p.Policy.Offline.Tools["tool"] != "digest" || p.Policy.Offline.Templates["template"] != "digest" {
		t.Fatal("callback mutates authority")
	}
}

func TestV3AdmissionBoundsCanonicalRuntimeCapabilities(t *testing.T) {
	for _, caps := range []string{`{}`, `null`, `[{}]`, `["superso.functions.offline-build-profile/2/sha256/forged"]`, `["` + string(make([]byte, 2100)) + `"]`} {
		if boundedRuntimeCapabilities([]byte(caps)) {
			t.Fatal("unbounded or reserved capabilities accepted")
		}
	}
	if !boundedRuntimeCapabilities([]byte(`[]`)) || !boundedRuntimeCapabilities([]byte(`["sync","async"]`)) {
		t.Fatal("canonical bounded capabilities denied")
	}
	f := setup(t)
	source := f.validated(t)
	if _, e := f.s.DB.Exec(`UPDATE functions_runtimes SET capabilities=jsonb_build_array(repeat('x',3000)) WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrRuntimeUnsupported) {
		t.Fatal("oversized context admitted", e)
	}
	var pending int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_jobs WHERE project_id=$1`, f.p.ProjectID).Scan(&pending)
	if pending != 0 {
		t.Fatal("rejected profile created unclaimable job")
	}
}

func TestV3ReceiptRejectsCaseAliasesBeforeJSONBNormalization(t *testing.T) {
	f := setup(t)
	source := f.validated(t)
	build, e := f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	var raw []byte
	f.s.DB.QueryRow(`SELECT budget FROM functions_reservations WHERE build_id=$1`, build.ID).Scan(&raw)
	var fields map[string]json.RawMessage
	json.Unmarshal(raw, &fields)
	var receipt map[string]json.RawMessage
	json.Unmarshal(fields["offline_profile"], &receipt)
	receipt["KEY_ID"] = receipt["key_id"]
	delete(receipt, "key_id")
	fields["offline_profile"] = mustJSON(t, receipt)
	if _, e = parseBuildBudget(mustJSON(t, fields)); e == nil {
		t.Fatal("nested case alias accepted")
	}
}
