package observer

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type recoveryFacts struct {
	*facts
	lease RecoveryLease
	err   error
}

func (r *recoveryFacts) OpenLease(_ context.Context, id uuid.UUID) (RecoveryLease, error) {
	return r.lease, r.err
}

type fakeStops struct {
	stop     obs.Stop
	err      error
	key      ed25519.PublicKey
	recorded bool
	start    *obs.Start
	startErr error
}

func (f *fakeStops) Recorded(lease uuid.UUID, binding string) bool { return f.recorded }
func (f *fakeStops) Started(key ed25519.PublicKey, lease uuid.UUID) (obs.Start, bool, error) {
	if f.startErr != nil || !key.Equal(f.key) {
		return obs.Start{}, false, errors.New("marker doubt")
	}
	if f.start == nil || f.start.LeaseID != lease {
		return obs.Start{}, false, nil
	}
	return *f.start, true, nil
}

func (f *fakeStops) Read(key ed25519.PublicKey, binding string) (obs.Stop, error) {
	if f.err != nil || !key.Equal(f.key) || binding != f.stop.Binding {
		return obs.Stop{}, errors.New("no stop")
	}
	return f.stop, nil
}

type recoverFixture struct {
	*fixture
	rf      *recoveryFacts
	stops   *fakeStops
	subject w.Physical
	pin     obs.Pin
}

func newRecoverFixture(t *testing.T, kind string) *recoverFixture {
	fx := newFixture(t)
	launcherPub, _, _ := ed25519.GenerateKey(nil)
	fx.worker = Worker{ID: uuid.New(), Pool: kind, CertificateSHA256: fmt.Sprintf("%064x", 9)}
	m := &fx.o.Manifest
	m.Workers = []Worker{fx.worker}
	m.Purposes = []string{"recover", "recover-unmetered"}
	pin := obs.Pin{Pool: kind, Runtime: "python-v1", Key: launcherPub}
	m.Launchers = map[string]obs.Pin{fx.worker.CertificateSHA256: pin}
	project, build, source, function := m.Projects[0], uuid.New(), uuid.New(), uuid.New()
	job := w.Job{ID: uuid.New(), Kind: kind, ProjectID: project, Environment: "development", FunctionID: function, ResourceID: build, RuntimeKey: "python-v1", BuildID: &build, SourceID: &source}
	if kind == "readiness" {
		dep := uuid.New()
		job.DeploymentID = &dep
		job.ResourceID = dep
	}
	lease := w.Lease{JobID: job.ID, LeaseID: uuid.New(), Kind: kind, ProjectID: project, Environment: "development", FunctionID: function, ResourceID: job.ResourceID, Generation: 2, ExpiresAt: time.Unix(1798100000, 0).UTC(), DeadlineAt: time.Unix(1798100600, 0).UTC(), SourceID: &source}
	subject, e := w.PhysicalScope(w.Peer{ID: fx.worker.ID, Pool: kind, CertificateFingerprint: fx.worker.CertificateSHA256}, job, lease)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(subject)
	h := sha256.Sum256(raw)
	binding := hex.EncodeToString(h[:])
	stop := obs.Stop{VMID: uuid.NewString(), ImageSHA256: strings.Repeat("a", 64), SourceID: source, Stage: m.Stage, Certificate: fx.worker.CertificateSHA256, Pool: kind, Runtime: "python-v1", Binding: binding,
		Deployment: m.Deployment, ProjectID: project, FunctionID: function, JobID: job.ID, LeaseID: lease.LeaseID, BuildID: build, ApplicationDeployment: job.DeploymentID, Generation: 2}
	rf := &recoveryFacts{facts: fx.f, lease: RecoveryLease{JobID: job.ID, WorkerID: fx.worker.ID, ProjectID: project, FunctionID: function, Environment: "development", Kind: kind, LeaseState: "running", JobState: "running", Generation: 2, Current: true, Expired: true, Quiet: true}}
	fx.o.Facts = rf
	stops := &fakeStops{stop: stop, key: launcherPub}
	fx.o.Stops = stops
	return &recoverFixture{fixture: fx, rf: rf, stops: stops, subject: subject, pin: pin}
}

func (fx *recoverFixture) offer(subject any) Offer {
	raw, _ := json.Marshal(subject)
	h := sha256.Sum256(raw)
	return Offer{Deployment: fx.o.Manifest.Deployment.String(), Purpose: "recover", Binding: hex.EncodeToString(h[:]), Subject: raw}
}

