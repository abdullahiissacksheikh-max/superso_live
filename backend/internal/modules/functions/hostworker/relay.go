package hostworker

import (
	"context"
	"net"
	"os"
	"syscall"

	"github.com/google/uuid"
	"golang.org/x/sys/unix"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/logcapture"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type drainRelay struct {
	cancel         context.CancelFunc
	done           chan struct{}
	chunks         *[]workerlogs.FlushChunk
	needsRedaction bool
	ready          bool
}

func relayPair() (*net.UnixConn, *net.UnixConn, error) {
	syscall.ForkLock.RLock()
	pair, e := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if e != nil {
		syscall.ForkLock.RUnlock()
		return nil, nil, denied
	}
	for _, fd := range pair {
		unix.CloseOnExec(fd)
	}
	syscall.ForkLock.RUnlock()
	var conns [2]*net.UnixConn
	for i, fd := range pair {
		f := os.NewFile(uintptr(fd), "observed-control")
		c, e := net.FileConn(f)
		f.Close()
		if e == nil {
			if u, ok := c.(*net.UnixConn); ok {
				conns[i] = u
			} else {
				c.Close()
			}
		}
	}
	if conns[0] == nil || conns[1] == nil {
		for _, c := range conns {
			if c != nil {
				c.Close()
			}
		}
		return nil, nil, denied
	}
	return conns[0], conns[1], nil
}

func observeControl(parent context.Context, guest g.ControlConn, signed g.SignedAssignment, b g.Binding, variables map[string]string) (*drainRelay, *net.UnixConn, error) {
	local, worker, e := relayPair()
	if e != nil {
		guest.Close()
		return nil, nil, e
	}
	ctx, cancel := context.WithDeadline(parent, b.Deadline)
	relay := &drainRelay{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer cancel()
		defer close(relay.done)
		defer local.Close()
		defer guest.Close()
		// Packet.Verify pins the exact nonsecret variables and an empty
		// version map. Recheck the binding before consuming the projection.
		// A legacy or secret-bearing configuration can prove only an empty stream.
		if variables == nil {
			variables = map[string]string{}
		}
		pin, pinErr := (g.Settings{Variables: variables, Versions: map[string]uuid.UUID{}}).Digest()
		canFilter := b.Kind == "build" && len(variables) == 0 || b.Kind == "execution" && pinErr == nil && b.SettingsSHA256 == pin
		var patterns [][]byte
		if canFilter {
			for _, v := range variables {
				if v != "" {
					patterns = append(patterns, []byte(v))
				}
			}
		}
		filter, err := logcapture.NewFilter(patterns)
		for _, v := range patterns {
			clear(v)
		}
		defer filter.Destroy()
		chunks := make([]workerlogs.FlushChunk, 0)
		emit := func(data []byte) error {
			chunks = append(chunks, workerlogs.FlushChunk{SHA256: artifact.Digest(data), Bytes: int64(len(data))})
			return nil
		}
		configuredLogs := false
		observe := func(data []byte) {
			if !canFilter {
				configuredLogs = true
				err = denied
				return
			}
			if err == nil {
				err = filter.Feed(data, false, emit)
			}
		}
		var ready bool
		if g.RelayObservedControl(ctx, local, guest, signed, b, observe, &ready) != nil {
			return
		}
		if b.Kind == "readiness" {
			relay.ready = ready
		} else if err == nil && filter.Feed(nil, true, emit) == nil && ctx.Err() == nil {
			relay.chunks = &chunks
		}
		// The worker cannot observe EOF until the independent digest list
		// has been finalised. A cancelled or failed relay proves nothing.
		relay.needsRedaction = configuredLogs
		if ctx.Err() != nil || local.CloseWrite() != nil {
			relay.ready = false
			relay.needsRedaction = false
			relay.chunks = nil
		}
	}()
	return relay, worker, nil
}

func (r *drainRelay) finish() *[]workerlogs.FlushChunk {
	if r == nil {
		return nil
	}
	r.cancel()
	<-r.done
	return r.chunks
}
