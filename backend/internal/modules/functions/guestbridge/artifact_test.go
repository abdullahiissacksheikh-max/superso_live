package guestbridge

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/buildplane"
)

type objectGuard struct{ deny bool }

func (g objectGuard) CheckObject(context.Context, ObjectTransfer) error {
	if g.deny {
		return ErrUnavailable
	}
	return nil
}

type quarantine struct {
	bytes.Buffer
	sealed, aborted bool
	fail            bool
}

func (q *quarantine) Seal(context.Context) error {
	if q.fail {
		return ErrUnavailable
	}
	q.sealed = true
	return nil
}
func (q *quarantine) Abort(ctx context.Context) error {
	if ctx.Err() != nil {
		return errors.New("cleanup context canceled")
	}
	q.aborted = true
	return nil
}

type sink struct{ q *quarantine }

func (s sink) Begin(context.Context, ObjectTransfer) (Quarantine, error) { return s.q, nil }
func TestAssignedObjectQuarantineRequiresWholeDigestBeforeSeal(t *testing.T) {
	for _, mode := range []string{"valid", "wrong-digest", "short", "trailing", "wrong-tenant", "revoked", "seal-failed", "nil-gate", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			b := f.a.Binding
			b.Kind = "build"
			b.ExecutionID = nil
			b.ExecutionAttemptID = nil
			b.DeploymentID = nil
			data := bytes.Repeat([]byte("trusted fixture bytes"), 5000)
			spec := buildplane.ObjectSpec{ID: uuid.New(), ProjectID: b.ProjectID, Environment: b.Environment, Kind: "artifact", SHA256: sha(data), SizeBytes: int64(len(data)), StorageKey: "opaque-fixture-artifact"}
			transfer := ObjectTransfer{b, spec}
			q := &quarantine{}
			var g ObjectGuard = objectGuard{}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch mode {
			case "wrong-digest":
				transfer.Object.SHA256 = sha([]byte("other"))
			case "wrong-tenant":
				transfer.Object.ProjectID = uuid.New()
			case "revoked":
				g = objectGuard{true}
			case "seal-failed":
				q.fail = true
			case "nil-gate":
				g = nil
			}
			hc, gc := pair(t)
			go func() {
				defer gc.Close()
				payload := data
				if mode == "short" {
					payload = data[:2]
				}
				_, _ = gc.Write(payload)
				if mode == "trailing" {
					_, _ = gc.Write([]byte{1})
				}
				if mode == "cancel" {
					cancel()
				}
				_ = gc.CloseWrite()
			}()
			err := ReceiveObject(ctx, hc, transfer, g, sink{q})
			if mode == "valid" {
				if err != nil || !q.sealed || q.aborted || !bytes.Equal(data, q.Bytes()) {
					t.Fatalf("valid quarantine %v", err)
				}
			} else if err == nil || q.sealed {
				t.Fatalf("unverified artifact sealed %v", err)
			}
			if mode == "wrong-digest" || mode == "short" || mode == "trailing" || mode == "seal-failed" {
				if !q.aborted {
					t.Fatal("uncertain quarantine not aborted")
				}
			}
		})
	}
}
func TestAssignedObjectCancellationInterruptsBlockedRead(t *testing.T) {
	f := setup(t)
	b := f.a.Binding
	b.Kind = "build"
	b.ExecutionID = nil
	b.ExecutionAttemptID = nil
	b.DeploymentID = nil
	hc, gc := pair(t)
	defer gc.Close()
	ctx, cancel := context.WithCancel(context.Background())
	q := &quarantine{}
	done := make(chan error, 1)
	go func() {
		done <- ReceiveObject(ctx, hc, ObjectTransfer{b, buildplane.ObjectSpec{ID: uuid.New(), ProjectID: b.ProjectID, Environment: b.Environment, Kind: "source", SHA256: sha([]byte("a")), SizeBytes: 1, StorageKey: "source-fixture"}}, objectGuard{}, sink{q})
	}()
	cancel()
	select {
	case e := <-done:
		if e == nil || q.sealed {
			t.Fatal("canceled object accepted")
		}
	case <-time.After(time.Second):
		t.Fatal("blocked read not interrupted")
	}
}

var _ io.Writer = (*quarantine)(nil)