// P6: build and readiness leases whose worker died are recovered (as
// WORKER_LOST by the engine) only with a matching signed launcher stop and an
// open, current, expired lease in the database.
func TestRecoverBuildAndReadiness(t *testing.T) {
	for _, kind := range []string{"build", "readiness"} {
		t.Run(kind, func(t *testing.T) {
			base := newRecoverFixture(t, kind)
			record, e := base.o.Decide(context.Background(), base.offer(base.subject))
			if e != nil {
				t.Fatal("measured stop refused:", e)
			}
			if st := verify(t, base.pub, record); st.Purpose != "recover" || string(st.Result) != "true" {
				t.Fatal("statement", st)
			}
			// A NotStarted stop (no guest ever created) also proves teardown.
			ns := base.stops.stop
			ns.NotStarted, ns.VMID = true, ""
			base.stops.stop = ns
			if _, e := base.o.Decide(context.Background(), base.offer(base.subject)); e != nil {
				t.Fatal("not-started stop refused:", e)
			}

			cases := map[string]func(fx *recoverFixture) Offer{
				"no stop record": func(fx *recoverFixture) Offer { fx.stops.err = errors.New("missing"); return fx.offer(fx.subject) },
				"stop for another lease generation": func(fx *recoverFixture) Offer {
					fx.stops.stop.Generation = 3
					return fx.offer(fx.subject)
				},
				"stop from another deployment": func(fx *recoverFixture) Offer {
					fx.stops.stop.Deployment = uuid.New()
					return fx.offer(fx.subject)
				},
				"lease not expired": func(fx *recoverFixture) Offer { fx.rf.lease.Expired = false; return fx.offer(fx.subject) },
				"lease superseded":  func(fx *recoverFixture) Offer { fx.rf.lease.Current = false; return fx.offer(fx.subject) },
				"lease settled":     func(fx *recoverFixture) Offer { fx.rf.lease.LeaseState = "succeeded"; return fx.offer(fx.subject) },
				"job settled":       func(fx *recoverFixture) Offer { fx.rf.lease.JobState = "failed"; return fx.offer(fx.subject) },
				"other worker":      func(fx *recoverFixture) Offer { fx.rf.lease.WorkerID = uuid.New(); return fx.offer(fx.subject) },
				"other generation":  func(fx *recoverFixture) Offer { fx.rf.lease.Generation = 1; return fx.offer(fx.subject) },
				"db error":          func(fx *recoverFixture) Offer { fx.rf.err = errors.New("db"); return fx.offer(fx.subject) },
				"no lease facts": func(fx *recoverFixture) Offer {
					fx.o.Facts = fx.f // Facts without RecoveryFacts
					return fx.offer(fx.subject)
				},
				"no stop reader":   func(fx *recoverFixture) Offer { fx.o.Stops = nil; return fx.offer(fx.subject) },
				"policy role":      func(fx *recoverFixture) Offer { fx.o.Manifest.Role = "policy"; return fx.offer(fx.subject) },
				"purpose unlisted": func(fx *recoverFixture) Offer { fx.o.Manifest.Purposes = []string{"peer"}; return fx.offer(fx.subject) },
				"unpinned worker": func(fx *recoverFixture) Offer {
					fx.o.Manifest.Workers = []Worker{{ID: uuid.New(), Pool: kind, CertificateSHA256: fx.worker.CertificateSHA256}}
					return fx.offer(fx.subject)
				},
				"unpinned launcher": func(fx *recoverFixture) Offer { fx.o.Manifest.Launchers = nil; return fx.offer(fx.subject) },
				"launcher pool": func(fx *recoverFixture) Offer {
					p := fx.pin
					p.Pool = "execution"
					fx.o.Manifest.Launchers = map[string]obs.Pin{fx.worker.CertificateSHA256: p}
					return fx.offer(fx.subject)
				},
				"project not owned": func(fx *recoverFixture) Offer { fx.f.owner = uuid.New(); return fx.offer(fx.subject) },
				"bearer token": func(fx *recoverFixture) Offer {
					s := fx.subject
					s.Lease.LeaseToken = "secret"
					return fx.offer(s)
				},
				"execution job": func(fx *recoverFixture) Offer {
					s := fx.subject
					ex := uuid.New()
					s.Job.ExecutionID = &ex
					return fx.offer(s)
				},
				"production environment in staging": func(fx *recoverFixture) Offer {
					s := fx.subject
					s.Job.Environment, s.Lease.Environment = "production", "production"
					return fx.offer(s)
				},
				"non-canonical subject": func(fx *recoverFixture) Offer {
					o := fx.offer(fx.subject)
					o.Subject = append([]byte(" "), o.Subject...)
					h := sha256.Sum256(o.Subject)
					o.Binding = hex.EncodeToString(h[:])
					return o
				},
			}
			for name, mutate := range cases {
				fx := newRecoverFixture(t, kind)
				if _, e := fx.o.Decide(context.Background(), mutate(fx)); e == nil {
					t.Fatalf("%s: recover signed", name)
				}
			}
		})
	}
}

