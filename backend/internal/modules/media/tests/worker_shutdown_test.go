package tests

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/modules/media/model"
)

func TestExpiredLeaseCannotRenew(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	ctx := context.Background()
	lease, err := e.svcs.IssueViewerLease(ctx, s.ID, a.ProjectID, nil, nil, model.DeliveryHLS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.ExecContext(ctx, `UPDATE live_viewer_leases SET expires_at=now()-interval '1 second' WHERE id=$1`, lease.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svcs.RenewViewerLease(ctx, lease.LeaseToken); err == nil {
		t.Fatal("renewed expired lease before sweeper")
	}
}

func TestWorkerInterruptActiveEncode(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	root := t.TempDir()
	dir := filepath.Join(root, a.ProjectID.String())
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "test.mp4")
	// Slow enough for a real SIGINT during encoding on a fast CPU.
	if out, err := exec.CommandContext(ctx, "ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=640x360:rate=25", "-t", "60", "-c:v", "libx264", "-preset", "ultrafast", source).CombinedOutput(); err != nil {
		t.Fatalf("source: %v %s", err, out)
	}
	bin := filepath.Join(root, "worker")
	mod, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		t.Fatal(err)
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/media-worker")
	build.Dir = filepath.Dir(strings.TrimSpace(string(mod)))
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("worker build: %v %s", err, out)
	}
	ref, err := json.Marshal(map[string]string{"type": "local_file", "path": source})
	if err != nil {
		t.Fatal(err)
	}
	store := e.svcs.ActiveRepository()
	job, err := store.CreateJob(ctx, &model.LiveProcessingJob{SessionID: s.ID, ProjectID: a.ProjectID, JobType: model.JobTypeTranscode, MaxRetries: 2, SourceRef: ref})
	if err != nil {
		t.Fatal(err)
	}
	defer store.CancelJob(context.Background(), job.ID)
	for _, tc := range []struct {
		setting string
		ok      bool
	}{
		{"MEDIA_WORKER_JOB_TYPES=transcode", true},
		{"MEDIA_WORKER_JOB_TYPES=unknown", false},
		{"MEDIA_WORKER_POLL_MS=0", false},
		{"PATH=" + root, false},
	} {
		check := exec.CommandContext(ctx, bin, "--check")
		check.Env = append(os.Environ(), tc.setting)
		if err := check.Run(); (err == nil) != tc.ok {
			t.Fatalf("worker check %s: %v", tc.setting, err)
		}
	}
	if row, err := store.GetJob(ctx, job.ID); err != nil || row.State != "pending" || row.WorkerID != nil {
		t.Fatal("readiness changed queued job", err)
	}
	worker := exec.CommandContext(ctx, bin)
	worker.Env = append(os.Environ(), "MEDIA_WORKER_JOB_TYPES=transcode", "MEDIA_WORKER_POLL_MS=50", "MEDIA_WORKER_SOURCE_ROOT="+root, "TMPDIR="+root)
	if err := worker.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- worker.Wait() }()
	for {
		select {
		case err := <-waited:
			t.Fatalf("early worker exit: %v", err)
		case <-time.After(20 * time.Millisecond):
			files, _ := filepath.Glob(filepath.Join(root, "superso-worker-"+job.ID.String()+"*", "hls", "*.ts"))
			if len(files) == 0 {
				continue
			}
			if err := worker.Process.Signal(os.Interrupt); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-waited:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(4 * time.Second):
				t.Fatal("busy worker did not stop")
			}
			actual, err := store.GetJob(ctx, job.ID)
			if err != nil || actual.State != model.JobStatePending || actual.RetryCount != 1 {
				t.Fatalf("expected one retry, got %v %v", actual, err)
			}
			if _, err := os.Stat(files[0]); !os.IsNotExist(err) {
				t.Fatal("segment left behind after shutdown")
			}
			return
		}
	}
}
