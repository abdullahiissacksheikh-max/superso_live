package guestbridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
)

// ObjectTransfer is resolved from a signed admitted assignment/private custody,
// never an untrusted guest-supplied object manifest. Artifact bytes remain
// quarantined until the existing manifest/file/provenance verifier approves.
type ObjectTransfer struct {
	Binding Binding
	Object  buildplane.ObjectSpec
}
type ObjectGuard interface {
	CheckObject(context.Context, ObjectTransfer) error
}

// Quarantine must encrypt each Write, reserve bounded physical capacity, and
// honor context cancellation. Seal only acknowledges quarantine, NEVER a version
// or verified artifact; Abort must retain any uncertain published custody holds.
type Quarantine interface {
	io.Writer
	Seal(context.Context) error
	Abort(context.Context) error
}
type QuarantineSink interface {
	Begin(context.Context, ObjectTransfer) (Quarantine, error)
}

// ReceiveObject copies exact assigned bytes over an authenticated private stream.
// Full digest and trailing EOF must be verified before sealing. It cannot execute
// source, extract archives, create immutable versions or issue worker completion.
func ReceiveObject(ctx context.Context, conn ControlConn, t ObjectTransfer, guard ObjectGuard, sink QuarantineSink) (err error) {
	b, o := t.Binding, t.Object
	if conn == nil || guard == nil || sink == nil || b.JobID == uuid.Nil || b.LeaseID == uuid.Nil || b.SourceID == uuid.Nil || b.BuildID == uuid.Nil || b.ProjectID == uuid.Nil || b.FunctionID == uuid.Nil || b.Generation < 1 || !digest(b.Nonce) || !digest(b.ImageSHA256) || !digest(b.AdapterSHA256) || !digest(b.ApplicationSHA256) || !b.Deadline.After(time.Now()) || b.Deadline.Sub(time.Now()) > 5*time.Minute || o.ID == uuid.Nil || o.ProjectID != b.ProjectID || o.Environment != b.Environment || (o.Environment != "development" && o.Environment != "production") || !digest(o.SHA256) || o.StorageKey == "" || len(o.StorageKey) > 1024 || o.SizeBytes < 0 {
		return ErrProtocol
	}
	max := int64(100 << 20)
	if o.Kind == "source" {
		max = 10 << 20
	} else if o.Kind != "artifact" {
		return ErrProtocol
	}
	if o.SizeBytes > max || b.Kind != "build" || b.ExecutionID != nil || b.ExecutionAttemptID != nil {
		return ErrProtocol
	}
	ctx, cancel := context.WithDeadline(ctx, b.Deadline)
	defer cancel()
	defer conn.Close()
	if e := conn.SetDeadline(b.Deadline); e != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if guard.CheckObject(ctx, t) != nil {
		return ErrUnavailable
	}
	q, e := sink.Begin(ctx, t)
	if e != nil || q == nil {
		return ErrUnavailable
	}
	sealed := false
	defer func() {
		if !sealed {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if q.Abort(cleanup) != nil {
				err = ErrUnavailable
			}
		}
	}()
	h := sha256.New()
	buf := make([]byte, 64<<10)
	remaining := o.SizeBytes
	for remaining > 0 {
		n := int64(len(buf))
		if remaining < n {
			n = remaining
		}
		got, e := io.ReadFull(conn, buf[:n])
		if e != nil || int64(got) != n {
			return ErrProtocol
		}
		if ctx.Err() != nil || guard.CheckObject(ctx, t) != nil {
			return ErrUnavailable
		}
		wrote, e := q.Write(buf[:got])
		if e != nil || wrote != got {
			return ErrUnavailable
		}
		_, _ = h.Write(buf[:got])
		remaining -= n
	}
	var tail [1]byte
	n, e := conn.Read(tail[:])
	if n != 0 || e != io.EOF || hex.EncodeToString(h.Sum(nil)) != o.SHA256 {
		return ErrProtocol
	}
	if ctx.Err() != nil || !time.Now().Before(b.Deadline) || guard.CheckObject(ctx, t) != nil {
		return ErrUnavailable
	}
	if q.Seal(ctx) != nil {
		return ErrUnavailable
	}
	sealed = true
	return nil
}
