package hostworker

import (
	"crypto/ed25519"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/guestbridge"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	s "superso.io/core/internal/modules/functions/supervisor"
	"superso.io/core/internal/modules/functions/workerconfig"
)

func TestMeasuredStopPublication(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	pub, key, _ := ed25519.GenerateKey(nil)
	o := &observer{root, key}
	digest := strings.Repeat("a", 64)
	a := workerconfig.PoolApproval{Stage: "development", CertificateSHA256: digest, Runtime: "node-v1", ExpiresAt: time.Now().Add(time.Minute), Observation: &workerconfig.ObservationPin{Deployment: uuid.New(), Key: pub, ReaderGID: 900}}
	r := s.Request{Limits: s.Limits{MemoryMiB: 256, CPUMillis: 500}, MaxDurationMS: 30000}
	usage := measurements{DurationMS: 150, ColdStartMS: 20, CPUMS: 12, PeakMemoryBytes: 10000}
	for i, kind := range []string{"build", "execution", "readiness"} {
		r.PhysicalSHA256 = strings.Repeat(string(rune('a'+i)), 64)
		a.Pool = kind
		b := g.Binding{JobID: uuid.New(), FunctionID: uuid.New(), ProjectID: uuid.New(), Generation: 1, LeaseID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), ImageSHA256: digest, Kind: kind}
		dep, ex, attempt := uuid.New(), uuid.New(), uuid.New()
		if kind != "build" {
			b.ApplicationSHA256 = digest
			b.DeploymentID = &dep
		}
		if kind == "execution" {
			b.ExecutionID = &ex
			b.ExecutionAttemptID = &attempt
		}
		vm := uuid.NewString()
		if o.record(a, b, r, vm, measurements{}, nil, false, false) == nil || o.record(a, b, r, "", usage, nil, false, false) == nil {
			t.Fatal("unmeasured")
		}
		if o.record(a, b, r, vm, usage, nil, false, kind == "readiness") != nil {
			t.Fatal("publish", kind)
		}
		rec, e := obs.Read(root, pub, r.PhysicalSHA256)
		if e != nil || rec.Ready != (kind == "readiness") || rec.VMID != vm || rec.SourceID != b.SourceID || rec.Pool != kind || rec.LeaseID != b.LeaseID || rec.Measurements.CPUMS != 12 || rec.Measurements.Allocation.MaxDurationMS != 30000 || rec.Expires != a.ExpiresAt.Unix() {
			t.Fatal("evidence", kind, e)
		}
	}
}

// P6: a verified assignment that never reached a guest gets a NotStarted
// stop; once any stop exists, the assignment is recorded and not relaunched.
func TestNotStartedStopPublication(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	pub, key, _ := ed25519.GenerateKey(nil)
	o := &observer{root, key}
	digest := strings.Repeat("d", 64)
	a := workerconfig.PoolApproval{Stage: "production", Pool: "build", CertificateSHA256: digest, Runtime: "node-v1", ExpiresAt: time.Now().Add(time.Hour), Observation: &workerconfig.ObservationPin{Deployment: uuid.New(), Key: pub, ReaderGID: 900}}
	r := s.Request{Limits: s.Limits{MemoryMiB: 256, CPUMillis: 500}, MaxDurationMS: 30000, PhysicalSHA256: digest}
	b := g.Binding{JobID: uuid.New(), FunctionID: uuid.New(), ProjectID: uuid.New(), Generation: 1, LeaseID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), ImageSHA256: digest, Kind: "build"}
	if o.recorded(a, r) {
		t.Fatal("recorded before any stop")
	}
	if o.notStarted(a, b, r) != nil {
		t.Fatal("publish not-started")
	}
	rec, e := obs.Read(root, pub, digest)
	if e != nil || !rec.NotStarted || rec.VMID != "" || rec.Measurements.DurationMS != 0 || rec.Measurements.Allocation.MemoryMiB != 256 || rec.LeaseID != b.LeaseID || rec.Expires > time.Now().Unix()+300 {
		t.Fatal("not-started evidence", e)
	}
	if !o.recorded(a, r) || o.notStarted(a, b, r) == nil || o.record(a, b, r, uuid.NewString(), measurements{DurationMS: 5, PeakMemoryBytes: 10}, nil, false, false) == nil {
		t.Fatal("assignment must stay recorded once")
	}
	var none *observer
	if !none.recorded(a, r) || none.notStarted(a, b, r) == nil {
		t.Fatal("enrolled observation without a store must fail closed")
	}
	a.Observation = nil
	if none.recorded(a, r) || none.notStarted(a, b, r) != nil {
		t.Fatal("no observation configured")
	}
}
