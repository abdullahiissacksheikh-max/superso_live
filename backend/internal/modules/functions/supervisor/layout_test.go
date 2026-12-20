package supervisor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDelegatedPathAndLimits(t *testing.T) {
	const id = "9cefbea2-bcd2-4f22-8d27-64019f976d15"
	const unit = "system.slice/superso-functions-launcher@901.service"
	const line = "0::/" + unit + "/manager\n"
	leaf, e := delegatedGroup(901, id, line)
	if e != nil || leaf != unit+"/"+id {
		t.Fatal("unit leaf")
	}
	for _, v := range []string{line + "\n", "0::/manager\n", "0::/" + unit + "/../manager\n", "0::/" + unit + "/manager/sub\n"} {
		if _, e := delegatedGroup(901, id, v); e == nil {
			t.Fatal("untrusted unit")
		}
	}
	for _, uid := range []uint32{0, 902, ^uint32(0)} {
		if _, e := delegatedGroup(uid, id, line); e == nil {
			t.Fatal("wrong worker")
		}
	}
	if _, e := delegatedGroup(901, "../"+id, line); e == nil {
		t.Fatal("invalid vm")
	}
	if !containsControllers("memory io cpu pids\n") || containsControllers("cpu memory io pids2") {
		t.Fatal("controller set")
	}
	args := []string{"--cgroup-version", "2", "--resource-limit", "no-file=256", "--", "--no-api"}
	got, e := parentArgs(args, leaf)
	if e != nil || !slices.Equal(got, []string{"--cgroup-version", "2", "--parent-cgroup", leaf, "--resource-limit", "no-file=256", "--", "--no-api"}) {
		t.Fatal("parent binding")
	}
	if _, e := parentArgs(got, leaf); e == nil {
		t.Fatal("duplicate parent")
	}
	n := nativeLayout{group: t.TempDir(), limits: groupLimits(Limits{MemoryMiB: 1024, CPUMillis: 1000, PIDs: 128})}
	write := func(k, v string) {
		if err := os.WriteFile(filepath.Join(n.group, k), []byte(v+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"cpu.max": "100000 100000", "memory.max": "1073741824", "memory.swap.max": "0", "pids.max": "128", "cgroup.procs": "243"} {
		write(k, v)
	}
	if !n.matches(243) || n.matches(244) {
		t.Fatal("pid binding")
	}
	write("cgroup.procs", "243\n244")
	if n.matches(243) {
		t.Fatal("accepted sibling")
	}
	write("cgroup.procs", "243")
	for k, v := range n.limits {
		write(k, "max")
		if n.matches(243) {
			t.Fatalf("open limit %s", k)
		}
		write(k, v)
	}
}

func TestReapRequiresExit(t *testing.T) {
	done := make(chan struct{})
	if reap(done, func() error { return ErrUnqualified }, 0) {
		t.Fatal("failed signal")
	}
	if reap(done, func() error { return nil }, 0) {
		t.Fatal("unreaped")
	}
	close(done)
	if !reap(done, func() error { t.Fatal("repeated stop"); return nil }, 0) {
		t.Fatal("exit")
	}
}
