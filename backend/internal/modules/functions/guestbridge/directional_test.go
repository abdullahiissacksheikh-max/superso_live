package guestbridge

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"
)

// Simulate Firecracker closing both directions at the host request EOF.
type fullShutdown struct{ ControlConn }

func (c fullShutdown) CloseWrite() error { return c.Close() }

func TestDirectionalControlSurvivesFullRequestShutdown(t *testing.T) {
	f := setup(t)
	hostReq, guestReq := pair(t)
	hostReply, guestReply := pair(t)
	hConn := &directional{ControlConn: hostReply, out: fullShutdown{hostReq}}
	gConn := &directional{ControlConn: guestReq, out: guestReply}
	h, s := hostFixture(f, hConn)
	done := make(chan error, 1)
	go func() {
		defer gConn.Close()
		done <- serve(context.Background(), gConn, f.profile, fakeRunner(func(_ context.Context, _ Assignment, o, e io.Writer) ([]byte, error) {
			if _, err := o.Write([]byte("synthetic stdout")); err != nil {
				return nil, err
			}
			if _, err := e.Write([]byte("synthetic stderr")); err != nil {
				return nil, err
			}
			return []byte(`{"protocol":"superso.functions/1","output":null}`), nil
		}))
	}()
	result, err := h.Run(context.Background(), f.s)
	if err != nil || !bytes.Contains(result, []byte(`"output":null`)) {
		t.Fatalf("roundtrip %s %v", result, err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	if s.n != 1 || h.Logs.(*logs).n != 2 {
		t.Fatal("missing teardown/log proof")
	}
}

func TestDirectionalControlRejectsTrailingRequest(t *testing.T) {
	f := setup(t)
	req, peer := pair(t)
	reply, out := pair(t)
	defer req.Close()
	defer reply.Close()
	guest := &directional{ControlConn: peer, out: out}
	defer guest.Close()
	if err := req.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(req, f.s); err != nil {
		t.Fatal(err)
	}
	if _, err := req.Write([]byte{0}); err != nil {
		t.Fatal(err)
	}
	if err := req.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	if serve(context.Background(), guest, f.profile, fakeRunner(func(context.Context, Assignment, io.Writer, io.Writer) ([]byte, error) {
		t.Fatal("accepted trailing data")
		return nil, nil
	})) == nil {
		t.Fatal("missing rejection")
	}
}
