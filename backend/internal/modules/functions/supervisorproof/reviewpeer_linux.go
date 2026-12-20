package supervisorproof

import (
	"golang.org/x/sys/unix"
	"net"
)

func ReviewPeer(c *net.UnixConn, uid uint32) bool {
	fd, e := c.SyscallConn()
	if e != nil {
		return false
	}
	var cred *unix.Ucred
	var err error
	e = fd.Control(func(v uintptr) { cred, err = unix.GetsockoptUcred(int(v), unix.SOL_SOCKET, unix.SO_PEERCRED) })
	return e == nil && err == nil && cred != nil && cred.Pid > 0 && cred.Uid == uid
}
