//go:build linux

package guestbuild

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"superso.io/core/internal/modules/functions/guestbridge"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func immutableFile(name string, max int64) ([]byte, error) {
	fd, e := unix.Open(name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if e != nil {
		return nil, ErrUnavailable
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != 0 || st.Mode&0022 != 0 || st.Nlink != 1 || st.Size < 1 || st.Size > max {
		return nil, ErrUnavailable
	}
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil || int64(len(b)) > max {
		return nil, ErrUnavailable
	}
	return b, nil
}
func guestBoundary() error {
	if os.Getuid() != 10000 || os.Geteuid() != 10000 || os.Getgid() != 10000 {
		return ErrUnavailable
	}
	groups, e := os.Getgroups()
	if e != nil || len(groups) != 0 {
		return ErrUnavailable
	}
	value, e := unix.PrctlRetInt(unix.PR_GET_NO_NEW_PRIVS, 0, 0, 0, 0)
	if e != nil || value != 1 {
		return ErrUnavailable
	}
	fd, e := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if e != nil {
		return ErrUnavailable
	}
	e = unix.Bind(fd, &unix.SockaddrVM{CID: 3, Port: unix.VMADDR_PORT_ANY})
	sa, se := unix.Getsockname(fd)
	unix.Close(fd)
	vm, ok := sa.(*unix.SockaddrVM)
	if e != nil || se != nil || !ok || vm.CID != 3 {
		return ErrUnavailable
	}
	cmdline, e := os.ReadFile("/proc/cmdline")
	if e != nil || len(cmdline) > 16<<10 {
		return ErrUnavailable
	}
	pool := 0
	for _, v := range strings.Fields(string(cmdline)) {
		if strings.HasPrefix(v, "superso.pool=") {
			if v != "superso.pool=build" {
				return ErrUnavailable
			}
			pool++
		}
	}
	if pool != 1 {
		return ErrUnavailable
	}
	status, e := os.ReadFile("/proc/self/status")
	if e != nil || len(status) > 64<<10 {
		return ErrUnavailable
	}
	for _, field := range []string{"CapEff:", "CapPrm:", "CapAmb:"} {
		found := false
		for _, line := range strings.Split(string(status), "\n") {
			if strings.HasPrefix(line, field) {
				v := strings.TrimSpace(strings.TrimPrefix(line, field))
				if strings.Trim(v, "0") != "" {
					return ErrUnavailable
				}
				found = true
			}
		}
		if !found {
			return ErrUnavailable
		}
	}
	mounts, e := os.ReadFile("/proc/self/mountinfo")
	if e != nil || len(mounts) > 1<<20 {
		return ErrUnavailable
	}
	rootRO, workspace := false, false
	for _, line := range strings.Split(string(mounts), "\n") {
		f := strings.Fields(line)
		if len(f) < 8 {
			continue
		}
		flags := map[string]bool{}
		for _, v := range strings.Split(f[5], ",") {
			flags[v] = true
		}
		if f[4] == "/" {
			rootRO = flags["ro"]
		}
		if f[4] == "/workspace" {
			sep := -1
			for i, v := range f {
				if v == "-" {
					sep = i
					break
				}
			}
			workspace = flags["rw"] && flags["nosuid"] && flags["nodev"] && sep >= 0 && len(f) > sep+2 && f[sep+1] == "ext4" && f[sep+2] == "/dev/vdb"
		}
	}
	if !rootRO || !workspace {
		return ErrUnavailable
	}
	var st unix.Statfs_t
	if unix.Statfs("/workspace", &st) != nil || st.Blocks == 0 || uint64(st.Bsize)*st.Blocks > 1<<30 {
		return ErrUnavailable
	}
	var limit unix.Rlimit
	if unix.Getrlimit(unix.RLIMIT_NPROC, &limit) != nil || limit.Cur == 0 || limit.Cur > 128 {
		return ErrUnavailable
	}
	return nil
}
func selfBuilderSHA() (string, error) {
	f, e := os.Open("/proc/self/exe")
	if e != nil {
		return "", ErrUnavailable
	}
	defer f.Close()
	var st unix.Stat_t
	if unix.Fstat(int(f.Fd()), &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != 0 || st.Mode&0022 != 0 || st.Nlink != 1 || st.Size < 1 || st.Size > 64<<20 {
		return "", ErrUnavailable
	}
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, 64<<20+1))
	if e != nil || n > 64<<20 {
		return "", ErrUnavailable
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func loadGuestPolicy() (Policy, map[string][]byte, error) {
	var p Policy
	if guestBoundary() != nil {
		return p, nil, ErrUnavailable
	}
	key, e := immutableFile("/superso/boot-authority.pub", 32)
	if e != nil || len(key) != ed25519.PublicKeySize {
		return p, nil, ErrUnavailable
	}
	bootRaw, e := immutableFile("/superso/boot-profile.json", 24<<10)
	if e != nil {
		return p, nil, e
	}
	var signed guestbridge.SignedBootProfile
	if decodeEnvelope(bootRaw, &signed) != nil {
		return p, nil, ErrPolicy
	}
	boot, e := guestbridge.VerifyBootProfile(signed, ed25519.PublicKey(key), time.Now())
	if e != nil || boot.Kind != "build" || !validDigest(boot.BuilderSHA256) {
		return p, nil, ErrPolicy
	}
	builder, e := immutableFile("/superso/builder", 64<<20)
	actualSelf, selfErr := selfBuilderSHA()
	if e != nil || digest(builder) != boot.BuilderSHA256 || selfErr != nil || actualSelf != boot.BuilderSHA256 {
		return p, nil, ErrPolicy
	}
	raw, e := immutableFile("/superso/build-policy.json", 48<<10)
	if e != nil {
		return p, nil, e
	}
	var policy SignedPolicy
	if decodeEnvelope(raw, &policy) != nil {
		return p, nil, ErrPolicy
	}
	p, e = verifyPolicy(policy, ed25519.PublicKey(key), time.Now())
	if e != nil || p.RuntimeID != boot.RuntimeKey || p.TargetAdapterSHA256 != boot.AdapterSHA256 || p.BuilderSHA256 != boot.BuilderSHA256 || p.Arch != runtime.GOARCH || p.ExpiresAt.After(boot.ExpiresAt) {
		return p, nil, ErrPolicy
	}
	templates := map[string][]byte{}
	for name, want := range p.Templates {
		b, e := immutableFile("/superso/templates/"+name, 1<<20)
		if e != nil || digest(b) != want {
			return p, nil, ErrPolicy
		}
		templates[name] = b
	}
	for name, want := range p.Tools {
		b, e := immutableFile(name, 128<<20)
		if e != nil || digest(b) != want {
			return p, nil, ErrPolicy
		}
	}
	return p, templates, nil
}

type cappedCapture struct {
	bytes  []byte
	failed bool
	mu     sync.Mutex
}

func (c *cappedCapture) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.bytes)+len(p) > 1<<20 {
		c.failed = true
		return 0, ErrStep
	}
	c.bytes = append(c.bytes, p...)
	return len(p), nil
}

type nativeExecutor struct{ policy Policy }

func (n nativeExecutor) run(ctx context.Context, s Step, cwd string, env []string, stdout, stderr io.Writer) ([]byte, error) {
	if guestBoundary() != nil || !n.policy.ExpiresAt.After(time.Now()) || len(s.Argv) == 0 {
		return nil, ErrUnavailable
	}
	tool, e := immutableFile(s.Argv[0], 128<<20)
	if e != nil || digest(tool) != n.policy.Tools[s.Argv[0]] {
		return nil, ErrPolicy
	}
	cmd := exec.CommandContext(ctx, s.Argv[0], s.Argv[1:]...)
	cmd.Dir = cwd
	cmd.Env = append([]string(nil), env...)
	capture := &cappedCapture{}
	cmd.Stdout = stdout
	if s.Capture {
		cmd.Stdout = capture
	}
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	e = cmd.Run()
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	if e != nil || ctx.Err() != nil || capture.failed {
		return nil, ErrStep
	}
	return capture.bytes, nil
}

// RunGuest is the only execution entry. No alternate path, environment flag or
// caller boolean can select the fake executor used by private unit fixtures.
func RunGuest(ctx context.Context) error {
	p, templates, e := loadGuestPolicy()
	if e != nil {
		return e
	}
	// Control descriptors must be private pipes and must not survive exec into
	// dependency tools/compilers. Enable Go's poller for inherited blocking pipes.
	for _, fd := range []int{3, 4} {
		var st unix.Stat_t
		if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFIFO {
			return ErrUnavailable
		}
		if unix.SetNonblock(fd, true) != nil {
			return ErrUnavailable
		}
		unix.CloseOnExec(fd)
	}
	input := os.NewFile(3, "build-control-input")
	output := os.NewFile(4, "build-control-output")
	if input == nil || output == nil {
		return ErrUnavailable
	}
	defer input.Close()
	defer output.Close()
	if input.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { input.Close(); output.Close() })
	defer stop()
	raw, e := fnruntime.ReadFrame(input)
	if e != nil {
		return ErrSource
	}
	input.Close()
	r, e := fnruntime.DecodeBuildRequest(raw, time.Now())
	if e != nil {
		return ErrSource
	}
	if p.BuildRootSHA256 != "" {
		if e = verifyNativeBuilderAssignment(ctx, raw, r, p); e != nil {
			return e
		}
	}
	if output.SetWriteDeadline(r.DeadlineAt) != nil {
		return ErrUnavailable
	}
	fd, e := unix.Open(SourcePath, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if e != nil {
		return ErrSource
	}
	file := os.NewFile(uintptr(fd), SourcePath)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != 10000 || st.Mode&0077 != 0 || st.Nlink != 1 || st.Size != r.SourceSizeBytes {
		file.Close()
		return ErrSource
	}
	source, e := io.ReadAll(io.LimitReader(file, 10<<20+1))
	file.Close()
	if e != nil || len(source) > 10<<20 {
		return ErrSource
	}
	result, e := build(ctx, buildInput{r, p, source, templates, "/superso/cache", "/workspace", nativeExecutor{p}, os.Stdout, os.Stderr})
	var response any
	if e == nil {
		response = struct {
			Protocol string           `json:"protocol"`
			Output   QuarantineResult `json:"output"`
		}{fnruntime.Protocol, result}
	} else {
		code, message := "USER_ERROR", "Build failed under the qualified offline policy."
		if e == ErrPolicy || e == ErrUnavailable {
			code = "PROTOCOL_ERROR"
			message = "Qualified offline build policy unavailable."
		}
		if e == ErrDependency {
			message = "Offline dependencies unavailable or rejected."
		}
		response = map[string]any{"protocol": fnruntime.Protocol, "error": map[string]string{"code": code, "message": message}}
	}
	b, _ := json.Marshal(response)
	return fnruntime.WriteFrame(output, b)
}
