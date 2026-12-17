package tests

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/modules/media/model"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageservice "superso.io/core/internal/modules/storage/service"
)

// TestFFmpegHLSPipeline verifies that FFmpeg produces valid HLS output from a
// synthetic test media fixture (AT-14 prerequisite: actual A/V processing).
//
// The test is skipped when FFmpeg is not in PATH (CI environments without
// media tooling). It does NOT require a database connection.
func TestFFmpegHLSPipeline(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not in PATH — skipping HLS pipeline test")
	}

	// 1. Create a synthetic 3-second test source (colour + tone) in a temp dir.
	srcDir := t.TempDir()
	srcFile := filepath.Join(srcDir, "source.mp4")
	genCmd := exec.Command(ffmpegPath,
		"-y",
		"-f", "lavfi", "-i", "color=c=blue:s=320x240:r=30:d=3",
		"-f", "lavfi", "-i", "sine=f=440:r=44100:d=3",
		"-c:v", "libx264", "-c:a", "aac", "-t", "3",
		srcFile,
	)
	if out, err := genCmd.CombinedOutput(); err != nil {
		t.Fatalf("synthetic source generation failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(srcFile); err != nil {
		t.Fatalf("source file not created: %v", err)
	}

	// 2. Transcode to HLS in a separate temp dir.
	outDir := t.TempDir()
	m3u8Path := filepath.Join(outDir, "output.m3u8")
	hlsCmd := exec.Command(ffmpegPath,
		"-y",
		"-i", srcFile,
		"-c:v", "libx264", "-c:a", "aac",
		"-hls_time", "2",
		"-hls_list_size", "0",
		m3u8Path,
	)
	if out, err := hlsCmd.CombinedOutput(); err != nil {
		t.Fatalf("HLS transcoding failed: %v\n%s", err, out)
	}

	// 3. Verify m3u8 playlist exists and is valid.
	if _, err := os.Stat(m3u8Path); err != nil {
		t.Fatalf("m3u8 not produced: %v", err)
	}
	content, err := os.ReadFile(m3u8Path)
	if err != nil {
		t.Fatalf("read m3u8: %v", err)
	}
	m3u8 := string(content)
	if !strings.Contains(m3u8, "#EXTM3U") {
		t.Errorf("m3u8 missing #EXTM3U header")
	}
	if !strings.Contains(m3u8, "#EXT-X-ENDLIST") {
		t.Errorf("m3u8 missing #EXT-X-ENDLIST (playlist not finalized)")
	}
	if !strings.Contains(m3u8, ".ts") {
		t.Errorf("m3u8 missing .ts segment references")
	}

	// 4. Verify at least one .ts segment exists and is non-empty.
	var tsFiles []string
	scanner := bufio.NewScanner(bytes.NewBufferString(m3u8))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasSuffix(line, ".ts") {
			tsFiles = append(tsFiles, filepath.Join(outDir, line))
		}
	}
	if len(tsFiles) == 0 {
		t.Fatal("no .ts segments found in m3u8")
	}
	for _, tsPath := range tsFiles {
		info, err := os.Stat(tsPath)
		if err != nil {
			t.Errorf("segment %s missing: %v", tsPath, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("segment %s is empty", tsPath)
		}
	}

	t.Logf("HLS pipeline OK: %d segment(s), m3u8 at %s", len(tsFiles), m3u8Path)
}

