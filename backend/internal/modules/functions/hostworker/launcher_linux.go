//go:build linux

package hostworker

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/sys/unix"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/guestbridge"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	"superso.io/core/internal/modules/functions/launch"
	s "superso.io/core/internal/modules/functions/supervisor"
	"superso.io/core/internal/modules/functions/workerconfig"
)

func socket(uid uint32) string {
	return "/run/sfn-launch-" + strconv.FormatUint(uint64(uid), 10) + "/control"
}
func peerUID(c *net.UnixConn, uid uint32) bool {
	raw, e := c.SyscallConn()
	if e != nil {
		return false
	}
	ok := false
	return raw.Control(func(fd uintptr) {
		peer, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		ok = e == nil && peer != nil && peer.Uid == uid
	}) == nil && ok
}
func approvalID(a workerconfig.PoolApproval) string {
	data, _ := json.Marshal(a)
	return artifact.Digest(data)
}
func trustedDirectory(path string, perm uint32) bool {
	real, e := filepath.EvalSymlinks(path)
	if e != nil || real != path {
		return false
	}
	for dir := path; ; dir = filepath.Dir(dir) {
		var st unix.Stat_t
		if unix.Lstat(dir, &st) != nil || st.Uid != 0 || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&0022 != 0 || dir == path && st.Mode&07777 != perm {
			return false
		}
		if dir == "/" {
			return true
		}
	}
}

// ServeLauncher accepts a single worker UID. The signed configuration comes
// from the launcher's own root, never from the socket. The only commands are
// a signed launch, the four fixed guest ports and stop.
func ServeLauncher(parent context.Context, uid uint32) error {
	a, e := workerconfig.LoadLauncher(uid)
	if e != nil {
		return denied
	}
	var observation *observer
	if a.Observation != nil {
		location := obs.Directory(a.Observation.Deployment)
		if !trustedDirectory(location, 02750) {
			return denied
		}
		key, e := workerconfig.LauncherObservationKey(a)
		if e != nil {
			return denied
		}
		defer clear(key)
		store, e := obs.OpenDirectory(a.Observation.Deployment, a.Observation.ReaderGID)
		if e != nil {
			return denied
		}
		defer store.Close()
		observation = &observer{store, key}
	}
	path := socket(uid)
	if !trustedDirectory(filepath.Dir(path), 0711) || !trustedDirectory(a.AssetRoot, 0700) || !trustedDirectory(a.WorkRoot, 0700) {
		return denied
	}
	var fs unix.Statfs_t
	if unix.Statfs(a.WorkRoot, &fs) != nil || fs.Type != unix.TMPFS_MAGIC || fs.Flags&unix.ST_NOEXEC != 0 {
		return denied
	}
	cfg := s.Config{Stage: a.Stage, LauncherUID: uid, AssetRoot: a.AssetRoot, WorkRoot: a.WorkRoot, UID: a.UID, GID: a.GID, QualificationKey: a.QualificationKey, ArtifactKeys: a.ArtifactKeys}
	q, e := s.CheckHost(a.Receipt, cfg)
	if e != nil || q.Pool != a.Pool || q.RuntimeKey != a.Runtime || q.ExpiresAt.Before(a.ExpiresAt) {
		return denied
	}
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return denied
	}
	defer l.Close()
	if os.Chmod(path, 0600) != nil || os.Chown(path, int(uid), -1) != nil {
		return denied
	}
	ctx, cancel := context.WithDeadline(parent, a.ExpiresAt)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	for ctx.Err() == nil {
		c, e := l.AcceptUnix()
		if e != nil {
			break
		}
		if peerUID(c, uid) {
			interrupt := context.AfterFunc(ctx, func() { c.Close() })
			err := serveSlot(ctx, c, a, cfg, observation)
			interrupt()
			c.Close()
			if err != nil {
				return denied
			}
		} else {
			c.Close()
		}
	}
	if parent.Err() != nil {
		return nil
	}
	return denied
}

type challengeGuard struct {
	checks int
	c      *net.UnixConn
	a      workerconfig.PoolApproval
	packet launch.Packet
}

func (h *challengeGuard) CheckCurrent(ctx context.Context, v s.LaunchBinding) error {
	r := h.packet.Request
	if ctx.Err() != nil || v.JobID != r.JobID || v.LeaseID != r.LeaseID || v.Generation != r.Generation || v.PolicyEpoch != r.PolicyEpoch || v.RequestSHA256 != r.RequestSHA256 || v.Limits != r.Limits {
		return denied
	}
	h.checks++
	if h.checks > 2 {
		return denied
	}
	nonce := make([]byte, 32)
	request := launch.Challenge{Random: nonce, Seal: h.packet.Seal, Final: h.checks == 2}
	var confirm launch.Confirmation
	end := time.Now().Add(3 * time.Second)
	if _, e := rand.Read(nonce); e != nil || h.c.SetDeadline(end) != nil || writeFrame(h.c, nonce) != nil || readFrame(h.c, &confirm) != nil || !time.Now().Before(end) || ctx.Err() != nil || !confirm.Valid(h.a.AssignmentKeys, r.JobID, r.LeaseID, r.Generation, r.PolicyEpoch, h.a.CertificateSHA256, request.Digest()) {
		return denied
	}
	return h.c.SetDeadline(r.Limits.Deadline)
}

type ticket struct {
	Packet launch.Packet
	Size   int64
}

