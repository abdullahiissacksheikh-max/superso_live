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
	Ready                                                      bool                     `json:",omitempty"`
	NeedsRedaction                                             bool                     `json:",omitempty"`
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
	vm, e := uuid.Parse(s.VMID)
	if e != nil || vm == uuid.Nil || vm.String() != s.VMID || s.SourceID == uuid.Nil || !digest(s.ImageSHA256) || s.Pool == "build" && s.ApplicationSHA256 != "" || s.Pool != "build" && !digest(s.ApplicationSHA256) {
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
	m := s.Measurements
	if s.Stage != "development" && s.Stage != "staging" && s.Stage != "production" || !digest(s.Certificate) || !digest(s.Binding) || s.Runtime == "" || s.Deployment == uuid.Nil || s.ProjectID == uuid.Nil || s.FunctionID == uuid.Nil || s.JobID == uuid.Nil || s.LeaseID == uuid.Nil || s.BuildID == uuid.Nil || s.Generation < 1 ||
		s.Issued > now || s.Issued < now-300 || s.Expires <= now || s.Expires > s.Issued+300 ||
		m.DurationMS < 1 || m.ColdStartMS < 0 || m.ColdStartMS > m.DurationMS || m.CPUMS < 0 || m.PeakMemoryBytes < 1 || m.Allocation.MemoryMiB < 1 || m.Allocation.CPUMillis < 1 || m.Allocation.MaxDurationMS < 1 || m.Allocation.MaxDurationMS > 300000 {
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
	if f.Close() != nil || root.Link(tmp, name(s.Binding)) != nil {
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
