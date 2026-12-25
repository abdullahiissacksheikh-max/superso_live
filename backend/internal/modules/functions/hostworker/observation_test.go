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
	"superso.io/core/internal/modules/functions/launch"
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
	if o.recorded(a, b, r) {
		t.Fatal("recorded before any stop")
	}
	if o.notStarted(a, b, r) != nil {
		t.Fatal("publish not-started")
	}
	rec, e := obs.Read(root, pub, digest)
	if e != nil || !rec.NotStarted || rec.VMID != "" || rec.Measurements.DurationMS != 0 || rec.Measurements.Allocation.MemoryMiB != 256 || rec.LeaseID != b.LeaseID || rec.Expires > time.Now().Unix()+300 {
		t.Fatal("not-started evidence", e)
	}
	if !o.recorded(a, b, r) || o.notStarted(a, b, r) == nil || o.record(a, b, r, uuid.NewString(), measurements{DurationMS: 5, PeakMemoryBytes: 10}, nil, false, false) == nil {
		t.Fatal("assignment must stay recorded once")
	}
	// The launch marker: exclusive per lease, signed, carries the later deadline.
	b2 := b
	b2.LeaseID = uuid.New()
	b2.Deadline = time.Now().Add(90 * time.Second)
	r2 := r
	r2.PhysicalSHA256 = strings.Repeat("e", 64)
	r2.Limits.Deadline = time.Now().Add(100 * time.Second)
	if o.recorded(a, b2, r2) || o.started(a, b2, r2) != nil {
		t.Fatal("first launch marker")
	}
	st, ok, e := obs.ReadStart(root, pub, b2.LeaseID)
	if e != nil || !ok || st.LeaseID != b2.LeaseID || st.JobID != b2.JobID || st.Deadline < r2.Limits.Deadline.Unix() || st.Deadline > r2.Limits.Deadline.Unix()+1 {
		t.Fatal("launch marker evidence", e)
	}
	if !o.recorded(a, b2, r2) || o.started(a, b2, r2) == nil {
		t.Fatal("a lease must launch at most once")
	}
	// A stop for the same lease under any other binding is refused and recorded.
	r3 := r2
	r3.PhysicalSHA256 = strings.Repeat("f", 64)
	if o.notStarted(a, b2, r2) != nil || o.notStarted(a, b2, r3) == nil || !obs.StopRecorded(root, b2.LeaseID, strings.Repeat("0", 64)) {
		t.Fatal("one stop per lease")
	}
	far := b2
	far.LeaseID = uuid.New()
	far.Deadline = time.Now().Add(10 * time.Minute)
	if o.started(a, far, r) == nil {
		t.Fatal("launch marker beyond the maximum run window")
	}
	var none *observer
	if !none.recorded(a, b, r) || none.notStarted(a, b, r) == nil {
		t.Fatal("enrolled observation without a store must fail closed")
	}
	a.Observation = nil
	if none.recorded(a, b, r) || none.notStarted(a, b, r) != nil {
		t.Fatal("no observation configured")
	}
}

// N1: the launcher refuses, before writing the launch marker, any packet whose
// sealed lease expiry has passed; nothing is recorded for such a packet.
func TestBeginRefusesExpiredSealedLease(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	pub, key, _ := ed25519.GenerateKey(nil)
	o := &observer{root, key}
	digest := strings.Repeat("a", 64)
	a := workerconfig.PoolApproval{Stage: "production", Pool: "readiness", CertificateSHA256: digest, Runtime: "node-v1", ExpiresAt: time.Now().Add(time.Hour), Observation: &workerconfig.ObservationPin{Deployment: uuid.New(), Key: pub, ReaderGID: 900}}
	dep := uuid.New()
	b := g.Binding{JobID: uuid.New(), FunctionID: uuid.New(), ProjectID: uuid.New(), Generation: 1, LeaseID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), ImageSHA256: digest, ApplicationSHA256: digest, DeploymentID: &dep, Kind: "readiness", Deadline: time.Now().Add(50 * time.Second)}
	now := time.Now()
	p := launch.Packet{Request: s.Request{PhysicalSHA256: digest, MaxDurationMS: 30000, Limits: s.Limits{Deadline: b.Deadline, MemoryMiB: 256, CPUMillis: 500}}}
	bindings := []string{strings.Repeat("b", 64), strings.Repeat("c", 64), strings.Repeat("d", 64)}
	n := 0
	for name, expiry := range map[string]time.Time{"no sealed expiry": {}, "expired": now.Add(-time.Second), "expiring now": now} {
		lb := b
		lb.LeaseID = uuid.New()
		lp := p
		lp.Request.PhysicalSHA256 = bindings[n]
		n++
		lp.LeaseExpiresAt = expiry
		if o.begin(a, lb, lp, now) == nil {
			t.Fatal(name, "packet admitted")
		}
		if _, started, e := obs.ReadStart(root, pub, lb.LeaseID); started || e != nil {
			t.Fatal(name, "launch marker written for a refused packet")
		}
		// N1-a: a signed NotStarted stop now exists for that lease (no VM,
		// zero usage), so the lease can never launch and recovery settles it.
		stop, e := obs.Read(root, pub, lp.Request.PhysicalSHA256)
		if e != nil || !stop.NotStarted || stop.LeaseID != lb.LeaseID || stop.VMID != "" || stop.Measurements.DurationMS != 0 || !obs.StopRecorded(root, lb.LeaseID, strings.Repeat("0", 64)) {
			t.Fatal(name, "no NotStarted stop for the expired lease", e)
		}
		lp.LeaseExpiresAt = now.Add(10 * time.Second)
		if o.begin(a, lb, lp, now) == nil {
			t.Fatal(name, "a lease with a NotStarted stop launched")
		}
	}
	p.LeaseExpiresAt = now.Add(10 * time.Second)
	if o.begin(a, b, p, now) != nil {
		t.Fatal("live sealed lease refused")
	}
	if _, started, e := obs.ReadStart(root, pub, b.LeaseID); !started || e != nil {
		t.Fatal("launch marker missing", e)
	}
	if o.begin(a, b, p, now) == nil {
		t.Fatal("second launch of the same lease admitted")
	}
	// Without an enrolled observer the sealed expiry is still enforced.
	a.Observation = nil
	p.LeaseExpiresAt = now.Add(-time.Second)
	b.LeaseID = uuid.New()
	if (*observer)(nil).begin(a, b, p, now) == nil {
		t.Fatal("expired sealed lease admitted without observation")
	}
}
