package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"testing"
	"time"
)

func readinessFixture() ReadinessRequest {
	return ReadinessRequest{Protocol, uuid.New(), uuid.New(), time.Now().UTC().Add(10 * time.Second), json.RawMessage("null"), ReadinessContext{uuid.New(), "development", uuid.New(), uuid.New()}}
}
func TestPrivateReadinessHasRealPhysicalIdentityWithoutExecution(t *testing.T) {
	r := readinessFixture()
	raw, _ := json.Marshal(r)
	got, e := DecodeReadinessRequest(raw, time.Now())
	if e != nil || got.JobID != r.JobID || got.LeaseID != r.LeaseID {
		t.Fatal(got, e)
	}
	if ValidateReadinessResult(ReadinessResult()) != nil {
		t.Fatal("ack")
	}
	for _, bad := range []string{strings.Replace(string(raw), `"job_id":`, `"execution_id":`, 1), strings.Replace(string(raw), `"input":null`, `"input":{}`, 1), strings.Replace(string(raw), `"job_id":`, `"Job_ID":`, 1), strings.Replace(string(raw), `"input":null`, `"input":null,"execution_attempt_id":"`+uuid.NewString()+`"`, 1)} {
		if _, e = DecodeReadinessRequest([]byte(bad), time.Now()); e == nil {
			t.Fatal("bad readiness accepted", bad)
		}
	}
	if _, e = DecodeReadinessRequest(raw, r.DeadlineAt); e == nil {
		t.Fatal("expired")
	}
	if ValidateReadinessResult([]byte(`{"protocol":"superso.functions/1","output":{"ready":false}}`)) == nil {
		t.Fatal("false ready")
	}
}
func TestPrivateBuildRequestBindsSourceAndApprovedLimits(t *testing.T) {
	m := SourceManifest{"js-fixture", "handler.mjs", "package.json", "package-lock.json", Protocol}
	manifest, _ := json.Marshal(m)
	h := sha256.Sum256(manifest)
	r := BuildRequest{Protocol: Protocol, JobID: uuid.New(), LeaseID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), RuntimeID: "js-fixture", Language: "javascript", SourceSHA256: strings.Repeat("a", 64), SourceManifestSHA256: hex.EncodeToString(h[:]), BuildProfileSHA256: strings.Repeat("b", 64), ImageSHA256: strings.Repeat("c", 64), AdapterSHA256: strings.Repeat("d", 64), DeadlineAt: time.Now().UTC().Add(time.Minute), SourceSizeBytes: 12, Manifest: manifest, BudgetSchema: "superso.functions.build-reservation/2", Resources: BuildResources{1024, 1000, 128, 64, 1024, 300, 100 << 20, 1 << 20, 101 << 20}}
	raw, _ := json.Marshal(r)
	if _, e := DecodeBuildRequest(raw, time.Now()); e != nil {
		t.Fatal(e)
	}
	for _, change := range []func(*BuildRequest){func(r *BuildRequest) { r.SourceSizeBytes = 10<<20 + 1 }, func(r *BuildRequest) { r.Resources.ScratchMiB = 2048 }, func(r *BuildRequest) { r.SourceManifestSHA256 = strings.Repeat("e", 64) }, func(r *BuildRequest) { r.BudgetSchema = "unknown" }, func(r *BuildRequest) { r.Resources.StorageBytes = 100 << 20 }} {
		bad := r
		change(&bad)
		b, _ := json.Marshal(bad)
		if _, e := DecodeBuildRequest(b, time.Now()); e == nil {
			t.Fatal("unbounded/unbound build")
		}
	}
	r.BudgetSchema = "superso.functions.build-reservation/1"
	r.Resources.StorageBytes = 100 << 20
	raw, _ = json.Marshal(r)
	if _, e := DecodeBuildRequest(raw, time.Now()); e != nil {
		t.Fatal("exact historical hold", e)
	}
}
func TestPrivateReadinessRejectsAmbiguousAndIdentityBearingProbeFrames(t *testing.T) {
	r := readinessFixture()
	raw, _ := json.Marshal(r)
	cases := []string{
		strings.Replace(string(raw), `"input":null`, `"input":null,"input":null`, 1),
		strings.Replace(string(raw), `"context":{`, `"context":{"subject_id":"`+uuid.NewString()+`",`, 1),
		strings.Replace(string(raw), `"lease_id":"`+r.LeaseID.String()+`"`, `"lease_id":null`, 1),
		strings.Replace(string(raw), `"input":null,`, "", 1),
	}
	for _, bad := range cases {
		if _, e := DecodeReadinessRequest([]byte(bad), time.Now()); e == nil {
			t.Fatal("ambiguous probe accepted", bad)
		}
	}
	r.DeadlineAt = time.Now().Add(61 * time.Second)
	raw, _ = json.Marshal(r)
	if _, e := DecodeReadinessRequest(raw, time.Now()); e == nil {
		t.Fatal("readiness deadline cap")
	}
	for _, bad := range []string{`{"protocol":"superso.functions/1","output":{"ready":true,"token":"no"}}`, `{"protocol":"superso.functions/1","output":{"ready":null}}`, `{"protocol":"superso.functions/1","output":{"ready":true,"ready":true}}`, `{"protocol":"superso.functions/1","output":{"ready":true},"error":null}`} {
		if ValidateReadinessResult([]byte(bad)) == nil {
			t.Fatal("ambiguous acknowledgment", bad)
		}
	}
}
