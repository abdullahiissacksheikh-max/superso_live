package tests

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

type ipcOutcome struct {
	data []byte
	err  error
}

func ipcTestFixture(t *testing.T) (string, interopIPCManifest, *os.File) {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal("fixture nonce failed")
	}
	nonce := hex.EncodeToString(b)
	// Never write synthetic frames into a registered native attempt tree.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal("test directory failed")
	}
	root, err := os.MkdirTemp(wd, ".ipc-scratch-")
	if err != nil {
		t.Fatal("private IPC fixture unavailable")
	}
	t.Cleanup(func() {
		if os.RemoveAll(root) != nil {
			t.Error("private fixture cleanup failed")
		}
	})
	dir := filepath.Join(root, "attempt-"+nonce)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal("fixture directory failed")
	}
	identity := func(name string) interopFileIdentity {
		p := filepath.Join(dir, name)
		if syscall.Mkfifo(p, 0600) != nil {
			t.Fatal("FIFO create failed")
		}
		_, st, e := interopStat(p, true)
		if e != nil {
			t.Fatal("FIFO identity failed")
		}
		return interopFileIdentity{p, uint64(st.Dev), st.Ino}
	}
	sid, err := unix.Getsid(os.Getpid())
	if err != nil {
		t.Fatal("session identity failed")
	}
	m := interopIPCManifest{Version: 1, Nonce: nonce, RootPID: os.Getpid(), RootPGID: syscall.Getpgrp(), RootSID: sid, GoPGID: syscall.Getpgrp(), Config: identity("config.fifo"), Result: identity("result.fifo")}
	ipcTestManifest(t, dir, m)
	reader, e := interopOpen(m.Config, os.O_RDONLY, true)
	if e != nil {
		t.Fatal("root reader failed")
	}
	t.Cleanup(func() { reader.Close() })
	return dir, m, reader
}
func ipcTestManifest(t *testing.T, dir string, m interopIPCManifest) {
	t.Helper()
	b, _ := json.Marshal(m)
	if os.WriteFile(filepath.Join(dir, "ipc.json"), b, 0600) != nil {
		t.Fatal("metadata failed")
	}
}
func ipcTestRead(t *testing.T, f *os.File) []byte {
	t.Helper()
	end := time.Now().Add(time.Second)
	var data []byte
	buf := make([]byte, 4096)
	for time.Now().Before(end) {
		n, e := syscall.Read(int(f.Fd()), buf)
		if n > 0 {
			data = append(data, buf[:n]...)
		}
		if n == 0 && e == nil && len(data) > 0 {
			return data
		}
		if e != nil && e != syscall.EAGAIN && e != syscall.EINTR {
			t.Fatal("root config read failed")
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("root config read deadline")
	return nil
}
func ipcTestWriter(t *testing.T, dir string, m interopIPCManifest) *os.File {
	t.Helper()
	var w *os.File
	var err error
	end := time.Now().Add(time.Second)
	for time.Now().Before(end) {
		w, err = interopOpen(m.Result, os.O_WRONLY, true)
		if err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err != nil {
		t.Fatal("result writer rendezvous failed")
	}
	t.Cleanup(func() { w.Close() })
	b, _ := json.Marshal(map[string]any{"nonce": m.Nonce, "root_pid": m.RootPID})
	if os.WriteFile(filepath.Join(dir, "result-connected.json"), b, 0600) != nil {
		t.Fatal("connected marker failed")
	}
	return w
}
func ipcTestTransfer(t *testing.T, dir string, cfg []byte) (context.CancelFunc, <-chan ipcOutcome) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	ch := make(chan ipcOutcome, 1)
	go func() { b, e := interopTransferUnder(ctx, cfg, dir, filepath.Dir(dir)); ch <- ipcOutcome{b, e} }()
	t.Cleanup(cancel)
	return cancel, ch
}
func ipcTestResult(t *testing.T, ch <-chan ipcOutcome) ipcOutcome {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(3 * time.Second):
		t.Fatal("IPC goroutine did not join")
		return ipcOutcome{}
	}
}
func TestInteropSiblingRoundTrip(t *testing.T) {
	dir, m, reader := ipcTestFixture(t)
	_, ch := ipcTestTransfer(t, dir, []byte(`{"writeKey":"synthetic-sensitive-value"}`))
	raw := ipcTestRead(t, reader)
	if len(raw) < 4 || int(binary.BigEndian.Uint32(raw)) != len(raw)-4 {
		t.Fatal("config frame invalid")
	}
	var env struct {
		Nonce  string          `json:"nonce"`
		PID    int             `json:"go_pid"`
		PGID   int             `json:"go_pgid"`
		Config json.RawMessage `json:"config"`
	}
	if json.Unmarshal(raw[4:], &env) != nil || env.Nonce != m.Nonce || env.PID != os.Getpid() || env.PGID != syscall.Getpgrp() {
		t.Fatal("config peer identity invalid")
	}
	w := ipcTestWriter(t, dir, m)
	payload := []byte(`{"fixed":true}`)
	frame := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(frame, uint32(len(payload)))
	copy(frame[4:], payload)
	if _, e := syscall.Write(int(w.Fd()), frame); e != nil {
		t.Fatal("result write failed")
	}
	w.Close()
	got := ipcTestResult(t, ch)
	if got.err != nil || string(got.data) != string(payload) {
		t.Fatal("round trip failed")
	}
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, reader.Fd(), syscall.F_GETFD, 0)
	if errno != 0 || flags&syscall.FD_CLOEXEC == 0 {
		t.Fatal("FIFO descriptor not close-on-exec")
	}
}
func TestInteropSiblingRejectsFrames(t *testing.T) {
	cases := [][]byte{{}, {0, 0}, {0, 0, 0, 0}, {0, 1, 0, 1}, {0, 0, 0, 5, 'x'}, {0, 0, 0, 1, 'x', 'y'}}
	for _, frame := range cases {
		t.Run("bounded-frame", func(t *testing.T) {
			dir, m, reader := ipcTestFixture(t)
			_, ch := ipcTestTransfer(t, dir, []byte(`{}`))
			ipcTestRead(t, reader)
			w := ipcTestWriter(t, dir, m)
			if len(frame) > 0 {
				syscall.Write(int(w.Fd()), frame)
			}
			w.Close()
			got := ipcTestResult(t, ch)
			if got.err == nil || len(got.data) != 0 {
				t.Fatal("invalid frame escaped")
			}
		})
	}
}
func TestInteropSiblingRejectsUnsafeFiles(t *testing.T) {
	for _, kind := range []string{"regular", "symlink", "hardlink", "mode", "inode"} {
		t.Run(kind, func(t *testing.T) {
			dir, m, reader := ipcTestFixture(t)
			reader.Close()
			p := m.Config.Path
			switch kind {
			case "regular":
				os.Remove(p)
				os.WriteFile(p, nil, 0600)
			case "symlink":
				os.Remove(p)
				os.Symlink(m.Result.Path, p)
			case "hardlink":
				os.Link(p, filepath.Join(dir, "alias"))
			case "mode":
				os.Chmod(p, 0644)
			case "inode":
				m.Config.Ino++
			}
			if f, e := interopOpen(m.Config, os.O_RDONLY, true); e == nil {
				f.Close()
				t.Fatal("unsafe FIFO accepted")
			}
		})
	}
}
func TestInteropSiblingCancellationAndBadPeer(t *testing.T) {
	dir, m, reader := ipcTestFixture(t)
	reader.Close()
	cancel, ch := ipcTestTransfer(t, dir, []byte(`{}`))
	cancel()
	if got := ipcTestResult(t, ch); got.err == nil {
		t.Fatal("cancelled rendezvous accepted")
	}
	m.RootPID = 2147483647
	ipcTestManifest(t, dir, m)
	if _, e := interopTransferUnder(context.Background(), []byte(`{}`), dir, filepath.Dir(dir)); e == nil {
		t.Fatal("bad root peer accepted")
	}
	if _, e := interopTransferUnder(context.Background(), make([]byte, 32769), dir, filepath.Dir(dir)); e == nil {
		t.Fatal("oversized config accepted")
	}
}
func TestInteropSiblingRootDeathDuringResult(t *testing.T) {
	dir, m, reader := ipcTestFixture(t)
	cmd := exec.Command("/bin/sleep", "10")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=" + dir, "LANG=C", "LC_ALL=C"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if cmd.Start() != nil {
		t.Fatal("owned harmless peer failed")
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	m.RootPID = cmd.Process.Pid
	m.RootPGID = cmd.Process.Pid
	m.RootSID, _ = unix.Getsid(cmd.Process.Pid)
	ipcTestManifest(t, dir, m)
	_, ch := ipcTestTransfer(t, dir, []byte(`{}`))
	ipcTestRead(t, reader)
	w := ipcTestWriter(t, dir, m)
	cmd.Process.Kill()
	cmd.Wait()
	w.Close()
	start := time.Now()
	if got := ipcTestResult(t, ch); got.err == nil {
		t.Fatal("root death accepted")
	}
	if time.Since(start) > time.Second {
		t.Fatal("root death cleanup slow")
	}
}
func TestInteropRunnerFixedOutput(t *testing.T) {
	value := map[string]any{"ok": true, "passed": []string{"fixed check"}, "failed": []string{}, "runner": map[string]any{"exit_code": 0, "timeout": false, "interrupted": false, "direct_joined": true, "leftover_before_cleanup": false, "group_absent": true, "output_bytes": 123, "output_valid": true, "summary": true}}
	encode := func() []byte { b, _ := json.Marshal(value); return b }
	allowed := map[string]bool{"fixed check": true}
	if _, _, ok := interopResult(encode(), allowed); !ok {
		t.Fatal("clean result rejected")
	}
	for _, field := range []string{"timeout", "interrupted", "leftover_before_cleanup"} {
		r := value["runner"].(map[string]any)
		r[field] = true
		if _, _, ok := interopResult(encode(), allowed); ok {
			t.Fatal("unclean result accepted")
		}
		r[field] = false
	}
	for _, field := range []string{"direct_joined", "group_absent", "output_valid", "summary"} {
		r := value["runner"].(map[string]any)
		r[field] = false
		if _, _, ok := interopResult(encode(), allowed); ok {
			t.Fatal("missing cleanup evidence accepted")
		}
		r[field] = true
	}
	value["passed"] = []string{"synthetic-sensitive-value"}
	p, f, ok := interopResult(encode(), allowed)
	if ok || len(p) > 0 || len(f) > 0 {
		t.Fatal("unregistered output escaped")
	}
}

func TestInteropSiblingLiveGuardRejectsPureFixture(t *testing.T) {
	dir, _, _ := ipcTestFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e := interopSiblingTransfer(ctx, []byte("{}"), dir); e == nil || ctx.Err() != nil {
		t.Fatal("live supervisor failed to reject scratch root immediately")
	}
}
