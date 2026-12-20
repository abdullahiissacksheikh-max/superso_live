package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"superso.io/core/internal/config"
	"syscall"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	"superso.io/core/internal/schemacatalog"

	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	mediaservice "superso.io/core/internal/modules/media/service"
	storageservice "superso.io/core/internal/modules/storage/service"
)

func main() {
	if _, set := os.LookupEnv("SUPERSO_LIMITED_SERVICE"); set {
		slog.Error("limited service mode excludes Media workers")
		os.Exit(1)
	}
	check := len(os.Args) == 2 && os.Args[1] == "--check"
	if len(os.Args) > 1 && !check {
		slog.Error("usage: media-worker [--check]")
		os.Exit(2)
	}
	for _, key := range []string{"MIGRATION_DATABASE_URL", "SUPERSO_INDEX_WORKER_DSN", "DATABASE_URL"} {
		if _, set := os.LookupEnv(key); set {
			slog.Error("media-worker: mixed database credentials forbidden")
			os.Exit(1)
		}
	}
	stage := os.Getenv("APP_ENV")
	if stage == "" {
		stage = "development"
	}
	if enabled, err := config.StorageEnabled(stage); err != nil || !enabled {
		slog.Error("media-worker: storage unavailable")
		os.Exit(78)
	}
	dbURL := os.Getenv("MEDIA_WORKER_DATABASE_URL")
	if dbURL == "" && stage == "development" {
		dbURL = os.Getenv("MEDIA_TEST_DATABASE_URL")
	}
	if dbURL == "" {
		slog.Error("media-worker: MEDIA_WORKER_DATABASE_URL or MEDIA_TEST_DATABASE_URL must be set")
		os.Exit(1)
	}

	workerID := os.Getenv("MEDIA_WORKER_ID")
	if workerID == "" {
		h, err := os.Hostname()
		if err != nil {
			workerID = uuid.NewString()
		} else {
			workerID = h
		}
	}

	pollMS := 2000
	if v := os.Getenv("MEDIA_WORKER_POLL_MS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || int64(n) > int64((1<<63-1)/time.Millisecond) {
			slog.Error("media-worker: invalid poll interval")
			os.Exit(2)
		}
		pollMS = n
	}

	jobTypes := []model.JobType{model.JobTypeRecordComposite, model.JobTypeRecordIndividual, model.JobTypeTranscode, model.JobTypePackageHLS}
	if v := os.Getenv("MEDIA_WORKER_JOB_TYPES"); v != "" {
		parts := strings.Split(v, ",")
		jobTypes = jobTypes[:0]
		for _, p := range parts {
			jt := model.JobType(strings.TrimSpace(p))
			switch jt {
			case model.JobTypeRecordComposite, model.JobTypeRecordIndividual, model.JobTypeTranscode, model.JobTypePackageHLS:
				jobTypes = append(jobTypes, jt)
			default:
				slog.Error("media-worker: unsupported job type")
				os.Exit(2)
			}
		}
	}

	slog.Info("media-worker starting",
		"worker_id", workerID,
		"poll_ms", pollMS,
		"job_types", jobTypes,
	)

	db, err := database.Connect(dbURL)
	if err != nil {
		slog.Error("media-worker: database connection failed")
		os.Exit(1)
	}
	defer db.Close()
	if migrations.CheckRuntime(context.Background(), db.DB, stage, true, schemacatalog.For(os.Getenv("FUNCTIONS_CONTROL_PLANE_ENABLED") == "true")) != nil {
		slog.Error("media-worker: incompatible database ledger or role")
		os.Exit(1)
	}
	if check {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, tool := range []string{"ffmpeg", "ffprobe"} {
			if exec.CommandContext(ctx, tool, "-version").Run() != nil {
				slog.Error("media-worker: missing or unusable dependency", "tool", tool)
				os.Exit(1)
			}
		}
		// Parse and authorize the worker and outbox projections without reading any rows.
		rows, err := db.QueryContext(ctx, `SELECT j.claimed_at,j.retry_count,j.deleted_at,j.source_ref,e.acks,e.created_at
		FROM live_processing_jobs j JOIN media_worker_events e ON e.job_id=j.id WHERE false`)
		if err != nil || rows.Close() != nil || rows.Err() != nil {
			slog.Error("media-worker: incompatible processing schema or insufficient read access")
			os.Exit(1)
		}
		slog.Info("media-worker: readiness passed")
		return
	}

	// Schema upgrades are owned by the dedicated migrator.
	store := repository.New(db)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	ticker := time.NewTicker(time.Duration(pollMS) * time.Millisecond)
	defer ticker.Stop()

	// Sources and HLS output go through the Storage Engine, the only object
	// store the worker knows about.
	storageSvcs := storageservice.NewStorageServices(db)

	slog.Info("media-worker: polling started")

