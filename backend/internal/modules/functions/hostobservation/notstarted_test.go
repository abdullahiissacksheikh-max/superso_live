package hostobservation

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// P6: a NotStarted stop proves "no guest ever ran" with zero usage, and is
// strictly separated from a measured stop.
func TestNotStartedStop(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	pub, key, _ := ed25519.GenerateKey(nil)
	now := time.Now().Unix()
	d := strings.Repeat("c", 64)
	alloc := w.Allocation{MemoryMiB: 512, CPUMillis: 1000, MaxDurationMS: 60000}
	base := Stop{NotStarted: true, ImageSHA256: d, SourceID: uuid.New(), Stage: "production", Pool: "build", Runtime: "node-v1", Certificate: d, Binding: d, Deployment: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), JobID: uuid.New(), LeaseID: uuid.New(), BuildID: uuid.New(), Generation: 1, Issued: now, Expires: now + 300, Measurements: w.Measurements{Allocation: alloc}}
	if !base.valid(now) {
		t.Fatal("not-started stop refused")
	}
	for name, mutate := range map[string]func(*Stop){
		"vm":        func(s *Stop) { s.VMID = uuid.NewString() },
		"duration":  func(s *Stop) { s.Measurements.DurationMS = 1 },
		"cpu":       func(s *Stop) { s.Measurements.CPUMS = 1 },
		"memory":    func(s *Stop) { s.Measurements.PeakMemoryBytes = 1 },
		"ready":     func(s *Stop) { s.Pool, s.Ready = "readiness", true },
		"redaction": func(s *Stop) { s.Pool, s.NeedsRedaction = "execution", true },
		"drain":     func(s *Stop) { s.Drain = &[]workerlogs.FlushChunk{} },
		"no alloc":  func(s *Stop) { s.Measurements.Allocation = w.Allocation{} },
		"stale":     func(s *Stop) { s.Issued, s.Expires = now-301, now-1 },
		"no source": func(s *Stop) { s.SourceID = uuid.Nil },
	} {
		s := base
		mutate(&s)
		if s.valid(now) {
			t.Fatalf("invalid not-started stop accepted: %s", name)
		}
	}
	// A measured stop still needs a VM and non-zero usage.
	measured := base
	measured.NotStarted = false
	if measured.valid(now) {
		t.Fatal("measured stop without VM or usage accepted")
	}
	// Records without NotStarted keep their exact canonical bytes (omitempty).
	measured.VMID = uuid.NewString()
	measured.Measurements.DurationMS, measured.Measurements.PeakMemoryBytes = 5, 4096
	raw, _ := json.Marshal(measured)
	if strings.Contains(string(raw), "NotStarted") || !measured.valid(now) {
		t.Fatal("measured stop format changed")
	}
	if Recorded(root, d) {
		t.Fatal("nothing recorded yet")
	}
	if Publish(root, key, base) != nil {
		t.Fatal("publish")
	}
	if !Recorded(root, d) || !Recorded(root, "bad") || !Recorded(nil, d) {
		t.Fatal("recorded")
	}
	got, e := Read(root, pub, d)
	if e != nil || !got.NotStarted || got.Measurements.DurationMS != 0 {
		t.Fatal("read back", e)
	}
	// Write-once: a later measured stop for the same assignment cannot replace it.
	measured.Binding = d
	if Publish(root, key, measured) == nil {
		t.Fatal("replaced not-started stop")
	}
	// Matches binds the stop to the exact subject and pin.
	b := w.Physical{Peer: w.Peer{ID: uuid.New(), Pool: "build", CertificateFingerprint: d}, Job: w.Job{ID: base.JobID, ProjectID: base.ProjectID, FunctionID: base.FunctionID, Kind: "build", RuntimeKey: "node-v1", BuildID: &base.BuildID, SourceID: &base.SourceID}, Lease: w.Lease{LeaseID: base.LeaseID, Generation: 1}}
	pin := Pin{Pool: "build", Runtime: "node-v1", Key: pub}
	if !got.Matches(b, pin, "production", base.Deployment) {
		t.Fatal("matching stop refused")
	}
	other := b
	other.Lease.Generation = 2
	if got.Matches(other, pin, "production", base.Deployment) || got.Matches(b, pin, "staging", base.Deployment) || got.Matches(b, Pin{Pool: "readiness", Runtime: "node-v1"}, "production", base.Deployment) {
		t.Fatal("mismatched stop accepted")
	}
}
