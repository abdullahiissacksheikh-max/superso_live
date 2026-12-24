// Package supervisorproof consumes independent supervisor attestations.
// It has no signing path, approval fallback, or worker-facing endpoint.
package supervisorproof

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type Authority struct {
	root   *os.Root
	socket string
	domain string
	key    ed25519.PublicKey
}

var (
	_ w.Teardown                  = (*Authority)(nil)
	_ w.Metering                  = (*Authority)(nil)
	_ w.RecoveryAuthority         = (*Authority)(nil)
	_ w.UnmeteredRecovery         = (*Authority)(nil)
	_ w.Qualifications            = (*Authority)(nil)
	_ execution.RecoveryAuthority = (*Authority)(nil)
	_ workerlogs.FlushReceipts    = (*Authority)(nil)
)

// Open requires an independently pinned per-stage key and deployment UUID.
// Mount the issuer's directory read-only to the API, inaccessible to workers.
func Open(path string, deployment uuid.UUID, key ed25519.PublicKey) (*Authority, error) {
	if !filepath.IsAbs(path) || deployment == uuid.Nil || len(key) != ed25519.PublicKeySize || bytes.Equal(key, make([]byte, ed25519.PublicKeySize)) {
		return nil, w.ErrUnavailable
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, w.ErrUnavailable
	}
	return &Authority{root: root, domain: deployment.String(), key: bytes.Clone(key)}, nil
}

// Connect replaces file polling with a bounded local issuer request. The
// socket receives no lease tokens, private keys, guest inputs or log bodies.
func Connect(path, socket string, deployment uuid.UUID, key ed25519.PublicKey) (*Authority, error) {
	if !filepath.IsAbs(socket) {
		return nil, w.ErrUnavailable
	}
	info, err := os.Lstat(socket)
	if err != nil || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm()&0007 != 0 {
		return nil, w.ErrUnavailable
	}
	a, err := Open(path, deployment, key)
	if err != nil {
		return nil, err
	}
	a.socket = socket
	return a, nil
}

type Request struct {
	Deployment, Purpose, Binding, Challenge string
	Subject                                 json.RawMessage
}

// ProjectsSubject is the shared wire contract. Only explicit, non-secret
// projections go to the issuer. Other subjects must remain digest-only.
func ProjectsSubject(purpose string) bool {
	switch purpose {
	case "reviewed-scan", "reviewed-seal", "gateway", "physical-reserved", "physical-published", "physical-aborted", "gateway-key", "readiness-profile", "assignment", "stopped", "meter", "launcher-eof", "recover", "recover-unmetered", "readiness-complete", "launcher-readiness", "readiness-release", "drained-eof", "peer", "job", "input-mac", "capability-key", "wrapping", "control", "build", "expire-queued",
		// capture/secrets: workerlogs.Scope with LeaseToken blanked; audited 24 Dec:
		// IDs, digests, signed public policy, actor IDs, no token/key/secret value.
		"capture", "secrets":
		return true
	}
	return false
}

func (a *Authority) exchange(ctx context.Context, purpose, binding, challenge string, subject any) ([]byte, error) {
	req := Request{Challenge: challenge, Deployment: a.domain, Purpose: purpose, Binding: binding}
	if ProjectsSubject(purpose) {
		raw, e := json.Marshal(subject)
		if e != nil || len(raw) > 256<<10 {
			return nil, w.ErrUnavailable
		}
		req.Subject = raw
	}
	bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	c, e := (&net.Dialer{}).DialContext(bounded, "unix", a.socket)
	if e != nil {
		return nil, w.ErrUnavailable
	}
	defer c.Close()
	interrupt := context.AfterFunc(bounded, func() { c.Close() })
	defer interrupt()
	deadline, _ := bounded.Deadline()
	if c.SetDeadline(deadline) != nil || json.NewEncoder(c).Encode(req) != nil {
		return nil, w.ErrUnavailable
	}
	raw, e := io.ReadAll(io.LimitReader(c, (2<<20)+1))
	if e != nil || len(raw) > 2<<20 || bounded.Err() != nil {
		return nil, w.ErrUnavailable
	}
	return raw, nil
}

func (a *Authority) Close() error { return a.root.Close() }

type Statement struct {
	Deployment, Purpose, Binding, Challenge string
	Issued, Expires                         int64
	Result                                  json.RawMessage
}
type Envelope struct {
	Statement Statement
	Signature []byte
}