loop:
	for {
		select {
		case <-ctx.Done():
			slog.Info("media-worker: shutdown signal received, draining")
			cancel()
			break loop
		case <-ticker.C:
			if n, err := store.RequeueStaleJobs(ctx, time.Now().Add(-jobLease)); err != nil {
				slog.Warn("media-worker: stale job recovery failed", "error", err)
			} else if n > 0 {
				slog.Warn("media-worker: recovered jobs from stopped workers", "count", n)
			}
			for _, jt := range jobTypes {
				if ctx.Err() != nil {
					break loop
				}
				processNext(ctx, store, storageSvcs, "binary:"+workerID+":"+uuid.NewString(), jt)
			}
		}
	}
	slog.Info("media-worker: stopped")
}

func processNext(ctx context.Context, store *repository.Store, storageSvcs *storageservice.StorageServices, workerID string, jobType model.JobType) {
	// The platform worker serves every project.
	job, err := store.ClaimNextPendingJob(ctx, jobType, workerID, nil)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) && ctx.Err() == nil {
			slog.Error("media-worker: claim failed", "error", err)
		}
		return
	}
	if job == nil {
		return
	}
	slog.Info("media-worker: claimed job", "job_id", job.ID, "job_type", job.JobType)

	start, release := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer release()
	if _, err := store.StartJob(start, job.ID, workerID); err != nil {
		slog.Error("media-worker: failed to start job", "job_id", job.ID, "error", err)
		return
	}

	run, stop := context.WithTimeout(ctx, 2*time.Hour)
	defer stop()
	renewalDone := make(chan struct{})
	go func() {
		defer close(renewalDone)
		tick := time.NewTicker(jobLease / 4)
		defer tick.Stop()
		for {
			select {
			case <-run.Done():
				return
			case <-tick.C:
				check, cancel := context.WithTimeout(run, 10*time.Second)
				ok, err := store.RenewWorkerClaim(check, job.ID, workerID)
				cancel()
				if err != nil || !ok {
					stop()
					return
				}
			}
		}
	}()
	var result json.RawMessage
	var execErr error
	if job.RetryCount > 0 && storageSvcs != nil {
		execErr = mediaservice.NewMediaStorageIntegration(storageSvcs).ClearAttempt(run, job.ProjectID, job.ID)
	}
	inputJob := *job
	individual := job.JobType == model.JobTypeRecordIndividual
	if execErr == nil && individual {
		var source *mediaservice.RecordingTracksSource
		source, execErr = mediaservice.IndividualSource(run, store, job, false)
		if execErr == nil {
			inputJob.SourceRef, execErr = json.Marshal(source)
		}
	}
	if execErr == nil {
		result, execErr = executeJob(run, &inputJob, storageSvcs)
	}
	if execErr == nil && individual {
		_, execErr = mediaservice.IndividualSource(run, store, job, false)
		if execErr != nil {
			cleanup, release := context.WithTimeout(context.Background(), 30*time.Second)
			execErr = errors.Join(execErr, mediaservice.NewMediaStorageIntegration(storageSvcs).ClearAttempt(cleanup, job.ProjectID, job.ID))
			release()
		}
	}
	stop()
	<-renewalDone
	// The outcome is recorded even when shutdown cancelled the job.
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if execErr != nil {
		slog.Warn("media-worker: job failed", "job_id", job.ID, "error", execErr)
		if _, err := store.FailJob(record, job.ID, workerID, execErr.Error()); err != nil {
			slog.Error("media-worker: failed to record job failure", "job_id", job.ID, "error", err)
		}
		return
	}

	if _, err := store.FinishJob(record, job.ID, workerID, result); err != nil {
		slog.Error("media-worker: failed to finish job", "job_id", job.ID, "error", err)
		return
	}
	slog.Info("media-worker: job completed", "job_id", job.ID)
}

