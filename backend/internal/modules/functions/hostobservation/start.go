package hostobservation

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
)

// StartDomain separates launch markers from stop records.
const StartDomain = "superso.functions.launcher-start/1\x00"

// MaxLaunchSeconds bounds Deadline-Issued in a launch marker. The supervisor
// refuses any request whose deadline is more than 5 minutes after launch
// (build; 60 s for the other pools), and the marker is written immediately
// before the launch. The marker carries whole seconds: Issued is the launch
// time rounded down and Deadline the deadline rounded up, so a deadline exactly
// at the 300 s budget can measure at most 301. valid allows that one second of rounding
// (the supervisor still enforces the exact bound at full precision).
const MaxLaunchSeconds = 300

// Start is the launcher's signed launch marker, written exclusively per lease
// BEFORE any guest process can be created. Deadline is the signed assignment
// deadline that bounds every guest of this lease (supervisor run deadline).
// Its absence, once the lease has expired, proves no launch ever began; its
// presence bounds when a launched guest must be gone.
type Start struct {
	Stage, Certificate, Pool, Runtime, Binding string
	Deployment, ProjectID, FunctionID, JobID   uuid.UUID
	LeaseID                                    uuid.UUID
	Generation, Issued, Deadline               int64
}
type StartEnvelope struct {
	Start     Start
	Signature []byte
}

func (s Start) valid() bool {
	return (s.Stage == "development" || s.Stage == "staging" || s.Stage == "production") && digest(s.Certificate) && digest(s.Binding) &&
		(s.Pool == "build" || s.Pool == "readiness" || s.Pool == "execution") && s.Runtime != "" && s.Deployment != uuid.Nil && s.ProjectID != uuid.Nil &&
		s.FunctionID != uuid.Nil && s.JobID != uuid.Nil && s.LeaseID != uuid.Nil && s.Generation >= 1 && s.Issued > 0 && s.Deadline > s.Issued && s.Deadline-s.Issued <= MaxLaunchSeconds+1
}

func startName(lease uuid.UUID) string { return "launcher-start-" + lease.String() + ".json" }

// PublishStart writes the marker once per lease (exclusive link); a second
// launch of the same lease is refused.
func PublishStart(root *os.Root, key ed25519.PrivateKey, s Start) error {
	if root == nil || len(key) != 64 || !s.valid() || s.Issued > time.Now().Unix()+1 {
		return denied
	}
	msg, e := json.Marshal(s)
	if e != nil {
		return denied
	}
	data, e := json.Marshal(StartEnvelope{s, ed25519.Sign(key, append([]byte(StartDomain), msg...))})
	if e != nil {
		return denied
	}
	tmp := ".starting-" + uuid.NewString()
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
	if f.Close() != nil || root.Link(tmp, startName(s.LeaseID)) != nil {
		return denied
	}
	dir, e := root.Open(".")
	if e != nil {
		return denied
	}
	defer dir.Close()
	return dir.Sync()
}

// ReadStart returns (marker, true) for a valid marker signed by key for lease,
// (zero, false, nil) when none exists, and an error on any doubt (alias,
// tamper, wrong signer, wrong lease, bad mode). No freshness window: the
// marker is historical evidence.
func ReadStart(root *os.Root, key ed25519.PublicKey, lease uuid.UUID) (Start, bool, error) {
	var zero Start
	if root == nil || len(key) != ed25519.PublicKeySize || lease == uuid.Nil {
		return zero, false, denied
	}
	path := startName(lease)
	st, e := root.Lstat(path)
	if errors.Is(e, os.ErrNotExist) {
		return zero, false, nil
	}
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0027 != 0 || st.Size() > maxObservationBytes {
		return zero, false, denied
	}
	f, e := root.Open(path)
	if e != nil {
		return zero, false, denied
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, maxObservationBytes+1))
	var env StartEnvelope
	if e != nil || len(data) > maxObservationBytes || json.Unmarshal(data, &env) != nil {
		return zero, false, denied
	}
	raw, e := json.Marshal(env)
	msg, me := json.Marshal(env.Start)
	if e != nil || me != nil || !bytes.Equal(data, raw) || !env.Start.valid() || env.Start.LeaseID != lease ||
		!ed25519.Verify(key, append([]byte(StartDomain), msg...), env.Signature) {
		return zero, false, denied
	}
	cur, e := root.Lstat(path)
	if e != nil || !os.SameFile(st, cur) || cur.Mode() != st.Mode() {
		return zero, false, denied
	}
	return env.Start, true, nil
}
