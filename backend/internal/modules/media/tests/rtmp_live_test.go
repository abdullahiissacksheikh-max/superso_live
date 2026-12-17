package tests

// TestRtmpLiveIntegration (F12-RTMP): end-to-end RTMP live stream integration.
//
// Requires mediamtx (checked via which mediamtx or /opt/homebrew/opt/mediamtx/bin/mediamtx)
// and ffmpeg. Skipped automatically when either is not found or the loopback port is in use.
//
// Flow:
//  1. In-process test server wired with real routes (no .env needed).
//  2. mediamtx started on :19352, configured to call the test server's webhook.
//  3. FFmpeg pushes a 8-second RTMP test stream to localhost:19352/live/{stream_key}.
//  4. Test waits for state=live, then stream ends, waits for state=ended.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
	"github.com/pion/webrtc/v3/pkg/media/ivfwriter"
	"github.com/pion/webrtc/v3/pkg/media/oggwriter"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"superso.io/core/internal/modules/media/model"
	mediaService "superso.io/core/internal/modules/media/service"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageservice "superso.io/core/internal/modules/storage/service"
	"sync/atomic"
	"testing"
	"time"
)

const rtmpTestWebhookSecret = "rtmp-live-integration-test-secret"
const mediamtxBin = "/opt/homebrew/opt/mediamtx/bin/mediamtx"

const rtmpTestPort = 19352 // non-standard to avoid conflict with real mediamtx

func findBin(bins ...string) string {
	for _, b := range bins {
		if _, err := os.Stat(b); err == nil {
			return b
		}
		if path, err := exec.LookPath(filepath.Base(b)); err == nil {
			return path
		}
	}
	return ""
}

