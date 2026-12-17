package guestbridge

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"time"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// SourceProvider must verify current signed encrypted source custody and exact
// original input identity before returning a reader. Close must interrupt Read;
// no host extraction, dependency execution or arbitrary path is supported.
type SourceProvider interface {
	OpenSource(context.Context, Binding, fnruntime.BuildRequest) (io.ReadCloser, error)
}
type SourceConnector interface {
	ConnectSource(context.Context, Binding) (ControlConn, error)
}
type sourceStage interface {
	io.Writer
	Seal(context.Context) error
	Abort(context.Context) error
}
type sourceStager interface {
	Begin(context.Context, fnruntime.BuildRequest) (sourceStage, error)
}

func (h *Host) sendBuildSource(ctx context.Context, s SignedAssignment, a Assignment) error {
	connector, ok := h.Connector.(SourceConnector)
	if !ok || h.Source == nil {
		return ErrUnavailable
	}
	r, e := fnruntime.DecodeBuildRequest(a.Request, time.Now())
	if e != nil {
		return ErrProtocol
	}
	source, e := h.Source.OpenSource(ctx, a.Binding, r)
	if e != nil || source == nil {
		return ErrUnavailable
	}
	defer source.Close()
	stopReader := context.AfterFunc(ctx, func() { source.Close() })
	defer stopReader()
	if h.Guard.CheckCurrent(ctx, a.Binding) != nil {
		return ErrUnavailable
	}
	conn, e := connector.ConnectSource(ctx, a.Binding)
	if e != nil || conn == nil {
		return ErrUnavailable
	}
	defer conn.Close()
	if conn.SetDeadline(a.Binding.Deadline) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if writeJSON(conn, s) != nil {
		return ErrProtocol
	}
	digest := sha256.New()
	buf := make([]byte, 64<<10)
	remaining := r.SourceSizeBytes
	for remaining > 0 {
		n := int64(len(buf))
		if remaining < n {
			n = remaining
		}
		got, e := io.ReadFull(source, buf[:n])
		if e != nil || int64(got) != n {
			return ErrProtocol
		}
		if ctx.Err() != nil || h.Guard.CheckCurrent(ctx, a.Binding) != nil {
			return ErrUnavailable
		}
		if _, e = io.Copy(conn, bytes.NewReader(buf[:got])); e != nil {
			return ErrUnavailable
		}
		_, _ = digest.Write(buf[:got])
		remaining -= n
	}
	var extra [1]byte
	n, e := source.Read(extra[:])
	if n != 0 || e != io.EOF || hex.EncodeToString(digest.Sum(nil)) != r.SourceSHA256 {
		return ErrProtocol
	}
	if ctx.Err() != nil || !time.Now().Before(a.Binding.Deadline) || h.Guard.CheckCurrent(ctx, a.Binding) != nil {
		return ErrUnavailable
	}
	return conn.CloseWrite()
}

// receiveBuildSource runs only after the control assignment was verified. Its
// portable tests use memory staging; the native stager is Linux-guest-only.
func receiveBuildSource(ctx context.Context, conn ControlConn, want Assignment, keys map[string]ed25519.PublicKey, stager sourceStager) (err error) {
	if conn == nil || stager == nil || want.Binding.Kind != "build" {
		return ErrUnavailable
	}
	defer conn.Close()
	ctx, cancel := context.WithDeadline(ctx, want.Binding.Deadline)
	defer cancel()
	if conn.SetDeadline(want.Binding.Deadline) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	raw, e := readOne(conn)
	if e != nil {
		return ErrProtocol
	}
	var signed SignedAssignment
	if exact(raw, &signed, "key_id", "payload", "signature") != nil {
		return ErrProtocol
	}
	got, e := verifyAssignment(signed, keys, time.Now())
	if e != nil {
		return e
	}
	left, _ := json.Marshal(want.Binding)
	right, _ := json.Marshal(got.Binding)
	if !bytes.Equal(left, right) || !bytes.Equal(want.Request, got.Request) {
		return ErrProtocol
	}
	request, e := fnruntime.DecodeBuildRequest(want.Request, time.Now())
	if e != nil {
		return ErrProtocol
	}
	stage, e := stager.Begin(ctx, request)
	if e != nil || stage == nil {
		return ErrUnavailable
	}
	sealed := false
	defer func() {
		if sealed {
			if finalizer, ok := stage.(interface{ release() }); ok {
				finalizer.release()
			}
			return
		}
		if !sealed {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
			defer cancel()
			if stage.Abort(cleanup) != nil {
				err = ErrUnavailable
			}
		}
	}()
	hash := sha256.New()
	remaining := request.SourceSizeBytes
	buf := make([]byte, 64<<10)
	for remaining > 0 {
		n := int64(len(buf))
		if remaining < n {
			n = remaining
		}
		got, e := io.ReadFull(conn, buf[:n])
		if e != nil || int64(got) != n {
			return ErrProtocol
		}
		if ctx.Err() != nil {
			return ErrUnavailable
		}
		written, e := stage.Write(buf[:got])
		if e != nil || written != got {
			return ErrUnavailable
		}
		_, _ = hash.Write(buf[:got])
		remaining -= n
	}
	var extra [1]byte
	n, e := conn.Read(extra[:])
	if n != 0 || e != io.EOF || hex.EncodeToString(hash.Sum(nil)) != request.SourceSHA256 {
		return ErrProtocol
	}
	if ctx.Err() != nil || !time.Now().Before(want.Binding.Deadline) {
		return ErrUnavailable
	}
	if stage.Seal(ctx) != nil {
		return ErrUnavailable
	}
	if ctx.Err() != nil || !time.Now().Before(want.Binding.Deadline) {
		return ErrUnavailable
	}
	sealed = true
	return nil
}