// The production StopReader reads the launcher's published, signed record.
func TestRecoverWithPublishedLauncherStop(t *testing.T) {
	fx := newRecoverFixture(t, "build")
	launcherPub, launcherKey, _ := ed25519.GenerateKey(nil)
	fx.pin.Key = launcherPub
	fx.o.Manifest.Launchers = map[string]obs.Pin{fx.worker.CertificateSHA256: fx.pin}
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	fx.o.Stops = DirStops{Root: root}
	offer := fx.offer(fx.subject)
	if _, e := fx.o.Decide(context.Background(), offer); e == nil {
		t.Fatal("signed without a published stop")
	}
	now := time.Now().Unix()
	stop := fx.stops.stop
	stop.NotStarted, stop.VMID = true, ""
	stop.Issued, stop.Expires = now, now+300
	stop.Measurements = w.Measurements{Allocation: w.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}}
	if obs.Publish(root, launcherKey, stop) != nil {
		t.Fatal("publish")
	}
	if _, e := fx.o.Decide(context.Background(), offer); e != nil {
		t.Fatal("published not-started stop refused:", e)
	}
	// A record signed by a different (unpinned) key is refused.
	other, _, _ := ed25519.GenerateKey(nil)
	fx.pin.Key = other
	fx.o.Manifest.Launchers = map[string]obs.Pin{fx.worker.CertificateSHA256: fx.pin}
	if _, e := fx.o.Decide(context.Background(), offer); e == nil {
		t.Fatal("stop under an unpinned key accepted")
	}
}

