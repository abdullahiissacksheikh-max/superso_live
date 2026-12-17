package guestbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"time"

	fn "superso.io/core/internal/modules/functions/runtime"
)

// RelayObservedControl is for the launcher side of a private socketpair.
// The worker never holds or duplicates the actual guest control descriptor.
// The caller already authenticated signed and b against the launch ticket.
// No log, guest input, or result body is returned as part of the observation.
func RelayObservedControl(ctx context.Context, worker, guest ControlConn, signed SignedAssignment, b Binding, observe func([]byte), ready *bool) error {
	if ready == nil {
		return ErrUnavailable
	}
	*ready = false
	var ack bool
	if ctx == nil || worker == nil || guest == nil || observe == nil || ctx.Err() != nil || !time.Now().Before(b.Deadline) || worker.SetDeadline(b.Deadline) != nil || guest.SetDeadline(b.Deadline) != nil {
		return ErrUnavailable
	}
	interrupt := context.AfterFunc(ctx, func() { worker.Close(); guest.Close() })
	defer interrupt()
	expected, e := json.Marshal(signed)
	defer clear(expected)
	if e != nil {
		return ErrProtocol
	}
	raw, e := fn.ReadFrame(worker)
	defer clear(raw)
	if e != nil || !bytes.Equal(raw, expected) || fn.WriteFrame(guest, raw) != nil || guest.CloseWrite() != nil {
		return ErrProtocol
	}
	total := 0
	for seq := uint64(1); seq <= 4098; seq++ {
		raw, e := readOne(guest)
		if e != nil {
			return ErrProtocol
		}
		final, err := relayOne(worker, guest, raw, b, seq, &total, observe, &ack)
		clear(raw)
		if err != nil || ctx.Err() != nil || !time.Now().Before(b.Deadline) {
			return ErrProtocol
		}
		if final {
			*ready = ack
			return nil
		}
	}
	return ErrProtocol
}

func relayOne(worker, guest ControlConn, raw []byte, b Binding, seq uint64, total *int, observe func([]byte), ready *bool) (bool, error) {
	var f Frame
	err := exact(raw, &f, "type", "lease_id", "nonce", "sequence", "stream", "data", "result")
	defer clear(f.Data)
	defer clear(f.Result)
	if err != nil || f.LeaseID != b.LeaseID || f.Nonce != b.Nonce || f.Sequence != seq {
		return false, ErrProtocol
	}
	switch f.Type {
	case "log":
		if b.Kind == "readiness" {
			return false, ErrProtocol
		}
		*total += len(f.Data)
		if f.Stream != "stdout" && f.Stream != "stderr" || len(f.Data) < 1 || len(f.Data) > MaxLogChunk || *total > MaxLogs || len(f.Result) != 0 {
			return false, ErrProtocol
		}
		observe(f.Data)
	case "result":
		if f.Stream != "" || len(f.Data) != 0 || validateModeResult(b.Kind, f.Result) != nil {
			return false, ErrProtocol
		}
		*ready = b.Kind == "readiness" && fn.ValidateReadinessResult(f.Result) == nil
		var extra [1]byte
		if n, e := guest.Read(extra[:]); n != 0 || e != io.EOF {
			return false, ErrProtocol
		}
	default:
		return false, ErrProtocol
	}
	if fn.WriteFrame(worker, raw) != nil {
		return false, ErrUnavailable
	}
	return f.Type == "result", nil
}
