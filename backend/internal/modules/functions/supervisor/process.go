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
func launchNative(ctx context.Context, p Plan) (result Observation, cleanupErr error) {
	var out Observation
	if runtime.GOOS != "linux" {
		return out, ErrUnqualified
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	layout, e := bindNative(&p)
	if e != nil {
		return out, ErrUnqualified
	}
	defer func() {
		if *p.retain || layout.close() != nil {
			*p.retain = true
			cleanupErr = ErrUnqualified
		}
	}()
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
	done := make(chan struct{})
	var err error
	go func() { err = cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		if !reap(done, func() error { return layout.stop(cmd.Process) }, 2*time.Second) {
			*p.retain = true
			return out, ErrUnqualified
		}
	}
	out.FinishedAt = time.Now().UTC()
	logs.mu.Lock()
	out.Logs = append([]byte(nil), logs.data...)
	out.LogsTruncated = logs.truncated
	logs.mu.Unlock()
	return out, err
}