// P6 (staging readiness d2dec3ae): the worker died after claim. recover-
// unmetered is keyed by the DB-anchored lease ID: refused while any stop
// exists (fresh or stale); with no launch marker it needs the lease quiet
// (expired + LaunchQuiet, DB clock); with a marker it needs the marker's
// signed deadline + UnmeteredGrace on the observer clock.
func TestRecoverUnmeteredWithoutStopRecord(t *testing.T) {
	for _, kind := range []string{"readiness", "build"} {
		unmetered := func(fx *recoverFixture) Offer {
			o := fx.offer(fx.subject)
			o.Purpose = "recover-unmetered"
			return o
		}
		marker := func(fx *recoverFixture, deadline time.Time) *obs.Start {
			j, l := fx.subject.Job, fx.subject.Lease
			return &obs.Start{Stage: fx.o.Manifest.Stage, Certificate: fx.worker.CertificateSHA256, Pool: kind, Runtime: "python-v1", Binding: fx.stops.stop.Binding,
				Deployment: fx.o.Manifest.Deployment, ProjectID: j.ProjectID, FunctionID: j.FunctionID, JobID: j.ID, LeaseID: l.LeaseID, Generation: l.Generation,
				Issued: deadline.Unix() - 60, Deadline: deadline.Unix()}
		}
		fx := newRecoverFixture(t, kind)
		fx.stops.err = errors.New("no record")
		if _, e := fx.o.Decide(context.Background(), fx.offer(fx.subject)); e == nil {
			t.Fatal(kind, "recover signed without a stop")
		}
		record, e := fx.o.Decide(context.Background(), unmetered(fx))
		if e != nil {
			t.Fatal(kind, "unmarked quiet lease refused:", e)
		}
		if st := verify(t, fx.pub, record); st.Purpose != "recover-unmetered" || string(st.Result) != "true" {
			t.Fatal("statement", st)
		}
		// A launch began and the launcher died: allowed only after its signed
		// deadline + grace (observer clock), whatever the DB says.
		fx.stops.start = marker(fx, fx.now.Add(-UnmeteredGrace-time.Second))
		fx.rf.lease.Quiet = false
		if _, e := fx.o.Decide(context.Background(), unmetered(fx)); e != nil {
			t.Fatal(kind, "marker past deadline+grace refused:", e)
		}
		for name, mutate := range map[string]func(fx *recoverFixture){
			"unmarked lease not quiet": func(fx *recoverFixture) { fx.rf.lease.Quiet = false },
			"marker within grace":      func(fx *recoverFixture) { fx.stops.start = marker(fx, fx.now.Add(-UnmeteredGrace+time.Second)) },
			"marker for other job": func(fx *recoverFixture) {
				m := marker(fx, fx.now.Add(-time.Hour))
				m.JobID = uuid.New()
				fx.stops.start = m
			},
			"marker for other generation": func(fx *recoverFixture) {
				m := marker(fx, fx.now.Add(-time.Hour))
				m.Generation = 9
				fx.stops.start = m
			},
			"marker unreadable": func(fx *recoverFixture) { fx.stops.startErr = errors.New("tampered") },
			"stale stop exists": func(fx *recoverFixture) { fx.stops.recorded = true },
			"no observations":   func(fx *recoverFixture) { fx.o.Stops = nil },
			"lease not expired": func(fx *recoverFixture) { fx.rf.lease.Expired = false },
			"lease superseded":  func(fx *recoverFixture) { fx.rf.lease.Current = false },
			"lease settled":     func(fx *recoverFixture) { fx.rf.lease.LeaseState = "failed" },
			"unpinned launcher": func(fx *recoverFixture) { fx.o.Manifest.Launchers = nil },
			"project not owned": func(fx *recoverFixture) { fx.f.owner = uuid.New() },
			"purpose unlisted":  func(fx *recoverFixture) { fx.o.Manifest.Purposes = []string{"recover"} },
			"execution subject": func(fx *recoverFixture) { fx.subject.Job.Kind = "execution" },
		} {
			fx := newRecoverFixture(t, kind)
			fx.stops.err = errors.New("no record")
			mutate(fx)
			if _, e := fx.o.Decide(context.Background(), unmetered(fx)); e == nil {
				t.Fatalf("%s %s: unmetered signed", kind, name)
			}
		}
	}
}

// DirStops on a real observations directory: lease-indexed stops and markers.
func TestDirStopsLeaseIndexed(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	pub, key, _ := ed25519.GenerateKey(nil)
	d := DirStops{Root: root}
	lease := uuid.New()
	bind := strings.Repeat("e", 64)
	if d.Recorded(lease, bind) {
		t.Fatal("empty directory recorded")
	}
	if _, ok, e := d.Started(pub, lease); ok || e != nil {
		t.Fatal("empty directory started")
	}
	now := time.Now().Unix()
	st := obs.Start{Stage: "staging", Certificate: bind, Pool: "build", Runtime: "python-v1", Binding: bind, Deployment: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), JobID: uuid.New(), LeaseID: lease, Generation: 1, Issued: now, Deadline: now + 120}
	if obs.PublishStart(root, key, st) != nil || obs.PublishStart(root, key, st) == nil {
		t.Fatal("marker must be exclusive")
	}
	if got, ok, e := d.Started(pub, lease); !ok || e != nil || got != st {
		t.Fatal("marker read back", e)
	}
	other, _, _ := ed25519.GenerateKey(nil)
	if _, _, e := d.Started(other, lease); e == nil {
		t.Fatal("marker under an unpinned key accepted")
	}
	stop := obs.Stop{NotStarted: true, ImageSHA256: bind, SourceID: uuid.New(), Stage: "staging", Pool: "build", Runtime: "python-v1", Certificate: bind, Binding: strings.Repeat("f", 64), Deployment: st.Deployment, ProjectID: st.ProjectID, FunctionID: st.FunctionID, JobID: st.JobID, LeaseID: lease, BuildID: uuid.New(), Generation: 1, Issued: now, Expires: now + 300, Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 1, CPUMillis: 1, MaxDurationMS: 1}}}
	if obs.Publish(root, key, stop) != nil {
		t.Fatal("publish stop")
	}
	// Found by lease ID even when the presented binding differs.
	if !d.Recorded(lease, bind) || d.Recorded(uuid.New(), bind) {
		t.Fatal("lease-indexed stop lookup")
	}
}
