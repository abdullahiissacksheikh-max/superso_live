//go:build linux

package guestbridge

import (
	"context"
	"crypto/ed25519"
	"golang.org/x/sys/unix"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	runtime "superso.io/core/internal/modules/functions/runtime"
	"sync"
	"syscall"
	"time"
)

// fixedFile rejects writable, non-root, symlinked or multiply linked trusted
// image files. A read-only root mount is additionally required by guestBoot.
func fixedFile(path string, max int64) ([]byte, error) {
	fd, e := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if e != nil {
		return nil, ErrUnavailable
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&0022 != 0 || st.Uid != 0 || st.Nlink != 1 || st.Size < 1 || st.Size > max {
		return nil, ErrUnavailable
	}
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil || int64(len(b)) > max {
		return nil, ErrUnavailable
	}
	return b, nil
}
func guestBoot() (BootProfile, error) {
	var p BootProfile
	if os.Getuid() != 10000 || os.Geteuid() != 10000 {
		return p, ErrUnavailable
	}
	n, e := unix.PrctlRetInt(unix.PR_GET_NO_NEW_PRIVS, 0, 0, 0, 0)
	if e != nil || n != 1 {
		return p, ErrUnavailable
	}
	// The agent is never safe as a host-side process. Verify the actual vsock CID.

	// Binding an exact nonlocal CID is rejected by AF_VSOCK. This check works
	// after the init UID drop without granting access to root-owned /dev/vsock.
	fd, e := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if e != nil {
		return p, ErrUnavailable
	}
	e = unix.Bind(fd, &unix.SockaddrVM{CID: 3, Port: unix.VMADDR_PORT_ANY})
	sa, se := unix.Getsockname(fd)
	unix.Close(fd)
	local, ok := sa.(*unix.SockaddrVM)
	if e != nil || se != nil || !ok || local.CID != 3 {
		return p, ErrUnavailable
	}

	mounts, e := os.ReadFile("/proc/self/mountinfo")
	if e != nil || len(mounts) > 1<<20 {
		return p, ErrUnavailable
	}
	rootRO, appRO, workspaceRW := false, false, false
	for _, line := range strings.Split(string(mounts), "\n") {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		ro := false
		for _, flag := range strings.Split(f[5], ",") {
			if flag == "ro" {
				ro = true
			}
		}
		if f[4] == "/" {
			rootRO = ro
		}
		if f[4] == "/app" {
			appRO = ro
		}
		if f[4] == "/workspace" && !ro {
			for i, k := range f {
				if k == "-" && i+2 < len(f) && f[i+1] == "ext4" && f[i+2] == "/dev/vdb" {
					workspaceRW = true
				}
			}
		}
	}
	if !rootRO {
		return p, ErrUnavailable
	}
	key, e := fixedFile("/superso/boot-authority.pub", 32)
	if e != nil || len(key) != ed25519.PublicKeySize {
		return p, ErrUnavailable
	}
	cmdline, e := os.ReadFile("/proc/cmdline")
	if e != nil {
		return p, ErrUnavailable
	}
	p, e = poolProfile(cmdline, key, time.Now(), fixedFile)
	if e != nil {
		return p, e
	}
	path, want := "/superso/adapter", p.AdapterSHA256
	if p.Kind == "build" {
		if !workspaceRW {
			return p, ErrUnavailable
		}
		path, want = "/superso/builder", p.BuilderSHA256
	} else if !appRO {
		return p, ErrUnavailable
	}
	executable, e := fixedFile(path, 64<<20)
	if e != nil || sha(executable) != want {
		return p, ErrUnavailable
	}

	return p, nil
}

type vsockConn struct{ f *os.File }

func (c *vsockConn) Read(p []byte) (int, error)         { return c.f.Read(p) }
func (c *vsockConn) Write(p []byte) (int, error)        { return c.f.Write(p) }
func (c *vsockConn) Close() error                       { return c.f.Close() }
func (c *vsockConn) SetDeadline(t time.Time) error      { return c.f.SetDeadline(t) }
func (c *vsockConn) SetReadDeadline(t time.Time) error  { return c.f.SetReadDeadline(t) }
func (c *vsockConn) SetWriteDeadline(t time.Time) error { return c.f.SetWriteDeadline(t) }
func (c *vsockConn) LocalAddr() net.Addr                { return vsockAddr("guest:3") }
func (c *vsockConn) RemoteAddr() net.Addr               { return vsockAddr("host:2") }

type vsockAddr string

func (v vsockAddr) Network() string { return "vsock" }
func (v vsockAddr) String() string  { return string(v) }
func (c *vsockConn) CloseWrite() error {
	sc, e := c.f.SyscallConn()
	if e != nil {
		return e
	}
	var se error
	e = sc.Control(func(fd uintptr) { se = unix.Shutdown(int(fd), unix.SHUT_WR) })
	if e != nil {
		return e
	}
	return se
}

type vsockListener struct{ fd int }

func listenHost(port uint32) (*vsockListener, error) {
	if port != responsePort && port != Port && port != SourcePort && port != BrokerPort && port != ArtifactPort {
		return nil, ErrUnavailable
	}
	fd, e := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, 0)
	if e != nil {
		return nil, ErrUnavailable
	}
	if unix.Bind(fd, &unix.SockaddrVM{CID: 3, Port: port}) != nil || unix.Listen(fd, 1) != nil {
		unix.Close(fd)
		return nil, ErrUnavailable
	}
	return &vsockListener{fd}, nil
}
func (l *vsockListener) close() { _ = unix.Close(l.fd) }
func (l *vsockListener) accept(ctx context.Context) (ControlConn, error) {
	deadline := time.Now().Add(30 * time.Second)
	for ctx.Err() == nil && time.Now().Before(deadline) {
		n, sa, e := unix.Accept4(l.fd, unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK)
		if e == unix.EAGAIN || e == unix.EWOULDBLOCK || e == unix.EINTR {
			_, _ = unix.Poll([]unix.PollFd{{Fd: int32(l.fd), Events: unix.POLLIN}}, 100)
			continue
		}
		if e != nil {
			return nil, ErrUnavailable
		}
		peer, ok := sa.(*unix.SockaddrVM)
		if !ok || peer.CID != unix.VMADDR_CID_HOST {
			unix.Close(n)
			return nil, ErrUnavailable
		}
		return &vsockConn{os.NewFile(uintptr(n), "guest-private-vsock")}, nil
	}
	return nil, ErrUnavailable
}