const (
	// A renewable claim allows short recovery even for long encodes.
	ffmpegLimit = 90 * time.Minute
	uploadLimit = 10 * time.Minute
	jobLease    = 2 * time.Minute

	// inputFormats are self-contained containers. Playlists and concat lists
	// are refused: they would make FFmpeg read other files on the host.
	inputFormats = "mov,matroska,mpegts,ogg,wav,mp3,flac,aac,ivf,h264,avi"
)

// sourceRefPayload is the JSON schema for the source_ref field of a processing
// job: {"type":"storage","file_id":"..."} for a file of the project in the
// Storage Engine, or {"type":"local_file","path":"..."} for a file the operator
// placed under MEDIA_WORKER_SOURCE_ROOT/<project id>.
type sourceRefPayload struct {
	Type   string                        `json:"type"`
	Path   string                        `json:"path,omitempty"`
	FileID uuid.UUID                     `json:"file_id,omitempty"`
	Tracks []mediaservice.RecordingTrack `json:"tracks,omitempty"`
}

// executeJob transcodes a job's source into HLS and stores the result in the
// Storage Engine. Any step that cannot be done fails the job.
func executeJob(ctx context.Context, job *model.LiveProcessingJob, storageSvcs *storageservice.StorageServices) (json.RawMessage, error) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, errors.New("ffmpeg is not installed on this worker")
	}

	// Per-job scratch space; segments leave it through the Storage Engine only.
	workDir, err := os.MkdirTemp("", "superso-worker-"+job.ID.String()+"-")
	if err != nil {
		return nil, fmt.Errorf("create work dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(workDir) }() // #nosec G703 -- MkdirTemp directory named from the job UUID

	inputs, err := inputArgs(ctx, job, storageSvcs, workDir)
	if err != nil {
		return nil, fmt.Errorf("resolve input: %w", err)
	}
	outputDir := filepath.Join(workDir, "hls")
	if err := os.Mkdir(outputDir, 0o700); err != nil { // #nosec G703 -- inside the job's work directory
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	outputM3U8 := filepath.Join(outputDir, "output.m3u8")

	runCtx, stop := context.WithTimeout(ctx, ffmpegLimit)
	defer stop()
	args := append([]string{"-y"}, inputs...)
	args = append(args, "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac",
		"-hls_time", "2", "-hls_list_size", "0", outputM3U8)
	cmd := exec.CommandContext(runCtx, ffmpegPath, args...) // #nosec G204 G702 -- ffmpeg from PATH; inputs are confined by inputArgs
	if cmdOut, cmdErr := cmd.CombinedOutput(); cmdErr != nil {
		// The job's error is visible to the project: keep host paths out of it.
		msg := strings.ReplaceAll(string(cmdOut), workDir, "")
		for _, a := range inputs {
			if filepath.IsAbs(a) {
				msg = strings.ReplaceAll(msg, a, "source")
			}
		}
		return nil, fmt.Errorf("ffmpeg: %w\noutput: %s", cmdErr, tail(msg, 512))
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return nil, fmt.Errorf("read output dir: %w", err)
	}
	var segments []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".ts" {
			segments = append(segments, filepath.Join(outputDir, e.Name()))
		}
	}
	if len(segments) == 0 {
		return nil, errors.New("ffmpeg produced no segments")
	}

	// Probe only our own generated transport stream. Audio-only HLS has no poster.
	probe, err := exec.CommandContext(runCtx, "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-f", "mpegts", "-select_streams", "v:0", "-show_entries", "stream=index", "-of", "csv=p=0", segments[0]).Output()
	if err != nil {
		return nil, errors.New("cannot inspect encoded segment")
	}
	if len(bytes.TrimSpace(probe)) > 0 {
		if err := exec.CommandContext(runCtx, ffmpegPath, "-v", "error", "-protocol_whitelist", "file", "-f", "mpegts", "-i", segments[0], "-frames:v", "1", "-vf", "scale=320:180:force_original_aspect_ratio=decrease,pad=320:180:(ow-iw)/2:(oh-ih)/2", "-update", "1", filepath.Join(outputDir, "poster.jpg")).Run(); err != nil {
			return nil, errors.New("cannot extract video thumbnail")
		}
		if _, err := os.Stat(filepath.Join(outputDir, "poster.jpg")); err != nil {
			return nil, errors.New("empty video thumbnail")
		}
	}
	uploadCtx, cancel := context.WithTimeout(ctx, uploadLimit)
	defer cancel()
	hls, err := mediaservice.NewMediaStorageIntegration(storageSvcs).
		UploadHLSOutput(uploadCtx, job.ProjectID, job.ID, outputDir, outputM3U8, segments)
	if err != nil {
		return nil, fmt.Errorf("storage engine upload: %w", err)
	}
	slog.Info("media-worker: HLS stored", "job_id", job.ID, "manifest_file_id", hls.ManifestFileID, "segments", hls.SegmentCount)

	return json.Marshal(map[string]any{
		"status":            "completed",
		"job_id":            job.ID.String(),
		"output_ref":        "storage:" + hls.ManifestFileID.String(),
		"storage_file_id":   hls.ManifestFileID.String(),
		"segment_count":     hls.SegmentCount,
		"thumbnail_file_id": hls.ThumbnailFileID,
		"processed_at":      time.Now().UTC().Format(time.RFC3339),
	})
}

// input is the FFmpeg arguments that open one local file. A source that
// references other resources must not reach them.
func input(path string) []string {
	return []string{"-protocol_whitelist", "file,crypto", "-format_whitelist", inputFormats, "-i", path}
}

// inputArgs returns the FFmpeg arguments that read the job's source.
func inputArgs(ctx context.Context, job *model.LiveProcessingJob, storageSvcs *storageservice.StorageServices, workDir string) ([]string, error) {
	var ref sourceRefPayload
	if err := json.Unmarshal(job.SourceRef, &ref); err != nil {
		return nil, errors.New("source_ref must be a JSON object")
	}
	if ref.Type != "tracks" {
		path, err := resolveInput(ctx, job.ProjectID, ref, storageSvcs, workDir)
		return input(path), err
	}
	if len(ref.Tracks) == 0 || len(ref.Tracks) > 128 {
		return nil, errors.New("source_ref.tracks must list 1 to 128 tracks")
	}
	var args []string
	var seconds []float64
	var usable []mediaservice.RecordingTrack
	for i, t := range ref.Tracks {
		path, err := download(ctx, job.ProjectID, t.FileID, storageSvcs, filepath.Join(workDir, fmt.Sprintf("track-%d", i)))
		if err != nil {
			return nil, err
		}
		// A segment cut off before any decodable media must not lose the rest
		// of the recording.
		length, err := duration(ctx, path)
		if err != nil {
			slog.Warn("media-worker: skipping an unreadable track", "job_id", job.ID, "file_id", t.FileID, "error", err)
			continue
		}
		args = append(args, input(path)...)
		seconds, usable = append(seconds, length), append(usable, t)
	}
	if len(usable) == 0 {
		return nil, errors.New("no captured track can be read")
	}
	filter, maps := composite(usable, seconds)
	return append(append(args, "-filter_complex", filter), maps...), nil
}

const tileWidth, tileHeight, maxTiles = 640, 360, 9

// duration is the length of a media file in seconds.
func duration(ctx context.Context, path string) (float64, error) {
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0, errors.New("ffprobe is not installed on this worker")
	}
	out, err := exec.CommandContext(ctx, ffprobe, // #nosec G204 G702 -- ffprobe from PATH; path is a file this job downloaded
		"-v", "error", "-protocol_whitelist", "file", "-format_whitelist", inputFormats,
		"-show_entries", "format=duration", "-of", "default=nw=1:nk=1", path).Output()
	if err != nil {
		return 0, errors.New("a captured track cannot be read")
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0, errors.New("a captured track has no duration")
	}
	return v, nil
}

