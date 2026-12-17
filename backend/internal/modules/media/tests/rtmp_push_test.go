package tests

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
)

func TestRTMPHostPush(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, viewer := newUser(t, e, a, "Host"), newUser(t, e, a, "Viewer")
	sess := createLiveSession(t, e, a, host, nil)
	h := mustJoin(t, e, a, sess.ID, host, nil)
	v := mustJoin(t, e, a, sess.ID, viewer, nil)
	work := t.TempDir()
	video, audio := filepath.Join(work, "video.ivf"), filepath.Join(work, "audio.ogg")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-t", "3", "-c:v", "libvpx", "-g", "25", "-deadline", "realtime", video},
		{"-f", "lavfi", "-i", "sine=frequency=690:sample_rate=48000", "-t", "3", "-c:a", "libopus", "-page_duration", "20000", audio},
	} {
		if err := exec.Command("ffmpeg", args...).Run(); err != nil {
			t.Fatal(err)
		}
	}
	pub := dialSignal(t, e, a, sess.ID, "publisher", h.Token)
	publishEncoded(t, pub, video, audio)
	waitFor(t, 6*time.Second, "host microphone and camera", func() bool {
		var n int
		return e.db.QueryRow("SELECT count(*) FROM live_tracks WHERE session_id=$1 AND ended_at IS NULL", sess.ID).Scan(&n) == nil && n == 2
	})
	scope := []string{"live_audio", "live_camera", "rtmp_push"}
	consent := func(t *testing.T, u *endUser, proof, state string, scopes []string, want int) {
		t.Helper()
		response := do(t, e, req{Method: "PUT", Path: sdk("/sessions/%s/consent", sess.ID), APIKey: a.WriteKey, Bearer: u.Token, PToken: proof, Body: map[string]any{"consent_state": state, "scope": scopes}})
		expect(t, response, want, "")
	}
	t.Setenv("MEDIA_RTMP_PUSH_PROJECT", a.ProjectID.String())
	t.Setenv("MEDIA_RTMP_PUSH_SESSION", sess.ID.String())
	t.Setenv("MEDIA_RTMP_PUSH_TTL_SEC", "30")
	t.Setenv("MEDIA_RTMP_PUSH_PORT", "rtmp://example.invalid")
	consent(t, host, h.Token, "granted", scope, 403)
	for _, mode := range []string{"withdraw", "expire", "archive"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			ln, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := ln.Addr().(*net.TCPAddr).Port
			ln.Close()
			t.Setenv("MEDIA_RTMP_PUSH_PORT", fmt.Sprint(port))
			if mode == "expire" {
				t.Setenv("MEDIA_RTMP_PUSH_TTL_SEC", "8")
			}
			path := filepath.Join(t.TempDir(), "received.flv")
			receiver := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-loglevel", "error", "-listen", "1", "-analyzeduration", "200000", "-probesize", "32000", "-i", fmt.Sprintf("rtmp://127.0.0.1:%d/relay/program", port), "-map", "0:a:0", "-map", "0:v:0", "-c", "copy", "-flush_packets", "1", "-f", "flv", path)
			if err := receiver.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- receiver.Wait(); close(done) }()
			defer func() { cancel(); <-done }()
			t.Cleanup(func() { e.svcs.SFU().StopPush(sess.ID, h.Participant.ID) })
			t.Setenv("MEDIA_RTMP_PUSH_PROJECT", uuid.NewString())
			consent(t, host, h.Token, "granted", scope, 403)
			t.Setenv("MEDIA_RTMP_PUSH_PROJECT", a.ProjectID.String())
			consent(t, viewer, v.Token, "granted", scope, 403)
			consent(t, host, "", "granted", scope, 403)
			consent(t, host, h.Token, "granted", scope[1:], 403)
			consent(t, host, h.Token, "granted", scope[:2], 200)
			time.Sleep(300 * time.Millisecond)
			if e.svcs.SFU().Pushing(sess.ID) {
				t.Fatal("HLS permission enabled RTMP")
			}
			start := time.Now()
			consent(t, host, h.Token, "granted", scope, 200)
			if _, err := e.svcs.AnnounceE2EEKey(ctx, a.ProjectID, sess.ID, h.Participant.ID, 1, "eHl6", "x25519"); !mediaerr.Is(err, mediaerr.CodeConflict) {
				t.Fatal("concurrent encryption admitted")
			}
			waitFor(t, 7*time.Second, "independent RTMP data", func() bool {
				if !e.svcs.SFU().Pushing(sess.ID) {
					t.Fatal("encoder stopped before delivery")
				}
				info, err := os.Stat(path)
				return err == nil && info.Size() > 45000 && time.Since(start) > 3*time.Second
			})
			if mode == "archive" {
				mustExec(t, e, "UPDATE projects SET is_archived=true WHERE id=$1", a.ProjectID)
				defer mustExec(t, e, "UPDATE projects SET is_archived=false WHERE id=$1", a.ProjectID)
				waitFor(t, 3*time.Second, "project deactivation", func() bool { return !e.svcs.SFU().Pushing(sess.ID) })
			} else if mode == "withdraw" {
				consent(t, host, h.Token, "withdrawn", scope, 200)
				if e.svcs.SFU().Pushing(sess.ID) {
					t.Fatal("encoder active after withdrawal")
				}
			} else {
				waitFor(t, 10*time.Second, "natural encoder expiry", func() bool { return !e.svcs.SFU().Pushing(sess.ID) })
				if elapsed := time.Since(start); elapsed < 8*time.Second || elapsed > 11*time.Second {
					t.Fatal("unexpected output lifetime", elapsed)
				}
			}
			select {
			case err := <-done:
				if err != nil {
					t.Fatal("receiver failed", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("output still connected")
			}
			checkTone(t, path, 690)
			// Compare separated frames, avoiding frame duplication during
			// synchronization of the audio and video clocks at encoder startup.
			frames, err := exec.CommandContext(ctx, "ffmpeg", "-loglevel", "error", "-i", path, "-vf", "fps=4", "-frames:v", "2", "-pix_fmt", "gray", "-f", "rawvideo", "pipe:1").Output()
			if err != nil || !movingPattern(frames) {
				t.Fatal("missing decoded moving test pattern", len(frames), err)
			}
			if e.svcs.SFU().Pushing(sess.ID) {
				t.Fatal("unsolicited restart")
			}
		})
	}
}