type fixedRunner struct {
	source   *vsockListener
	transfer *buildTransfer
}
type buildTransfer struct {
	deadline time.Time
	size     int64
}

func (t buildTransfer) send(ctx context.Context, l *vsockListener) error {
	ctx, cancel := context.WithDeadline(ctx, t.deadline)
	defer cancel()
	c, err := l.accept(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if c.SetDeadline(t.deadline) != nil {
		return ErrUnavailable
	}
	root, err := os.OpenRoot("/workspace")
	if err != nil {
		return ErrUnavailable
	}
	defer root.Close()
	f, err := root.OpenFile("output/artifact.zip", os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return ErrUnavailable
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() != t.size {
		return ErrUnavailable
	}
	if _, err = io.CopyN(c, f, t.size); err != nil {
		return ErrUnavailable
	}
	return c.CloseWrite()
}

func (r fixedRunner) run(ctx context.Context, a Assignment, stdout, stderr io.Writer) ([]byte, error) {
	return r.runOriginal(ctx, a, nil, stdout, stderr)
}

func (r fixedRunner) runOriginal(ctx context.Context, a Assignment, originalSigned []byte, stdout, stderr io.Writer) ([]byte, error) {
	// Recheck image trust at the launch boundary, not just before accepting a peer.
	p, e := guestBoot()
	if e != nil || p.AdapterSHA256 != a.Binding.AdapterSHA256 || p.RuntimeKey != a.Binding.RuntimeKey || p.Kind != a.Binding.Kind || p.BuilderSHA256 != a.Binding.BuilderSHA256 {
		return nil, ErrUnavailable
	}
	if p.Kind == "build" {
		if r.source == nil {
			return nil, ErrUnavailable
		}
		conn, e := r.source.accept(ctx)
		if e != nil {
			return nil, e
		}
		if e = receiveBuildSource(ctx, conn, a, p.assignmentKeys(), guestSourceStager{}); e != nil {
			return nil, e
		}
	}
	inputR, inputW, e := os.Pipe()
	if e != nil {
		return nil, e
	}
	defer inputR.Close()
	defer inputW.Close()
	outputR, outputW, e := os.Pipe()
	if e != nil {
		return nil, e
	}
	defer outputR.Close()
	defer outputW.Close()
	path, args, e := fixedCommand(p)
	if e != nil {
		return nil, e
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = "/app"
	if p.Kind == "build" {
		cmd.Dir = "/workspace"
	}

	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent"}
	cmd.ExtraFiles = []*os.File{inputR, outputW}
	var pipes *servicePipes
	var assignmentR, assignmentW *os.File
	if p.Kind == "build" {
		if _, e = VerifyBuilderAssignment(originalSigned, a.Request, p, time.Now()); e != nil {
			return nil, e
		}
		assignmentR, assignmentW, e = os.Pipe()
		if e != nil {
			return nil, e
		}
		defer assignmentR.Close()
		defer assignmentW.Close()
		cmd.ExtraFiles = append(cmd.ExtraFiles, assignmentR)
	}
	if p.Kind == "execution" {
		if r.source == nil {
			return nil, ErrUnavailable
		}
		conn, err := r.source.accept(ctx)
		if err != nil {
			return nil, ErrUnavailable
		}
		defer conn.Close()
		if a.Binding.SettingsSHA256 == "" {
			return nil, ErrUnavailable
		}
		{
			var fs unix.Statfs_t
			if unix.Statfs("/run/superso", &fs) != nil || fs.Type != unix.TMPFS_MAGIC {
				return nil, ErrUnavailable
			}
			root, e := os.OpenRoot("/run/superso")
			if e != nil {
				return nil, ErrUnavailable
			}
			e = boundedSettings(ctx, conn, a.Binding, root)
			root.Close()
			if e != nil || ctx.Err() != nil {
				return nil, ErrUnavailable
			}
		}
		if p.BrokerPipes {
			pipes, e = pipeService(conn)
			if e != nil {
				return nil, e
			}
			defer pipes.close()
			cmd.ExtraFiles = append(cmd.ExtraFiles, pipes.reply, pipes.request)
		} else {
			socket, ok := conn.(*vsockConn)
			if !ok || unix.SetNonblock(int(socket.f.Fd()), false) != nil {
				return nil, ErrUnavailable
			}
			cmd.ExtraFiles = append(cmd.ExtraFiles, socket.f)
		}
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	if pipes != nil {
		pipes.releaseChild()
	}
	inputR.Close()
	outputW.Close()
	if assignmentR != nil {
		assignmentR.Close()
	}
	// Closing descriptors interrupts inherited-writer hangs as well as read waits.
	stop := context.AfterFunc(ctx, func() {
		inputW.Close()
		outputR.Close()
		if assignmentW != nil {
			assignmentW.Close()
		}
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	})
	defer stop()
	var wg sync.WaitGroup
	wg.Add(1)
	var writeErr error
	go func() {
		defer wg.Done()
		writeErr = runtime.WriteFrame(inputW, a.Request)
		inputW.Close()
		if assignmentW != nil {
			if writeErr == nil {
				writeErr = runtime.WriteFrame(assignmentW, originalSigned)
			}
			assignmentW.Close()
		}
	}()
	result, readErr := runtime.ReadFrame(outputR)
	if readErr != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	waitErr := cmd.Wait()
	wg.Wait()
	// A descendant surviving the trusted adapter is never reusable state.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if readErr != nil || writeErr != nil || waitErr != nil || ctx.Err() != nil {
		return nil, ErrProtocol
	}
	if p.Kind == "build" && r.transfer != nil {
		if q, err := report(result); err == nil {
			*r.transfer = buildTransfer{a.Binding.Deadline, q.Size}
		}
	}
	return result, nil
}

// RunGuest is image-only. It accepts a single hostCID2 assignment and runs one fixed
// trusted adapter. There is no arbitrary command option or host execution path.
func RunGuest(ctx context.Context) error {
	p, e := guestBoot()
	if e != nil {
		return e
	}
	var source *vsockListener
	if p.Kind == "build" || p.Kind == "execution" {
		port := SourcePort
		if p.Kind == "execution" {
			port = BrokerPort
		}
		source, e = listenHost(port)
		if e != nil {
			return e
		}
		defer source.close()
	}
	reply, e := listenHost(responsePort)
	if e != nil {
		return e
	}
	defer reply.close()
	control, e := listenHost(Port)
	if e != nil {
		return e
	}
	defer control.close()
	conn, e := control.accept(ctx)
	if e != nil {
		return e
	}
	defer conn.Close()
	out, e := reply.accept(ctx)
	if e != nil {
		return e
	}
	defer out.Close()
	var transfer buildTransfer
	var l *vsockListener
	if p.Kind == "build" {
		l, e = listenHost(ArtifactPort)
		if e != nil {
			return e
		}
		defer l.close()
	}
	if e = serve(ctx, &directional{ControlConn: conn, out: out}, p, fixedRunner{source: source, transfer: &transfer}); e != nil {
		return e
	}
	// Complete the return stream before the host opens the artifact lane.
	if err := out.Close(); err != nil {
		return ErrUnavailable
	}
	if transfer.size > 0 {
		return transfer.send(ctx, l)
	}
	return nil
}
