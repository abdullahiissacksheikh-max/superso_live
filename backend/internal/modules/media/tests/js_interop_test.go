package tests

// Web SDK interop: runs supersosdk/tests/interop/webrtc-interop.cjs (the BUILT
// Web SDK + libwebrtc via @roamhq/wrtc) against this in-process backend over
// real HTTP, WebSocket signalling and ICE/DTLS/RTP. Automated simulation with
// synthetic media sources — not physical-device validation.
//
// Skipped unless both are set to their reviewed source/private module paths:
// MEDIA_JS_INTEROP_SDK and MEDIA_JS_INTEROP_WRTC. The fixture uses the fresh
// CommonJS build and provenance under .run/finish/wrtc/interop-fixture.
// Configuration crosses private FIFOs to the root-owned sibling supervisor,
// then native stdin. The native subtree admits loopback only.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

const interopFixtureRoot = "/Users/abdullahi/Desktop/superso_final_integration/.run/finish/wrtc/interop-fixture"
const interopSDKRoot = "/Users/abdullahi/Desktop/superso_final_integration/supersosdk"
const interopWRTCRoot = "/Users/abdullahi/Desktop/superso_final_integration/.run/finish/wrtc/runtime-206f6e88089845aa9e8ff9d647d9ad74/node_modules/@roamhq/wrtc"

const interopSiblingRoot = interopFixtureRoot + "/sibling-harness"

type interopFileIdentity struct {
	Path string `json:"path"`
	Dev  uint64 `json:"dev"`
	Ino  uint64 `json:"ino"`
}
type interopIPCManifest struct {
	Version  int                 `json:"version"`
	Nonce    string              `json:"nonce"`
	RootPID  int                 `json:"root_pid"`
	RootPGID int                 `json:"root_pgid"`
	RootSID  int                 `json:"root_sid"`
	GoPGID   int                 `json:"go_pgid"`
	Config   interopFileIdentity `json:"config"`
	Result   interopFileIdentity `json:"result"`
}

func interopFixedError() error { return errors.New("interop private IPC rejected") }
func interopStat(path string, fifo bool) (os.FileInfo, *syscall.Stat_t, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, nil, interopFixedError()
	}
	raw, ok := st.Sys().(*syscall.Stat_t)
	if !ok || st.Mode()&os.ModeSymlink != 0 || raw.Uid != uint32(os.Getuid()) || raw.Nlink != 1 || st.Mode().Perm() != 0600 || (fifo && st.Mode()&os.ModeNamedPipe == 0) || (!fifo && !st.Mode().IsRegular()) {
		return nil, nil, interopFixedError()
	}
	return st, raw, nil
}
func interopOpen(identity interopFileIdentity, flags int, fifo bool) (*os.File, error) {
	before, b, err := interopStat(identity.Path, fifo)
	if err != nil {
		return nil, err
	}
	if uint64(b.Dev) != identity.Dev || b.Ino != identity.Ino {
		return nil, interopFixedError()
	}
	f, err := os.OpenFile(identity.Path, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, interopFixedError()
	}
	a, ok := after.Sys().(*syscall.Stat_t)
	if !ok || !os.SameFile(before, after) || a.Uid != b.Uid || a.Nlink != 1 || after.Mode().Perm() != 0600 || uint64(a.Dev) != identity.Dev || a.Ino != identity.Ino || (fifo && after.Mode()&os.ModeNamedPipe == 0) || (!fifo && !after.Mode().IsRegular()) {
		f.Close()
		return nil, interopFixedError()
	}
	return f, nil
}
func interopReadMetadata(path string, max int) ([]byte, error) {
	st, raw, err := interopStat(path, false)
	if err != nil || st.Size() > int64(max) {
		return nil, interopFixedError()
	}
	f, err := interopOpen(interopFileIdentity{path, uint64(raw.Dev), raw.Ino}, os.O_RDONLY, false)
	if err != nil {
		return nil, interopFixedError()
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, int64(max+1)))
	if err != nil || len(b) > max {
		return nil, interopFixedError()
	}
	return b, nil
}
func interopConnected(path string, value any) error {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if e != nil {
		return interopFixedError()
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return interopFixedError()
	}
	raw, ok := st.Sys().(*syscall.Stat_t)
	if !ok || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || raw.Uid != uint32(os.Getuid()) || raw.Nlink != 1 {
		return interopFixedError()
	}
	if json.NewEncoder(f).Encode(value) != nil {
		return interopFixedError()
	}
	return nil
}
func interopRootAlive(m interopIPCManifest) bool {
	if m.RootPID <= 1 || m.RootPGID <= 1 || m.RootSID <= 1 || syscall.Kill(m.RootPID, 0) != nil {
		return false
	}
	pg, err := syscall.Getpgid(m.RootPID)
	if err != nil || pg != m.RootPGID {
		return false
	}
	sid, err := unix.Getsid(m.RootPID)
	return err == nil && sid == m.RootSID
}
func interopPause(ctx context.Context, m interopIPCManifest, deadline time.Time) error {
	if !interopRootAlive(m) || time.Now().After(deadline) {
		return interopFixedError()
	}
	select {
	case <-ctx.Done():
		return interopFixedError()
	case <-time.After(10 * time.Millisecond):
		return nil
	}
}
func interopSiblingTransfer(ctx context.Context, cfg []byte, dir string) ([]byte, error) {
	return interopTransferUnder(ctx, cfg, dir, interopSiblingRoot)
}

