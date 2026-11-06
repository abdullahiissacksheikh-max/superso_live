package tests

// Web SDK interop: runs supersosdk/tests/interop/webrtc-interop.cjs (the BUILT
// Web SDK + libwebrtc via @roamhq/wrtc) against this in-process backend over
// real HTTP, WebSocket signalling and ICE/DTLS/RTP. Automated simulation with
// synthetic media sources — not physical-device validation.
//
// Skipped unless both are set:
//   MEDIA_JS_INTEROP_SDK   path to supersosdk, after `npm run pretest` (uses the
//                          CommonJS build in .test-build/ of the same src/; the
//                          published dist/ is a bundler-only ESM build)
//   MEDIA_JS_INTEROP_WRTC  path to an installed @roamhq/wrtc module

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestWebSDKInterop(t *testing.T) {
	sdkDir, wrtcDir := os.Getenv("MEDIA_JS_INTEROP_SDK"), os.Getenv("MEDIA_JS_INTEROP_WRTC")
	if sdkDir == "" || wrtcDir == "" {
		t.Skip("MEDIA_JS_INTEROP_SDK / MEDIA_JS_INTEROP_WRTC not set — Web SDK interop skipped")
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
		"sdkDist":          filepath.Join(sdkDir, ".test-build", "index.js"),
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
	cmd := exec.CommandContext(ctx, "node", filepath.Join(sdkDir, "tests", "interop", "webrtc-interop.cjs"))
	cmd.Env = append(os.Environ(), "INTEROP_CFG="+string(cfg))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start node: %v", err)
	}
	passed, failed := 0, 0
	sc := bufio.NewScanner(stdout)
	for sc.Scan() { // streamed, so a hang still shows how far the run got
		var line struct {
			Check  string `json:"check"`
			OK     bool   `json:"ok"`
			Detail any    `json:"detail"`
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil || line.Check == "" {
			continue
		}
		if line.OK {
			passed++
			t.Logf("PASS %s", line.Check)
		} else {
			failed++
			t.Errorf("FAIL %s — %v", line.Check, line.Detail)
		}
	}
	err = cmd.Wait()
	if err != nil {
		t.Fatalf("interop script: %v (passed=%d failed=%d)\nstderr: %s", err, passed, failed, stderr.String())
	}
	if passed == 0 {
		t.Fatalf("interop script reported no checks; stderr: %s", stderr.String())
	}
	t.Logf("Web SDK interop: %d checks passed", passed)
}
