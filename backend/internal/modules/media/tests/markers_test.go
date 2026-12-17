package tests

import (
	"context"
	"encoding/binary"
	"github.com/google/uuid"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	storageservice "superso.io/core/internal/modules/storage/service"
	"testing"
)

// Check a sequence of 100 ms windows so codec priming and timing offsets
// cannot turn a silence check into a false positive.
func hasTone(pcm []byte, hz float64) bool {
	const n = 4800
	for len(pcm) >= 2*n {
		var x, y float64
		for i := 0; i < n; i++ {
			sample := float64(int16(binary.LittleEndian.Uint16(pcm[2*i:])))
			angle := 2 * math.Pi * hz * float64(i) / 48000
			x += sample * math.Cos(angle)
			y += sample * math.Sin(angle)
		}
		if math.Hypot(x, y)/n > 200 {
			return true
		}
		pcm = pcm[n*2:]
	}
	return false
}
func markerFile(t *testing.T, files *storageservice.StorageServices, project, id uuid.UUID) string {
	t.Helper()
	_, body, err := files.ReadFile(context.Background(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	name := filepath.Join(t.TempDir(), "segment.mkv")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(f, body)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	return name
}
func checkTone(t *testing.T, file string, hz float64) {
	t.Helper()
	data, err := exec.Command("ffmpeg", "-loglevel", "error", "-i", file, "-t", "5", "-vn", "-f", "s16le", "-ar", "48000", "-ac", "1", "pipe:1").Output()
	if err != nil || !hasTone(data, hz) {
		t.Fatalf("missing decoded %g Hz tone: %v", hz, err)
	}
}
func movingPattern(data []byte) bool {
	const frame = 320 * 240
	if len(data) < 2*frame {
		return false
	}
	var dark, light, change int
	for i, p := range data[:frame] {
		if p < 40 {
			dark++
		}
		if p > 215 {
			light++
		}
		if p != data[i+frame] {
			change++
		}
	}
	return dark > 500 && light > 500 && change > 100
}
func checkPattern(t *testing.T, file string) {
	t.Helper()
	data, err := exec.Command("ffmpeg", "-loglevel", "error", "-i", file, "-frames:v", "2", "-pix_fmt", "gray", "-f", "rawvideo", "pipe:1").Output()
	if err != nil || !movingPattern(data) {
		t.Fatalf("missing decoded moving video: %v", err)
	}
}