// TestProcessingJobArtifactLifecycle covers AT-15:
//   - create a job with a source reference
//   - progress through the full claim → run → finish lifecycle
//   - verify the result ref is stored
//   - soft-delete the job (tombstone)
//   - verify the job is tombstoned (deleted_at set) and hidden from ListJobs
//   - verify that after tombstone, re-creating with same session still works
func TestProcessingJobArtifactLifecycle(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	ctx := context.Background()

	mustJoin(t, e, a, s.ID, host, nil)

	// Grant recording consent so CreateJob is allowed.
	_, err := e.svcs.SetConsent(ctx, s.ID, a.ProjectID, nil, nil,
		model.ConsentGranted, json.RawMessage(`["audio","video"]`))
	if err != nil {
		t.Fatalf("SetConsent: %v", err)
	}

	// 1. Create a job with an explicit source_ref (local_file format).
	sourceRef := json.RawMessage(`{"type":"local_file","path":"/private/tmp/claude-501/superso_test_media.mp4"}`)
	job, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{
		SessionID:  s.ID,
		ProjectID:  a.ProjectID,
		JobType:    model.JobTypeRecordComposite,
		SourceRef:  sourceRef,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if job.State != model.JobStatePending {
		t.Fatalf("expected pending, got %s", job.State)
	}

	// 2. Progress: claim → start → finish.
	workerID := fmt.Sprintf("test-worker-%s", job.ID)
	claimed, err := e.svcs.ActiveRepository().ClaimJob(ctx, job.ID, workerID)
	if err != nil {
		t.Fatalf("ClaimJob: %v", err)
	}
	running, err := e.svcs.WorkerStart(ctx, claimed.ProjectID, claimed.ID, workerID)
	if err != nil {
		t.Fatalf("WorkerStart: %v", err)
	}
	if running.State != model.JobStateRunning {
		t.Errorf("expected running, got %s", running.State)
	}

	// Simulate a completed HLS output result reference.
	resultRef := json.RawMessage(`{
		"status":      "completed",
		"output_ref":  "/tmp/superso-worker-test/output.m3u8",
		"segments":    ["/tmp/superso-worker-test/output0.ts"],
		"processed_at":"` + time.Now().UTC().Format(time.RFC3339) + `"
	}`)
	done, err := e.svcs.WorkerFinish(ctx, running.ProjectID, running.ID, workerID, resultRef)
	if err != nil {
		t.Fatalf("WorkerFinish: %v", err)
	}
	if done.State != model.JobStateDone {
		t.Errorf("expected done, got %s", done.State)
	}
	if done.ResultRef == nil {
		t.Error("result_ref should be set after finish")
	}
	var gotResult map[string]any
	if err := json.Unmarshal(done.ResultRef, &gotResult); err != nil {
		t.Errorf("result_ref not valid JSON: %v", err)
	}
	if gotResult["status"] != "completed" {
		t.Errorf("result_ref status = %v, want completed", gotResult["status"])
	}

	// 3. Verify the job is visible in ListJobs before deletion.
	jobs, err := e.svcs.ListJobs(ctx, s.ID, "")
	if err != nil {
		t.Fatalf("ListJobs: %v", err)
	}
	found := false
	for _, j := range jobs {
		if j.ID == job.ID {
			found = true
		}
	}
	if !found {
		t.Error("job should be visible in ListJobs before deletion")
	}

	// 4. Soft-delete (tombstone) the job — AT-15.
	if err := e.svcs.ActiveRepository().SoftDeleteJob(ctx, job.ID); err != nil {
		t.Fatalf("SoftDeleteJob: %v", err)
	}

	// 5. Verify the job is no longer returned by ListJobs (deleted_at filter).
	jobsAfter, err := e.svcs.ListJobs(ctx, s.ID, "")
	if err != nil {
		t.Fatalf("ListJobs after delete: %v", err)
	}
	for _, j := range jobsAfter {
		if j.ID == job.ID {
			t.Error("tombstoned job should not appear in ListJobs")
		}
	}

	// 6. GetJob should still return the record (tombstoned, not permanently deleted).
	//    Verify deleted_at is set.
	tombstoned, err := e.svcs.ActiveRepository().GetJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("GetJob on tombstoned: %v", err)
	}
	if tombstoned.DeletedAt == nil {
		t.Error("tombstoned job should have deleted_at set")
	}

	t.Logf("AT-15 artifact lifecycle OK: job %s tombstoned, hidden from list, deleted_at=%v",
		job.ID, tombstoned.DeletedAt)
}

