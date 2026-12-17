//go:build darwin || linux

package repository

import (
	"net"
	"os"
	"path/filepath"
	"syscall"
)

func socketOwner(path string, client bool) (int, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return -1, errWorker
	}
	dir := filepath.Dir(path)
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || st.Mode().Perm()&0027 != 0 {
		return -1, errWorker
	}
	owner := int(st.Sys().(*syscall.Stat_t).Uid)
	if client {
		file, err := os.Lstat(path)
		if err != nil || file.Mode()&os.ModeSocket == 0 || file.Mode().Perm() != 0660 || int(file.Sys().(*syscall.Stat_t).Uid) != owner {
			return -1, errWorker
		}
	}
	return owner, nil
}

func indexPeer(c *net.UnixConn, uid int) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	accepted := false
	return raw.Control(func(fd uintptr) { accepted = peerUID(int(fd)) == uid }) == nil && accepted
}
