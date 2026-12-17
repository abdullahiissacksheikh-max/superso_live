// Package logcapture composes bounded literal/UTF-8 streaming capture with native
// current policy and durable W03 acknowledgements. It never proves native EOF,
// host teardown or lossless delivery; LogFinalization remains a separate gate.
package logcapture

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"sync"
	"unicode/utf8"

	"superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/logpolicy"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

var ErrUnavailable = logpolicy.ErrUnavailable

// Summary accounts only for this local capture and durable accepted responses.
// It is not a trusted EOF/drain receipt and cannot authorize false incomplete.
type Summary struct {
	InputBytes, AcknowledgedBytes, RemovedBytes int64
	AcknowledgedChunks                          int64
}

// Policies is a mandatory current, qualified policy adapter. Native Store is
// trusted-Core only; workers must use a separately approved scoped transport,
// never inherit Core DB or wrapping keys. No remote/default provider is shipped.
type Policies interface {
	Current(context.Context, workerlogs.Scope) (*logpolicy.Snapshot, error)
}

type Config struct {
	Binding  guestbridge.Binding
	Scope    workerlogs.Scope
	Peer     workerengine.Peer
	Policies Policies
	Appender workerlogs.Service
}
type Session struct {
	mu      sync.Mutex
	config  Config
	policy  *logpolicy.Snapshot
	stream  stream
	summary Summary
	closed  bool
}
type scanner interface {
	Prefix([]byte, bool) ([]byte, int, error)
	Validate([]byte) error
}
type stream struct {
	policy          scanner
	pending, output []byte
	removed         int64
}

func (s *stream) destroy() { clear(s.pending); clear(s.output); s.pending = nil; s.output = nil }
func cloneBinding(b guestbridge.Binding) guestbridge.Binding {
	if b.DeploymentID != nil {
		v := *b.DeploymentID
		b.DeploymentID = &v
	}
	if b.ExecutionID != nil {
		v := *b.ExecutionID
		b.ExecutionID = &v
	}
	if b.ExecutionAttemptID != nil {
		v := *b.ExecutionAttemptID
		b.ExecutionAttemptID = &v
	}
	return b
}
func matches(c Config) bool {
	b, j, l := c.Binding, c.Scope.Job, c.Scope.Lease
	return b.JobID == j.ID && b.LeaseID == l.LeaseID && b.Generation == l.Generation && b.ProjectID == j.ProjectID && b.FunctionID == j.FunctionID && b.Environment == j.Environment && b.Kind == j.Kind && b.RuntimeKey == j.RuntimeKey && b.Deadline.Equal(j.DeadlineAt) && j.Kind == l.Kind && j.ProjectID == l.ProjectID && reflect.DeepEqual(b.ExecutionID, j.ExecutionID) && reflect.DeepEqual(b.ExecutionAttemptID, l.ExecutionAttemptID) && reflect.DeepEqual(b.DeploymentID, j.DeploymentID) && j.BuildID != nil && j.SourceID != nil && b.BuildID == *j.BuildID && b.SourceID == *j.SourceID && (j.Kind == "build" || (j.Kind == "execution" && j.ExecutionID != nil))
}
func present(v any) bool {
	if v == nil {
		return false
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Interface, reflect.Func, reflect.Chan:
		return !r.IsNil()
	}
	return true
}
func New(ctx context.Context, c Config) (*Session, error) {
	if !present(c.Policies) || !present(c.Appender) || !matches(c) {
		return nil, ErrUnavailable
	}
	c.Binding = cloneBinding(c.Binding)
	c.Scope = logpolicy.DetachedScope(c.Scope)
	input := logpolicy.DetachedScope(c.Scope)
	p, e := c.Policies.Current(ctx, input)
	if e != nil || p == nil || p.Fingerprint() == "" || !reflect.DeepEqual(input, c.Scope) {
		if p != nil {
			p.Destroy()
		}
		return nil, ErrUnavailable
	}
	return &Session{config: c, policy: p, stream: stream{policy: p}}, nil
}
func (s *Session) current(ctx context.Context) error {
	if s.closed || ctx.Err() != nil {
		return ErrUnavailable
	}
	input := logpolicy.DetachedScope(s.config.Scope)
	p, e := s.config.Policies.Current(ctx, input)
	if e != nil || p == nil || p == s.policy || p.Fingerprint() == "" || !reflect.DeepEqual(input, s.config.Scope) {
		if p != nil && p != s.policy {
			p.Destroy()
		}
		return ErrUnavailable
	}
	defer p.Destroy()
	if p.Fingerprint() != s.policy.Fingerprint() {
		return ErrUnavailable
	}
	return nil
}
func (s *Session) fail() error {
	s.closed = true
	s.stream.destroy()
	s.policy.Destroy()
	return ErrUnavailable
}
func (s *Session) emit(ctx context.Context, final bool) error {
	if len(s.stream.output) == 0 {
		return nil
	}
	if len(s.stream.output) > 64<<10 {
		return ErrUnavailable
	}
	if s.policy.Validate(s.stream.output) != nil {
		if final {
			return ErrUnavailable
		}
		return nil
	}
	if s.current(ctx) != nil {
		return ErrUnavailable
	}
	raw := s.stream.output
	sum := sha256.Sum256(raw)
	l := s.config.Scope.Lease
	ack, e := s.config.Appender.Append(ctx, s.config.Peer, l.JobID, workerlogs.Append{LeaseToken: l.LeaseToken, LeaseID: l.LeaseID, Generation: l.Generation, Sequence: s.summary.AcknowledgedChunks, SHA256: hex.EncodeToString(sum[:]), Content: string(raw)})
	if e != nil || !ack.Accepted {
		return ErrUnavailable
	}
	s.summary.AcknowledgedBytes += int64(len(raw))
	s.summary.AcknowledgedChunks++
	if s.current(ctx) != nil {
		return ErrUnavailable
	}
	clear(raw)
	s.stream.output = nil
	return nil
}
func (s *stream) feed(raw []byte, final bool) error {
	s.pending = append(s.pending, raw...)
	out, n, e := s.policy.Prefix(s.pending, final)
	if e != nil {
		clear(out)
		return e
	}
	rest := bytes.Clone(s.pending[n:])
	clear(s.pending)
	s.pending = rest
	s.removed += int64(n - len(out))
	s.output = append(s.output, out...)
	clear(out)
	if len(s.output) > 64<<10 || len(s.pending) > 16384+utf8.UTFMax {
		return ErrUnavailable
	}
	if final && len(s.pending) != 0 {
		return ErrUnavailable
	}
	return nil
}