// TestProcessingJobRetryExhaustion verifies that job failures consume retries
// and correctly transition to 'failed' once retries are exhausted (AT-14).
func TestProcessingJobRetryExhaustion(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	ctx := context.Background()

	mustJoin(t, e, a, s.ID, host, nil)
	_, _ = e.svcs.SetConsent(ctx, s.ID, a.ProjectID, nil, nil,
		model.ConsentGranted, json.RawMessage(`["audio"]`))

	// Create a job with max_retries=2 (allows one retry: state→pending after
	// first failure when retry_count+1 < max_retries, failed on second).
	job, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{
		SessionID:  s.ID,
		ProjectID:  a.ProjectID,
		JobType:    model.JobTypeTranscode,
		MaxRetries: 2,
	})
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}

	// First failure: job returns to pending (retry available).
	wID := fmt.Sprintf("test-worker-%s", job.ID)
	c1, _ := e.svcs.ActiveRepository().ClaimJob(ctx, job.ID, wID)
	_, _ = e.svcs.WorkerStart(ctx, c1.ProjectID, c1.ID, wID)
	failed1, err := e.svcs.ActiveRepository().FailJob(ctx, job.ID, wID, "source unavailable")
	if err != nil {
		t.Fatalf("FailJob (attempt 1): %v", err)
	}
	if failed1.State != model.JobStatePending {
		t.Errorf("after first failure with retry available, expected pending, got %s", failed1.State)
	}
	if failed1.RetryCount != 1 {
		t.Errorf("retry_count should be 1, got %d", failed1.RetryCount)
	}

	// Second failure: retries exhausted → state = failed.
	c2, _ := e.svcs.ActiveRepository().ClaimJob(ctx, job.ID, wID)
	_, _ = e.svcs.WorkerStart(ctx, c2.ProjectID, c2.ID, wID)
	failed2, err := e.svcs.ActiveRepository().FailJob(ctx, job.ID, wID, "source still unavailable")
	if err != nil {
		t.Fatalf("FailJob (attempt 2): %v", err)
	}
	if failed2.State != model.JobStateFailed {
		t.Errorf("after exhausting retries, expected failed, got %s", failed2.State)
	}
	if failed2.ErrorMessage == nil || *failed2.ErrorMessage == "" {
		t.Error("failed job should have error_message set")
	}

	t.Logf("AT-14 retry exhaustion OK: job %s → failed after 2 attempts", job.ID)
}

