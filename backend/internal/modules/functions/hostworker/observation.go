package hostworker

import (
	"crypto/ed25519"
	"os"
	"time"

	g "superso.io/core/internal/modules/functions/guestbridge"
	obs "superso.io/core/internal/modules/functions/hostobservation"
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