func TestRtmpLiveIntegration(t *testing.T) {
	if os.Getenv("MEDIA_TEST_DATABASE_URL") == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set")
	}

	// Require mediamtx and ffmpeg.
	mtxBin := findBin(mediamtxBin, "mediamtx")
	if mtxBin == "" {
		t.Skip("mediamtx not found — skipping live RTMP integration test")
	}
	ffmpegBin := findBin("/opt/homebrew/bin/ffmpeg", "ffmpeg")
	if ffmpegBin == "" {
		t.Skip("ffmpeg not found — skipping live RTMP integration test")
	}

	// Check the RTMP port is free.
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", rtmpTestPort))
	if err != nil {
		t.Skipf("port %d in use — skipping live RTMP test: %v", rtmpTestPort, err)
	}
	ln.Close()

	t.Setenv("MEDIA_RTMP_WEBHOOK_SECRET", rtmpTestWebhookSecret)
	t.Setenv("MEDIA_RTMP_PULL_PORT", fmt.Sprint(rtmpTestPort))
	rtmpNotifyScript, err := filepath.Abs("../../../../../local/rtmp/rtmp-notify.sh")
	if err != nil {
		t.Fatal(err)
	}

	e := getEnv(t)
	a := newTenant(t, e)
	storeDir := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", storeDir)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(context.Background(), a.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: "local", IsEnabled: true, IsDefault: true, Config: map[string]any{"base_path": storeDir, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatal(err)
	}
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))
	host := newUser(t, e, a, "Host")

	s := createLiveSession(t, e, a, host, nil)
	owner := mustJoin(t, e, a, s.ID, host, nil)
	sub := dialSignal(t, e, a, s.ID, "subscriber", owner.Token)
	defer sub.close()

	// Create RTMP source, capture plain stream key.
	rCreate := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"name": "live-integration-test"},
	})
	expect(t, rCreate, 201, "")
	var src map[string]any
	rCreate.into(t, &src)
	plainKey, _ := src["stream_key"].(string)
	if plainKey == "" {
		t.Fatal("stream_key not returned")
	}

	// Write a temporary wrapper script and mediamtx config pointing to the
	// in-process test server.
	backendURL := e.base
	tmpDir := t.TempDir()

	// Wrapper script: sets env vars then delegates to rtmp-notify.sh.
	wrapScript := filepath.Join(tmpDir, "rtmp-hook.sh")
	wrapContent := fmt.Sprintf(`#!/usr/bin/env bash
export RTMP_WEBHOOK_URL=%q
export RTMP_WEBHOOK_SECRET=%q
exec bash %q "$1"
`, backendURL, rtmpTestWebhookSecret, rtmpNotifyScript)
	if err := os.WriteFile(wrapScript, []byte(wrapContent), 0700); err != nil {
		t.Fatalf("write wrapper script: %v", err)
	}

	endpoint, _ := url.Parse(backendURL)
	proxy := httputil.NewSingleHostReverseProxy(endpoint)
	checkEdge := func(action, ip, query, key, secret string, status int) {
		t.Helper()
		res := do(t, e, req{Method: "POST", Path: "/internal/rtmp/authorize", Headers: map[string]string{"X-Rtmp-Secret": secret}, Body: map[string]string{"action": action, "protocol": "rtmp", "ip": ip, "query": query, "path": "live/" + key}})
		if res.Status != status || strings.Contains(res.Raw, plainKey) {
			t.Fatal("unexpected edge decision", status, res.Status)
		}
	}
	checkEdge("publish", "192.0.2.1", "", plainKey, "", 401)
	checkEdge("publish", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 204)
	checkEdge("publish", "192.0.2.1", "x=1", plainKey, rtmpTestWebhookSecret, 403)
	checkEdge("read", "127.0.0.1", "", plainKey, rtmpTestWebhookSecret, 403)
	checkEdge("publish", "192.0.2.1", "", strings.Repeat("0", 64), rtmpTestWebhookSecret, 403)
	if _, err := e.db.Exec("UPDATE projects SET is_archived=true WHERE id=$1", a.ProjectID); err != nil {
		t.Fatal(err)
	}
	checkEdge("publish", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 403)
	if _, err := e.db.Exec("UPDATE projects SET is_archived=false WHERE id=$1", a.ProjectID); err != nil {
		t.Fatal(err)
	}
	var publishes, reads atomic.Int32
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/internal/rtmp/authorize" {
			w.WriteHeader(403)
			return
		}
		r.Header.Set("X-Rtmp-Secret", rtmpTestWebhookSecret)
		data, err := io.ReadAll(io.LimitReader(r.Body, 8193))
		var input struct{ Action string }
		if err != nil || len(data) > 8192 || json.Unmarshal(data, &input) != nil {
			w.WriteHeader(400)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(data))
		recorder := httptest.NewRecorder()
		proxy.ServeHTTP(recorder, r)
		if recorder.Code == 204 {
			switch input.Action {
			case "publish":
				publishes.Add(1)
			case "read":
				reads.Add(1)
			}
		}
		w.WriteHeader(recorder.Code)
	}))
	defer auth.Close()
	t.Cleanup(func() {
		if publishes.Load() < 2 || reads.Load() < 2 {
			t.Error("missing edge authorization")
		}
	})
	mtxCfg := fmt.Sprintf(`
logLevel: info
logDestinations: [stdout]
rtsp: false
rtmp: true
rtmpAddress: 127.0.0.1:%d
hls: false
webrtc: false
srt: false
authMethod: http
authHTTPAddress: %s/internal/rtmp/authorize
authHTTPExclude: []
paths:
  "~.*":
    runOnOnline: bash %s publish
    runOnOnlineRestart: false
    runOnOffline: bash %s publish_done
`, rtmpTestPort, auth.URL, wrapScript, wrapScript)

	cfgFile := filepath.Join(t.TempDir(), "mediamtx-test.yml")
	if err := os.WriteFile(cfgFile, []byte(mtxCfg), 0600); err != nil {
		t.Fatalf("write mediamtx config: %v", err)
	}

	// Start mediamtx.
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	mtxCmd := exec.CommandContext(ctx, mtxBin, cfgFile)
	mtxCmd.Dir = tmpDir
	if err := mtxCmd.Start(); err != nil {
		t.Fatalf("start mediamtx: %v", err)
	}
	defer func() {
		_ = mtxCmd.Process.Signal(os.Interrupt)
		_ = mtxCmd.Wait()
	}()

	// Wait for mediamtx RTMP to be ready.
	for i := 0; i < 20; i++ {
		if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", rtmpTestPort), 200*time.Millisecond); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
		if i == 19 {
			t.Fatal("mediamtx RTMP not ready after 2s")
		}
	}

	// Push a 8-second RTMP test stream with FFmpeg.
	rtmpURL := fmt.Sprintf("rtmp://127.0.0.1:%d/live/%s", rtmpTestPort, plainKey)
	ffCmd := exec.CommandContext(ctx, ffmpegBin,
		"-re", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=15",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100",
		"-t", "8", "-g", "15",
		"-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency",
		"-c:a", "aac",
		"-f", "flv", rtmpURL,
	)

	ffErrCh := make(chan error, 1)
	go func() { ffErrCh <- ffCmd.Run() }()

	// Wait for state to become live (up to 8 seconds).
	sourceLive := false
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		rList := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID), APIKey: a.ReadKey})
		if rList.Status == 200 {
			var sources []map[string]any
			if err := json.Unmarshal(rList.Data, &sources); err == nil && len(sources) > 0 {
				if state, _ := sources[0]["state"].(string); state == "live" {
					sourceLive = true
					break
				}
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	if !sourceLive {
		t.Error("RTMP source did not transition to live state within 8 seconds")
	}

	waitFor(t, 4*time.Second, "remote RTMP participant", func() bool { return len(sub.trackIDs()) >= 2 })
	participant, err := uuid.Parse(sub.streamOf(sub.trackIDs()[0]))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.svcs.SetConsent(ctx, s.ID, a.ProjectID, &participant, nil, model.ConsentGranted, json.RawMessage(`["audio","camera"]`)); err != nil {
		t.Fatal(err)
	}
	start := req{Method: "POST", Path: sdk("/sessions/%s/recording/start", s.ID), APIKey: a.WriteKey, Bearer: host.Token, PToken: owner.Token}
	expect(t, do(t, e, start), 201, "")
	time.Sleep(3 * time.Second)
	start.Path = sdk("/sessions/%s/recording/stop", s.ID)
	recording := do(t, e, start)
	expect(t, recording, 200, "")
	var job model.LiveProcessingJob
	recording.into(t, &job)
	var captured mediaService.RecordingTracksSource
	if err = json.Unmarshal(job.SourceRef, &captured); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, tr := range captured.Tracks {
		if tr.ParticipantID == participant && tr.FileID != uuid.Nil {
			file := markerFile(t, files, a.ProjectID, tr.FileID)
			if tr.Kind == "audio" {
				checkTone(t, file, 440)
			} else {
				checkPattern(t, file)
			}
			kinds[tr.Kind] = true
		}
	}
	if !kinds["audio"] || !kinds["video"] {
		t.Fatalf("missing captured tracks: %v", kinds)
	}
	// Wait for FFmpeg to finish (stream ends naturally after 8s).
	select {
	case ffErr := <-ffErrCh:
		if ffErr != nil && !strings.Contains(ffErr.Error(), "signal") {
			t.Errorf("ffmpeg exited: %v", ffErr)
		}
	case <-time.After(10 * time.Second):
		t.Error("ffmpeg did not exit within 10 seconds")
	}

	var audio, video bool
	for _, id := range sub.trackIDs() {
		if sub.count(id) > 5 {
			audio = audio || strings.HasPrefix(id, "audio-")
			video = video || strings.HasPrefix(id, "video-")
		}
	}
	if !audio || !video {
		t.Errorf("missing remote tracks, audio %t video %t", audio, video)
	}
	// Wait for state to become ended.
	sourceEnded := false
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rList := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID), APIKey: a.ReadKey})
		if rList.Status == 200 {
			var sources []map[string]any
			if err := json.Unmarshal(rList.Data, &sources); err == nil && len(sources) > 0 {
				if state, _ := sources[0]["state"].(string); state == "ended" {
					sourceEnded = true
					break
				}
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	if !sourceEnded {
		t.Error("RTMP source did not transition to ended state after stream stopped")
	}

	// Republish the same key. Reconnect must get a new guest and cannot inherit consent.
	sub.close()
	sub2 := dialSignal(t, e, a, s.ID, "subscriber", owner.Token)
	defer sub2.close()
	decoded := make(chan error, 4)
	sub2.pc.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if track.StreamID() == participant.String() {
			decoded <- errors.New("old guest identity reused")
			return
		}
		decoded <- decodeReconnectedTrack(ctx, tmpDir, track)
	})
	reconnect := exec.CommandContext(ctx, ffmpegBin, ffCmd.Args[1:]...)
	if err = reconnect.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if reconnect.ProcessState == nil {
			_ = reconnect.Process.Kill()
			_ = reconnect.Wait()
		}
	}()
	waitFor(t, 6*time.Second, "second publisher live", func() bool {
		sources, e2 := e.svcs.ListRtmpSources(ctx, s.ID)
		return e2 == nil && len(sources) == 1 && sources[0].State == model.RtmpStateLive
	})
	checkEdge("read", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 403)
	checkEdge("publish", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 403)
	if err := e.svcs.HandleRtmpPublisher(ctx, e.svcs.HashStreamKey(plainKey), plainKey, "publish_done"); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		select {
		case e2 := <-decoded:
			if e2 != nil {
				t.Fatal(e2)
			}
		case <-time.After(8 * time.Second):
			t.Fatal("no decoded RTMP track after reconnect")
		}
	}
	if err = reconnect.Wait(); err != nil {
		t.Fatal(err)
	}
	sourceID, err := uuid.Parse(src["id"].(string))
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, 4*time.Second, "reconnected publisher cleanup", func() bool {
		source, e2 := e.svcs.GetRtmpSource(ctx, sourceID, a.ProjectID)
		return e2 == nil && source.State == model.RtmpStateEnded
	})
	checkEdge("publish", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 204)
	mustExec(t, e, "INSERT INTO media_e2ee_keys(session_id,participant_id,epoch,public_key) VALUES($1,$2,1,'synthetic')", s.ID, owner.Participant.ID)
	checkEdge("publish", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 403)
	mustExec(t, e, "DELETE FROM media_e2ee_keys WHERE participant_id=$1 AND epoch=1", owner.Participant.ID)
	if _, _, err = e.svcs.RegenerateStreamKey(ctx, sourceID, s.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}
	checkEdge("publish", "192.0.2.1", "", plainKey, rtmpTestWebhookSecret, 403)
	if err = e.svcs.HandleRtmpPublisher(ctx, e.svcs.HashStreamKey(plainKey), plainKey, "publish"); err == nil {
		t.Fatal("retired stream key accepted")
	}
}

