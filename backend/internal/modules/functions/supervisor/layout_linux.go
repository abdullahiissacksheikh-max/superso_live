package supervisor

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strings"
)

// Write only to pre-existing kernel control files.
func setControl(path, v string) error {
	f, e := os.OpenFile(path, os.O_WRONLY|unix.O_NOFOLLOW, 0)
	if e != nil {
		return e
	}
	_, err := f.WriteString(v)
	if e = f.Close(); err != nil {
		return err
	}
	return e
}

func privateTmpfs(path string, device bool) bool {
	var st unix.Statfs_t
	if unix.Statfs(path, &st) != nil || st.Type != unix.TMPFS_MAGIC || st.Flags&unix.ST_NOSUID == 0 || (st.Flags&unix.ST_NODEV == 0) != device || (st.Flags&unix.ST_NOEXEC != 0) != device {
		return false
	}
	data, e := os.ReadFile("/proc/self/mountinfo")
	if e != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) < 10 || f[4] != path || f[len(f)-3] != "tmpfs" {
			continue
		}
		for _, flag := range f[6 : len(f)-4] {
			if strings.HasPrefix(flag, "shared:") {
				return false
			}
		}
		return strings.Contains(","+f[len(f)-1]+",", ",noswap,")
	}
	return false
}

func hostLayout(c Config) bool {
	raw, err := os.ReadFile("/proc/self/cgroup")
	unit, e := managerUnit(c.Stage, c.LauncherUID, string(raw))
	if err != nil || e != nil || !privateTmpfs(c.WorkRoot, false) {
		return false
	}
	parent := filepath.Join("/sys/fs/cgroup", unit)
	var fs unix.Statfs_t
	controllers, e := os.ReadFile(parent + "/cgroup.controllers")
	return e == nil && containsControllers(string(controllers)) && unix.Statfs(parent, &fs) == nil && fs.Type == unix.CGROUP2_SUPER_MAGIC && exactFile(parent+"/cgroup.procs", "")
}

func bindNative(p *Plan) (*nativeLayout, error) {
	raw, e := os.ReadFile("/proc/self/cgroup")
	if e != nil {
		return nil, ErrUnqualified
	}
	rel, e := delegatedGroup(p.stage, p.launcherUID, p.ID, string(raw))
	if e != nil || !privateTmpfs(filepath.Dir(p.Directory), false) {
		return nil, ErrUnqualified
	}
	args, e := parentArgs(p.Arguments, rel)
	if e != nil {
		return nil, e
	}
	n := &nativeLayout{group: filepath.Join("/sys/fs/cgroup", rel), dev: filepath.Join(p.Directory, "jails", "firecracker", p.ID, "root", "dev"), limits: groupLimits(p.limits)}
	parent := filepath.Dir(n.group)
	var fs unix.Statfs_t
	if unix.Statfs(parent, &fs) != nil || fs.Type != unix.CGROUP2_SUPER_MAGIC || !exactFile(parent+"/cgroup.procs", "") {
		return nil, ErrUnqualified
	}
	control := parent + "/cgroup.subtree_control"
	if setControl(control, "+cpu +memory +io +pids") != nil {
		return nil, ErrUnqualified
	}
	b, e := os.ReadFile(control)
	if e != nil || !containsControllers(string(b)) || os.Mkdir(n.group, 0700) != nil {
		return nil, ErrUnqualified
	}
	ok := false
	defer func() {
		if !ok {
			_ = n.close()
		}
	}()
	for name, v := range n.limits {
		if setControl(filepath.Join(n.group, name), v) != nil {
			return nil, ErrUnqualified
		}
	}
	kill, e := os.OpenFile(n.group+"/cgroup.kill", os.O_WRONLY|unix.O_NOFOLLOW, 0)
	if e != nil || kill.Close() != nil {
		return nil, ErrUnqualified
	}
	if !n.matches(0) || os.Mkdir(n.dev, 0700) != nil {
		return nil, ErrUnqualified
	}
	if unix.Mount("tmpfs", n.dev, "tmpfs", unix.MS_NOSUID|unix.MS_NOEXEC, "size=1M,mode=0700,noswap") != nil {
		return nil, ErrUnqualified
	}
	n.mounted = true
	if !privateTmpfs(n.dev, true) {
		return nil, ErrUnqualified
	}
	// Pin the original root before Jailer changes ownership. Reclaim it
	// only after the exact process and all descendants have exited.
	n.jailDir, e = os.Open(filepath.Dir(n.dev))
	if e != nil {
		return nil, ErrUnqualified
	}
	p.Arguments = args
	ok = true
	return n, nil
}

func (n *nativeLayout) close() error {
	// No recursive removal. Only touch the freshly created instance leaf.
	empty := exactFile(n.group+"/cgroup.procs", "")
	if !empty {
		_ = setControl(n.group+"/cgroup.kill", "1")
	}
	reclaimed := true
	if n.jailDir != nil {
		reclaimed = empty && n.jailDir.Chown(0, 0) == nil
		_ = n.jailDir.Close()
	}
	unmounted := !n.mounted || unix.Unmount(n.dev, 0) == nil
	if unix.Rmdir(n.group) != nil || !unmounted || !empty || !reclaimed {
		return ErrUnqualified
	}
	return nil
}

// Before the UID drop the foreground process belongs to the launcher. After
// the drop, signal only the allocated leaf, never the service or a numeric PID.
func (n *nativeLayout) stop(p *os.Process) error {
	if err := p.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return setControl(n.group+"/cgroup.kill", "1")
	}
	return nil
}