const Domain = "superso-physical-v1\n"

func digest(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", w.ErrUnavailable
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
func (a *Authority) read(ctx context.Context, purpose string, subject, out any) error {
	if a == nil || a.root == nil || ctx == nil || ctx.Err() != nil {
		return w.ErrUnavailable
	}
	binding, err := digest(subject)
	if err != nil {
		return err
	}
	var b []byte
	var challenge string
	if a.socket != "" {
		challenge = uuid.NewString()
		b, err = a.exchange(ctx, purpose, binding, challenge, subject)
		if err != nil {
			return err
		}
	} else {
		name := purpose + "-" + binding + ".json"
		info, err := a.root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			return os.ErrNotExist
		}
		if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
			return w.ErrUnavailable
		}
		f, err := a.root.Open(name)
		if err != nil {
			return w.ErrUnavailable
		}
		defer f.Close()
		actual, err := f.Stat()
		if err != nil || !os.SameFile(info, actual) {
			return w.ErrUnavailable
		}
		b, err = io.ReadAll(io.LimitReader(f, (2<<20)+1))
		if err != nil || len(b) > 2<<20 {
			return w.ErrUnavailable
		}
	}
	var e Envelope
	if json.Unmarshal(b, &e) != nil {
		return w.ErrUnavailable
	}
	canonical, err := json.Marshal(e)
	if err != nil || !bytes.Equal(canonical, b) {
		return w.ErrUnavailable
	}
	s := e.Statement
	msg, err := json.Marshal(s)
	now := time.Now().Unix()
	if err != nil || s.Challenge != challenge || s.Purpose != purpose || s.Deployment != a.domain || s.Binding != binding ||
		s.Issued > now || s.Expires <= now || s.Issued < now-300 || s.Expires > s.Issued+300 ||
		!ed25519.Verify(a.key, append([]byte(Domain), msg...), e.Signature) || ctx.Err() != nil {
		return w.ErrUnavailable
	}
	if json.Unmarshal(s.Result, out) != nil {
		return w.ErrUnavailable
	}
	expected, err := json.Marshal(out)
	if err != nil || !bytes.Equal(expected, s.Result) {
		return w.ErrUnavailable
	}
	return nil
}

func (a *Authority) allow(ctx context.Context, purpose string, subject any) error {
	var ok bool
	if a.read(ctx, purpose, subject, &ok) != nil || !ok {
		return w.ErrUnavailable
	}
	return nil
}

type PeerRuntime struct {
	Peer    w.Peer
	Runtime string
}

func (a *Authority) Peer(ctx context.Context, tx *sql.Tx, p w.Peer, ids []string) error {
	if tx == nil || p.ID == uuid.Nil || len(ids) == 0 {
		return w.ErrUnavailable
	}
	for _, id := range ids {
		if id == "" || a.allow(ctx, "peer", PeerRuntime{p, id}) != nil {
			return w.ErrUnavailable
		}
	}
	return nil
}

type QualifiedJob struct {
	Peer w.Peer
	Job  w.Job
}

func (a *Authority) Job(ctx context.Context, tx *sql.Tx, p w.Peer, j w.Job) error {
	if tx == nil || j.ID == uuid.Nil || j.ProjectID == uuid.Nil || p.ID == uuid.Nil || p.Pool != j.Kind {
		return w.ErrUnavailable
	}
	return a.allow(ctx, "job", QualifiedJob{p, j})
}

// Lease tokens are never present in receipt bindings or results.
type Physical = w.Physical
type Measurements = w.Measurements

func physical(p w.Peer, j w.Job, l w.Lease) (Physical, error) {
	return w.PhysicalScope(p, j, l)
}

// Verify meters a normal completion. A launcher NotStarted record meters zero
// and is accepted only by Observe (recovery), never here: DurationMS < 1.
func (a *Authority) Verify(ctx context.Context, tx *sql.Tx, p w.Peer, j w.Job, l w.Lease, f w.Finish) (w.Allocation, error) {
	var m Measurements
	b, err := physical(p, j, l)
	if err != nil || tx == nil || f.Generation != l.Generation || f.LeaseID != l.LeaseID || f.Kind != j.Kind ||
		a.read(ctx, "meter", b, &m) != nil || m.DurationMS != f.DurationMS || m.CPUMS != f.CPUMS ||
		m.PeakMemoryBytes != f.PeakMemoryBytes || m.ColdStartMS != f.ColdStartMS || m.DurationMS < 1 || m.Allocation.MemoryMiB < 1 || m.Allocation.CPUMillis < 1 || m.Allocation.MaxDurationMS < 1 {
		return w.Allocation{}, w.ErrUnavailable
	}
	return m.Allocation, nil
}
func (a *Authority) Stop(ctx context.Context, p w.Peer, j w.Job, l w.Lease) error {
	b, err := physical(p, j, l)
	if err != nil {
		return err
	}
	return a.allow(ctx, "stopped", b)
}