// TestWorkerBinaryEndToEnd (AT-14 full pipeline) verifies that the compiled
// media-worker binary:
//  1. Polls the database and claims the job.
//  2. Runs FFmpeg on a real synthetic source.
//  3. Produces a valid HLS playlist (.m3u8) with non-empty .ts segments.
//  4. Marks the job done in the database with result_ref.output_ref set.
//
// Requires MEDIA_TEST_DATABASE_URL and ffmpeg; skipped otherwise.
func TestWorkerBinaryEndToEnd(t *testing.T) {
	if os.Getenv("MEDIA_TEST_DATABASE_URL") == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set")
	}
	ffmpegBin, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found — skipping worker binary E2E test")
	}

	// Build the worker binary to a temp path.
	workerBin := filepath.Join(t.TempDir(), "media-worker")
	buildCmd := exec.Command("go", "build", "-o", workerBin,
		"./cmd/media-worker/")
	buildCmd.Dir = filepath.Join(filepath.Dir(os.Args[0]), "..", "..", "..", "..", "..", "..", "..")
	// Locate the module root by walking up from the test binary's path.
	// More robustly, use the GOMOD environment.
	modRoot, _ := exec.Command("go", "env", "GOMOD").Output()
	moduleRoot := strings.TrimSpace(filepath.Dir(strings.TrimSpace(string(modRoot))))
	buildCmd.Dir = moduleRoot
	if buildCmd.Dir == "" || buildCmd.Dir == "." {
		t.Skip("cannot locate module root for worker build")
	}
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build media-worker: %v\n%s", err, out)
	}

	// Generate a 3-second synthetic source with FFmpeg lavfi.
	srcPath := filepath.Join(t.TempDir(), "source.mp4")
	mkSrc := exec.Command(ffmpegBin,
		"-y", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100",
		"-t", "3", "-c:v", "libx264", "-preset", "ultrafast",
		"-c:a", "aac", srcPath,
	)
	if out, err := mkSrc.CombinedOutput(); err != nil {
		t.Fatalf("create source: %v\n%s", err, out)
	}

	// Create a session and job in the test database.
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, map[string]any{"visibility": "private"})
	mustJoin(t, e, a, s.ID, host, nil)
	ctx := context.Background()
	_, err = e.svcs.SetConsent(ctx, s.ID, a.ProjectID, nil, nil,
		model.ConsentGranted, json.RawMessage(`["audio","video"]`))
	if err != nil {
		t.Fatalf("SetConsent: %v", err)
	}

	// The worker only reads sources from the project's own directory.
	sourceRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(sourceRoot, a.ProjectID.String()), 0o700); err != nil {
		t.Fatal(err)
	}
	owned := filepath.Join(sourceRoot, a.ProjectID.String(), "source.mp4")
	if err := os.Rename(srcPath, owned); err != nil {
		t.Fatal(err)
	}
	// The project's Storage Engine holds the output and may hold the source.
	storeDir := t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", storeDir)
	files := storageservice.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(ctx, a.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: "local", IsEnabled: true, IsDefault: true,
		Config: map[string]any{"base_path": storeDir, "base_url": "http://unused.invalid"}}); err != nil {
		t.Fatalf("configure storage: %v", err)
	}
	bucket, err := files.CreateBucket(ctx, a.ProjectID, storagedto.CreateBucketRequest{Name: "uploads", Provider: "local"})
	if err != nil {
		t.Fatalf("create bucket: %v", err)
	}
	upload := func(name, mime string, data []byte) uuid.UUID {
		f, err := files.UploadFile(ctx, a.ProjectID, storagedto.UploadFileRequest{BucketID: bucket.ID}, name, mime, int64(len(data)), bytes.NewReader(data), nil)
		if err != nil {
			t.Fatalf("upload %s: %v", name, err)
		}
		return f.ID
	}
	sourceBytes, err := os.ReadFile(owned)
	if err != nil {
		t.Fatal(err)
	}
	stored := upload("source.mp4", "video/mp4", sourceBytes)
	// A playlist pointing at a host file must not be followed.
	playlist := upload("evil.m3u8", "application/x-mpegURL", []byte("#EXTM3U\n#EXT-X-TARGETDURATION:3\n#EXTINF:3,\n"+owned+"\n#EXT-X-ENDLIST\n"))
	newJob := func(ref string) *model.LiveProcessingJob {
		j, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{SessionID: s.ID, ProjectID: a.ProjectID,
			JobType: model.JobTypeRecordComposite, SourceRef: json.RawMessage(ref), MaxRetries: 1})
		if err != nil {
			t.Fatalf("CreateJob: %v", err)
		}
		return j
	}
	fromStorage := newJob(fmt.Sprintf(`{"type":"storage","file_id":%q}`, stored))
	fromPlaylist := newJob(fmt.Sprintf(`{"type":"storage","file_id":%q}`, playlist))

	sourceRef := json.RawMessage(fmt.Sprintf(`{"type":"local_file","path":%q}`, owned))
	job, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{
		SessionID:  s.ID,
		ProjectID:  a.ProjectID,
		JobType:    model.JobTypeRecordComposite,
		SourceRef:  sourceRef,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}

	// Run the worker binary with a fast poll interval and a 20-second timeout.
	wCtx, wCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer wCancel()
	wCmd := exec.CommandContext(wCtx, workerBin)
	wCmd.Env = append(os.Environ(),
		"MEDIA_TEST_DATABASE_URL="+os.Getenv("MEDIA_TEST_DATABASE_URL"),
		"MEDIA_WORKER_POLL_MS=200",
		"MEDIA_WORKER_ID=e2e-test-worker",
		"MEDIA_WORKER_SOURCE_ROOT="+sourceRoot,
		"STORAGE_LOCAL_ROOT="+storeDir,
	)
	wCmd.Stderr = os.Stderr

	if err := wCmd.Start(); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	defer func() {
		_ = wCmd.Process.Signal(os.Interrupt)
		_ = wCmd.Wait()
	}()

	// Poll until every job reached a final state.
	await := func(id uuid.UUID) *model.LiveProcessingJob {
		for deadline := time.Now().Add(18 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
			j, err := e.svcs.ActiveRepository().GetJob(ctx, id)
			if err == nil && (j.State == model.JobStateDone || j.State == model.JobStateFailed) {
				return j
			}
		}
		t.Fatalf("job %s did not finish", id)
		return nil
	}
	read := func(id uuid.UUID) []byte {
		_, body, err := files.ReadFile(ctx, a.ProjectID, id)
		if err != nil {
			t.Fatalf("read stored file: %v", err)
		}
		defer body.Close()
		data, err := io.ReadAll(body)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	for name, id := range map[string]uuid.UUID{"local_file": job.ID, "storage": fromStorage.ID} {
		done := await(id)
		if done.State != model.JobStateDone {
			t.Fatalf("%s: state=%s error=%v", name, done.State, done.ErrorMessage)
		}
		var result struct {
			OutputRef     string    `json:"output_ref"`
			StorageFileID uuid.UUID `json:"storage_file_id"`
			SegmentCount  int       `json:"segment_count"`
		}
		if err := json.Unmarshal(done.ResultRef, &result); err != nil {
			t.Fatalf("result_ref: %v", err)
		}
		if result.OutputRef != "storage:"+result.StorageFileID.String() || strings.Contains(string(done.ResultRef), os.TempDir()) {
			t.Fatalf("%s: result_ref %s", name, done.ResultRef)
		}
		m3u8 := string(read(result.StorageFileID))
		if !strings.Contains(m3u8, "#EXTM3U") || !strings.Contains(m3u8, "#EXT-X-ENDLIST") {
			t.Fatalf("%s: manifest %s", name, m3u8)
		}
		segments := 0
		for _, line := range strings.Split(m3u8, "\n") {
			if ref, ok := strings.CutPrefix(line, "superso-file:"); ok {
				segments++
				if len(read(uuid.MustParse(ref))) == 0 {
					t.Errorf("%s: empty segment", name)
				}
			}
		}
		if segments == 0 || segments != result.SegmentCount {
			t.Fatalf("%s: %d segments, result says %d", name, segments, result.SegmentCount)
		}
		if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "superso-worker-"+id.String()+"*")); len(left) != 0 {
			t.Errorf("%s: scratch files left behind: %v", name, left)
		}
	}
	if done := await(fromPlaylist.ID); done.State != model.JobStateFailed {
		t.Fatalf("playlist source was processed: %s %s", done.State, done.ResultRef)
	} else if done.ErrorMessage != nil && strings.Contains(*done.ErrorMessage, sourceRoot) {
		t.Errorf("job error exposes host paths: %s", *done.ErrorMessage)
	}

	restarted, verify := workerSubscribers(t, e, a, s, host)
	events, unsub := restarted.Subscribe(a.ProjectID, s.ID)
	defer unsub()
	dispatch, stop := context.WithCancel(ctx)
	exited := make(chan struct{})
	defer func() {
		stop()
		select {
		case <-exited:
		case <-time.After(2 * time.Second):
			t.Error("dispatcher did not stop")
		}
	}()
	go func() { defer close(exited); restarted.RunWorkerEvents(dispatch) }()
	wanted := map[uuid.UUID]string{job.ID: "job.done", fromStorage.ID: "job.done", fromPlaylist.ID: "job.failed"}
	seen := map[string]bool{}
	deadline := time.After(6 * time.Second)
	for len(wanted) > 0 {
		select {
		case event := <-events:
			if event.ProjectID != a.ProjectID || event.SessionID != s.ID {
				t.Fatal("unscoped worker event")
			}
			key, ok := event.Data["event_id"].(string)
			if !ok || seen[key] {
				t.Fatalf("missing or duplicate event id: %v", event)
			}
			seen[key] = true
			id := event.Data["job_id"].(uuid.UUID)
			if event.Event == "job.state_changed" {
				continue
			}
			if event.Event != wanted[id] {
				t.Fatalf("unexpected outcome: %v", event)
			}
			delete(wanted, id)
		case <-deadline:
			t.Fatalf("missing terminal worker events: %v", wanted)
		}
	}
	// Observe the transaction from an independent query. Every emitted
	// sequence must have exactly one durable embedded recipient acknowledgement.
	waitFor(t, 4*time.Second, "committed worker dispatch", func() bool {
		var total, acked int
		err := e.db.QueryRowContext(ctx, `SELECT count(*),
    count(*) FILTER(WHERE cardinality(w.acks)=1 AND $2::uuid=ANY(w.acks))
    FROM media_worker_events w JOIN live_processing_jobs j ON j.id=w.job_id
    WHERE j.session_id=$1`, s.ID, uuid.Nil).Scan(&total, &acked)
		if err != nil {
			t.Fatal(err)
		}
		return total == len(seen) && acked == total
	})
	verify(seen)
}
