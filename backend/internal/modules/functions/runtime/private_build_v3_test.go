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

func TestPrivateV3BuildKeepsExactResourceCeilings(t *testing.T) {
	m, _ := json.Marshal(SourceManifest{"fixture-js", "handler.mjs", "package.json", "package-lock.json", Protocol})
	h := sha256.Sum256(m)
	r := BuildRequest{Protocol: Protocol, JobID: uuid.New(), LeaseID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), RuntimeID: "fixture-js", Language: "javascript", SourceSHA256: strings.Repeat("a", 64), SourceManifestSHA256: hex.EncodeToString(h[:]), BuildProfileSHA256: strings.Repeat("b", 64), ImageSHA256: strings.Repeat("c", 64), AdapterSHA256: strings.Repeat("d", 64), DeadlineAt: time.Now().Add(time.Minute), SourceSizeBytes: 1, Manifest: m, BudgetSchema: "superso.functions.build-reservation/3", Resources: BuildResources{1024, 1000, 128, 64, 1024, 300, 100 << 20, 1 << 20, 101 << 20}}
	raw, _ := json.Marshal(r)
	if _, e := DecodeBuildRequest(raw, time.Now()); e != nil {
		t.Fatal(e)
	}
	for _, mutation := range []func(*BuildRequest){func(r *BuildRequest) { r.Resources.StorageBytes = 100 << 20 }, func(r *BuildRequest) { r.Resources.LogBytes = 2 << 20 }, func(r *BuildRequest) { r.Resources.ArtifactBytes = 101 << 20 }, func(r *BuildRequest) { r.BudgetSchema = "superso.functions.build-reservation/4" }} {
		bad := r
		mutation(&bad)
		raw, _ = json.Marshal(bad)
		if _, e := DecodeBuildRequest(raw, time.Now()); e == nil {
			t.Fatal("version/resource reinterpretation")
		}
	}
}
