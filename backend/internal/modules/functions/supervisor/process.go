package supervisor

import (
	"context"
	"io"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
)

type boundedLog struct {
	mu        sync.Mutex
	data      []byte
	truncated bool
}

func (b *boundedLog) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	remaining := (1 << 20) - len(b.data)
	if len(p) > remaining {
		b.truncated = true
		p = p[:remaining]
	}
	b.data = append(b.data, p...)
	return n, nil
}

var _ io.Writer = (*boundedLog)(nil)

// launchNative never invokes a shell. Host credentials, ambient env and inherited
// descriptors are absent. Jailer must exec the foreground VMM (no daemon mode).
// Killing that exact process terminates the VM; complete cgroup/socket cleanup is OP01/OP08
// qualification evidence, not inferred from successful process termination.
func launchNative(ctx context.Context, p Plan) (Observation, error) {
	var out Observation
	if runtime.GOOS != "linux" {
		return out, ErrUnqualified
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	var logs boundedLog
	// #nosec G204 -- executable and arguments come from the digest-pinned supervisor plan
	cmd := exec.Command(p.Executable, p.Arguments...)
	cmd.Env = []string{}
	cmd.Dir = p.Directory
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if e := cmd.Start(); e != nil {
		return out, e
	}
	out.StartedAt = time.Now().UTC()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		err = <-done
	}
	out.FinishedAt = time.Now().UTC()
	logs.mu.Lock()
	out.Logs = append([]byte(nil), logs.data...)
	out.LogsTruncated = logs.truncated
	logs.mu.Unlock()
	return out, err
}
