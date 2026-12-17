package service

// Server-side recording: the SFU captures the tracks of consenting
// participants, the files go to the Storage Engine and a composite job turns
// them into one playable stream.

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// maxRecordingDuration stops a recording nobody ended.
const maxRecordingDuration = 4 * time.Hour

// RecordingTracksSource is the source_ref of a job that composites captured
// tracks.
type RecordingTracksSource struct {
	CaptureID  uuid.UUID        `json:"capture_id"`
	Partial    bool             `json:"partial,omitempty"`
	BreakoutID *uuid.UUID       `json:"breakout_id,omitempty"`
	Type       string           `json:"type"` // "tracks"
	Tracks     []RecordingTrack `json:"tracks"`
}

// RecordingTrack is one captured file held by the Storage Engine.
type RecordingTrack struct {
	FileID        uuid.UUID `json:"file_id"`
	ParticipantID uuid.UUID `json:"participant_id"`
	Kind          string    `json:"kind"`
	Source        string    `json:"source"`
	OffsetMS      int64     `json:"offset_ms"`
}

// StartRecording begins capturing the session's main room. Only participants
// who granted consent themselves are captured, including ones who grant it
// later; withdrawing consent discards that participant's tracks.
func (s *MediaServices) StartRecording(ctx context.Context, sess *model.LiveSession) error {
	return s.StartRoomRecording(ctx, sess, uuid.Nil)
}
func (s *MediaServices) StartRoomRecording(ctx context.Context, sess *model.LiveSession, room uuid.UUID) error {
	lock := &s.recordingLocks[sess.ID[0]%64]
	lock.Lock()
	defer lock.Unlock()
	current, err := s.store.GetSessionInProject(ctx, sess.ID, sess.ProjectID)
	if err != nil {
		return mediaerr.ErrSessionNotFound
	}
	sess = current
	key := engine.RoomKey{SessionID: sess.ID, BreakoutID: room}
	if room != uuid.Nil {
		br, err := s.store.GetBreakoutRoom(ctx, sess.ID, room)
		if err != nil || br.ProjectID != sess.ProjectID || br.Status != model.BreakoutRoomStatusOpen {
			return mediaerr.New(mediaerr.CodeNotFound, "open breakout not found")
		}
	}
	if sess.Status != model.SessionStatusLive {
		return mediaerr.New(mediaerr.CodeConflict, "only a live session can be recorded")
	}
	if _, err := s.localEpoch(ctx, sess.ID); err != nil {
		return err
	}
	if s.recordings == nil {
		return mediaerr.New(mediaerr.CodeConflict, "recording storage is not available")
	}
	// The server cannot decode end-to-end encrypted media.
	keys, err := s.store.ListE2EEKeys(ctx, sess.ID)
	if err != nil {
		return internal(err, "check encryption")
	}
	if len(keys) > 0 {
		return mediaerr.New(mediaerr.CodeConflict, "an end-to-end encrypted session cannot be recorded")
	}
	consented, err := s.store.SessionHasConsent(ctx, sess.ID)
	if err != nil {
		return internal(err, "check consent")
	}
	if !consented {
		return mediaerr.New(mediaerr.CodeForbidden, "recording requires at least one participant with granted consent")
	}
	// Fail now rather than after the meeting if the output cannot be stored.
	if err := s.recordings.CheckRecordingStorage(ctx, sess.ProjectID); err != nil {
		slog.Info("media: recording storage unavailable", "project", sess.ProjectID, "error", err)
		return mediaerr.New(mediaerr.CodeConflict, "the project has no storage provider that can hold recordings")
	}

	dir, err := newCaptureDir(sess, key)
	if err != nil {
		return internal(err, "start recording")
	}
	sessionID := sess.ID
	allowed := func(participantID uuid.UUID) (engine.CaptureScope, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		c, err := s.store.GetConsent(ctx, sessionID, &participantID)
		if errors.Is(err, repository.ErrNotFound) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		if c.ConsentState != model.ConsentGranted {
			return 0, nil
		}
		return engine.ParseCaptureScope(c.Scope)
	}
	rec, err := s.sfu.StartRecording(key, dir, allowed)
	if err != nil {
		_ = os.RemoveAll(dir)
		if errors.Is(err, engine.ErrRecordingActive) {
			return mediaerr.New(mediaerr.CodeConflict, "the session is already being recorded")
		}
		slog.Warn("media: cannot start recording", "session", sess.ID, "error", err)
		return mediaerr.New(mediaerr.CodeConflict, "recording is not available on this server")
	}
	s.emit(sess.ProjectID, sess.ID, EvRecordingStarted, map[string]interface{}{"breakout_room_id": room})

	copied := *sess
	time.AfterFunc(maxRecordingDuration, func() {
		if s.sfu.Recording(key) == rec {
			if _, err := s.stopRoomRecording(context.Background(), &copied, room, rec); err != nil {
				slog.Warn("media: time-limited recording not saved", "session", copied.ID, "error", err)
			}
		}
	})
	return nil
}