// composite lays each participant's camera and screen out in a grid and mixes
// the audio, every segment at the time it happened in the meeting.
func composite(tracks []mediaservice.RecordingTrack, seconds []float64) (filter string, maps []string) {
	var chains, audio, tiles []string
	segments := map[string][]int{} // video segments of one tile
	end := 0.0
	for i, t := range tracks {
		offset := float64(max(t.OffsetMS, 0)) / 1000
		end = max(end, offset+seconds[i])
		switch t.Kind {
		case "video":
			key := t.ParticipantID.String() + "/" + t.Source
			if segments[key] == nil {
				if len(tiles) == maxTiles {
					continue
				}
				tiles = append(tiles, key)
			}
			segments[key] = append(segments[key], i)
		case "audio":
			label := fmt.Sprintf("[a%d]", i)
			chains = append(chains, fmt.Sprintf("[%d:a]asetpts=PTS-STARTPTS,adelay=%d:all=1%s", i, max(t.OffsetMS, 0), label))
			audio = append(audio, label)
		}
	}
	var outputs []string
	for n, key := range tiles {
		base := fmt.Sprintf("[tile%d]", n)
		chains = append(chains, fmt.Sprintf("color=black:s=%dx%d:r=25:d=%.3f%s", tileWidth, tileHeight, end, base))
		for _, i := range segments[key] {
			scaled, merged := fmt.Sprintf("[v%d]", i), fmt.Sprintf("[tile%d_%d]", n, i)
			chains = append(chains,
				fmt.Sprintf("[%d:v]setpts=PTS-STARTPTS+%.3f/TB,scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1%s",
					i, float64(max(tracks[i].OffsetMS, 0))/1000, tileWidth, tileHeight, tileWidth, tileHeight, scaled),
				base+scaled+"overlay=eof_action=pass:repeatlast=0"+merged)
			base = merged
		}
		outputs = append(outputs, base)
	}
	if n := len(outputs); n > 1 {
		cols := 1
		for cols*cols < n {
			cols++
		}
		layout := make([]string, n)
		for i := range layout {
			layout[i] = fmt.Sprintf("%d_%d", (i%cols)*tileWidth, (i/cols)*tileHeight)
		}
		chains = append(chains, fmt.Sprintf("%sxstack=inputs=%d:layout=%s:fill=black[vout]", strings.Join(outputs, ""), n, strings.Join(layout, "|")))
		maps = append(maps, "-map", "[vout]")
	} else if n == 1 {
		maps = append(maps, "-map", outputs[0])
	}
	if n := len(audio); n > 1 {
		// No per-input scaling: segments of one speaker must not get quieter.
		chains = append(chains, fmt.Sprintf("%samix=inputs=%d:duration=longest:normalize=0,alimiter[aout]", strings.Join(audio, ""), n))
		maps = append(maps, "-map", "[aout]")
	} else if n == 1 {
		maps = append(maps, "-map", audio[0])
	}
	return strings.Join(chains, ";"), maps
}

