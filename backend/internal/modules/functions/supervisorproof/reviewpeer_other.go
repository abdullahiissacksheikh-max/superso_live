//go:build !linux

package supervisorproof

import "net"

func ReviewPeer(*net.UnixConn, uint32) bool { return false }