// Recording reports whether the session is being recorded.
func (s *MediaServices) Recording(sessionID uuid.UUID) bool {
	return s.sfu.Recording(engine.RoomKey{SessionID: sessionID}) != nil
}

// StopRecording ends the capture, stores the tracks and creates the job that
// composites them.
func (s *MediaServices) StopRecording(ctx context.Context, sess *model.LiveSession) (*model.LiveProcessingJob, error) {
	return s.StopRoomRecording(ctx, sess, uuid.Nil)
}
func (s *MediaServices) StopRoomRecording(ctx context.Context, sess *model.LiveSession, room uuid.UUID) (*model.LiveProcessingJob, error) {
	return s.stopRoomRecording(ctx, sess, room, nil)
}

// Recovery and timer callbacks own only the recorder they captured, even if
// a successor starts a new recording for the same room before storage returns.
func (s *MediaServices) stopRoomRecording(ctx context.Context, sess *model.LiveSession, room uuid.UUID, expected *engine.Recorder) (*model.LiveProcessingJob, error) {
	key := engine.RoomKey{SessionID: sess.ID, BreakoutID: room}
	lock := &s.recordingLocks[sess.ID[0]%64]
	lock.Lock()
	if expected != nil && s.sfu.Recording(key) != expected {
		lock.Unlock()
		return nil, nil
	}
	rec, tracks := s.sfu.StopRecording(key)
	if rec != nil {
		s.savingRooms.Store(rec, sess.ID)
		defer s.savingRooms.Delete(rec)
	}
	lock.Unlock()
	if rec == nil {
		return nil, mediaerr.New(mediaerr.CodeConflict, "the session is not being recorded")
	}
	s.emit(sess.ProjectID, sess.ID, EvRecordingStopped, map[string]interface{}{"breakout_room_id": room})
	// The capture cannot be repeated: finish even if the caller goes away.
	ctx = context.WithoutCancel(ctx)
	if len(tracks) == 0 {
		_ = os.RemoveAll(rec.Dir())
		return nil, mediaerr.New(mediaerr.CodeConflict, "nothing was recorded")
	}
	id, err := uuid.Parse(filepath.Base(rec.Dir()))
	if err != nil {
		return nil, internal(err, "capture identity")
	}
	_, partial := rec.Status()
	return s.persistCapture(ctx, sess, room, id, rec.Dir(), tracks, partial)
}
func (s *MediaServices) persistCapture(ctx context.Context, sess *model.LiveSession, room, id uuid.UUID, dir string, tracks []engine.RecordedTrack, partial bool) (*model.LiveProcessingJob, error) {
	source, err := s.recordings.StoreTracks(ctx, sess.ProjectID, id, tracks)
	if err != nil {
		return nil, internal(err, "store recording")
	}
	source.Partial = partial
	if room != uuid.Nil {
		source.BreakoutID = &room
	}
	raw, err := json.Marshal(source)
	if err != nil {
		return nil, internal(err, "serialize recording")
	}
	job, err := s.store.EnqueueCapture(ctx, id, sess.ID, sess.ProjectID, raw)
	if err != nil {
		return nil, internal(err, "enqueue capture")
	}
	if err := os.RemoveAll(dir); err != nil {
		slog.Error("media: capture cleanup failed", "id", id, "error", err)
	}
	s.emit(sess.ProjectID, sess.ID, EvJobCreated, map[string]interface{}{"job_id": job.ID, "job_type": string(job.JobType)})
	return job, nil
}

// saveRecordingOnEnd stores a recording still running when its session ends.
func (s *MediaServices) saveRecordingOnEnd(sess *model.LiveSession) {
	s.saveRecorders(sess, s.sfu.SessionRecorders(sess.ID))
}
func (s *MediaServices) saveRecorders(sess *model.LiveSession, recorders map[engine.RoomKey]*engine.Recorder) {
	copied := *sess
	for key, rec := range recorders {
		s.saving.Add(1)
		go func() {
			defer s.saving.Done()
			if _, err := s.stopRoomRecording(context.Background(), &copied, key.BreakoutID, rec); err != nil {
				slog.Warn("media: recording of ended session not saved", "session", copied.ID, "error", err)
			}
		}()
	}
}

func (s *MediaServices) RecordingStatus(id uuid.UUID) (active, paused, partial bool) {
	return s.RoomRecordingStatus(id, uuid.Nil)
}
func (s *MediaServices) RoomRecordingStatus(id, room uuid.UUID) (active, paused, partial bool) {
	rec := s.sfu.Recording(engine.RoomKey{SessionID: id, BreakoutID: room})
	if rec == nil {
		return false, false, false
	}
	paused, partial = rec.Status()
	return true, paused, partial
}
func (s *MediaServices) PauseRecording(id uuid.UUID, paused bool) error {
	return s.PauseRoomRecording(id, uuid.Nil, paused)
}
func (s *MediaServices) PauseRoomRecording(id, room uuid.UUID, paused bool) error {
	rec := s.sfu.Recording(engine.RoomKey{SessionID: id, BreakoutID: room})
	if rec == nil || !rec.Pause(paused) {
		return mediaerr.New(mediaerr.CodeConflict, "no active recording")
	}
	return nil
}
