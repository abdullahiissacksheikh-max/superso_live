package workerengine

import (
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
)

func copyUUID(v *uuid.UUID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := *v
	return &x
}

// External qualification/custody/telemetry hooks receive detached snapshots.
// Their Go arguments never alias authority used for fencing or post-validation.
func cloneJob(j Job) Job {
	if j.BuildProfile != nil {
		v := buildplane.CloneRecordedBuildProfile(*j.BuildProfile)
		j.BuildProfile = &v
	}
	j.ActorKeyID = copyUUID(j.ActorKeyID)
	j.SourceObjectID = copyUUID(j.SourceObjectID)
	j.VersionID = copyUUID(j.VersionID)
	j.ExecutionID = copyUUID(j.ExecutionID)
	j.DeploymentID = copyUUID(j.DeploymentID)
	j.BuildID = copyUUID(j.BuildID)
	j.SourceID = copyUUID(j.SourceID)
	j.ArtifactID = copyUUID(j.ArtifactID)
	j.ConfigurationID = copyUUID(j.ConfigurationID)
	if j.SubjectID != nil {
		v := *j.SubjectID
		j.SubjectID = &v
	}
	j.Runtime.Capabilities = append([]byte(nil), j.Runtime.Capabilities...)
	j.WorkerCapabilities = append([]byte(nil), j.WorkerCapabilities...)
	// Profile/Candidate/Resources contain only value fields, UUID arrays and immutable strings/times.
	if j.ReadinessProfile != nil {
		v := *j.ReadinessProfile
		j.ReadinessProfile = &v
	}
	return j
}
func cloneLease(l Lease) Lease {
	l.ArtifactID = copyUUID(l.ArtifactID)
	l.SourceID = copyUUID(l.SourceID)
	l.ExecutionAttemptID = copyUUID(l.ExecutionAttemptID)
	return l
}

func cloneFinish(f Finish) Finish {
	f.ArtifactID = copyUUID(f.ArtifactID)
	if f.ProtocolValid != nil {
		v := *f.ProtocolValid
		f.ProtocolValid = &v
	}
	f.Output = append([]byte(nil), f.Output...)
	return f
}
