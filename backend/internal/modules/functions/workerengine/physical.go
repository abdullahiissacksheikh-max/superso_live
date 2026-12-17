package workerengine

import (
	"encoding/json"
	"github.com/google/uuid"
)

// Physical is bound to the authenticated sealed claim, excluding bearer material.
type Physical struct {
	Peer  Peer
	Job   Job
	Lease Lease
}
type Measurements struct {
	Allocation                                      Allocation
	DurationMS, CPUMS, PeakMemoryBytes, ColdStartMS int64
}

func PhysicalScope(p Peer, j Job, l Lease) (Physical, error) {
	if p.ID == uuid.Nil || j.ID == uuid.Nil || j.ProjectID == uuid.Nil || l.LeaseID == uuid.Nil ||
		l.Generation < 1 || p.Pool != j.Kind || j.ID != l.JobID || j.ProjectID != l.ProjectID || j.Kind != l.Kind ||
		j.FunctionID != l.FunctionID || j.ResourceID != l.ResourceID || j.Environment != l.Environment {
		return Physical{}, ErrUnavailable
	}
	l.LeaseToken = ""
	return Physical{p, j, l}, nil
}

// PhysicalDigest is sealed by the launch issuer and checked against the
// exact physical authority subject at terminal settlement and recovery.
func PhysicalDigest(p Peer, j Job, l Lease) (string, error) {
	b, err := PhysicalScope(p, j, l)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return "", ErrUnavailable
	}
	return digest(raw), nil
}
