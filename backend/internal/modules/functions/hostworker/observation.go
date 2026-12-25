package hostworker

import (
	"crypto/ed25519"
	"os"
	"time"

	g "superso.io/core/internal/modules/functions/guestbridge"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	"superso.io/core/internal/modules/functions/launch"
	s "superso.io/core/internal/modules/functions/supervisor"
	"superso.io/core/internal/modules/functions/workerconfig"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type measurements struct{ DurationMS, ColdStartMS, CPUMS, PeakMemoryBytes int64 }
type observer struct {
	root *os.Root
	key  ed25519.PrivateKey
}

// Only the trusted launcher calls record, after measured teardown and
// assigned application removal. Never accept measurements from a socket.
func (o *observer) record(a workerconfig.PoolApproval, b g.Binding, r s.Request, vmID string, v measurements, drain *[]workerlogs.FlushChunk, needsRedaction, ready bool) error {
	if a.Observation == nil {
		return nil
	}
	if o == nil {
		return denied
	}
	now := time.Now().Unix()
	m := w.Measurements{
		Allocation: w.Allocation{MemoryMiB: int64(r.Limits.MemoryMiB), CPUMillis: int64(r.Limits.CPUMillis), MaxDurationMS: r.MaxDurationMS},
		DurationMS: v.DurationMS, ColdStartMS: v.ColdStartMS, CPUMS: v.CPUMS, PeakMemoryBytes: v.PeakMemoryBytes,
	}
	return obs.Publish(o.root, o.key, obs.Stop{
		Ready: ready, NeedsRedaction: needsRedaction, Drain: drain, VMID: vmID, SourceID: b.SourceID, ImageSHA256: b.ImageSHA256, ApplicationSHA256: b.ApplicationSHA256, Stage: a.Stage, Certificate: a.CertificateSHA256, Pool: a.Pool, Runtime: a.Runtime, Binding: r.PhysicalSHA256,
		Deployment: a.Observation.Deployment, ProjectID: b.ProjectID, FunctionID: b.FunctionID, JobID: b.JobID, LeaseID: b.LeaseID, BuildID: b.BuildID,
		ApplicationDeployment: b.DeploymentID, ExecutionID: b.ExecutionID, AttemptID: b.ExecutionAttemptID, Generation: b.Generation,
		Issued: now, Expires: min(now+300, a.ExpiresAt.Unix()), Measurements: m,
	})
}

// recorded: a stop record already exists for this assignment (any doubt: yes).
// Without an enrolled observer there is nothing to protect.
func (o *observer) recorded(a workerconfig.PoolApproval, b g.Binding, r s.Request) bool {
	if a.Observation == nil {
		return false
	}
	if o == nil || obs.StopRecorded(o.root, b.LeaseID, r.PhysicalSHA256) {
		return true
	}
	_, started, e := obs.ReadStart(o.root, o.key.Public().(ed25519.PublicKey), b.LeaseID)
	return started || e != nil
}

// started publishes the signed launch marker for this lease BEFORE any guest
// process can exist (P6). It is exclusive per lease, so a lease launches at
// most once, and it carries the later of the signed assignment deadline and
// the supervisor run deadline, which together bound every guest of the lease.
func (o *observer) started(a workerconfig.PoolApproval, b g.Binding, r s.Request) error {
	if a.Observation == nil {
		return nil
	}
	if o == nil {
		return denied
	}
	return obs.PublishStart(o.root, o.key, obs.Start{Stage: a.Stage, Certificate: a.CertificateSHA256, Pool: a.Pool, Runtime: a.Runtime, Binding: r.PhysicalSHA256,
		Deployment: a.Observation.Deployment, ProjectID: b.ProjectID, FunctionID: b.FunctionID, JobID: b.JobID, LeaseID: b.LeaseID, Generation: b.Generation,
		Issued: time.Now().Unix(), Deadline: max(throughSecond(b.Deadline), throughSecond(r.Limits.Deadline))})
}

// begin is the launcher's last gate before any step that can create a guest:
// no stop or launch marker may exist for the lease, the packet's SEALED lease
// expiry (N1, covered by the launch seal, not read from the database) must
// still be ahead, and only then is the exclusive launch marker written.
// A packet can therefore never start a guest after the lease it was issued
// under expired, even if recover-unmetered has since settled that lease.
//
// N1-a: when the sealed lease expiry has passed (and nothing is recorded yet),
// the launcher writes a signed NotStarted stop for the lease before refusing:
// no guest exists, and with that lease-keyed stop the lease can never launch
// afterwards, so recovery (recover + NotStarted meter, or execution-recover)
// settles it as WORKER_LOST with zero usage. It never writes launcher-start.
func (o *observer) begin(a workerconfig.PoolApproval, b g.Binding, p launch.Packet, now time.Time) error {
	if o.recorded(a, b, p.Request) {
		return denied
	}
	if !p.LeaseLive(now) {
		_ = o.notStarted(a, b, p.Request)
		return denied
	}
	return o.started(a, b, p.Request)
}

// throughSecond rounds a deadline up to the next whole second.
func throughSecond(t time.Time) int64 {
	end := t.Unix()
	if t.Nanosecond() != 0 {
		end++
	}
	return end
}

// notStarted publishes the P6 NotStarted stop for a verified assignment whose
// guest process was never created, so recovery can settle the lease as
// WORKER_LOST instead of leaving it leased. Call it only before Start, or
// after Start returned supervisor.ErrNotStarted.
func (o *observer) notStarted(a workerconfig.PoolApproval, b g.Binding, r s.Request) error {
	if a.Observation == nil {
		return nil
	}
	if o == nil {
		return denied
	}
	now := time.Now().Unix()
	m := w.Measurements{Allocation: w.Allocation{MemoryMiB: int64(r.Limits.MemoryMiB), CPUMillis: int64(r.Limits.CPUMillis), MaxDurationMS: r.MaxDurationMS}}
	return obs.Publish(o.root, o.key, obs.Stop{
		NotStarted: true, SourceID: b.SourceID, ImageSHA256: b.ImageSHA256, ApplicationSHA256: b.ApplicationSHA256, Stage: a.Stage, Certificate: a.CertificateSHA256, Pool: a.Pool, Runtime: a.Runtime, Binding: r.PhysicalSHA256,
		Deployment: a.Observation.Deployment, ProjectID: b.ProjectID, FunctionID: b.FunctionID, JobID: b.JobID, LeaseID: b.LeaseID, BuildID: b.BuildID,
		ApplicationDeployment: b.DeploymentID, ExecutionID: b.ExecutionID, AttemptID: b.ExecutionAttemptID, Generation: b.Generation,
		Issued: now, Expires: min(now+300, a.ExpiresAt.Unix()), Measurements: m,
	})
}
