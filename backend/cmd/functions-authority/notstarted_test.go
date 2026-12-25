package main

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// N1-a / P6: the physical authority answers "stopped" and a zero "meter" from
// a launcher NotStarted stop (what the launcher writes for an expired sealed
// lease), and never a log-EOF proof for it.
func TestMeasuredNotStartedStop(t *testing.T) {
	cert := strings.Repeat("c", 64)
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	_, issuer, _ := ed25519.GenerateKey(nil)
	lpub, lkey, _ := ed25519.GenerateKey(nil)
	for _, pool := range []string{"execution", "build"} {
		cfg := config{Stage: "staging", Deployment: uuid.New(), Role: "physical", Seed: issuer.Seed(), Launchers: map[string]obs.Pin{cert: {Pool: pool, Runtime: "node-v1", Key: lpub}}}
		build, source := uuid.New(), uuid.New()
		job := w.Job{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), Kind: pool, RuntimeKey: "node-v1", BuildID: &build, SourceID: &source, ResourceID: build}
		lease := w.Lease{JobID: job.ID, LeaseID: uuid.New(), Kind: pool, ProjectID: job.ProjectID, Environment: "development", FunctionID: job.FunctionID, ResourceID: build, Generation: 1}
		stop := obs.Stop{NotStarted: true, SourceID: source, ImageSHA256: cert, Stage: "staging", Certificate: cert, Pool: pool, Runtime: "node-v1", Deployment: cfg.Deployment, ProjectID: job.ProjectID, FunctionID: job.FunctionID, JobID: job.ID, LeaseID: lease.LeaseID, BuildID: build, Generation: 1,
			Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}}}
		if pool == "execution" {
			dep, ex, at := uuid.New(), uuid.New(), uuid.New()
			job.DeploymentID, job.ExecutionID, lease.ExecutionAttemptID = &dep, &ex, &at
			job.ResourceID, lease.ResourceID = ex, ex
			stop.ApplicationSHA256 = cert
			stop.ApplicationDeployment, stop.ExecutionID, stop.AttemptID = &dep, &ex, &at
		}
		subject, e := w.PhysicalScope(w.Peer{ID: uuid.New(), Pool: pool, CertificateFingerprint: cert}, job, lease)
		if e != nil {
			t.Fatal(e)
		}
		raw, _ := json.Marshal(subject)
		binding := hashBytes(raw)
		now := time.Now().Unix()
		stop.Binding, stop.Issued, stop.Expires = binding, now, now+300
		if obs.Publish(root, lkey, stop) != nil {
			t.Fatal(pool, "publish")
		}
		ask := func(purpose string) ([]byte, error) {
			return cfg.measured(root, sp.Request{Deployment: cfg.Deployment.String(), Purpose: purpose, Challenge: uuid.NewString(), Binding: binding, Subject: raw})
		}
		if _, e := ask("stopped"); e != nil {
			t.Fatal(pool, "stopped refused", e)
		}
		out, e := ask("meter")
		var env sp.Envelope
		var m w.Measurements
		if e != nil || json.Unmarshal(out, &env) != nil || json.Unmarshal(env.Statement.Result, &m) != nil || m.DurationMS != 0 || m.CPUMS != 0 || m.PeakMemoryBytes != 0 || m.Allocation.MemoryMiB != 256 {
			t.Fatal(pool, "zero meter", e)
		}
		if _, e := ask("launcher-eof"); e == nil {
			t.Fatal(pool, "log EOF proof from a NotStarted stop")
		}
	}
}
