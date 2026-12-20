//go:build linux

package guestbridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// openDirectory walks only real directories, without following path components.
func openDirectory(path string) (int, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return -1, ErrUnavailable
	}
	fd, e := unix.Open("/", unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY, 0)
	if e != nil {
		return -1, e
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if part == "" {
			continue
		}
		next, e := unix.Openat(fd, part, unix.O_PATH|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
		unix.Close(fd)
		if e != nil {
			return -1, e
		}
		fd = next
	}
	return fd, nil
}

// Use only the enrolled VMM filesystem credentials on a dedicated thread.
// Never grant ptrace access or return this thread to the Go scheduler.
func withVMFiles(p VMEndpoint, fn func() error) error {
	if p.UID == 0 || p.GID == 0 || p.UID == ^uint32(0) || p.GID == ^uint32(0) {
		return ErrUnavailable
	}
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		// A locked goroutine exiting retires the OS thread, including on partial failure.
		if _, e := unix.SetfsgidRetGid(int(p.GID)); e != nil {
			done <- ErrUnavailable
			return
		}
		if _, e := unix.SetfsuidRetUid(int(p.UID)); e != nil {
			done <- ErrUnavailable
			return
		}
		gid, ge := unix.SetfsgidRetGid(-1)
		uid, ue := unix.SetfsuidRetUid(-1)
		if ge != nil || ue != nil || gid != int(p.GID) || uid != int(p.UID) {
			done <- ErrUnavailable
			return
		}
		done <- fn()
	}()
	return <-done
}

