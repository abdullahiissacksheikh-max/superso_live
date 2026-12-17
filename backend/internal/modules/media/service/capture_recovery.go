package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	"time"
)

type captureIdentity struct {
	Project uuid.UUID
	Room    engine.RoomKey
}

// The operator must give each API instance an exclusive persistent directory.
// A fresh instance reconciles it before opening the HTTP listener.
func captureRoot() (string, error) {
	root := os.Getenv("MEDIA_CAPTURE_ROOT")
	if root == "" {
		return "", nil
	}
	if !filepath.IsAbs(root) {
		return "", errors.New("MEDIA_CAPTURE_ROOT must be absolute")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	st, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return "", errors.New("capture root must be a private directory")
	}
	return root, nil
}
func newCaptureDir(sess *model.LiveSession, key engine.RoomKey) (string, error) {
	root, err := captureRoot()
	if err != nil {
		return "", err
	}
	if root == "" {
		root = os.TempDir()
	}
	dir := filepath.Join(root, uuid.NewString())
	if err = os.Mkdir(dir, 0700); err != nil {
		return "", err
	}
	raw, err := json.Marshal(captureIdentity{sess.ProjectID, key})
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "capture.json"), raw, 0600)
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// Delete only artifacts in this job's own namespace. Arbitrary file IDs in
// source_ref or result_ref are never deletion authority.
func (m *MediaStorageIntegration) removeOutputs(ctx context.Context, project, id uuid.UUID, includeHLS bool) error {
	return m.removeArtifacts(ctx, project, id, true, includeHLS)
}

