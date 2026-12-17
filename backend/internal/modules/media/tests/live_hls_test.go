package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"superso.io/core/internal/modules/media/model"
)

func TestLiveHLSHostRenditions(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, viewer := newUser(t, e, a, "Host"), newUser(t, e, a, "Viewer")
	s := createLiveSession(t, e, a, host, nil)
	h := mustJoin(t, e, a, s.ID, host, nil)
	v := mustJoin(t, e, a, s.ID, viewer, nil)
	work := t.TempDir()
	video, audio := filepath.Join(work, "video.ivf"), filepath.Join(work, "audio.ogg")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-t", "3", "-c:v", "libvpx", "-g", "25", "-deadline", "realtime", video},
		{"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "3", "-c:a", "libopus", "-page_duration", "20000", audio},
	} {
		if out, err := exec.Command("ffmpeg", append([]string{"-y", "-loglevel", "error"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("fixture: %v %s", err, out)
		}
	}
	pub := dialSignal(t, e, a, s.ID, "publisher", h.Token)
	publishEncoded(t, pub, video, audio)
	time.Sleep(time.Second)
	for _, kind := range []string{"dash", "low_latency_hls", "unknown"} {
		expect(t, do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/leases", s.ID), APIKey: a.WriteKey, Bearer: viewer.Token, PToken: v.Token, Body: map[string]any{"delivery_type": kind}}), 400, "")
	}
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/leases", s.ID), APIKey: a.WriteKey, Bearer: viewer.Token, PToken: v.Token, Body: map[string]any{"delivery_type": "hls"}})
	expect(t, r, 201, "")
	var lease model.LiveViewerLease
	r.into(t, &lease)
	origin := e.base
	if os.Getenv("MEDIA_TEST_EDGE") == "1" {
		origin = loopbackEdge(t, e.base)
	}
	get := func(file string, want int) []byte {
		res, err := e.client.Get(origin + sdk("/leases/%s/stream?live=%s", lease.LeaseToken, file))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if origin != e.base && (!strings.Contains(res.Header.Get("Cache-Control"), "no-store") || res.Header.Get("Referrer-Policy") != "no-referrer") {
			t.Fatal("edge response lacks privacy headers")
		}
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("live %s: status %d err %v", file, res.StatusCode, err)
		}
		return data
	}
	grant := func(state model.RecordingConsentState, scope string) {
		if _, err := e.svcs.SetConsent(context.Background(), s.ID, a.ProjectID, &h.Participant.ID, &host.ID, state, json.RawMessage(scope)); err != nil {
			t.Fatal(err)
		}
	}
	bandwidth := func() int64 {
		var value int64
		if err := e.db.QueryRow("SELECT COALESCE(sum(total_bandwidth_bytes),0) FROM live_usage WHERE project_id=$1", a.ProjectID).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	initial := bandwidth()
	grant(model.ConsentGranted, `["audio","camera"]`)
	get("master", 403)
	grant(model.ConsentGranted, `["live_audio","live_camera"]`)
	if bandwidth() != initial {
		t.Fatal("denied live request charged")
	}
	master := get("master", 200)
	if bandwidth() != initial+int64(len(master)) {
		t.Fatal("master playlist usage mismatch")
	}
	if bytes.Count(master, []byte("#EXT-X-STREAM-INF")) != 2 {
		t.Fatal("missing renditions")
	}
	var file string
	for _, variant := range []string{"0", "1"} {
		list := string(get(variant, 200))
		if strings.Contains(list, "#EXT-X-ENDLIST") {
			t.Fatal("finite playlist")
		}
		file = ""
		for _, line := range strings.Split(list, "\n") {
			if name, ok := strings.CutPrefix(line, "stream?live="); ok {
				file = name
				break
			}
		}
		if file == "" {
			t.Fatalf("empty rendition: %s", list)
		}
		cmd := exec.Command("ffmpeg", "-loglevel", "error", "-i", "pipe:0", "-map", "0:v", "-map", "0:a", "-f", "null", "-")
		base := bandwidth()
		data := get(file, 200)
		if bandwidth() != base+int64(len(data)) {
			t.Fatal("segment usage mismatch")
		}
		cmd.Stdin = bytes.NewReader(data)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("decode: %v %s", err, out)
		}
	}
	before := get("0", 200)
	waitFor(t, 7*time.Second, "advancing live playlist", func() bool { return !bytes.Equal(before, get("0", 200)) })
	// Handoff through the same session identity. Keep the viewer lease until
	// a real subscriber receives both media tracks.
	peer := dialSignal(t, e, a, s.ID, "subscriber", v.Token)
	defer peer.close()
	waitFor(t, 5*time.Second, "live handoff", func() bool {
		ids := peer.trackIDs()
		return len(ids) >= 2 && peer.count(ids[0]) > 3 && peer.count(ids[1]) > 3
	})
	grant(model.ConsentWithdrawn, "[]")
	get(file, 403)
	grant(model.ConsentGranted, `["live_audio","live_camera"]`)
	if !bytes.Contains(get("1", 200), []byte(".ts")) {
		t.Fatal("no live recovery after renewed permission")
	}
	if _, err := e.db.Exec("UPDATE live_viewer_leases SET expires_at=now()-interval '1 second' WHERE id=$1", lease.ID); err != nil {
		t.Fatal(err)
	}
	get("master", 401)
}

// Load the actual edge include into a disposable HTTP-only loopback server.
func loopbackEdge(t *testing.T, origin string) string {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	root := t.TempDir()
	include, err := filepath.Abs("../../../../../deploy/production/media-edge.conf.example")
	if err != nil {
		t.Fatal(err)
	}
	config := fmt.Sprintf(`daemon off; master_process off; pid nginx.pid; error_log stderr;
 events {} http {access_log off; upstream superso_media_origin {server %s;}
 server {listen %s; include "%s";}}`, strings.TrimPrefix(origin, "http://"), addr, include)
	path := filepath.Join(root, "nginx.conf")
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("nginx", "-p", root+"/", "-c", path, "-e", "stderr")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Signal(syscall.SIGTERM); _ = cmd.Wait() })
	waitFor(t, 3*time.Second, "loopback edge", func() bool {
		c, e := net.DialTimeout("tcp", addr, time.Millisecond*100)
		if e != nil {
			return false
		}
		c.Close()
		return true
	})
	return "http://" + addr
}