func procIdentity(p VMEndpoint) error {
	if p.PID < 1 || p.UID == 0 || p.GID == 0 || p.StartTime == "" || p.Cgroup == "" || len(p.Cgroup) > 4096 || !digest(p.ExecutableSHA256) {
		return ErrUnavailable
	}
	base := "/proc/" + strconv.Itoa(p.PID)
	stat, e := os.ReadFile(base + "/stat")
	if e != nil {
		return ErrUnavailable
	}
	at := strings.LastIndexByte(string(stat), ')')
	if at < 0 {
		return ErrUnavailable
	}
	fields := strings.Fields(string(stat[at+1:]))
	if len(fields) < 20 || fields[19] != p.StartTime {
		return ErrUnavailable
	}
	cg, e := os.ReadFile(base + "/cgroup")
	if e != nil || len(cg) > 4096 || string(cg) != p.Cgroup {
		return ErrUnavailable
	}
	var f *os.File
	e = withVMFiles(p, func() error {
		var err error
		f, err = os.Open(base + "/exe")
		return err
	})
	if e != nil {
		return ErrUnavailable
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, 64<<20+1))
	if e != nil || n > 64<<20 || hex.EncodeToString(h.Sum(nil)) != p.ExecutableSHA256 {
		return ErrUnavailable
	}

	// Pin process incarnation across the executable/cgroup inspection as well.
	again, e := os.ReadFile(base + "/stat")
	if e != nil {
		return ErrUnavailable
	}
	end := strings.LastIndexByte(string(again), ')')
	if end < 0 {
		return ErrUnavailable
	}
	af := strings.Fields(string(again[end+1:]))
	if len(af) < 20 || af[19] != p.StartTime {
		return ErrUnavailable
	}
	return nil
}
func (n *NativeConnector) Connect(ctx context.Context, b Binding) (ControlConn, error) {
	// Jailer creates the UDS before the guest can listen. Retry only the
	// initial handshake, never a write of a signed assignment.
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for startup.Err() == nil {
		c, err := n.connect(startup, b, Port)
		if err == nil {
			// Never retry the second handshake against another incarnation.
			reply, err := n.connect(startup, b, responsePort)
			if err != nil {
				c.Close()
				return nil, ErrUnavailable
			}
			return &directional{ControlConn: reply, out: c}, nil
		}
		select {
		case <-startup.Done():
			return nil, ErrUnavailable
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil, ErrUnavailable
}
func (n *NativeConnector) ConnectArtifact(ctx context.Context, b Binding) (ControlConn, error) {
	if b.Kind != "build" {
		return nil, ErrUnavailable
	}
	return n.connect(ctx, b, ArtifactPort)
}
func (n *NativeConnector) ConnectBroker(ctx context.Context, b Binding) (ControlConn, error) {
	if b.Kind != "execution" {
		return nil, ErrUnavailable
	}
	return n.connect(ctx, b, BrokerPort)
}
func (n *NativeConnector) ConnectSource(ctx context.Context, b Binding) (ControlConn, error) {
	if b.Kind != "build" {
		return nil, ErrUnavailable
	}
	return n.connect(ctx, b, SourcePort)
}

// Resolve the last component relative to a pinned directory. A VMM-owned
// directory may be mode 0700. Never change its permissions for observation.
func socketStat(p VMEndpoint, fd int, st *unix.Stat_t) error {
	var dir unix.Stat_t
	if unix.Fstat(fd, &dir) != nil || dir.Mode&0777 != 0700 {
		return ErrUnavailable
	}
	read := func() error { return unix.Fstatat(fd, "control.vsock", st, unix.AT_SYMLINK_NOFOLLOW) }
	if dir.Uid == 0 {
		return read()
	}
	if dir.Uid != p.UID {
		return ErrUnavailable
	}
	return withVMFiles(p, read)
}
func SocketReady(dir string, uid, gid uint32) bool {
	fd, e := openDirectory(dir)
	if e != nil {
		return false
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	return socketStat(VMEndpoint{UID: uid, GID: gid}, fd, &st) == nil && st.Mode&unix.S_IFMT == unix.S_IFSOCK && st.Uid == uid && st.Mode&0007 == 0
}

func (n *NativeConnector) connect(ctx context.Context, b Binding, port uint32) (ControlConn, error) {
	if port != responsePort && port != Port && port != SourcePort && port != BrokerPort && port != ArtifactPort {
		return nil, ErrUnavailable
	}
	if n == nil || b.validate(time.Now()) != nil || procIdentity(n.Endpoint) != nil {
		return nil, ErrUnavailable
	}
	p := n.Endpoint
	bound, _ := json.Marshal(b)
	if !digest(p.BindingSHA256) || sha(bound) != p.BindingSHA256 {
		return nil, ErrUnavailable
	}
	fd, e := openDirectory(p.Directory)
	if e != nil {
		return nil, ErrUnavailable
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&0777 != 0700 || (st.Uid != 0 && st.Uid != p.UID) {
		return nil, ErrUnavailable
	}
	var before unix.Stat_t
	if socketStat(p, fd, &before) != nil || before.Mode&unix.S_IFMT != unix.S_IFSOCK || before.Uid != p.UID || before.Mode&0007 != 0 {
		return nil, ErrUnavailable
	}
	raw, e := dialPinned(ctx, p, fd, before)
	if e != nil {
		return nil, ErrUnavailable
	}
	ok := false
	defer func() {
		if !ok {
			raw.Close()
		}
	}()
	conn, okType := raw.(*net.UnixConn)
	if !okType {
		return nil, ErrUnavailable
	}
	if conn.SetDeadline(b.Deadline) != nil {
		return nil, ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	sc, e := conn.SyscallConn()
	if e != nil {
		return nil, ErrUnavailable
	}
	var cred *unix.Ucred
	var ce error
	if sc.Control(func(s uintptr) { cred, ce = unix.GetsockoptUcred(int(s), unix.SOL_SOCKET, unix.SO_PEERCRED) }) != nil || ce != nil || cred == nil || int(cred.Pid) != p.PID || cred.Uid != p.UID || cred.Gid != p.GID {
		return nil, ErrUnavailable
	}
	var after unix.Stat_t
	if socketStat(p, fd, &after) != nil || before.Ino != after.Ino || before.Dev != after.Dev || procIdentity(p) != nil {
		return nil, ErrUnavailable
	}
	if _, e = io.WriteString(conn, fmt.Sprintf("CONNECT %d\n", port)); e != nil {
		return nil, ErrUnavailable
	}
	// The returned port is allocated to the HOST end, not the guest port.
	if readConnectAck(conn) != nil || ctx.Err() != nil {
		return nil, ErrUnavailable
	}

	ok = true
	return conn, nil
}

func dialPinned(ctx context.Context, p VMEndpoint, fd int, before unix.Stat_t) (net.Conn, error) {
	var dir unix.Stat_t
	if unix.Fstat(fd, &dir) != nil || dir.Mode&0777 != 0700 || (dir.Uid != 0 && dir.Uid != p.UID) {
		return nil, ErrUnavailable
	}
	var sock int
	pin := func() error {
		var err error
		sock, err = unix.Openat(fd, "control.vsock", unix.O_PATH|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		return err
	}
	var e error
	if dir.Uid == 0 {
		e = pin()
	} else {
		e = withVMFiles(p, pin)
	}
	if e != nil {
		return nil, ErrUnavailable
	}
	defer unix.Close(sock)
	var pinned unix.Stat_t
	if unix.Fstat(sock, &pinned) != nil || pinned.Ino != before.Ino || pinned.Dev != before.Dev {
		return nil, ErrUnavailable
	}
	var raw net.Conn
	e = withVMFiles(p, func() error {
		var d net.Dialer
		var err error
		raw, err = d.DialContext(ctx, "unix", fmt.Sprintf("/proc/thread-self/fd/%d", sock))
		return err
	})
	if e != nil {
		return nil, ErrUnavailable
	}
	return raw, nil
}
