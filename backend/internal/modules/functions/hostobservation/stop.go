// Package hostobservation transports independent launcher evidence to the
// physical authority. A measured stop alone proves neither guest success nor log EOF.
package hostobservation

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

var denied = errors.New("launcher observation unavailable")

const maxObservationBytes = 32 << 10
const Domain = "superso.functions.launcher-stop/1\x00"

type Pin struct {
	Pool, Runtime string
	Key           ed25519.PublicKey
}

type Stop struct {
	Ready          bool `json:",omitempty"`
	NeedsRedaction bool `json:",omitempty"`
	// NotStarted (P6): the launcher verified this exact assignment but no guest
	// process was ever created (the failure preceded the jailer/VM exec). It
	// carries no VM, zero usage and the requested allocation, proves teardown
	// for recovery only, and can never meter a normal completion (DurationMS 0).
	NotStarted                                                 bool                     `json:",omitempty"`
	Drain                                                      *[]workerlogs.FlushChunk `json:",omitempty"`
	VMID, ImageSHA256, ApplicationSHA256                       string
	SourceID                                                   uuid.UUID
	Stage, Certificate, Pool, Runtime, Binding                 string
	Deployment, ProjectID, FunctionID, JobID, LeaseID, BuildID uuid.UUID
	ApplicationDeployment, ExecutionID, AttemptID              *uuid.UUID
	Generation, Issued, Expires                                int64
	Measurements                                               w.Measurements
}

type Envelope struct {
	Stop      Stop
	Signature []byte
}

func digest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}

func (s Stop) valid(now int64) bool {
	m := s.Measurements
	if s.NotStarted {
		if s.VMID != "" || s.Ready || s.NeedsRedaction || s.Drain != nil || m.DurationMS != 0 || m.ColdStartMS != 0 || m.CPUMS != 0 || m.PeakMemoryBytes != 0 {
			return false
		}
	} else {
		vm, e := uuid.Parse(s.VMID)
		if e != nil || vm == uuid.Nil || vm.String() != s.VMID || m.DurationMS < 1 || m.PeakMemoryBytes < 1 {
			return false
		}
	}
	if s.SourceID == uuid.Nil || !digest(s.ImageSHA256) || s.Pool == "build" && s.ApplicationSHA256 != "" || s.Pool != "build" && !digest(s.ApplicationSHA256) {
		return false
	}
	if s.Ready && s.Pool != "readiness" {
		return false
	}
	if s.NeedsRedaction && (s.Pool != "execution" || s.Drain != nil) {
		return false
	}
	if s.Drain != nil {
		if s.Pool == "readiness" || *s.Drain == nil || len(*s.Drain) > 256 {
			return false
		}
		var total int64
		for _, chunk := range *s.Drain {
			if !digest(chunk.SHA256) || chunk.Bytes <= 0 || chunk.Bytes > 64<<10 {
				return false
			}
			total += chunk.Bytes
		}
		if total > 1<<20 {
			return false
		}
	}
	if s.Stage != "development" && s.Stage != "staging" && s.Stage != "production" || !digest(s.Certificate) || !digest(s.Binding) || s.Runtime == "" || s.Deployment == uuid.Nil || s.ProjectID == uuid.Nil || s.FunctionID == uuid.Nil || s.JobID == uuid.Nil || s.LeaseID == uuid.Nil || s.BuildID == uuid.Nil || s.Generation < 1 ||
		s.Issued > now || s.Issued < now-300 || s.Expires <= now || s.Expires > s.Issued+300 ||
		m.ColdStartMS < 0 || m.ColdStartMS > m.DurationMS || m.CPUMS < 0 || m.Allocation.MemoryMiB < 1 || m.Allocation.CPUMillis < 1 || m.Allocation.MaxDurationMS < 1 || m.Allocation.MaxDurationMS > 300000 {
		return false
	}
	id := func(v *uuid.UUID) bool { return v != nil && *v != uuid.Nil }
	switch s.Pool {
	case "build":
		return s.ApplicationDeployment == nil && s.ExecutionID == nil && s.AttemptID == nil
	case "readiness":
		return id(s.ApplicationDeployment) && s.ExecutionID == nil && s.AttemptID == nil
	case "execution":
		return id(s.ApplicationDeployment) && id(s.ExecutionID) && id(s.AttemptID)
	}
	return false
}

func name(binding string) string { return "launcher-stop-" + binding + ".json" }

func stopLeaseName(lease uuid.UUID) string { return "launcher-stop-lease-" + lease.String() + ".json" }

// StopRecorded reports whether any stop record exists for the lease (by its
// DB-anchored ID) or for the binding, fresh or stale. Any doubt: recorded.
func StopRecorded(root *os.Root, lease uuid.UUID, binding string) bool {
	if root == nil || lease == uuid.Nil {
		return true
	}
	_, e := root.Lstat(stopLeaseName(lease))
	return !errors.Is(e, os.ErrNotExist) || Recorded(root, binding)
}

