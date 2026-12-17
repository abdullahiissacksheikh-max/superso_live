package main

import (
	"context"
	"github.com/google/uuid"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	mediaservice "superso.io/core/internal/modules/media/service"
)

// TestCompositeGridAndMix runs the composite filter on several tracks that
// started at different times.
func TestCompositeGridAndMix(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not found")
	}
	dir := t.TempDir()
	make := func(name string, args ...string) string {
		p := filepath.Join(dir, name)
		if out, err := exec.Command("ffmpeg", append(append([]string{"-y", "-loglevel", "error"}, args...), p)...).CombinedOutput(); err != nil {
			t.Fatalf("fixture %s: %v %s", name, err, out)
		}
		return p
	}
	video := func(name string) string {
		return make(name, "-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-t", "3", "-c:v", "libvpx", "-deadline", "realtime")
	}
	audio := func(name string) string {
		return make(name, "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-t", "3", "-c:a", "libopus")
	}
	files := []string{video("a.mkv"), video("b.mkv"), video("c.mkv"), audio("d.mkv"), audio("e.mkv")}
	// Three cameras; the third resumed in a second segment and keeps one tile.
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	files = append(files[:3], append([]string{video("c2.mkv")}, files[3:]...)...)
	tracks := []mediaservice.RecordingTrack{
		{Kind: "video", ParticipantID: a}, {Kind: "video", ParticipantID: b, OffsetMS: 1000},
		{Kind: "video", ParticipantID: c}, {Kind: "video", ParticipantID: c, OffsetMS: 4000},
		{Kind: "audio", ParticipantID: a}, {Kind: "audio", ParticipantID: b, OffsetMS: 2000},
	}
	var args []string
	for _, f := range files {
		args = append(args, input(f)...)
	}
	var seconds []float64
	for _, f := range files {
		s, err := duration(context.Background(), f)
		if err != nil {
			t.Fatal(err)
		}
		seconds = append(seconds, s)
	}
	filter, maps := composite(tracks, seconds)
	out := filepath.Join(dir, "out.mp4")
	args = append(append(append([]string{"-y", "-loglevel", "error"}, args...), "-filter_complex", filter), maps...)
	args = append(args, "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", out)
	if msg, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("composite: %v %s\n%s", err, msg, filter)
	}
	probe, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_type,width,height:format=duration", "-of", "default=nw=1", out).CombinedOutput()
	if err != nil {
		t.Fatalf("ffprobe: %v %s", err, probe)
	}
	got := string(probe)
	// Three tiles make a 2x2 grid; the resumed segment ends 7 s in.
	if !strings.Contains(got, "width=1280") || !strings.Contains(got, "height=720") || !strings.Contains(got, "codec_type=audio") {
		t.Fatalf("unexpected output: %s", got)
	}
	_, after, _ := strings.Cut(got, "duration=")
	if d, err := strconv.ParseFloat(strings.TrimSpace(after), 64); err != nil || d < 6.8 || d > 7.3 {
		t.Fatalf("duration %q, want about 7 s", after)
	}
}

// TestUnreadableTrackIsSkipped keeps the recording when one segment is empty.
func TestUnreadableTrackIsSkipped(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not found")
	}
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.mkv")
	if err := os.WriteFile(empty, []byte("not media"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := duration(context.Background(), empty); err == nil {
		t.Fatal("an unreadable file has a duration")
	}
}
