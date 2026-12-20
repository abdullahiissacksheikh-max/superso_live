package guestbridge

import (
	"errors"
	"time"
)

// A host EOF on a Firecracker hybrid socket signals BOTH directions to
// the guest. Keep the authenticated, single-frame request and its EOF on
// one connection. Return logs and the terminal frame on a separate one.
const responsePort uint32 = 5004

type directional struct {
	ControlConn // inbound
	out         ControlConn
}

func (d *directional) Write(p []byte) (int, error)        { return d.out.Write(p) }
func (d *directional) SetWriteDeadline(t time.Time) error { return d.out.SetWriteDeadline(t) }
func (d *directional) SetDeadline(t time.Time) error {
	return errors.Join(d.SetReadDeadline(t), d.SetWriteDeadline(t))
}
func (d *directional) CloseWrite() error { return d.out.CloseWrite() }
func (d *directional) Close() error      { return errors.Join(d.ControlConn.Close(), d.out.Close()) }
