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
	stop obs.Stop
	err  error
	key  ed25519.PublicKey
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
	rf := &recoveryFacts{facts: fx.f, lease: RecoveryLease{JobID: job.ID, WorkerID: fx.worker.ID, ProjectID: project, FunctionID: function, Environment: "development", Kind: kind, LeaseState: "running", JobState: "running", Generation: 2, Current: true, Expired: true, PastDeadline: true}}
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

// P6 (staging readiness d2dec3ae): the worker died after claim, before any
// launcher saw the assignment, so no stop record exists. recover-unmetered
// settles it only after the job deadline plus grace, and never while a fresh
// matching stop exists (that lease must be recovered with its meter).
func TestRecoverUnmeteredWithoutStopRecord(t *testing.T) {
	for _, kind := range []string{"readiness", "build"} {
		unmetered := func(fx *recoverFixture) Offer {
			o := fx.offer(fx.subject)
			o.Purpose = "recover-unmetered"
			return o
		}
		fx := newRecoverFixture(t, kind)
		fx.stops.err = errors.New("no record")
		if _, e := fx.o.Decide(context.Background(), fx.offer(fx.subject)); e == nil {
			t.Fatal(kind, "recover signed without a stop")
		}
		record, e := fx.o.Decide(context.Background(), unmetered(fx))
		if e != nil {
			t.Fatal(kind, "unmetered refused:", e)
		}
		if st := verify(t, fx.pub, record); st.Purpose != "recover-unmetered" || string(st.Result) != "true" {
			t.Fatal("statement", st)
		}
		fx.o.Stops = nil // no observation directory configured: still DB-gated
		if _, e := fx.o.Decide(context.Background(), unmetered(fx)); e != nil {
			t.Fatal(kind, "unmetered refused without stop reader:", e)
		}
		for name, mutate := range map[string]func(fx *recoverFixture){
			"before deadline grace": func(fx *recoverFixture) { fx.rf.lease.PastDeadline = false },
			"lease not expired":     func(fx *recoverFixture) { fx.rf.lease.Expired = false },
			"lease superseded":      func(fx *recoverFixture) { fx.rf.lease.Current = false },
			"lease settled":         func(fx *recoverFixture) { fx.rf.lease.LeaseState = "failed" },
			"fresh stop exists":     func(fx *recoverFixture) { fx.stops.err = nil },
			"unpinned launcher":     func(fx *recoverFixture) { fx.o.Manifest.Launchers = nil },
			"project not owned":     func(fx *recoverFixture) { fx.f.owner = uuid.New() },
			"purpose unlisted":      func(fx *recoverFixture) { fx.o.Manifest.Purposes = []string{"recover"} },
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
