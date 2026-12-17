package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"image/jpeg"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
	"github.com/pion/webrtc/v3/pkg/media"
	"github.com/pion/webrtc/v3/pkg/media/ivfreader"
	"github.com/pion/webrtc/v3/pkg/media/oggreader"
	"superso.io/core/internal/modules/media/model"
	mediaService "superso.io/core/internal/modules/media/service"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageservice "superso.io/core/internal/modules/storage/service"
)

// publishEncoded sends real VP8 and/or Opus until the test ends.
func publishEncoded(t *testing.T, c *rtcClient, videoFile, audioFile string, label ...string) (videoPaused *atomic.Bool) {
	t.Helper()
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	videoPaused = &atomic.Bool{}
	var pumps []func()
	add := func(mime, id, source string, run func(*webrtc.TrackLocalStaticSample) func()) {
		track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: mime}, id, "s-"+id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.pc.AddTrack(track); err != nil {
			t.Fatal(err)
		}
		c.send(map[string]any{"type": "track_info", "track_id": id, "source": source})
		pumps = append(pumps, run(track))
	}
	loop := func(every time.Duration, next func() ([]byte, bool), track *webrtc.TrackLocalStaticSample) func() {
		return func() {
			tick := time.NewTicker(every)
			defer tick.Stop()
			for {
				select {
				case <-stop:
					return
				case <-tick.C:
				}
				if track.Kind() == webrtc.RTPCodecTypeVideo && videoPaused.Load() {
					continue
				}
				data, ok := next()
				if !ok || track.WriteSample(media.Sample{Data: data, Duration: every}) != nil {
					return
				}
			}
		}
	}
	if videoFile != "" {
		source := "camera"
		if len(label) > 0 {
			source = label[0]
		}
		add(webrtc.MimeTypeVP8, source+"-"+uuid.NewString()[:8], source, func(track *webrtc.TrackLocalStaticSample) func() {
			var reader *ivfreader.IVFReader
			var f *os.File
			return loop(40*time.Millisecond, func() ([]byte, bool) {
				for range 2 {
					if reader != nil {
						if frame, _, err := reader.ParseNextFrame(); err == nil {
							return frame, true
						}
						f.Close()
					}
					var err error
					if f, err = os.Open(videoFile); err != nil {
						return nil, false
					}
					if reader, _, err = ivfreader.NewWith(f); err != nil {
						return nil, false
					}
				}
				return nil, false
			}, track)
		})
	}
	if audioFile != "" {
		add(webrtc.MimeTypeOpus, "mic-"+uuid.NewString()[:8], "microphone", func(track *webrtc.TrackLocalStaticSample) func() {
			var reader *oggreader.OggReader
			var f *os.File
			return loop(20*time.Millisecond, func() ([]byte, bool) {
				for range 2 {
					if reader != nil {
						page, _, err := reader.ParseNextPage()
						if err == nil {
							return page, true
						}
						f.Close()
					}
					var err error
					if f, err = os.Open(audioFile); err != nil {
						return nil, false
					}
					if reader, _, err = oggreader.NewWith(f); err != nil {
						return nil, false
					}
				}
				return nil, false
			}, track)
		})
	}
	offer, err := c.pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.pc.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}
	c.send(map[string]any{"type": "offer", "sdp": offer.SDP})
	select {
	case <-c.answered:
	case <-time.After(5 * time.Second):
		t.Fatal("publisher got no answer")
	}
	for _, p := range pumps {
		go p()
	}
	return videoPaused
}

