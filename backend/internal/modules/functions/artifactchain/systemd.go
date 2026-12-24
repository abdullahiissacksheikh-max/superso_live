package artifactchain

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"time"
)

// SystemdRunner runs each role as a transient unit with the EXACT unit name
// the binary expects, its own UID, LoadCredential (read by PID 1, so the
// supervisor never reads a seed), no network and a hard runtime limit.
type SystemdRunner struct {
	Users     map[string]string // role → dedicated nologin account
	ReviewBin string            // /usr/libexec/superso/functions-artifact-review
	ScanBin   string            // /usr/libexec/superso/functions-artifact-scan
	ClamdDir  string            // clamd socket directory (scan only, read-write for the socket)
	Stage     string            // supervisor Stage; only its own unit names are run or reset
}

// ownUnit reports whether unit is one of this runner's stage units.
func (s SystemdRunner) ownUnit(unit string) bool {
	roles, e := StageRoles(s.Stage)
	if e != nil {
		return false
	}
	for _, r := range roles {
		if r.Unit == unit {
			return true
		}
	}
	return false
}

var userName = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

func (s SystemdRunner) Args(r Role, creds map[string]string, remaining time.Duration) ([]string, error) {
	user, ok := s.Users[r.Name]
	want, known := UnitName(r.Name, s.Stage)
	if !ok || !known || r.Unit != want || !userName.MatchString(user) || remaining < time.Second {
		return nil, errors.New("role")
	}
	bin := s.ReviewBin
	if r.Name == "scan" {
		bin = s.ScanBin
	}
	args := []string{"--quiet", "--wait", "--pipe", "--collect", "--service-type=exec", "--unit=" + r.Unit,
		"-p", "User=" + user, "-p", "Group=" + user,
		"-p", "NoNewPrivileges=yes", "-p", "PrivateNetwork=yes", "-p", "RestrictAddressFamilies=AF_UNIX",
		"-p", "ProtectSystem=strict", "-p", "ProtectHome=yes", "-p", "PrivateTmp=yes", "-p", "PrivateDevices=yes",
		"-p", "CapabilityBoundingSet=", "-p", "LimitCORE=0", "-p", "MemorySwapMax=0", "-p", "MemoryMax=512M",
		"-p", "TasksMax=64", "-p", "Environment=GOMAXPROCS=2", "-p", "RuntimeMaxSec=" + strconv.Itoa(int(remaining/time.Second)),
		"-p", "StandardError=null"}
	if r.Name == "scan" {
		args = append(args, "-p", "BindReadOnlyPaths="+s.ClamdDir)
	}
	names := make([]string, 0, len(creds))
	for n := range creds {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		args = append(args, "-p", "LoadCredential="+n+":"+creds[n])
	}
	return append(args, bin), nil
}

func (s SystemdRunner) Run(ctx context.Context, r Role, creds map[string]string, stdin io.Reader) ([]byte, error) {
	dl, ok := ctx.Deadline()
	if !ok {
		return nil, errors.New("deadline")
	}
	args, e := s.Args(r, creds, time.Until(dl))
	if e != nil {
		return nil, e
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/systemd-run", args...)
	var out bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, &limited{w: &out, n: 1 << 20}, io.Discard
	if e := cmd.Run(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}

// Reset stops the exact transient unit and waits until systemd no longer
// knows it as active, so the next chain can reuse the unit name (S3).
func (s SystemdRunner) Reset(ctx context.Context, unit string) error {
	if !s.ownUnit(unit) {
		return errors.New("unit")
	}
	_ = exec.CommandContext(ctx, "/usr/bin/systemctl", "stop", unit).Run()
	for i := 0; i < 100; i++ {
		if exec.CommandContext(ctx, "/usr/bin/systemctl", "is-active", "--quiet", unit).Run() != nil {
			_ = exec.CommandContext(ctx, "/usr/bin/systemctl", "reset-failed", unit).Run()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return errors.New("unit still active")
}

type limited struct {
	w io.Writer
	n int
}

func (l *limited) Write(p []byte) (int, error) {
	if len(p) > l.n {
		return 0, errors.New("output too large")
	}
	l.n -= len(p)
	return l.w.Write(p)
}
