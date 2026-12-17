//go:build linux

package hostworker

import (
	"context"
	"io"
	"net"
	"reflect"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/workerconfig"
	"time"
)

type remote struct {
	measurements
	c         *net.UnixConn
	binding   g.Binding
	interrupt func() bool
}

func openLauncher(ctx context.Context, q workerconfig.PoolApproval) (*net.UnixConn, error) {
	d := net.Dialer{Timeout: 2 * time.Second}
	raw, e := d.DialContext(ctx, "unix", socket(q.WorkerUID))
	if e != nil {
		return nil, denied
	}
	c := raw.(*net.UnixConn)
	var id string
	if !peerUID(c, 0) || c.SetDeadline(time.Now().Add(3*time.Second)) != nil || readFrame(c, &id) != nil || id != approvalID(q) {
		c.Close()
		return nil, denied
	}
	return c, nil
}
func (a *attempt) start(ctx context.Context, c *net.UnixConn, p launch.Packet) (*remote, error) {
	b := a.binding
	if c.SetDeadline(b.Deadline) != nil {
		return nil, denied
	}
	v := &remote{c: c, binding: b, interrupt: context.AfterFunc(ctx, func() {
		if ctx.Err() != context.DeadlineExceeded {
			c.Close()
		}
	})}
	success := false
	defer func() {
		if !success {
			v.interrupt()
			c.Close()
		}
	}()
	if b.Kind == "build" {
		if writeFrame(c, ticket{Packet: p}) != nil {
			return nil, denied
		}
	} else {
		resp, e := a.request(ctx, a.path("artifact"), nil, &a.proof, "")
		if e != nil {
			return nil, e
		}
		defer resp.Body.Close()
		size := resp.ContentLength
		if size < 1 || size > artifact.MaxArtifactBytes || writeFrame(c, ticket{Packet: p, Size: size}) != nil {
			return nil, denied
		}
		if _, e = io.CopyN(c, resp.Body, size); e != nil {
			return nil, denied
		}
	}
	for count := 0; count <= 2; count++ {
		var nonce []byte
		if readFrame(c, &nonce) != nil {
			return nil, denied
		}
		if count == 2 && len(nonce) == 0 {
			if c.SetDeadline(b.Deadline.Add(5*time.Second)) != nil {
				return nil, denied
			}
			success = true
			return v, nil
		}
		var confirm launch.Confirmation
		if len(nonce) != 32 || count == 2 || a.CheckCurrent(ctx, b) != nil || a.call(ctx, a.path("confirm"), launch.Challenge{Proof: a.proof, Random: nonce, Seal: p.Seal, Final: count == 1}, &confirm, nil, "") != nil || writeFrame(c, confirm) != nil {
			return nil, denied
		}
	}
	return nil, denied
}
func (v *remote) channel(ctx context.Context, b g.Binding, command byte) (g.ControlConn, error) {
	if ctx.Err() != nil || !reflect.DeepEqual(b, v.binding) {
		return nil, denied
	}
	if _, e := v.c.Write([]byte{command}); e != nil {
		return nil, denied
	}
	c, e := takeSocket(v.c)
	if e != nil {
		return nil, denied
	}
	if c.SetDeadline(b.Deadline) != nil {
		c.Close()
		return nil, denied
	}
	return c, nil
}
func (v *remote) Connect(ctx context.Context, b g.Binding) (g.ControlConn, error) {
	return v.channel(ctx, b, 'C')
}
func (v *remote) ConnectBroker(ctx context.Context, b g.Binding) (g.ControlConn, error) {
	return v.channel(ctx, b, 'B')
}
func (v *remote) ConnectSource(ctx context.Context, b g.Binding) (g.ControlConn, error) {
	return v.channel(ctx, b, 'S')
}
func (v *remote) ConnectArtifact(ctx context.Context, b g.Binding) (g.ControlConn, error) {
	return v.channel(ctx, b, 'A')
}
func (v *remote) Stop(ctx context.Context, b g.Binding) error {
	defer v.c.Close()
	defer v.interrupt()
	if !reflect.DeepEqual(b, v.binding) || ctx.Err() != nil {
		return denied
	}
	stop := context.AfterFunc(ctx, func() { v.c.Close() })
	defer stop()
	if _, e := v.c.Write([]byte{'X'}); e != nil || readFrame(v.c, &v.measurements) != nil || v.PeakMemoryBytes <= 0 {
		return denied
	}
	return nil
}
