package main

import (
	"encoding/json"
	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// DrainInput carries digests from an independent observer, never stream data.
// The external signer must select its own trusted deployment and launcher pin,
// and compare the exact ordered summary with its own completed capture.
type DrainInput struct {
	Stage      string
	Deployment uuid.UUID
	Pin        obs.Pin
	Physical   w.Physical
	Evidence   obs.Envelope
	Chunks     []workerlogs.FlushChunk
}

func validDrainResult(raw []byte) bool {
	var chunks []workerlogs.FlushChunk
	return len(raw) <= 23<<10 && exact(raw, &chunks) && len(chunks) <= 256 && workerlogs.ValidDrainSummary(chunks)
}

func prepareDrain(raw []byte) ([]byte, error) {
	var in DrainInput
	if !exact(raw, &in) || (in.Stage != "development" && in.Stage != "staging" && in.Stage != "production") || in.Deployment == uuid.Nil {
		return nil, denied
	}
	s := in.Evidence.Stop
	p, j, l := in.Physical.Peer, in.Physical.Job, in.Physical.Lease
	digest, e := w.PhysicalDigest(p, j, l)
	if e != nil || l.LeaseToken != "" || !obs.VerifyEnvelope(in.Evidence, in.Pin.Key, digest) ||
		!matchesStop(s, in.Physical, in.Pin, in.Stage, in.Deployment) || s.Pool != "execution" || !s.NeedsRedaction || s.Drain != nil ||
		(j.Environment != "development" && j.Environment != "production") || j.PolicyEpoch < 0 {
		return nil, denied
	}
	b := workerlogs.FlushBinding{JobID: j.ID, LeaseID: l.LeaseID, WorkerID: p.ID, ProjectID: j.ProjectID, Environment: j.Environment, Kind: j.Kind, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch}
	scope, e := scopeHash(b)
	if e != nil {
		return nil, denied
	}
	result, e := json.Marshal(in.Chunks)
	if e != nil || !validDrainResult(result) {
		return nil, denied
	}
	body, e := json.Marshal(sp.Statement{Deployment: in.Deployment.String(), Purpose: "drained-eof", Binding: scope, Issued: s.Issued, Expires: s.Expires, Result: result})
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), body...), nil
}
