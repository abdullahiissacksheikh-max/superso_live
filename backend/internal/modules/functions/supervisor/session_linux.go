//go:build linux

package supervisor

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"syscall"
	"time"
)

// Session owns exactly one foreground VMM. The process and the jail are
// reaped before Stop releases the local slot. No process is adopted by name.
type Session struct {
	VMID                                            string
	Connector                                       *g.NativeConnector
	cancel                                          context.CancelFunc
	done                                            chan struct{}
	clean                                           bool
	DurationMS, CPUMS, PeakMemoryBytes, ColdStartMS int64
}

func (v *Session) Stop(ctx context.Context, _ g.Binding) error {
	v.cancel()
	select {
	case <-ctx.Done():
		return g.ErrStopped
	case <-v.done:
	}
	if !v.clean {
		return g.ErrStopped
	}
	return nil
}
func CheckHost(receipt SignedQualification, c Config) (Qualification, error) {
	if !hostLayout(c) {
		return Qualification{}, ErrUnqualified
	}
	h, err := ProbeLocal()
	if err != nil {
		return Qualification{}, ErrUnqualified
	}
	return verifyQualification(receipt, c.QualificationKey, h, time.Now())
}

func (s *Supervisor) Start(ctx context.Context, receipt SignedQualification, r Request, b g.Binding) (*Session, error) {
	q, err := CheckHost(receipt, s.config)
	if err != nil || q.RootFSSHA256 != b.ImageSHA256 || q.AdapterSHA256 != b.AdapterSHA256 || q.RuntimeKey != b.RuntimeKey || r.RequestSHA256 != b.RequestSHA256 || r.JobID != b.JobID || r.LeaseID != b.LeaseID {
		return nil, ErrNotStarted
	}
	raw, _ := json.Marshal(b)
	ctx, cancel := context.WithCancel(ctx)
	v := &Session{cancel: cancel, done: make(chan struct{})}
	ready := make(chan struct{})
	owner := *s
	var dir string
	// invoked is written only by the Run goroutine before any process can
	// exist and read only after v.done is closed (happens-after).
	invoked := false
	owner.launch = func(ctx context.Context, p Plan) (out Observation, err error) {
		invoked = true
		layout, err := bindNative(&p)
		if err != nil {
			return Observation{}, ErrUnqualified
		}
		defer func() {
			if *p.retain || layout.close() != nil {
				*p.retain = true
				v.clean = false
				err = ErrUnqualified
			}
		}()
		dir = p.Directory
		v.VMID = p.ID
		cmd := exec.Command(p.Executable, p.Arguments...)
		cmd.Dir = dir
		cmd.Env = []string{}
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		started := time.Now()
		if err := cmd.Start(); err != nil {
			return Observation{}, err
		}
		exited := make(chan struct{})
		go func() { defer close(exited); _ = cmd.Wait() }()
		expectedGroup := layout.group
		defer func() {
			if !*p.retain && !reap(exited, func() error { return layout.stop(cmd.Process) }, 2*time.Second) {
				*p.retain = true
			}
		}()
		jail := filepath.Join(dir, "jails", "firecracker", p.ID, "root")
		proc := "/proc/" + strconv.Itoa(cmd.Process.Pid)
		tick := time.NewTicker(15 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return Observation{}, ctx.Err()
			case <-exited:
				return Observation{}, ErrUnqualified
			case <-tick.C:
			}
			if !g.SocketReady(jail, s.config.UID, s.config.GID) {
				continue
			}
			stat, e := os.ReadFile(proc + "/stat")
			if e != nil {
				return Observation{}, ErrUnqualified
			}
			fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
			group, e := os.ReadFile(proc + "/cgroup")
			if e != nil || len(fields) < 20 || !strings.HasPrefix(string(group), "0::/") || !strings.HasSuffix(string(group), "/"+p.ID+"\n") {
				return Observation{}, ErrUnqualified
			}
			cg := filepath.Join("/sys/fs/cgroup", strings.TrimSpace(string(group[3:])))
			if cg != expectedGroup || string(group) != "0::"+strings.TrimPrefix(expectedGroup, "/sys/fs/cgroup")+"\n" || !layout.matches(cmd.Process.Pid) {
				return Observation{}, ErrUnqualified
			}
			v.Connector = &g.NativeConnector{Endpoint: g.VMEndpoint{BindingSHA256: artifact.Digest(raw), Directory: jail, PID: cmd.Process.Pid, UID: s.config.UID, GID: s.config.GID, StartTime: fields[19], Cgroup: string(group), ExecutableSHA256: q.FirecrackerSHA256}}
			v.ColdStartMS = time.Since(started).Milliseconds()
			close(ready)
			select {
			case <-ctx.Done():
				if !reap(exited, func() error { return layout.stop(cmd.Process) }, 2*time.Second) {
					*p.retain = true
					return Observation{}, ErrUnqualified
				}
			case <-exited:
			}
			v.DurationMS = time.Since(started).Milliseconds()
			// A teardown receipt requires a quiescent cgroup and measured usage.
			if !layout.matches(0) {
				return Observation{}, ErrUnqualified
			}
			mem, em := os.ReadFile(filepath.Join(cg, "memory.peak"))
			cpu, ec := os.ReadFile(filepath.Join(cg, "cpu.stat"))
			peak, ep := strconv.ParseInt(strings.TrimSpace(string(mem)), 10, 64)
			usage := strings.Fields(string(cpu))
			if em != nil || ec != nil || ep != nil || peak <= 0 || len(usage) < 2 || usage[0] != "usage_usec" {
				return Observation{}, ErrUnqualified
			}
			micros, e := strconv.ParseInt(usage[1], 10, 64)
			if e != nil || micros < 0 {
				return Observation{}, ErrUnqualified
			}
			v.CPUMS = (micros + 999) / 1000
			v.PeakMemoryBytes = peak
			v.clean = true
			return Observation{}, nil
		}
	}
	go func() {
		defer close(v.done)
		_, _ = owner.Run(ctx, receipt, r)
		if _, err := os.Lstat(dir); dir == "" || !os.IsNotExist(err) {
			v.clean = false
		}
	}()
	select {
	case <-ready:
		return v, nil
	case <-v.done:
		cancel()
		if !invoked {
			return nil, ErrNotStarted // Run failed before the launch step
		}
		return nil, ErrUnqualified
	case <-ctx.Done():
		cancel()
		<-v.done
		return nil, ctx.Err()
	}
}