// ObserveRecovery settles an expired lease as uncertain/WORKER_LOST; it can
// never manufacture a success.
//   - A launcher stop record exists: the independent "recover" approval and
//     the measured meter are required. A measured stop returns its usage
//     (unmetered=false; the engine then runs Verify and Teardown.Stop). A
//     NotStarted stop meters exactly zero usage (unmetered=true): no guest
//     process was ever created, so there is nothing to verify or tear down.
//   - No stop record: BUILD or READINESS only, with the independent
//     "recover-unmetered" approval (the observer requires that no launcher
//     recorded the lease, or that its signed launch deadline plus grace has
//     passed), unmetered=true.
func (a *Authority) ObserveRecovery(ctx context.Context, p w.Peer, j w.Job, l w.Lease) (w.Finish, bool, error) {
	b, err := physical(p, j, l)
	if err != nil {
		return w.Finish{}, false, w.ErrUnavailable
	}
	lost := w.Finish{Kind: j.Kind, Outcome: "uncertain", ErrorCode: "WORKER_LOST"}
	if a.Stop(ctx, p, j, l) == nil {
		var m Measurements
		if a.allow(ctx, "recover", b) != nil || a.read(ctx, "meter", b, &m) != nil {
			return w.Finish{}, false, w.ErrUnavailable
		}
		if m.DurationMS == 0 {
			if m.CPUMS != 0 || m.PeakMemoryBytes != 0 || m.ColdStartMS != 0 {
				return w.Finish{}, false, w.ErrUnavailable
			}
			return lost, true, nil
		}
		lost.DurationMS, lost.CPUMS, lost.PeakMemoryBytes, lost.ColdStartMS = m.DurationMS, m.CPUMS, m.PeakMemoryBytes, m.ColdStartMS
		return lost, false, nil
	}
	if j.Kind != "build" && j.Kind != "readiness" || a.allow(ctx, "recover-unmetered", b) != nil {
		return w.Finish{}, false, w.ErrUnavailable
	}
	return lost, true, nil
}

// Observe is the metered-only RecoveryAuthority form: it refuses any
// recovery that has no launcher meter (those need ObserveRecovery).
func (a *Authority) Observe(ctx context.Context, p w.Peer, j w.Job, l w.Lease) (w.Finish, error) {
	f, unmetered, err := a.ObserveRecovery(ctx, p, j, l)
	if err != nil || unmetered {
		return w.Finish{}, w.ErrUnavailable
	}
	return f, nil
}
func (a *Authority) AuthorizeRecovery(ctx context.Context, tx *sql.Tx, project uuid.UUID) error {
	if tx == nil || project == uuid.Nil {
		return w.ErrUnavailable
	}
	return a.allow(ctx, "expire-queued", project)
}
func (a *Authority) VerifiedFlush(ctx context.Context, tx *sql.Tx, b workerlogs.FlushBinding) (workerlogs.FlushReceipt, bool, error) {
	var chunks []workerlogs.FlushChunk
	if tx == nil {
		return workerlogs.FlushReceipt{}, false, w.ErrUnavailable
	}
	err := a.read(ctx, "drained-eof", b, &chunks)
	if errors.Is(err, os.ErrNotExist) {
		return workerlogs.FlushReceipt{}, false, nil
	}
	if err != nil || chunks == nil {
		return workerlogs.FlushReceipt{}, false, w.ErrUnavailable
	}
	return workerlogs.FlushReceipt{Binding: b, Chunks: chunks}, true, nil
}

// A fresh exact approval for a never-started build or readiness job is
// distinct from either measured recovery or an execution timeout.
func (a *Authority) AuthorizePreparation(ctx context.Context, v w.PreparationExpiry) error {
	if !v.Valid() {
		return w.ErrUnavailable
	}
	return a.allow(ctx, "expire-preparation", v)
}
