package main

import (
	"context"
	"io"
	"net"

	"golang.org/x/sys/unix"
)

// Connect only to the enrolled local engine. Do not send bytes before
// checking socket credentials. One command per connection, exact replies.
func exchange(ctx context.Context, p policy, r io.Reader) error {
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() != nil {
		return denied
	}
	var dial net.Dialer
	stream, e := dial.DialContext(ctx, "unix", p.Socket)
	if e != nil {
		return denied
	}
	defer stream.Close()
	if stream.SetDeadline(deadline) != nil {
		return denied
	}
	fd, e := stream.(*net.UnixConn).SyscallConn()
	if e != nil {
		return denied
	}
	var cred *unix.Ucred
	if fd.Control(func(f uintptr) { cred, e = unix.GetsockoptUcred(int(f), unix.SOL_SOCKET, unix.SO_PEERCRED) }) != nil || e != nil || cred == nil || cred.Uid != p.UID {
		return denied
	}
	return protocol(stream, p, r)
}

func clamScan(ctx context.Context, p policy, r io.Reader) error {
	if r == nil || exchange(ctx, p, nil) != nil || exchange(ctx, p, r) != nil || exchange(ctx, p, nil) != nil {
		return denied
	}
	return nil
}