// Recorded reports whether any stop record (or something in its place) exists
// for binding. The launcher refuses to start an assignment that already has
// one, so a NotStarted record can never stand for a guest that ran later.
// Any doubt counts as recorded.
func Recorded(root *os.Root, binding string) bool {
	if root == nil || !digest(binding) {
		return true
	}
	_, e := root.Lstat(name(binding))
	return !errors.Is(e, os.ErrNotExist)
}

func sameID(a, b *uuid.UUID) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// Matches binds a verified stop to the exact physical subject (sealed claim
// without bearer material) and the independently pinned launcher. Shared by
// the physical authority and the physical observer's recover verifier.
func (s Stop) Matches(b w.Physical, pin Pin, stage string, deployment uuid.UUID) bool {
	p := b.Peer
	return b.Job.BuildID != nil && b.Job.SourceID != nil && pin.Pool == p.Pool && pin.Runtime == b.Job.RuntimeKey && s.Stage == stage && s.Deployment == deployment && s.Certificate == p.CertificateFingerprint &&
		s.Pool == p.Pool && s.Runtime == pin.Runtime && s.ProjectID == b.Job.ProjectID && s.FunctionID == b.Job.FunctionID &&
		s.JobID == b.Job.ID && s.LeaseID == b.Lease.LeaseID && s.Generation == b.Lease.Generation && s.BuildID == *b.Job.BuildID && s.SourceID == *b.Job.SourceID &&
		sameID(s.ExecutionID, b.Job.ExecutionID) && sameID(s.ApplicationDeployment, b.Job.DeploymentID) && sameID(s.AttemptID, b.Lease.ExecutionAttemptID)
}

// Publish makes the fully synced evidence visible once. No attempt can
// replace or refresh an existing observation. The root must be private and
// provisioned setgid to the authority reader group.
func Publish(root *os.Root, key ed25519.PrivateKey, s Stop) error {
	if root == nil || len(key) != 64 || !s.valid(time.Now().Unix()) {
		return denied
	}
	msg, e := json.Marshal(s)
	if e != nil {
		return denied
	}
	data, e := json.Marshal(Envelope{s, ed25519.Sign(key, append([]byte(Domain), msg...))})
	if e != nil {
		return denied
	}
	tmp := ".observing-" + uuid.NewString()
	f, e := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return denied
	}
	defer root.Remove(tmp)
	n, e := f.Write(data)
	if e != nil || n != len(data) || f.Chmod(0640) != nil || f.Sync() != nil {
		f.Close()
		return denied
	}
	// The lease-indexed link is created first and exclusively: one stop per
	// lease, findable by the DB-anchored lease ID whatever subject the API
	// later presents (P6).
	if f.Close() != nil || root.Link(tmp, stopLeaseName(s.LeaseID)) != nil || root.Link(tmp, name(s.Binding)) != nil {
		return denied
	}
	dir, e := root.Open(".")
	if e != nil {
		return denied
	}
	defer dir.Close()
	return dir.Sync()
}

// Read verifies the independent pin, scope and freshness on each challenge.
// No fallback to a worker-supplied measurement or a different signer.
func Read(root *os.Root, key ed25519.PublicKey, binding string) (Stop, error) {
	var zero Stop
	if root == nil || len(key) != 32 || !digest(binding) {
		return zero, denied
	}
	path := name(binding)
	st, e := root.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0027 != 0 || st.Size() > maxObservationBytes {
		return zero, denied
	}
	f, e := root.Open(path)
	if e != nil {
		return zero, denied
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, maxObservationBytes+1))
	var env Envelope
	if e != nil || len(data) > maxObservationBytes || json.Unmarshal(data, &env) != nil {
		return zero, denied
	}
	raw, e := json.Marshal(env)
	if e != nil || !bytes.Equal(data, raw) || !VerifyEnvelope(env, key, binding) {
		return zero, denied
	}
	current, e := root.Lstat(path)
	if e != nil || !os.SameFile(st, current) || current.Mode() != st.Mode() {
		return zero, denied
	}
	return env.Stop, nil
}

// VerifyEnvelope checks detached evidence against an independently selected pin.
// Online consumers must also check publication state via Read for revocation.
func VerifyEnvelope(env Envelope, key ed25519.PublicKey, binding string) bool {
	if len(key) != ed25519.PublicKeySize || !digest(binding) || env.Stop.Binding != binding || !env.Stop.valid(time.Now().Unix()) {
		return false
	}
	msg, e := json.Marshal(env.Stop)
	return e == nil && ed25519.Verify(key, append([]byte(Domain), msg...), env.Signature)
}