// ClearAttempt removes only worker output. The input belongs to the capture.
func (m *MediaStorageIntegration) ClearAttempt(ctx context.Context, project, id uuid.UUID) error {
	return m.removeArtifacts(ctx, project, id, false, true)
}
func (m *MediaStorageIntegration) removeArtifacts(ctx context.Context, project, id uuid.UUID, capture, includeHLS bool) error {
	buckets, err := m.storageSvcs.ListBuckets(ctx, project)
	if err != nil {
		return err
	}
	for _, b := range buckets {
		if b.Name != mediaRecordingsBucketName {
			continue
		}
		var ids []uuid.UUID
		for offset := 0; ; {
			files, total, err := m.storageSvcs.ListFiles(ctx, project, b.ID, 100, offset)
			if err != nil {
				return err
			}
			for _, file := range files {
				if (capture && file.Path == "captures/"+id.String()) || (includeHLS && file.Path == "hls/"+id.String()) {
					ids = append(ids, file.ID)
				}
			}
			offset += len(files)
			if int64(offset) >= total || len(files) == 0 {
				break
			}
		}
		for _, fid := range ids {
			if err := m.storageSvcs.DeleteFile(ctx, fid, project, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

var segmentFile = regexp.MustCompile(`^track-[0-9]{3}\.mkv\.json$`)

func (s *MediaServices) recoverCapture(ctx context.Context, dir string, id uuid.UUID) error {
	data, err := os.ReadFile(filepath.Join(dir, "capture.json"))
	if err != nil {
		return err
	}
	var ident captureIdentity
	if err = json.Unmarshal(data, &ident); err != nil {
		return err
	}
	sid := ident.Room.SessionID
	if s.sfu.Recording(ident.Room) != nil {
		return errors.New("cannot recover active room")
	}
	if job, err := s.store.GetJob(ctx, id); err == nil {
		if job.SessionID != sid || job.ProjectID != ident.Project {
			return errors.New("capture job identity mismatch")
		}
		return os.RemoveAll(dir)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	sess, err := s.store.GetSessionInProject(ctx, sid, ident.Project)
	if errors.Is(err, repository.ErrNotFound) {
		if _, missing := s.store.GetSession(ctx, sid); !errors.Is(missing, repository.ErrNotFound) {
			return errors.New("cannot verify removed capture session")
		}
		if err := s.recordings.removeOutputs(ctx, ident.Project, id, false); err != nil {
			return err
		}
		return os.RemoveAll(dir)
	}
	if err != nil {
		return err
	}
	if err = s.recordings.removeOutputs(ctx, ident.Project, id, false); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var tracks []engine.RecordedTrack
	for _, e := range entries {
		if !segmentFile.MatchString(e.Name()) || !e.Type().IsRegular() {
			continue
		}
		name := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		var seg engine.SegmentJournal
		if json.Unmarshal(raw, &seg) != nil || seg.Opened.IsZero() {
			continue
		}
		c, err := s.store.GetConsent(ctx, sid, &seg.ParticipantID)
		if errors.Is(err, repository.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		// A later regrant cannot revive an earlier recording. Discard ambiguous
		// segments rather than infer the intervening consent history.
		if c.ProjectID != ident.Project || c.ConsentState != model.ConsentGranted || c.UpdatedAt.After(seg.Opened) {
			continue
		}
		mask, err := engine.ParseCaptureScope(c.Scope)
		if err != nil || !mask.Permits(seg.RecordedTrack) {
			continue
		}
		seg.Path = strings.TrimSuffix(name, ".json")
		st, err := os.Lstat(seg.Path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			continue
		}
		probe, stop := context.WithTimeout(ctx, 10*time.Second)
		duration, err := captureDuration(probe, seg.Path)
		probeErr := probe.Err()
		stop()
		if probeErr != nil {
			return probeErr
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				return err
			}
			continue
		}
		if !(duration > 0) {
			if err := finalizeInterruptedTrack(ctx, seg.Path); err != nil {
				return err
			}
		}
		tracks = append(tracks, seg.RecordedTrack)
	}
	if len(tracks) == 0 {
		return os.RemoveAll(dir)
	}
	_, err = s.persistCapture(ctx, sess, ident.Room.BreakoutID, id, dir, tracks, true)
	return err
}

func captureDuration(ctx context.Context, path string) (float64, error) {
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-f", "matroska", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", path).Output()
	if err != nil {
		return 0, err
	}
	n, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return n, nil
}

// A killed Matroska writer may leave decodable clusters without a duration.
// Remux privately and replace only after verifying a usable timeline. Keep
// the original spool on I/O failures so the next restart can retry.
func finalizeInterruptedTrack(ctx context.Context, path string) error {
	run, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".remux-*.mkv")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := exec.CommandContext(run, "ffmpeg", "-nostdin", "-y", "-v", "error", "-protocol_whitelist", "file", "-f", "matroska", "-i", path, "-map", "0", "-c", "copy", "-f", "matroska", tmp.Name()).Run(); err != nil {
		return fmt.Errorf("finalize interrupted recording: %w", err)
	}
	n, err := captureDuration(run, tmp.Name())
	if err != nil || !(n > 0) {
		return errors.New("no recoverable recording timeline")
	}
	return os.Rename(tmp.Name(), path)
}

func (s *MediaServices) RecoverCaptures(ctx context.Context) error {
	root, err := captureRoot()
	if err != nil || root == "" {
		return err
	}
	if s.recordings == nil {
		return errors.New("capture recovery needs storage")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		id, err := uuid.Parse(entry.Name())
		if err != nil || !entry.IsDir() || entry.Name() != id.String() {
			continue
		}

		if err = s.recoverCapture(ctx, filepath.Join(root, entry.Name()), id); err != nil {
			failures = append(failures, fmt.Errorf("recover %s: %w", id, err))
		}
	}
	return errors.Join(failures...)
}

// Retention is opt-in. The owner sets the policy for the instance.
func (s *MediaServices) RunCaptureRetention(ctx context.Context) {
	days, err := strconv.Atoi(os.Getenv("MEDIA_RECORDING_RETENTION_DAYS"))
	if err != nil || days < 1 || days > 36500 {
		days = 0 // Only retry explicitly requested removals.
	}
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		jobs, err := s.store.ExpiredCaptures(ctx, days)
		if err != nil {
			slog.Error("media: retention lookup", "error", err)
		}
		for _, job := range jobs {
			if err := s.DeleteJob(ctx, job.ID, job.SessionID, job.ProjectID); err != nil {
				slog.Error("media: retention", "job", job.ID, "error", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