func serveSlot(ctx context.Context, c *net.UnixConn, a workerconfig.PoolApproval, cfg s.Config, observation *observer) error {
	if c.SetDeadline(time.Now().Add(20*time.Second)) != nil || writeFrame(c, approvalID(a)) != nil {
		return nil
	}
	var t ticket
	if readFrame(c, &t) != nil {
		return nil
	} // check-only or empty queue
	defer clear(t.Packet.Signed.Payload)
	b, e := t.Packet.Verify(a.AssignmentKeys)
	if e != nil || b.Kind != a.Pool || b.RuntimeKey != a.Runtime || b.Deadline.After(a.ExpiresAt) || c.SetDeadline(b.Deadline) != nil {
		return denied
	}
	// P6: never launch an assignment that already has a stop record, so a
	// NotStarted record can never stand for a guest that ran afterwards.
	// Recorded/started guard, sealed lease expiry (N1), then the signed launch
	// marker: all before every step that could create a guest.
	if observation.begin(a, b, t.Packet, time.Now()) != nil {
		return denied
	}
	// Until Start may have created a process, every failure below records a
	// NotStarted stop (no VM, zero usage) for automatic WORKER_LOST recovery.
	launched := false
	defer func() {
		if !launched {
			_ = observation.notStarted(a, b, t.Packet.Request)
		}
	}()
	if _, err := s.CheckHost(a.Receipt, cfg); err != nil {
		return denied
	}
	if b.Kind != "build" {
		if t.Size < 1 || t.Size > artifact.MaxArtifactBytes {
			return denied
		}
		dir, e := os.MkdirTemp(cfg.WorkRoot, "assigned-")
		if e != nil {
			return denied
		}
		defer os.RemoveAll(dir)
		cfg.ApplicationRoot = dir
		store, e := artifact.OpenStore(dir)
		if e != nil {
			return denied
		}
		defer store.Close()
		r := &io.LimitedReader{R: c, N: t.Size}
		if store.Put(r, b.ApplicationSHA256) != nil || r.N != 0 {
			return denied
		}
	} else if t.Size != 0 {
		return denied
	}
	// Keep authority tied to worker liveness even while Start or a guest
	// CONNECT is blocked and no handler is reading the command stream.
	ctx, release, err := watchPeer(ctx, c)
	if err != nil {
		return denied
	}
	defer release()
	cfg.CurrentLeaseGuard = &challengeGuard{c: c, a: a, packet: t.Packet}
	supervisor, e := s.New(cfg)
	if e != nil {
		return denied
	}
	launched = true
	vm, e := supervisor.Start(ctx, a.Receipt, t.Packet.Request, b)
	if e != nil {
		if errors.Is(e, s.ErrNotStarted) {
			launched = false
		}
		return denied
	}
	// The launcher's own cgroup observation survives loss of the worker
	// connection. A failed cleanup never produces even a partial receipt.
	var relay *drainRelay
	var usage measurements
	stopped := false
	stop := func() error {
		if stopped {
			return denied
		}
		stopped = true
		drain := relay.finish()
		if vm.Stop(context.Background(), b) != nil || cfg.ApplicationRoot != "" && os.RemoveAll(cfg.ApplicationRoot) != nil {
			return denied
		}
		usage = measurements{vm.DurationMS, vm.ColdStartMS, vm.CPUMS, vm.PeakMemoryBytes}
		return observation.record(a, b, t.Packet.Request, vm.VMID, usage, drain, relay != nil && relay.needsRedaction, relay != nil && relay.ready)
	}
	defer func() {
		if !stopped {
			_ = stop()
		}
	}()
	// A zero-length challenge means that both live authority checks succeeded.
	if c.SetDeadline(b.Deadline.Add(5*time.Second)) != nil || writeFrame(c, []byte{}) != nil {
		return denied
	}
	opened := map[byte]bool{}
	for {
		var cmd [1]byte
		if _, e := io.ReadFull(c, cmd[:]); e != nil || opened[cmd[0]] {
			return denied
		}
		opened[cmd[0]] = true
		var conn g.ControlConn
		switch cmd[0] {
		case 'C':
			conn, e = vm.Connector.Connect(ctx, b)
			// Always bridge the two pinned guest lanes to one private worker FD.
			// Receipt generation remains conditional on the enrolled observer.
			if e == nil {
				relay, conn, e = observeControl(ctx, conn, t.Packet.Signed, b, t.Packet.LogVariables)
			}
		case 'B':
			conn, e = vm.Connector.ConnectBroker(ctx, b)
		case 'S':
			conn, e = vm.Connector.ConnectSource(ctx, b)
		case 'A':
			conn, e = vm.Connector.ConnectArtifact(ctx, b)
		case 'X':
			if stop() != nil {
				return denied
			}
			return writeFrame(c, usage)
		default:
			return denied
		}
		if e != nil || passSocket(c, conn) != nil {
			return denied
		}
	}
}

// watchPeer never reads command bytes or rights. Control pins the descriptor
// during each nonblocking poll, including when the connection closes locally.
func watchPeer(parent context.Context, c *net.UnixConn) (context.Context, context.CancelFunc, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return nil, nil, denied
	}
	connected := func() bool {
		ok := false
		err := raw.Control(func(fd uintptr) {
			fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLRDHUP}}
			for {
				n, e := unix.Poll(fds, 0)
				if e == unix.EINTR {
					continue
				}
				ok = e == nil && n == 0
				return
			}
		})
		return err == nil && ok
	}
	if parent.Err() != nil || !connected() {
		return nil, nil, denied
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !connected() {
					cancel()
					c.Close()
					return
				}
			}
		}
	}()
	return ctx, func() { cancel(); <-done }, nil
}
