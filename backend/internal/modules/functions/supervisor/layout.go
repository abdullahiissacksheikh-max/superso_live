package supervisor

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// A peer UID comes from the enrolled instance, never from a guest or job.
func delegatedGroup(stage string, uid uint32, id, line string) (string, error) {
	v, err := uuid.Parse(id)
	if err != nil || v.Version() != 4 || v.String() != id {
		return "", ErrUnqualified
	}
	unit, e := managerUnit(stage, uid, line)
	if e != nil {
		return "", e
	}
	return filepath.Join(unit, id), nil
}
func managerUnit(stage string, uid uint32, line string) (string, error) {
	if uid == 0 || uid == ^uint32(0) {
		return "", ErrUnqualified
	}
	var prefix string
	switch stage {
	case "production":
		prefix = "superso.slice/superso-functions.slice/superso-functions-production.slice/superso-functions-prd-launcher@"
	case "staging":
		// Staging moves from system.slice to its dedicated slice during the split.
		prefix = "superso.slice/superso-functions.slice/superso-functions-staging.slice/superso-functions-launcher@"
		if strings.HasPrefix(line, "0::/system.slice/") {
			prefix = "system.slice/superso-functions-launcher@"
		}
	case "development":
		prefix = "system.slice/superso-functions-launcher@"
	default:
		return "", ErrUnqualified
	}
	unit := prefix + strconv.FormatUint(uint64(uid), 10) + ".service"
	if line != "0::/"+unit+"/manager\n" {
		return "", ErrUnqualified
	}
	return unit, nil
}

type nativeLayout struct {
	jailDir    *os.File
	group, dev string
	limits     map[string]string
	mounted    bool
}

func groupLimits(l Limits) map[string]string {
	return map[string]string{"cpu.max": strconv.Itoa(l.CPUMillis*100) + " 100000", "memory.max": strconv.Itoa(l.MemoryMiB << 20), "memory.swap.max": "0", "pids.max": strconv.Itoa(l.PIDs)}
}
func exactFile(path, value string) bool {
	b, e := os.ReadFile(path)
	return e == nil && string(b) == value
}
func (n *nativeLayout) matches(pid int) bool {
	for k, v := range n.limits {
		if !exactFile(filepath.Join(n.group, k), v+"\n") {
			return false
		}
	}
	want := ""
	if pid > 0 {
		want = strconv.Itoa(pid) + "\n"
	}
	return exactFile(filepath.Join(n.group, "cgroup.procs"), want)
}
func parentArgs(args []string, leaf string) ([]string, error) {
	for i, x := range args {
		if x == "--" {
			break
		}
		if x == "--parent-cgroup" || x == "--cgroup" {
			return nil, ErrUnqualified
		}
		if x == "--resource-limit" && i >= 2 && args[i-2] == "--cgroup-version" && args[i-1] == "2" {
			return append(append(append([]string{}, args[:i]...), "--parent-cgroup", leaf), args[i:]...), nil
		}
	}
	return nil, ErrUnqualified
}
func containsControllers(list string) bool {
	seen := map[string]bool{}
	for _, s := range strings.Fields(list) {
		seen[s] = true
	}
	return seen["cpu"] && seen["memory"] && seen["io"] && seen["pids"]
}

// Failure leaves the private job intact for service containment. Never issue
// a successful teardown observation or re-admit another worker in that case.
func reap(exited <-chan struct{}, stop func() error, bound time.Duration) bool {
	select {
	case <-exited:
		return true
	default:
	}
	if stop() != nil {
		return false
	}
	timer := time.NewTimer(bound)
	defer timer.Stop()
	select {
	case <-exited:
		return true
	case <-timer.C:
		return false
	}
}