// Decode the reconnected subscriber's actual Opus and VP8 RTP, independently
// of the SFU packet counters, callback status and stored track references.
func decodeReconnectedTrack(ctx context.Context, dir string, tr *webrtc.TrackRemote) error {
	type writer interface {
		WriteRTP(*rtp.Packet) error
		Close() error
	}
	var w writer
	var err error
	audio := tr.Kind() == webrtc.RTPCodecTypeAudio
	path := filepath.Join(dir, "remote.ivf")
	if audio {
		path = filepath.Join(dir, "remote.ogg")
		w, err = oggwriter.New(path, 48000, 2)
	} else {
		w, err = ivfwriter.New(path)
	}
	if err != nil {
		return err
	}
	var first, last uint32
	count := 0
	start := time.Now()
	for time.Since(start) < 2300*time.Millisecond {
		p, _, e := tr.ReadRTP()
		if e != nil {
			w.Close()
			return e
		}
		if count == 0 {
			first = p.Timestamp
		}
		last = p.Timestamp
		count++
		if e = w.WriteRTP(p); e != nil {
			w.Close()
			return e
		}
	}
	if last == first {
		return errors.New("RTP timestamps did not advance")
	}
	if err = w.Close(); err != nil {
		return err
	}
	args := []string{"-loglevel", "error", "-i", path}
	if audio {
		args = append(args, "-f", "s16le", "-ar", "48000", "-ac", "1")
	} else {
		args = append(args, "-frames:v", "2", "-pix_fmt", "gray", "-f", "rawvideo")
	}
	buf, e := exec.CommandContext(ctx, "ffmpeg", append(args, "pipe:1")...).Output()
	if e != nil || len(buf) < 48000 || (audio && !hasTone(buf, 440)) || (!audio && !movingPattern(buf)) {
		return fmt.Errorf("decode %s returned %d bytes, %v", tr.Kind(), len(buf), e)
	}
	return nil
}
