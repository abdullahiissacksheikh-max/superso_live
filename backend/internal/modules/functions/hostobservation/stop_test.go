package hostobservation

import (
	"crypto/ed25519"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	w "superso.io/core/internal/modules/functions/workerengine"
)

func TestStopRejectsStaleAlteredOrAliasedEvidence(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	pub, key, _ := ed25519.GenerateKey(nil)
	now := time.Now().Unix()
	pin := strings.Repeat("b", 64)
	s := Stop{VMID: uuid.NewString(), ImageSHA256: pin, SourceID: uuid.New(), Stage: "development", Pool: "build", Runtime: "node-v1", Certificate: pin, Binding: pin, Deployment: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), JobID: uuid.New(), LeaseID: uuid.New(), BuildID: uuid.New(), Generation: 1, Issued: now, Expires: now + 120, Measurements: w.Measurements{Allocation: w.Allocation{MemoryMiB: 1024, CPUMillis: 1000, MaxDurationMS: 300000}, DurationMS: 250, CPUMS: 90, PeakMemoryBytes: 2048}}
	if !s.valid(now) || s.valid(now-1) || s.valid(now+120) {
		t.Fatal("time window")
	}
	if e := Publish(root, key, s); e != nil {
		t.Fatal(e)
	}
	data, e := root.ReadFile(name(pin))
	if e != nil {
		t.Fatal(e)
	}
	data[20] ^= 1
	if e := root.WriteFile(name(pin), data, 0640); e != nil {
		t.Fatal(e)
	}
	if _, e := Read(root, pub, pin); e == nil {
		t.Fatal("tamper")
	}
	if e := root.Remove(name(pin)); e != nil {
		t.Fatal(e)
	}
	if e := root.Symlink("stale", name(pin)); e != nil {
		t.Fatal(e)
	}
	if _, e := Read(root, pub, pin); e == nil || Publish(root, key, s) == nil {
		t.Fatal("alias")
	}
	if _, e := OpenDirectory(uuid.Nil, 123); e == nil {
		t.Fatal("empty deployment")
	}
	if _, e := OpenDirectory(uuid.New(), 0); e == nil {
		t.Fatal("root reader group")
	}
}