// TestServerRecordingCapturesConsentingParticipants records a real WebRTC
// session and composites it with the worker binary.
func TestServerRecordingCapturesConsentingParticipants(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not found")
	}
	e := getEnv(t)
	ctx := context.Background()
	work := t.TempDir()
	videoFile, audioFile := filepath.Join(work, "v.ivf"), filepath.Join(work, "a.ogg")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-t", "8", "-c:v", "libvpx", "-g", "25", "-deadline", "realtime", videoFile},
		// One Opus packet per Ogg page, as the reader returns a page at a time.
		{"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "8", "-c:a", "libopus", "-page_duration", "20000", audioFile},
	} {
		if out, err := exec.Command("ffmpeg", append([]string{"-y", "-loglevel", "error"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("fixture: %v %s", err, out)
		}
	}

	a := newTenant(t, e)
	storeDir := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", storeDir)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: "local", IsEnabled: true, IsDefault: true,
		Config: map[string]any{"base_path": storeDir, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatal(err)
	}
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))

	alice, bob := newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	sess := createLiveSession(t, e, a, alice, nil)
	aj := mustJoin(t, e, a, sess.ID, alice, nil)
	bj := mustJoin(t, e, a, sess.ID, bob, nil)

	start := req{Method: "POST", Path: sdk("/sessions/%s/recording/start", sess.ID), APIKey: a.WriteKey, Bearer: alice.Token, PToken: aj.Token}
	// Nobody has consented yet, and a guest who is not the host cannot start it.
	expect(t, do(t, e, start), 403, "MEDIA_FORBIDDEN")
	aliceID := aj.Participant.ID
	if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &aliceID, &alice.ID, model.ConsentGranted, json.RawMessage(`[]`)); err != nil {
		t.Fatal(err)
	}
	guest := start
	guest.Bearer, guest.PToken = bob.Token, bj.Token
	if r := do(t, e, guest); r.Status != 403 {
		t.Fatalf("guest started a recording: %d", r.Status)
	}

	pubA := dialSignal(t, e, a, sess.ID, "publisher", aj.Token)
	pubB := dialSignal(t, e, a, sess.ID, "publisher", bj.Token)
	aliceCamera := publishEncoded(t, pubA, videoFile, audioFile)
	bobAudio := filepath.Join(work, "bob.ogg")
	if err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=880:sample_rate=48000", "-t", "8", "-c:a", "libopus", "-page_duration", "20000", bobAudio).Run(); err != nil {
		t.Fatal(err)
	}
	publishEncoded(t, pubB, "", bobAudio)
	time.Sleep(500 * time.Millisecond)

	expect(t, do(t, e, start), 201, "")
	if r := do(t, e, start); r.Status != 409 {
		t.Fatalf("second start: %d", r.Status)
	}
	time.Sleep(3 * time.Second)
	// Bob consents late, and Alice's camera goes silent for longer than FFmpeg
	// waits, then resumes.
	bobID := bj.Participant.ID
	consent := func(state model.RecordingConsentState) {
		if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &bobID, &bob.ID, state, json.RawMessage(`[]`)); err != nil {
			t.Fatal(err)
		}
	}
	consent(model.ConsentGranted)
	aliceCamera.Store(true)
	time.Sleep(13 * time.Second)
	aliceCamera.Store(false)
	time.Sleep(4 * time.Second)

	stop := start
	stop.Path = sdk("/sessions/%s/recording/stop", sess.ID)
	r := do(t, e, stop)
	expect(t, r, 200, "")
	var job model.LiveProcessingJob
	r.into(t, &job)
	var source mediaService.RecordingTracksSource
	if err := json.Unmarshal(job.SourceRef, &source); err != nil {
		t.Fatal(err)
	}
	video := 0
	var bobOffset int64 = -1
	for _, track := range source.Tracks {
		switch {
		case track.ParticipantID == aliceID && track.Kind == "video":
			video++
		case track.ParticipantID == bobID:
			bobOffset = track.OffsetMS
		}
	}
	if video < 2 {
		t.Fatalf("the camera did not resume in a new segment: %s", job.SourceRef)
	}
	if bobOffset < 2500 {
		t.Fatalf("Bob was recorded from %d ms, before consenting or not at all: %s", bobOffset, job.SourceRef)
	}

	// A withdrawal during the recording removes everything of that participant.
	expect(t, do(t, e, start), 201, "")
	time.Sleep(3 * time.Second)
	consent(model.ConsentWithdrawn)
	time.Sleep(2 * time.Second)
	second := do(t, e, stopReq(start, sess.ID))
	expect(t, second, 200, "")
	var secondJob model.LiveProcessingJob
	second.into(t, &secondJob)
	if strings.Contains(string(secondJob.SourceRef), bobID.String()) || !strings.Contains(string(secondJob.SourceRef), aliceID.String()) {
		t.Fatalf("tracks after withdrawal: %s", secondJob.SourceRef)
	}
	if _, err := e.svcs.CancelJob(ctx, secondJob.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}

	// A session host cannot point a job at arbitrary project files.
	forged := req{Method: "POST", Path: sdk("/sessions/%s/jobs", sess.ID), APIKey: a.WriteKey, Bearer: alice.Token, PToken: aj.Token,
		Body: map[string]any{"job_type": "record_composite", "source_ref": map[string]any{"type": "storage", "file_id": source.Tracks[0].FileID}}}
	expect(t, do(t, e, forged), 403, "MEDIA_FORBIDDEN")

	bin := filepath.Join(work, "media-worker")
	gomod, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		t.Fatal(err)
	}
	build := exec.Command("go", "build", "-o", bin, "./cmd/media-worker")
	build.Dir = filepath.Dir(strings.TrimSpace(string(gomod)))
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build worker: %v %s", err, out)
	}
	wctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	worker := exec.CommandContext(wctx, bin)
	worker.Env = append(os.Environ(), "MEDIA_WORKER_POLL_MS=200", "MEDIA_WORKER_ID=capture-test",
		"MEDIA_WORKER_JOB_TYPES=record_composite,record_individual", "STORAGE_LOCAL_ROOT="+storeDir)
	worker.Stderr = os.Stderr
	if err := worker.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = worker.Process.Signal(os.Interrupt); _ = worker.Wait() }()
	var done *model.LiveProcessingJob
	for deadline := time.Now().Add(60 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		j, err := e.svcs.GetJob(ctx, job.ID)
		if err == nil && (j.State == model.JobStateDone || j.State == model.JobStateFailed) {
			done = j
			break
		}
	}
	if done == nil || done.State != model.JobStateDone {
		if done != nil && done.ErrorMessage != nil {
			t.Fatalf("composite failed: %s", *done.ErrorMessage)
		}
		t.Fatal("composite job did not finish (other pending jobs may be ahead of it)")
	}

	// Rebuild the playlist locally and decode it.
	var result struct {
		StorageFileID uuid.UUID `json:"storage_file_id"`
	}
	if err := json.Unmarshal(done.ResultRef, &result); err != nil {
		t.Fatal(err)
	}
	save := func(id uuid.UUID, name string) []byte {
		_, body, err := files.ReadFile(ctx, a.ProjectID, id)
		if err != nil {
			t.Fatal(err)
		}
		defer body.Close()
		data, err := io.ReadAll(body)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
		return data
	}
	manifest := string(save(result.StorageFileID, "raw.m3u8"))
	lines := strings.Split(manifest, "\n")
	for i, line := range lines {
		if ref, ok := strings.CutPrefix(line, "superso-file:"); ok {
			name := "seg" + strconv.Itoa(i) + ".ts"
			save(uuid.MustParse(ref), name)
			lines[i] = name
		}
	}
	playlist := filepath.Join(work, "play.m3u8")
	if err := os.WriteFile(playlist, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	checkTone(t, playlist, 440)
	probe, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_type:format=duration", "-of", "default=nw=1", playlist).CombinedOutput()
	if err != nil {
		t.Fatalf("ffprobe: %v %s", err, probe)
	}
	out := string(probe)
	var seconds float64
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(line, "duration="); ok {
			seconds, _ = strconv.ParseFloat(strings.TrimSpace(v), 64)
		}
	}
	if !strings.Contains(out, "codec_type=video") || !strings.Contains(out, "codec_type=audio") || seconds < 17 || seconds > 25 {
		t.Fatalf("recording is not the captured meeting: %s", out)
	}
	if out, err := exec.Command("ffmpeg", "-v", "error", "-i", playlist, "-f", "null", "-").CombinedOutput(); err != nil {
		t.Fatalf("decode: %v %s", err, out)
	}
	// The video poster must decode through the same authenticated lease as the manifest.
	issuedPoster := do(t, e, req{Method: "POST", Path: adm(a, "/sessions/%s/leases", sess.ID), Bearer: a.AdminJWT, Body: map[string]any{"job_id": job.ID}})
	expect(t, issuedPoster, 201, "")
	var lease model.LiveViewerLease
	issuedPoster.into(t, &lease)
	read := func(token, suffix string, status int) []byte {
		t.Helper()
		res, err := e.client.Get(e.base + sdk("/leases/%s/stream", token) + suffix)
		if err != nil {
			t.Fatal("lease transport failed")
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("playback expected %d, received %d", status, res.StatusCode)
		}
		return body
	}
	poster, err := jpeg.Decode(bytes.NewReader(read(lease.LeaseToken, "?thumbnail=1", 200)))
	if err != nil || poster.Bounds().Dx() != 320 || poster.Bounds().Dy() != 180 {
		t.Fatal("invalid recording poster", err)
	}
	if err := e.svcs.RevokeViewerLease(ctx, lease.LeaseToken); err != nil {
		t.Fatal(err)
	}
	read(lease.LeaseToken, "?thumbnail=1", 401)
	// Narrow Alice to microphone. The export must contain neither camera nor Bob.
	grant := func(state model.RecordingConsentState) {
		if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &aliceID, &alice.ID, state, json.RawMessage(`["audio"]`)); err != nil {
			t.Fatal(err)
		}
	}
	grant(model.ConsentGranted)
	export := func(id uuid.UUID) req {
		return req{Method: "POST", Path: adm(a, "/sessions/%s/jobs", sess.ID), Bearer: a.AdminJWT, Body: map[string]any{"job_type": "record_individual", "source_ref": map[string]any{"capture_id": job.ID, "participant_id": id, "tracks": source.Tracks}}}
	}
	expect(t, do(t, e, export(bobID)), 403, "")
	forged.Body = export(aliceID).Body
	expect(t, do(t, e, forged), 403, "")
	created := do(t, e, export(aliceID))
	expect(t, created, 201, "")
	var single model.LiveProcessingJob
	created.into(t, &single)
	if strings.Contains(string(single.SourceRef), "tracks") {
		t.Fatal("retained arbitrary input files")
	}
	waitFor(t, 30*time.Second, "individual export", func() bool {
		item, err := e.svcs.GetJob(ctx, single.ID)
		if err != nil || item.State != model.JobStateDone {
			return false
		}
		single = *item
		return true
	})
	viewer := req{Method: "POST", Path: sdk("/sessions/%s/leases", sess.ID), APIKey: a.WriteKey, Bearer: alice.Token, PToken: aj.Token, Body: map[string]any{"job_id": single.ID}}
	expect(t, do(t, e, viewer), 403, "")
	viewer.Path = adm(a, "/sessions/%s/leases", sess.ID)
	viewer.APIKey, viewer.PToken, viewer.Bearer = "", "", a.AdminJWT
	viewer.Body = map[string]any{"job_id": single.ID, "participant_id": aliceID}
	expect(t, do(t, e, viewer), 400, "")
	viewer.Body = map[string]any{"job_id": single.ID}
	issued := do(t, e, viewer)
	expect(t, issued, 201, "")
	issued.into(t, &lease)
	read(lease.LeaseToken, "?thumbnail=1", 404)
	if !bytes.Contains(read(lease.LeaseToken, "", 200), []byte("segments/")) {
		t.Fatal("missing individual playlist")
	}
	var audioResult struct {
		StorageFileID uuid.UUID `json:"storage_file_id"`
	}
	if err := json.Unmarshal(single.ResultRef, &audioResult); err != nil {
		t.Fatal(err)
	}
	audioLines := strings.Split(string(save(audioResult.StorageFileID, "audio.m3u8")), "\n")
	for i, line := range audioLines {
		if ref, ok := strings.CutPrefix(line, "superso-file:"); ok {
			name := "audio" + strconv.Itoa(i) + ".ts"
			save(uuid.MustParse(ref), name)
			audioLines[i] = name
		}
	}
	audioList := filepath.Join(work, "individual.m3u8")
	if err := os.WriteFile(audioList, []byte(strings.Join(audioLines, "\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkTone(t, audioList, 440)
	pcm, err := exec.Command("ffmpeg", "-v", "error", "-i", audioList, "-vn", "-f", "s16le", "-ar", "48000", "-ac", "1", "pipe:1").Output()
	if err != nil || hasTone(pcm, 880) {
		t.Fatal("other participant in individual output", err)
	}
	mixed, err := exec.Command("ffmpeg", "-v", "error", "-i", playlist, "-vn", "-f", "s16le", "-ar", "48000", "-ac", "1", "pipe:1").Output()
	if err != nil || !hasTone(mixed, 880) {
		t.Fatal("missing second participant in composite", err)
	}
	info, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_type", "-of", "csv=p=0", audioList).Output()
	if err != nil || bytes.Contains(info, []byte("video")) {
		t.Fatal("video outside scoped individual export", err)
	}
	grant(model.ConsentWithdrawn)
	read(lease.LeaseToken, "", 403)
	grant(model.ConsentGranted)
	read(lease.LeaseToken, "", 403)
	if err := e.svcs.DeleteJob(ctx, job.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := files.GetFile(ctx, audioResult.StorageFileID, a.ProjectID); err == nil {
		t.Fatal("orphaned individual export")
	}
	if _, err := e.svcs.GetJob(ctx, single.ID); err == nil {
		t.Fatal("individual job survived parent deletion")
	}
	expect(t, do(t, e, export(aliceID)), 404, "")
	t.Logf("recorded %.1fs, %d tracks", seconds, len(source.Tracks))
}

func stopReq(start req, sessionID uuid.UUID) req {
	start.Path = sdk("/sessions/%s/recording/stop", sessionID)
	return start
}

func TestScopedRecordingPause(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not found")
	}
	e := getEnv(t)
	ctx := context.Background()
	work := t.TempDir()
	videoFile, audioFile := filepath.Join(work, "v.ivf"), filepath.Join(work, "a.ogg")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-t", "8", "-c:v", "libvpx", "-g", "25", "-deadline", "realtime", videoFile},
		// One Opus packet per Ogg page, as the reader returns a page at a time.
		{"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "8", "-c:a", "libopus", "-page_duration", "20000", audioFile},
	} {
		if out, err := exec.Command("ffmpeg", append([]string{"-y", "-loglevel", "error"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("fixture: %v %s", err, out)
		}
	}

	a := newTenant(t, e)
	storeDir := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", storeDir)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: "local", IsEnabled: true, IsDefault: true,
		Config: map[string]any{"base_path": storeDir, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatal(err)
	}
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))

	alice, bob := newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	sess := createLiveSession(t, e, a, alice, nil)
	aj := mustJoin(t, e, a, sess.ID, alice, nil)
	_ = mustJoin(t, e, a, sess.ID, bob, nil)

	start := req{Method: "POST", Path: sdk("/sessions/%s/recording/start", sess.ID), APIKey: a.WriteKey, Bearer: alice.Token, PToken: aj.Token}

	aliceID := aj.Participant.ID
	guest := start
	guest.Bearer = bob.Token
	guest.PToken = ""
	stop := stopReq(start, sess.ID)
	pub := dialSignal(t, e, a, sess.ID, "publisher", aj.Token)
	publishEncoded(t, pub, videoFile, audioFile)
	time.Sleep(500 * time.Millisecond)
	// Host pause closes sinks, and the resumed audio-only grant excludes camera.
	if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &aliceID, &alice.ID, model.ConsentGranted, json.RawMessage(`["audio"]`)); err != nil {
		t.Fatal(err)
	}
	pause, resume := start, start
	pause.Path = sdk("/sessions/%s/recording/pause", sess.ID)
	resume.Path = sdk("/sessions/%s/recording/resume", sess.ID)
	expect(t, do(t, e, pause), 409, "")
	expect(t, do(t, e, start), 201, "")
	time.Sleep(3 * time.Second)
	forbidden := guest
	forbidden.Path = pause.Path
	expect(t, do(t, e, forbidden), 403, "")
	for range 2 {
		expect(t, do(t, e, pause), 200, "")
	}
	active, paused, partial := e.svcs.RecordingStatus(sess.ID)
	if !active || !paused || partial {
		t.Fatal("incorrect pause status")
	}
	time.Sleep(2 * time.Second)
	for range 2 {
		expect(t, do(t, e, resume), 200, "")
	}
	time.Sleep(3 * time.Second)
	third := do(t, e, stop)
	expect(t, third, 200, "")
	var audioJob model.LiveProcessingJob
	third.into(t, &audioJob)
	var audioOnly mediaService.RecordingTracksSource
	if err := json.Unmarshal(audioJob.SourceRef, &audioOnly); err != nil {
		t.Fatal(err)
	}
	var early, late bool
	for _, tr := range audioOnly.Tracks {
		if tr.Kind != "audio" || tr.ParticipantID != aliceID {
			t.Fatal("out of scope media", tr)
		}
		checkTone(t, markerFile(t, files, a.ProjectID, tr.FileID), 440)
		early = early || tr.OffsetMS < 3000
		late = late || tr.OffsetMS >= 5000
	}
	if !early || !late {
		t.Fatalf("pause failed to split audio: %+v", audioOnly)
	}
	if _, err := e.svcs.CancelJob(ctx, audioJob.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}

	if err := e.svcs.DeleteJob(ctx, audioJob.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}
	for _, tr := range audioOnly.Tracks {
		if _, err := files.GetFile(ctx, tr.FileID, a.ProjectID); err == nil {
			t.Fatal("source survived deletion")
		}
	}
}

// Exercise both a closed segment and a currently open Matroska stream.
// In both cases the publisher exits without Go cleanup or StopRecording.
func TestCaptureProcessRecovery(t *testing.T)       { testCaptureProcessRecovery(t, false) }
func TestActiveCaptureProcessRecovery(t *testing.T) { testCaptureProcessRecovery(t, true) }
func testCaptureProcessRecovery(t *testing.T, active bool) {
	e := getEnv(t)
	ctx := context.Background()
	phase := os.Getenv("MEDIA_CAPTURE_TEST_CHILD")
	if active && phase == "" {
		runCaptureRestart(t)
		return
	}
	if active {
		if err := e.svcs.ConfigureNode(ctx); err != nil || !e.svcs.Clustered() {
			t.Fatal("configure recording node", err)
		}
		defer e.svcs.StopNode(ctx)
		pulse, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); e.svcs.RunNode(pulse) }()
		defer func() { cancel(); <-done }()
	}
	if phase == "1" {
		root := os.Getenv("MEDIA_CAPTURE_ROOT")
		work := os.Getenv("STORAGE_LOCAL_ROOT")
		a := newTenant(t, e)
		files := storageservice.NewStorageServices(e.db)
		if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{
			Provider: "local", IsEnabled: true, IsDefault: true, Config: map[string]any{"base_path": work, "base_url": "http://unused.invalid"}}); err != nil {
			t.Fatal(err)
		}
		e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))
		host := newUser(t, e, a, "Host")
		sess := createLiveSession(t, e, a, host, nil)
		if active {
			mustExec(t, e, "UPDATE live_sessions SET preferred_region=$1 WHERE id=$2", os.Getenv("MEDIA_NODE_REGION"), sess.ID)
		}
		joined := mustJoin(t, e, a, sess.ID, host, nil)
		br := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", sess.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Audio"}})
		expect(t, br, 201, "")
		var room model.BreakoutRoom
		br.into(t, &room)
		audio := filepath.Join(work, "tone.ogg")
		if err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=700:sample_rate=48000", "-t", "6", "-c:a", "libopus", "-page_duration", "20000", audio).Run(); err != nil {
			t.Fatal(err)
		}
		if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &joined.Participant.ID, &host.ID, model.ConsentGranted, json.RawMessage(`["audio"]`)); err != nil {
			t.Fatal(err)
		}
		pub := dialSignal(t, e, a, sess.ID, "publisher", joined.Token, "breakout_room_id", room.ID.String())
		publishEncoded(t, pub, "", audio)
		start := req{Method: "POST", Path: sdk("/sessions/%s/recording/start?breakout_room_id=%s", sess.ID, room.ID), APIKey: a.WriteKey, Bearer: host.Token, PToken: joined.Token}
		expect(t, do(t, e, start), 201, "")
		time.Sleep(4 * time.Second)
		if !active {
			start.Path = strings.Replace(start.Path, "/start?", "/pause?", 1)
			expect(t, do(t, e, start), 200, "")
		}
		waitFor(t, 18*time.Second, "durable breakout audio", func() bool {
			entries, _ := filepath.Glob(filepath.Join(root, "*", "track-*.mkv"))
			if len(entries) != 1 {
				return false
			}
			info, err := os.Stat(entries[0])
			return err == nil && info.Size() > 5000
		})
		if active {
			if watchedFailures.Load() != 0 {
				t.Fatal("failure before crash")
			}
			if err := os.WriteFile(filepath.Join(work, "kill-ready"), nil, 0600); err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Minute)
			t.Fatal("parent did not terminate media")
		}
		os.Exit(77)
	}
	root := os.Getenv("MEDIA_CAPTURE_ROOT")
	if !active {
		root = t.TempDir()
		if err := os.Chmod(root, 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MEDIA_CAPTURE_ROOT", root)
		t.Setenv("STORAGE_LOCAL_ROOT", t.TempDir())
		child := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
		child.Env = append(os.Environ(), "MEDIA_CAPTURE_TEST_CHILD=1")
		out, err := child.CombinedOutput()
		if err == nil || child.ProcessState.ExitCode() != 77 {
			t.Fatalf("child did not reach crash checkpoint: %v (%d private diagnostic bytes)", err, len(out))
		}
	}
	dirs, err := os.ReadDir(root)
	if err != nil || len(dirs) != 1 {
		t.Fatal("missing capture spool", err)
	}
	id := uuid.MustParse(dirs[0].Name())
	files := storageservice.NewStorageServices(e.db)
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))
	for range 2 {
		if err := e.svcs.RecoverCaptures(ctx); err != nil {
			t.Fatal(err)
		}
	}
	job, err := e.svcs.GetJob(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var src mediaService.RecordingTracksSource
	if err := json.Unmarshal(job.SourceRef, &src); err != nil || !src.Partial || src.BreakoutID == nil || len(src.Tracks) != 1 || src.Tracks[0].Kind != "audio" {
		t.Fatal("invalid recovered recording", src, err)
	}
	if dirs, _ := os.ReadDir(root); len(dirs) != 0 {
		t.Fatal("scratch not reconciled")
	}
	if _, err := files.GetFile(ctx, src.Tracks[0].FileID, job.ProjectID); err != nil {
		t.Fatal(err)
	}
	marker := markerFile(t, files, job.ProjectID, src.Tracks[0].FileID)
	checkTone(t, marker, 700)
	duration, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", marker).Output()
	seconds, parseErr := strconv.ParseFloat(strings.TrimSpace(string(duration)), 64)
	if err != nil || parseErr != nil || seconds < 0.2 {
		t.Fatal("recovered track unusable by compositor", err, parseErr)
	}
	original, err := e.svcs.SessionInProject(ctx, job.ProjectID, job.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		verifySuccessorRoom(t, e, original, src.Tracks[0].ParticipantID)
	}
	actor := mediaService.SystemActor(job.ProjectID)
	ended, err := e.svcs.EndSession(ctx, actor, original, model.EndedReasonHostEnded)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svcs.PurgeSession(ctx, actor, ended); err == nil {
		t.Fatal("purged pending processing")
	}
	if _, err := e.svcs.CancelJob(ctx, id, job.SessionID, job.ProjectID); err != nil {
		t.Fatal(err)
	}
	if err := e.svcs.PurgeSession(ctx, actor, ended); err != nil {
		t.Fatal(err)
	}
	if _, err := files.GetFile(ctx, src.Tracks[0].FileID, job.ProjectID); err == nil {
		t.Fatal("purge retained breakout source")
	}
}

