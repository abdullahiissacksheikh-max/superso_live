package guestbridge

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net"
	"time"
)

// CurrentLeaseGuard must resolve sealed ORIGINAL authority, host qualification,
// immutable assigned application and current lease/epoch from trusted state.
// A guest/frame/signature alone never satisfies this check.
type CurrentLeaseGuard interface {
	CheckCurrent(context.Context, Binding) error
}
type ControlConn interface {
	net.Conn
	CloseWrite() error
}
type Connector interface {
	Connect(context.Context, Binding) (ControlConn, error)
}

// Append must redact BEFORE persisting and preserve tenant/physical ancestry.
type LogSink interface {
	Append(context.Context, Binding, string, []byte) error
}

// Stop must return only after the actual VM/cgroup is dead and private tmp erased.
// This is not an execution effect authority; it runs under a bounded cleanup ctx.
type Stopper interface {
	Stop(context.Context, Binding) error
}
type Host struct {
	Build  BuildSink
	Broker Broker
	Source SourceProvider
	// Binding is the immutable trusted launch assignment, NOT parsed from guest input.
	Binding   Binding
	Keys      map[string]ed25519.PublicKey
	Guard     CurrentLeaseGuard
	Connector Connector
	Logs      LogSink
	Stopper   Stopper
}

// Run does not create a version, execution completion, usage or worker proof.
// Even valid guest JSON is an untrusted value until a separate fenced settlement.
func (h *Host) Run(ctx context.Context, s SignedAssignment) (result json.RawMessage, err error) {

	if h == nil || h.Stopper == nil || h.Binding.JobID == uuid.Nil || h.Binding.LeaseID == uuid.Nil {
		return nil, ErrUnavailable
	}
	b := h.Binding
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if h.Stopper.Stop(cleanup, b) != nil {
			result = nil
			err = ErrStopped
		}
		if err != nil {
			if capture, ok := h.Logs.(LogInputFinalizer); ok {
				capture.Abort()
			}
		}
	}()
	if h.Guard == nil || h.Connector == nil || h.Logs == nil {
		return nil, ErrUnavailable
	}
	a, e := verifyAssignment(s, h.Keys, time.Now())
	if e != nil {
		return nil, e
	}
	expected, _ := json.Marshal(b)
	actual, _ := json.Marshal(a.Binding)
	if !bytes.Equal(expected, actual) {
		return nil, ErrProtocol
	}

	ctx, cancel := context.WithDeadline(ctx, b.Deadline)
	defer cancel()
	if e = h.Guard.CheckCurrent(ctx, b); e != nil {
		return nil, ErrUnavailable
	}
	conn, e := h.Connector.Connect(ctx, b)
	if e != nil || conn == nil {
		return nil, ErrUnavailable
	}
	defer conn.Close()
	if e = conn.SetDeadline(b.Deadline); e != nil {
		return nil, ErrUnavailable
	}
	// Cancellation must interrupt blocked I/O, even when peer ignores cancellation.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if e = writeJSON(conn, s); e != nil {
		return nil, e
	}
	if e = conn.CloseWrite(); e != nil {
		return nil, ErrProtocol
	}
	if b.Kind == "build" {
		if e = h.sendBuildSource(ctx, s, a); e != nil {
			return nil, e
		}
	}
	join := func() bool { return true }
	service, available := h.Connector.(serviceConnector)
	if b.Kind == "execution" && h.Broker != nil && !available {
		return nil, ErrUnavailable
	}
	if b.Kind == "execution" && available {
		c, connectErr := service.ConnectBroker(ctx, b)
		if connectErr != nil || c == nil {
			return nil, ErrUnavailable
		}
		srv, stopService := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); h.serveBroker(srv, c, b) }()
		join = func() bool {
			stopService()
			c.Close()
			select {
			case <-done:
				return true
			case <-time.After(time.Second):
				return false
			}
		}
		defer func() {
			if !join() {
				result = nil
				err = ErrStopped
			}
		}()
	}
	count := 0
	windowStart := time.Now()
	windowBytes := 0
	for seq := uint64(1); ; seq++ {
		if seq > 4098 {
			return nil, ErrProtocol
		}
		raw, e := readOne(conn)
		if e != nil {
			return nil, e
		}
		var f Frame
		if exact(raw, &f, "type", "lease_id", "nonce", "sequence", "stream", "data", "result") != nil || f.LeaseID != b.LeaseID || f.Nonce != b.Nonce || f.Sequence != seq {
			return nil, ErrProtocol
		}
		if ctx.Err() != nil || !time.Now().Before(b.Deadline) || h.Guard.CheckCurrent(ctx, b) != nil {
			return nil, ErrUnavailable
		}
		switch f.Type {
		case "log":
			if (f.Stream != "stdout" && f.Stream != "stderr") || len(f.Data) == 0 || len(f.Data) > MaxLogChunk || len(f.Result) != 0 {
				return nil, ErrProtocol
			}
			count += len(f.Data)
			if count > MaxLogs {
				return nil, ErrProtocol
			}
			now := time.Now()
			if now.Sub(windowStart) >= time.Second {
				windowStart = now
				windowBytes = 0
			}
			windowBytes += len(f.Data)
			if windowBytes > 16<<10 {
				return nil, ErrProtocol
			}
			if e = h.Logs.Append(ctx, b, f.Stream, f.Data); e != nil {
				return nil, ErrUnavailable
			}
		case "result":
			if !join() {
				return nil, ErrStopped
			}
			if f.Stream != "" || len(f.Data) != 0 || validateModeResult(b.Kind, f.Result) != nil {
				return nil, ErrProtocol
			}
			// Require peer EOF after its only terminal result; no ignored trailing bytes.
			var extra [1]byte
			n, e := conn.Read(extra[:])
			if n != 0 || e != io.EOF {
				return nil, ErrProtocol
			}
			if ctx.Err() != nil || h.Guard.CheckCurrent(ctx, b) != nil || !time.Now().Before(b.Deadline) {
				return nil, ErrUnavailable
			}
			if b.Kind == "build" && h.receiveBuild(ctx, b, f.Result) != nil {
				return nil, ErrUnavailable
			}
			if capture, ok := h.Logs.(LogInputFinalizer); ok {
				if capture.FinishGuestInput(ctx, detachedLogBinding(b)) != nil {
					return nil, ErrUnavailable
				}
				// Tail publication may cross a policy/lease/deadline boundary.
				if ctx.Err() != nil || h.Guard.CheckCurrent(ctx, b) != nil || !time.Now().Before(b.Deadline) {
					return nil, ErrUnavailable
				}
			}
			return append(json.RawMessage(nil), f.Result...), nil
		default:
			return nil, ErrProtocol
		}
	}
}