// Only pure FIFO tests supply a private scratch root. The actual browser
// rendezvous is always pinned to the reviewed supervisor path above.
func interopTransferUnder(ctx context.Context, cfg []byte, dir, root string) ([]byte, error) {
	if len(cfg) > 32768 || !filepath.IsAbs(dir) || filepath.Dir(dir) != root || !strings.HasPrefix(filepath.Base(dir), "attempt-") {
		return nil, interopFixedError()
	}
	resolved, resolveErr := filepath.EvalSymlinks(dir)
	if resolveErr != nil || resolved != dir {
		return nil, interopFixedError()
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 || st.Mode().Perm() != 0700 {
		return nil, interopFixedError()
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Getuid()) {
		return nil, interopFixedError()
	}
	body, err := interopReadMetadata(filepath.Join(dir, "ipc.json"), 16384)
	if err != nil {
		return nil, interopFixedError()
	}
	var m interopIPCManifest
	if json.Unmarshal(body, &m) != nil || m.Version != 1 || len(m.Nonce) != 32 || m.GoPGID != syscall.Getpgrp() || !interopRootAlive(m) || m.Config.Path != filepath.Join(dir, "config.fifo") || m.Result.Path != filepath.Join(dir, "result.fifo") {
		return nil, interopFixedError()
	}
	envelope, err := json.Marshal(struct {
		Version int             `json:"version"`
		Nonce   string          `json:"nonce"`
		PID     int             `json:"go_pid"`
		PGID    int             `json:"go_pgid"`
		Config  json.RawMessage `json:"config"`
	}{1, m.Nonce, os.Getpid(), syscall.Getpgrp(), json.RawMessage(cfg)})
	if err != nil || len(envelope) > 32768 {
		return nil, interopFixedError()
	}
	// Real result reader first; never create a dummy writer that can hide EOF.
	result, err := interopOpen(m.Result, os.O_RDONLY, true)
	if err != nil {
		return nil, interopFixedError()
	}
	defer result.Close()
	deadline := time.Now().Add(5 * time.Second)
	var config *os.File
	for {
		config, err = interopOpen(m.Config, os.O_WRONLY, true)
		if err == nil {
			break
		}
		if err = interopPause(ctx, m, deadline); err != nil {
			return nil, err
		}
	}
	if e := interopConnected(filepath.Join(dir, "config-connected.json"), map[string]any{"nonce": m.Nonce, "go_pid": os.Getpid(), "go_pgid": syscall.Getpgrp()}); e != nil {
		config.Close()
		return nil, e
	}
	frame := make([]byte, 4+len(envelope))
	binary.BigEndian.PutUint32(frame, uint32(len(envelope)))
	copy(frame[4:], envelope)
	for len(frame) > 0 {
		n, e := syscall.Write(int(config.Fd()), frame)
		if n > 0 {
			frame = frame[n:]
		}
		if e != nil && e != syscall.EAGAIN && e != syscall.EINTR {
			config.Close()
			return nil, interopFixedError()
		}
		if len(frame) > 0 {
			if e = interopPause(ctx, m, deadline); e != nil {
				config.Close()
				return nil, e
			}
		}
	}
	config.Close()
	// Marker follows the actual root writer open. Before it exists rendezvous is
	// bounded; afterward EOF always means peer closure, never an empty success.
	for {
		b, e := interopReadMetadata(filepath.Join(dir, "result-connected.json"), 1024)
		if e == nil {
			var marker struct {
				Nonce string `json:"nonce"`
				PID   int    `json:"root_pid"`
			}
			if json.Unmarshal(b, &marker) != nil || marker.Nonce != m.Nonce || marker.PID != m.RootPID {
				return nil, interopFixedError()
			}
			break
		}
		if e = interopPause(ctx, m, deadline); e != nil {
			return nil, e
		}
	}
	deadline = time.Now().Add(175 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	data := make([]byte, 0, 65541)
	chunk := make([]byte, 4096)
	want := -1
	for {
		n, e := syscall.Read(int(result.Fd()), chunk)
		if n > 0 {
			data = append(data, chunk[:n]...)
			if len(data) > 65540 {
				return nil, interopFixedError()
			}
			if want < 0 && len(data) >= 4 {
				want = int(binary.BigEndian.Uint32(data[:4]))
				if want < 1 || want > 65536 {
					return nil, interopFixedError()
				}
			}
			if want >= 0 && len(data) > want+4 {
				return nil, interopFixedError()
			}
		}
		if n == 0 && e == nil {
			if want >= 0 && len(data) == want+4 {
				return data[4:], nil
			}
			return nil, interopFixedError()
		}
		if e != nil && e != syscall.EAGAIN && e != syscall.EINTR {
			return nil, interopFixedError()
		}
		if err = interopPause(ctx, m, deadline); err != nil {
			return nil, err
		}
	}
}

func interopResult(data []byte, allowed map[string]bool) ([]string, []string, bool) {
	if len(data) > 65536 {
		return nil, nil, false
	}
	var result struct {
		OK     bool     `json:"ok"`
		Passed []string `json:"passed"`
		Failed []string `json:"failed"`
		Runner struct {
			Exit        int  `json:"exit_code"`
			Timeout     bool `json:"timeout"`
			Interrupted bool `json:"interrupted"`
			Joined      bool `json:"direct_joined"`
			Leftover    bool `json:"leftover_before_cleanup"`
			Absent      bool `json:"group_absent"`
			Bytes       int  `json:"output_bytes"`
			Valid       bool `json:"output_valid"`
			Summary     bool `json:"summary"`
		} `json:"runner"`
	}
	if json.Unmarshal(data, &result) != nil || len(result.Passed)+len(result.Failed) > 256 {
		return nil, nil, false
	}
	for _, name := range append(append([]string{}, result.Passed...), result.Failed...) {
		if !allowed[name] {
			return nil, nil, false
		}
	}
	r := result.Runner
	clean := result.OK && r.Exit == 0 && !r.Timeout && !r.Interrupted && r.Joined && !r.Leftover && r.Absent && r.Bytes >= 0 && r.Bytes <= 65536 && r.Valid && r.Summary && len(result.Passed) > 0 && len(result.Failed) == 0
	return result.Passed, result.Failed, clean
}

func TestWebSDKInterop(t *testing.T) {
	sdkDir, wrtcDir := os.Getenv("MEDIA_JS_INTEROP_SDK"), os.Getenv("MEDIA_JS_INTEROP_WRTC")
	if sdkDir == "" || wrtcDir == "" {
		t.Skip("MEDIA_JS_INTEROP_SDK / MEDIA_JS_INTEROP_WRTC not set — Web SDK interop skipped")
	}
	if sdkDir != interopSDKRoot || wrtcDir != interopWRTCRoot {
		t.Fatal("interop requires reviewed private source/module paths")
	}
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host Interop")
	alice := newUser(t, e, a, "Alice Interop")
	bob := newUser(t, e, a, "Bob Interop")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	w := createLiveSession(t, e, a, host, map[string]any{"waiting_room": true})
	mustJoin(t, e, a, w.ID, host, nil)

	cfg, _ := json.Marshal(map[string]any{
		"sdkDist":          filepath.Join(interopFixtureRoot, "sdk-build", "index.js"),
		"localFixture":     true,
		"wrtcModule":       wrtcDir,
		"base":             e.base + "/v1",
		"writeKey":         a.WriteKey,
		"hostToken":        host.Token,
		"aliceToken":       alice.Token,
		"bobToken":         bob.Token,
		"sessionId":        s.ID.String(),
		"waitingSessionId": w.ID.String(),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	data, err := interopSiblingTransfer(ctx, cfg, os.Getenv("MEDIA_JS_INTEROP_FIFO_ROOT"))
	namesFile, readErr := os.Open(filepath.Join(interopFixtureRoot, "check-names.json"))
	if readErr != nil {
		t.Fatal("interop fixed check registry unavailable")
	}
	namesBytes, readErr := io.ReadAll(io.LimitReader(namesFile, 32769))
	namesFile.Close()
	var names []string
	if readErr != nil || len(namesBytes) > 32768 || json.Unmarshal(namesBytes, &names) != nil {
		t.Fatal("interop fixed check registry unavailable")
	}
	allowed := map[string]bool{}
	for _, name := range names {
		allowed[name] = true
	}
	passed, failed, clean := interopResult(data, allowed)
	for _, name := range passed {
		t.Logf("PASS %s", name)
	}
	for _, name := range failed {
		t.Errorf("FAIL %s", name)
	}
	if err != nil || !clean {
		t.Fatal("interop constrained runner failed; consult fixed private result metadata")
	}
	t.Logf("Web SDK interop: %d checks passed", len(passed))
}