func TestScreenRecordingScope(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not found")
	}
	e := getEnv(t)
	ctx := context.Background()
	work := t.TempDir()
	videoFile, audioFile := filepath.Join(work, "v.ivf"), filepath.Join(work, "a.ogg")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-t", "8", "-c:v", "libvpx", "-g", "25", "-deadline", "realtime", videoFile},
		// One Opus packet per Ogg page, as the reader returns a page at a time.
		{"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "8", "-c:a", "libopus", "-page_duration", "20000", audioFile},
	} {
		if out, err := exec.Command("ffmpeg", append([]string{"-y", "-loglevel", "error"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("fixture: %v %s", err, out)
		}
	}

	a := newTenant(t, e)
	storeDir := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", storeDir)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: "local", IsEnabled: true, IsDefault: true,
		Config: map[string]any{"base_path": storeDir, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatal(err)
	}
	e.svcs.SetRecordingStorage(mediaService.NewMediaStorageIntegration(files))

	alice, bob := newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	sess := createLiveSession(t, e, a, alice, nil)
	aj := mustJoin(t, e, a, sess.ID, alice, nil)
	_ = mustJoin(t, e, a, sess.ID, bob, nil)

	start := req{Method: "POST", Path: sdk("/sessions/%s/recording/start", sess.ID), APIKey: a.WriteKey, Bearer: alice.Token, PToken: aj.Token}

	aliceID := aj.Participant.ID
	stop := stopReq(start, sess.ID)
	pub := dialSignal(t, e, a, sess.ID, "publisher", aj.Token)
	publishEncoded(t, pub, videoFile, audioFile, "screen")
	grant := func(scope string) {
		if _, err := e.svcs.SetConsent(ctx, sess.ID, a.ProjectID, &aliceID, &alice.ID, model.ConsentGranted, json.RawMessage(scope)); err != nil {
			t.Fatal(err)
		}
	}
	grant(`["camera"]`)
	expect(t, do(t, e, start), 201, "")
	time.Sleep(2200 * time.Millisecond)
	grant(`["screen"]`)
	time.Sleep(3500 * time.Millisecond)
	r := do(t, e, stop)
	expect(t, r, 200, "")
	var job model.LiveProcessingJob
	r.into(t, &job)
	var src mediaService.RecordingTracksSource
	if json.Unmarshal(job.SourceRef, &src) != nil || len(src.Tracks) == 0 {
		t.Fatal("missing screen")
	}
	for _, tr := range src.Tracks {
		if tr.Source != "screen" || tr.OffsetMS < 2000 {
			t.Fatal("unpermitted source or early screen", tr)
		}
		checkPattern(t, markerFile(t, files, a.ProjectID, tr.FileID))
	}
	if _, err := e.svcs.CancelJob(ctx, job.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}
	if err := e.svcs.DeleteJob(ctx, job.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatal(err)
	}
}
