package guestbridge

import (
	"context"
	"encoding/json"
	"io"
	runtime "superso.io/core/internal/modules/functions/runtime"
	"sync"
	"time"
)

// runner is deliberately unexported. RunGuest always uses the Linux fixed-path
// implementation; tests can substitute trusted bytes without executing code.
type runner interface {
	run(context.Context, Assignment, io.Writer, io.Writer) ([]byte, error)
}
type frameWriter struct {
	mu            sync.Mutex
	conn          ControlConn
	b             Binding
	seq           uint64
	total, window int
	since         time.Time
	failed        bool
}

func (w *frameWriter) log(stream string, p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failed || len(p) == 0 {
		return 0, ErrProtocol
	}
	n := len(p)
	for len(p) > 0 {
		chunk := p
		if len(chunk) > 4096 {
			chunk = chunk[:4096]
		}
		now := time.Now()
		if now.Sub(w.since) >= time.Second {
			w.since = now
			w.window = 0
		}
		w.total += len(chunk)
		w.window += len(chunk)
		if w.total > MaxLogs || w.window > 16<<10 {
			w.failed = true
			return 0, ErrProtocol
		}
		w.seq++
		if e := writeJSON(w.conn, Frame{Type: "log", LeaseID: w.b.LeaseID, Nonce: w.b.Nonce, Sequence: w.seq, Stream: stream, Data: chunk}); e != nil {
			w.failed = true
			return 0, e
		}
		p = p[len(chunk):]
	}
	return n, nil
}

type logWriter struct {
	w      *frameWriter
	stream string
}

func (w logWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return w.w.log(w.stream, p)
}
func serve(ctx context.Context, conn ControlConn, p BootProfile, r runner) error {
	if r == nil || conn == nil {
		return ErrUnavailable
	}
	// Limit unassigned peers too. The actual guest accepts only hostCID2 once.
	if conn.SetDeadline(time.Now().Add(5*time.Second)) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	raw, e := runtime.ReadFrame(conn)
	if e != nil {
		return e
	}
	var s SignedAssignment
	if exact(raw, &s, "key_id", "payload", "signature") != nil {
		return ErrProtocol
	}
	a, e := verifyAssignment(s, p.assignmentKeys(), time.Now())
	if e != nil {
		return e
	}
	if p.Kind != a.Binding.Kind || p.RuntimeKey != a.Binding.RuntimeKey || p.AdapterSHA256 != a.Binding.AdapterSHA256 || p.BuilderSHA256 != a.Binding.BuilderSHA256 || !time.Now().Before(p.ExpiresAt) || a.Binding.Deadline.After(p.ExpiresAt) {
		return ErrUnavailable
	}
	ctx, cancel := context.WithDeadline(ctx, a.Binding.Deadline)
	defer cancel()
	if conn.SetDeadline(a.Binding.Deadline) != nil {
		return ErrUnavailable
	}
	w := &frameWriter{conn: conn, b: a.Binding, since: time.Now()}
	var result []byte
	if original, ok := r.(interface {
		runOriginal(context.Context, Assignment, []byte, io.Writer, io.Writer) ([]byte, error)
	}); ok {
		result, e = original.runOriginal(ctx, a, append([]byte(nil), raw...), logWriter{w, "stdout"}, logWriter{w, "stderr"})
	} else {
		result, e = r.run(ctx, a, logWriter{w, "stdout"}, logWriter{w, "stderr"})
	}
	if e != nil || ctx.Err() != nil || validateModeResult(a.Binding.Kind, result) != nil {
		return ErrProtocol
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failed {
		return ErrProtocol
	}
	w.seq++
	if e = writeJSON(conn, Frame{Type: "result", LeaseID: a.Binding.LeaseID, Nonce: a.Binding.Nonce, Sequence: w.seq, Result: json.RawMessage(result)}); e != nil {
		return e
	}
	return conn.CloseWrite()
}