// download copies a project's file from the Storage Engine to a new local file.
func download(ctx context.Context, projectID, fileID uuid.UUID, storageSvcs *storageservice.StorageServices, path string) (string, error) {
	_, body, err := storageSvcs.ReadFile(ctx, projectID, fileID)
	if err != nil {
		return "", err
	}
	defer body.Close()
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 G703 -- server-chosen name inside the job's work directory
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, body); err != nil {
		return "", fmt.Errorf("download source: %w", err)
	}
	return out.Name(), out.Close()
}

// resolveInput returns a local file holding the job's source.
func resolveInput(ctx context.Context, projectID uuid.UUID, ref sourceRefPayload, storageSvcs *storageservice.StorageServices, workDir string) (string, error) {
	switch ref.Type {
	case "local_file":
		return confineSource(projectID, ref.Path)
	case "storage":
		return download(ctx, projectID, ref.FileID, storageSvcs, filepath.Join(workDir, "source"))
	}
	return "", errors.New(`source_ref.type must be "storage", "tracks" or "local_file"`)
}

// confineSource accepts a job-supplied path only inside the project's own
// directory, MEDIA_WORKER_SOURCE_ROOT/<project id>. source_ref comes from API
// callers, who must not be able to make the worker read arbitrary host files or
// another project's media.
func confineSource(projectID uuid.UUID, p string) (string, error) {
	root := os.Getenv("MEDIA_WORKER_SOURCE_ROOT")
	if root == "" {
		return "", errors.New("local_file sources require MEDIA_WORKER_SOURCE_ROOT")
	}
	realRoot, err := filepath.EvalSymlinks(filepath.Join(root, projectID.String()))
	if err != nil {
		return "", errors.New("MEDIA_WORKER_SOURCE_ROOT is not readable")
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", errors.New("source file is not readable")
	}
	rel, err := filepath.Rel(realRoot, real)
	if err != nil || !filepath.IsLocal(rel) {
		return "", errors.New("source file is outside MEDIA_WORKER_SOURCE_ROOT")
	}
	return real, nil
}

// tail keeps the end of FFmpeg's output, where the error is.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