// Append implements guestbridge.LogSink. Both stdout and stderr share one
// ordered redaction state, preventing secrets split across alternating streams.
func (s *Session) Append(ctx context.Context, b guestbridge.Binding, source string, raw []byte) error {
	if s == nil {
		return ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !reflect.DeepEqual(b, s.config.Binding) || (source != "stdout" && source != "stderr") || len(raw) == 0 || len(raw) > 64<<10 || s.summary.InputBytes+int64(len(raw)) > 1<<20 {
		return s.fail()
	}
	if s.current(ctx) != nil {
		return s.fail()
	}
	s.summary.InputBytes += int64(len(raw))
	// Bound scanner lookahead independently of a64KiB private frame.
	for len(raw) > 0 {
		n := len(raw)
		if n > 4096 {
			n = 4096
		}
		if s.stream.feed(raw[:n], false) != nil || s.emit(ctx, false) != nil {
			return s.fail()
		}
		raw = raw[n:]
	}
	s.summary.RemovedBytes = s.stream.removed
	return nil
}

// FinishInput flushes a caller-ended stream only. FinishGuestInput connects the
// Host's verified EOF to this flush; neither method proves physical stop or
// lossless delivery for workerengine.LogFinalization.
func (s *Session) FinishInput(ctx context.Context) (Summary, error) {
	if s == nil {
		return Summary{}, ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finishInput(ctx)
}
func (s *Session) finishInput(ctx context.Context) (Summary, error) {
	if s.current(ctx) != nil || s.stream.feed(nil, true) != nil || s.emit(ctx, true) != nil {
		return s.summary, s.fail()
	}
	s.summary.RemovedBytes = s.stream.removed
	s.closed = true
	s.stream.destroy()
	s.policy.Destroy()
	return s.summary, nil
}
func (s *Session) Abort() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail()
}
