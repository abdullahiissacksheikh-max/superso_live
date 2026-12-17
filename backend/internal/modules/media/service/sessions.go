package service

import (
	"context"
	"log/slog"

	"strings"

	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"superso.io/core/internal/modules/media/dto"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// ── Create ────────────────────────────────────────────────────────────────────

// CreateSession creates a video/audio session. owner is the end user who owns
// it (JWT subject or host_user_id) — they become host on first join.
func (s *MediaServices) CreateSession(ctx context.Context, actor Actor, owner *uuid.UUID, req *dto.CreateSessionRequest) (*model.LiveSession, error) {
	st, err := s.Settings(ctx, actor.ProjectID)
	if err != nil {
		return nil, err
	}
	if !st.Enabled {
		return nil, mediaerr.New(mediaerr.CodeDisabled, "media is disabled for this project")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || len(title) > 200 {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "title is required (max 200 characters)")
	}
	typ := req.Type
	if typ == "" {
		typ = model.SessionTypeVideo
	}
	if typ != model.SessionTypeVideo && typ != model.SessionTypeAudio {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "type must be video or audio")
	}
	mode := req.SessionMode
	if mode == "" {
		mode = model.SessionModeConference
	}
	if !mode.Valid() || mode == model.SessionModeVoice {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "session_mode must be conference, classroom, webinar or call (use /voice-rooms for voice)")
	}
	// F05 — webinar preset: apply defaults that the caller may still override.
	if mode == model.SessionModeWebinar {
		if req.MaxPublishers == 0 {
			req.MaxPublishers = 1
		}
		if req.ScreenShareEnabled == nil {
			f := false
			req.ScreenShareEnabled = &f
		}
		if req.WaitingRoom == nil {
			t := true
			req.WaitingRoom = &t
		}
	}
	sess := &model.LiveSession{
		ProjectID: actor.ProjectID, Title: title, Type: typ, Status: model.SessionStatusScheduled,
		SessionMode: mode, Topic: strPtr(strings.TrimSpace(req.Topic)),
		ScheduledAt: req.ScheduledAt, ExpiresAt: req.ExpiresAt, Metadata: repository.MetadataJSON(req.Metadata),
		WaitingRoom:         pick(req.WaitingRoom, st.WaitingRoomDefault),
		ScreenShareEnabled:  pick(req.ScreenShareEnabled, st.ScreenShareDefault),
		GuestAllowed:        pick(req.GuestAllowed, true),
		AttendanceEnabled:   pick(req.AttendanceEnabled, true),
		AllowSelfUnmute:     pick(req.AllowSelfUnmute, true),
		HostLeaveTimeoutSec: 600,
		OptInSuccession:     pick(req.OptInSuccession, false),
	}
	if req.Description != "" {
		sess.Description = strPtr(req.Description)
	}
	if req.PreferredRegion != "" {
		if region, rerr := s.store.SelectAdmissionRegion(ctx, actor.ProjectID, req.PreferredRegion); rerr == nil && region != nil {
			sess.PreferredRegion = &region.Name
		}
	}
	if err := s.applyCommonCreate(sess, st, owner, req.Visibility, req.Password, req.MaxPublishers, req.MaxParticipants, req.HostLeaveTimeoutSec); err != nil {
		return nil, err
	}
	created, err := s.insertSession(ctx, actor, sess, "session.created")
	if err != nil {
		return nil, err
	}
	// F06: for call sessions, create ring invites immediately after the session is persisted.
	if mode == model.SessionModeCall && len(req.InviteSubjects) > 0 {
		callerName := ""
		if owner != nil {
			callerName = owner.String()
		}
		deadline := time.Duration(req.CallRingDeadlineSec) * time.Second
		s.createCallInvites(ctx, created, callerName, req.InviteSubjects, deadline)
	}
	return created, nil
}

// CreateVoiceRoom creates a voice room (audio session with voice roles).
func (s *MediaServices) CreateVoiceRoom(ctx context.Context, actor Actor, owner *uuid.UUID, req *dto.CreateVoiceRoomRequest) (*model.LiveSession, error) {
	st, err := s.Settings(ctx, actor.ProjectID)
	if err != nil {
		return nil, err
	}
	if !st.Enabled {
		return nil, mediaerr.New(mediaerr.CodeDisabled, "media is disabled for this project")
	}
	if !st.VoiceRoomsEnabled {
		return nil, mediaerr.New(mediaerr.CodeDisabled, "voice rooms are disabled for this project")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || len(title) > 200 {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "title is required (max 200 characters)")
	}
	rt := req.RoomType
	if rt == "" {
		rt = model.VoiceRoomTypeOpen
	}
	if !rt.Valid() {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "room_type must be open, stage or moderated")
	}
	sess := &model.LiveSession{
		ProjectID: actor.ProjectID, Title: title, Type: model.SessionTypeAudio, Status: model.SessionStatusScheduled,
		SessionMode: model.SessionModeVoice, VoiceRoom: true, RoomType: rt,
		AllowListenersToSpeak: req.AllowListenersToSpeak, RequireHandRaise: req.RequireHandRaise,
		Topic: strPtr(strings.TrimSpace(req.Topic)), ScheduledAt: req.ScheduledAt, ExpiresAt: req.ExpiresAt,
		WaitingRoom: pick(req.WaitingRoom, st.WaitingRoomDefault), GuestAllowed: pick(req.GuestAllowed, true),
		AttendanceEnabled: true, AllowSelfUnmute: true, HostLeaveTimeoutSec: 600,
	}
	if req.Description != "" {
		sess.Description = strPtr(req.Description)
	}
	if err := s.applyCommonCreate(sess, st, owner, req.Visibility, req.Password, req.MaxParticipants, req.MaxParticipants, nil); err != nil {
		return nil, err
	}
	return s.insertSession(ctx, actor, sess, "voice_room.created")
}

func pick(v *bool, def bool) bool {
	if v != nil {
		return *v
	}
	return def
}

func (s *MediaServices) applyCommonCreate(sess *model.LiveSession, st *model.MediaSettings, owner *uuid.UUID,
	vis model.SessionVisibility, password string, maxPub, maxPart int, hostTimeout *int) error {
	if vis == "" {
		vis = model.SessionVisibilityPublic
	}
	if !vis.Valid() {
		return mediaerr.New(mediaerr.CodeValidationFailed, "visibility must be public, private, invite_only or password_protected")
	}
	sess.Visibility = vis
	if vis == model.SessionVisibilityPasswordProtected {
		if len(password) < 4 || len(password) > 128 {
			return mediaerr.New(mediaerr.CodeValidationFailed, "password_protected sessions need a password of 4-128 characters")
		}
		h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return mediaerr.Wrap(err, "hash password")
		}
		hs := string(h)
		sess.PasswordHash = &hs
	}
	capOr := func(v, projCap, def int) int {
		if v <= 0 {
			v = def
		}
		if projCap > 0 && v > projCap {
			v = projCap
		}
		return v
	}
	if maxPub < 0 || maxPart < 0 {
		return mediaerr.New(mediaerr.CodeValidationFailed, "capacities must be positive")
	}
	sess.MaxPublishers = capOr(maxPub, st.MaxPublishersPerSession, 25)
	sess.MaxParticipants = capOr(maxPart, st.MaxParticipantsPerSession, 1000)
	if hostTimeout != nil {
		if *hostTimeout < 0 || *hostTimeout > 86400 {
			return mediaerr.New(mediaerr.CodeValidationFailed, "host_leave_timeout_sec must be between 0 and 86400")
		}
		sess.HostLeaveTimeoutSec = *hostTimeout
	}
	if sess.ExpiresAt != nil && sess.ExpiresAt.Before(s.now()) {
		return mediaerr.New(mediaerr.CodeValidationFailed, "expires_at must be in the future")
	}
	if owner != nil {
		sess.CreatedBy = *owner
	}
	// Record an immutable capability snapshot at creation time (F04).
	// Errors are non-fatal — the session is still created without it.
	if snap, err := s.capabilitySnapshotJSON(st); err == nil {
		sess.CapabilitySnapshot = snap
	}
	return nil
}

func (s *MediaServices) insertSession(ctx context.Context, actor Actor, sess *model.LiveSession, auditEvent string) (*model.LiveSession, error) {
	created, err := s.store.CreateSession(ctx, sess)
	if err != nil {
		return nil, internal(err, "create session")
	}
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, created.ID, created.ProjectID, nil, model.SessionEventCreated, nil))
	s.auditSession(ctx, created, nil, auditEvent, actor, "", nil)
	return created, nil
}

// ── Read ──────────────────────────────────────────────────────────────────────

// ListSessions returns a project's sessions.
func (s *MediaServices) ListSessions(ctx context.Context, projectID uuid.UUID, f repository.SessionFilter, limit, offset int) ([]model.LiveSession, int64, error) {
	out, total, err := s.store.ListSessions(ctx, projectID, f, limit, offset)
	return out, total, internal(err, "list sessions")
}

// SessionByJoinToken resolves a session by its invite token.
func (s *MediaServices) SessionByJoinToken(ctx context.Context, projectID uuid.UUID, token string) (*model.LiveSession, error) {
	if token == "" {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "join_token is required")
	}
	sess, err := s.store.GetSessionByJoinToken(ctx, projectID, token)
	if err == repository.ErrNotFound {
		return nil, mediaerr.ErrSessionNotFound
	}
	return sess, internal(err, "resolve join token")
}

// ── Update ────────────────────────────────────────────────────────────────────

// UpdateSession applies a partial configuration update (host / admin).
func (s *MediaServices) UpdateSession(ctx context.Context, actor Actor, sess *model.LiveSession, req *dto.UpdateSessionRequest) (*model.LiveSession, error) {
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	p := repository.SessionPatch{
		Description: req.Description, Topic: req.Topic, RoomLocked: req.RoomLocked, WaitingRoom: req.WaitingRoom,
		GuestAllowed: req.GuestAllowed, ScreenShareEnabled: req.ScreenShareEnabled, AllowSelfUnmute: req.AllowSelfUnmute,
		HostLeaveTimeoutSec: req.HostLeaveTimeoutSec,
	}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" || len(t) > 200 {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "title must be 1-200 characters")
		}
		p.Title = &t
	}
	if err := s.validateCaps(ctx, sess, req.MaxPublishers, req.MaxParticipants, &p); err != nil {
		return nil, err
	}
	if req.HostLeaveTimeoutSec != nil && (*req.HostLeaveTimeoutSec < 0 || *req.HostLeaveTimeoutSec > 86400) {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "host_leave_timeout_sec must be between 0 and 86400")
	}
	return s.patchAndAnnounce(ctx, actor, sess, p, EvSessionUpdated, "session.updated")
}

// UpdateVoiceRoom applies a partial update of a voice room.
func (s *MediaServices) UpdateVoiceRoom(ctx context.Context, actor Actor, sess *model.LiveSession, req *dto.UpdateVoiceRoomRequest) (*model.LiveSession, error) {
	if !sess.VoiceRoom {
		return nil, mediaerr.ErrSessionNotFound
	}
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	p := repository.SessionPatch{Description: req.Description, Topic: req.Topic, RoomLocked: req.RoomLocked,
		AllowListenersToSpeak: req.AllowListenersToSpeak, RequireHandRaise: req.RequireHandRaise}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" || len(t) > 200 {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "title must be 1-200 characters")
		}
		p.Title = &t
	}
	if req.RoomType != nil {
		if !req.RoomType.Valid() {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "room_type must be open, stage or moderated")
		}
		p.RoomType = req.RoomType
	}
	return s.patchAndAnnounce(ctx, actor, sess, p, EvVoiceUpdated, "voice_room.updated")
}

func (s *MediaServices) validateCaps(ctx context.Context, sess *model.LiveSession, maxPub, maxPart *int, p *repository.SessionPatch) error {
	if maxPub == nil && maxPart == nil {
		return nil
	}
	st, err := s.Settings(ctx, sess.ProjectID)
	if err != nil {
		return err
	}
	check := func(v *int, projCap int, name string) error {
		if v == nil {
			return nil
		}
		if *v <= 0 || (projCap > 0 && *v > projCap) {
			return mediaerr.New(mediaerr.CodeValidationFailed, name+" must be between 1 and the project limit")
		}
		return nil
	}
	if err := check(maxPub, st.MaxPublishersPerSession, "max_publishers"); err != nil {
		return err
	}
	if err := check(maxPart, st.MaxParticipantsPerSession, "max_participants"); err != nil {
		return err
	}
	p.MaxPublishers, p.MaxParticipants = maxPub, maxPart
	return nil
}

func (s *MediaServices) patchAndAnnounce(ctx context.Context, actor Actor, sess *model.LiveSession, p repository.SessionPatch, event, auditEvent string) (*model.LiveSession, error) {
	if err := s.store.PatchSession(ctx, sess.ID, p); err != nil {
		return nil, internal(err, "update session")
	}
	updated, err := s.store.GetSession(ctx, sess.ID)
	if err != nil {
		return nil, internal(err, "reload session")
	}
	s.auditSession(ctx, updated, nil, auditEvent, actor, "", nil)
	s.emit(updated.ProjectID, updated.ID, event, map[string]interface{}{"session": dto.ToSession(updated, false)})
	return updated, nil
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

// StartSession moves a session to live.
func (s *MediaServices) StartSession(ctx context.Context, actor Actor, sess *model.LiveSession) (*model.LiveSession, error) {
	if sess.Status == model.SessionStatusLive {
		return sess, nil
	}
	if !sess.Status.CanTransitionTo(model.SessionStatusLive) {
		if sess.Status.IsTerminal() {
			return nil, mediaerr.ErrSessionEnded
		}
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "session cannot be started from status "+string(sess.Status))
	}
	st, err := s.Settings(ctx, sess.ProjectID)
	if err != nil {
		return nil, err
	}
	if !st.Enabled {
		return nil, mediaerr.New(mediaerr.CodeDisabled, "media is disabled for this project")
	}
	var updated *model.LiveSession
	err = s.store.Tx(ctx, func(tx *repository.Store) error {
		if st.MaxSessions > 0 {
			// Serialise concurrent starts of one project.
			if _, err := tx.LockSession(ctx, sess.ID); err != nil {
				return err
			}
			n, err := tx.CountLiveSessions(ctx, sess.ProjectID)
			if err != nil {
				return err
			}
			if n >= st.MaxSessions {
				return mediaerr.New(mediaerr.CodeSessionLimitReached, "the project's concurrent live session limit is reached")
			}
		}
		n, err := tx.TransitionSession(ctx, sess.ID, []model.SessionStatus{model.SessionStatusScheduled, model.SessionStatusWaiting}, model.SessionStatusLive, nil, s.now())
		if err != nil {
			return err
		}
		updated, err = tx.GetSession(ctx, sess.ID)
		if err != nil {
			return err
		}
		if n == 0 && updated.Status != model.SessionStatusLive {
			return mediaerr.New(mediaerr.CodeInvalidState, "session state changed concurrently")
		}
		return nil
	})
	if err != nil {
		return nil, internal(err, "start session")
	}
	s.usage(sess.ProjectID, repository.UsageSessions, 1)
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, sess.ID, sess.ProjectID, nil, model.SessionEventStarted, nil))
	s.auditSession(ctx, updated, nil, "session.started", actor, "", nil)
	event := EvSessionStarted
	if updated.VoiceRoom {
		event = EvVoiceStarted
	}
	s.emit(updated.ProjectID, updated.ID, event, map[string]interface{}{"status": updated.Status, "started_at": updated.StartedAt})
	return updated, nil
}

// EndSession ends a session with a reason. Idempotent for terminal sessions.
func (s *MediaServices) EndSession(ctx context.Context, actor Actor, sess *model.LiveSession, reason model.EndedReason) (*model.LiveSession, error) {
	return s.terminate(ctx, actor, sess, model.SessionStatusEnded, reason)
}

// CancelSession cancels a session that has not ended yet. A live session is
// ended (with reason cancelled) — deleting a running session never leaves
// connected clients behind.
func (s *MediaServices) CancelSession(ctx context.Context, actor Actor, sess *model.LiveSession) (*model.LiveSession, error) {
	to := model.SessionStatusCancelled
	if sess.Status == model.SessionStatusLive {
		to = model.SessionStatusEnded
	}
	return s.terminate(ctx, actor, sess, to, model.EndedReasonCancelled)
}

func (s *MediaServices) terminate(ctx context.Context, actor Actor, sess *model.LiveSession, to model.SessionStatus, reason model.EndedReason) (*model.LiveSession, error) {
	if sess.Status.IsTerminal() {
		return sess, nil
	}
	from := []model.SessionStatus{model.SessionStatusScheduled, model.SessionStatusWaiting, model.SessionStatusLive}
	if to == model.SessionStatusCancelled {
		from = []model.SessionStatus{model.SessionStatusScheduled, model.SessionStatusWaiting}
	}
	n, err := s.store.TransitionSession(ctx, sess.ID, from, to, &reason, s.now())
	if err != nil {
		return nil, internal(err, "end session")
	}
	updated, err := s.store.GetSession(ctx, sess.ID)
	if err != nil {
		return nil, internal(err, "reload session")
	}
	if n == 0 {
		return updated, nil // a concurrent path already terminated it
	}
	// Close every media connection (main + breakouts) after the durable change.
	s.stopSessionBridges(sess.ID)
	s.sfu.CloseSession(sess.ID, "MEDIA_SESSION_ENDED", string(reason))
	lock := &s.recordingLocks[sess.ID[0]%64]
	lock.Lock()
	s.saveRecordingOnEnd(sess)
	lock.Unlock()
	ev := model.SessionEventEnded
	auditEv := "session.ended"
	if to == model.SessionStatusCancelled {
		ev, auditEv = model.SessionEventCancelled, "session.cancelled"
	}
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, sess.ID, sess.ProjectID, nil, ev, map[string]string{"ended_reason": string(reason)}))
	s.auditSession(ctx, updated, nil, auditEv, actor, string(reason), nil)
	s.emit(updated.ProjectID, updated.ID, EvSessionEnded, map[string]interface{}{
		"status": updated.Status, "ended_reason": reason, "ended_at": updated.EndedAt,
	})
	// F06: cancel any outstanding ring invites when a call session ends.
	if updated.SessionMode == model.SessionModeCall {
		s.cancelCallInvites(ctx, updated)
	}
	// F08: release placement on session end.
	s.endPlacementOnSessionEnd(ctx, updated)
	// F10: revoke all active viewer leases for the session.
	warn("RevokeSessionLeases", s.store.RevokeSessionLeases(ctx, updated.ID))
	// F12: purge E2EE public keys on session end (best-effort).
	warn("DeleteE2EEKeys", s.store.DeleteE2EEKeys(ctx, updated.ID))
	return updated, nil
}

// ArchiveSession archives a finished session.
func (s *MediaServices) ArchiveSession(ctx context.Context, actor Actor, sess *model.LiveSession) (*model.LiveSession, error) {
	if sess.Status == model.SessionStatusArchived {
		return sess, nil
	}
	if sess.Status != model.SessionStatusEnded && sess.Status != model.SessionStatusCancelled {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "only ended or cancelled sessions can be archived")
	}
	if _, err := s.store.TransitionSession(ctx, sess.ID, []model.SessionStatus{model.SessionStatusEnded, model.SessionStatusCancelled}, model.SessionStatusArchived, nil, s.now()); err != nil {
		return nil, internal(err, "archive session")
	}
	updated, err := s.store.GetSession(ctx, sess.ID)
	if err != nil {
		return nil, internal(err, "reload session")
	}
	s.auditSession(ctx, updated, nil, "session.archived", actor, "", nil)
	s.emit(updated.ProjectID, updated.ID, EvSessionArchived, map[string]interface{}{"archived_at": updated.ArchivedAt})
	return updated, nil
}

// PurgeSession permanently deletes a finished session (admin only).
func (s *MediaServices) PurgeSession(ctx context.Context, actor Actor, sess *model.LiveSession) error {
	switch sess.Status {
	case model.SessionStatusEnded, model.SessionStatusCancelled, model.SessionStatusArchived:
	default:
		return mediaerr.New(mediaerr.CodeInvalidState, "end the session before deleting it permanently")
	}
	lock := &s.recordingLocks[sess.ID[0]%64]
	lock.Lock()
	defer lock.Unlock()
	busy := len(s.sfu.SessionRecorders(sess.ID)) > 0
	s.savingRooms.Range(func(_, v any) bool {
		if v == sess.ID {
			busy = true
		}
		return !busy
	})
	if busy {
		return mediaerr.New(mediaerr.CodeConflict, "wait for capture finalization")
	}
	jobs, err := s.store.ListJobs(ctx, sess.ID, "")
	if err != nil {
		return internal(err, "list recordings")
	}
	for _, j := range jobs {
		if !j.State.IsTerminal() {
			return mediaerr.New(mediaerr.CodeConflict, "finish or cancel processing before purge")
		}
	}
	// Remove individual derivatives before their parents to avoid processing
	// a child twice when the parent cascades.
	for _, individual := range []bool{true, false} {
		for _, j := range jobs {
			if (j.JobType == model.JobTypeRecordIndividual) != individual {
				continue
			}
			if err := s.DeleteJob(ctx, j.ID, sess.ID, sess.ProjectID); err != nil {
				return err
			}
		}
	}
	s.stopSessionBridges(sess.ID)
	s.sfu.CloseSession(sess.ID, "MEDIA_SESSION_ENDED", "purged")
	if _, err := s.store.DeleteSession(ctx, sess.ID, sess.ProjectID); err != nil {
		return internal(err, "purge session")
	}
	s.audit(ctx, auditEntry{ProjectID: sess.ProjectID, Event: "session.purged", Actor: actor,
		Message: "permanently deleted session " + sess.ID.String(), Metadata: map[string]interface{}{"session_id": sess.ID}})
	return nil
}

// ── Host presence & auto-end ─────────────────────────────────────────────────

// afterLeave runs when a participant's last connection closes: end the
// session when nobody is connected, or start the host grace period when no
// privileged participant remains.
func (s *MediaServices) afterLeave(ctx context.Context, sessionID uuid.UUID) {
	sess, err := s.store.GetSession(ctx, sessionID)
	if err != nil || sess.Status != model.SessionStatusLive {
		return
	}
	connected, err := s.store.CountParticipants(ctx, sessionID, model.ParticipantStatusJoined)
	if err != nil {
		return
	}
	if connected == 0 {
		if _, err := s.EndSession(ctx, SystemActor(sess.ProjectID), sess, model.EndedReasonRoomEmpty); err == nil {
			s.emit(sess.ProjectID, sess.ID, EvRoomEmpty, nil)
		}
		return
	}
	hosts, err := s.store.CountConnectedPrivileged(ctx, sessionID)
	if err != nil || hosts > 0 || sess.HostLeftAt != nil {
		return
	}
	now := s.now()
	if err := s.store.SetHostLeftAt(ctx, sessionID, &now); err != nil {
		return
	}
	s.emit(sess.ProjectID, sess.ID, EvHostLeft, map[string]interface{}{"host_left_at": now, "timeout_sec": sess.HostLeaveTimeoutSec})
	// F05 opt-in succession: offer host role to next-eligible participant.
	if sess.OptInSuccession {
		s.tryOfferSuccession(ctx, sess)
	}
}

// tryOfferSuccession picks the most-eligible active participant and sends a
// succession offer (F05). If no eligible candidate exists, the existing
// host-leave timeout governs session end.
func (s *MediaServices) tryOfferSuccession(ctx context.Context, sess *model.LiveSession) {
	candidate, err := s.store.FindSuccessionCandidate(ctx, sess.ID)
	if err != nil || candidate == nil {
		return
	}
	_, _ = s.OfferSuccession(ctx, sess, candidate)
}

// afterPrivilegedPresent clears a pending host grace period and cancels any
// outstanding succession offer so the cohost cannot inadvertently become host
// after the original host has returned.
func (s *MediaServices) afterPrivilegedPresent(ctx context.Context, sess *model.LiveSession) {
	fresh, err := s.store.GetSession(ctx, sess.ID)
	if err != nil || fresh.HostLeftAt == nil {
		return
	}
	if err := s.store.SetHostLeftAt(ctx, sess.ID, nil); err != nil {
		return
	}
	_ = s.store.CancelSuccessionOffers(ctx, sess.ID)
	s.emit(sess.ProjectID, sess.ID, EvHostReturned, map[string]interface{}{"returned_at": s.now()})
}

// Sweeper ends sessions whose host never returned, whose project maximum
// duration elapsed, or whose expires_at passed. The deadlines are persisted,
// so any instance (including a restarted one) reconciles on its next tick.
type Sweeper struct {
	svcs     *MediaServices
	interval time.Duration
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
}

// NewSweeper builds the lifecycle sweeper (default 30s tick).
func NewSweeper(svcs *MediaServices, interval time.Duration) *Sweeper {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &Sweeper{svcs: svcs, interval: interval, stop: make(chan struct{}), done: make(chan struct{})}
}

// Start runs the loop in the background.
func (w *Sweeper) Start() {
	go func() {
		defer close(w.done)
		t := time.NewTicker(w.interval)
		defer t.Stop()
		for {
			select {
			case <-w.stop:
				return
			case <-t.C:
				w.svcs.Sweep(context.Background())
			}
		}
	}()
}

// Stop stops the loop and waits (bounded) for an in-flight sweep.
func (w *Sweeper) Stop() {
	w.once.Do(func() { close(w.stop) })
	select {
	case <-w.done:
	case <-time.After(10 * time.Second):
	}
}

// Sweep performs one reconciliation pass (exported for tests).
func (s *MediaServices) Sweep(ctx context.Context) {
	if expired, err := s.store.ListHostLeaveExpired(ctx, 100); err == nil {
		for i := range expired {
			if _, err := s.EndSession(ctx, SystemActor(expired[i].ProjectID), &expired[i], model.EndedReasonHostLeaveTimeout); err != nil {
				slog.Error("media: sweep end session failed", "session_id", expired[i].ID, "error", err)
			}
		}
	} else {
		slog.Error("media: sweep host-leave failed", "error", err)
	}
	if expired, err := s.store.ListDurationExpired(ctx, 100); err == nil {
		for i := range expired {
			reason := model.EndedReasonMaxDuration
			if expired[i].ExpiresAt != nil && !expired[i].ExpiresAt.After(s.now()) {
				reason = model.EndedReasonExpired
			}
			var err error
			if expired[i].Status == model.SessionStatusLive {
				_, err = s.EndSession(ctx, SystemActor(expired[i].ProjectID), &expired[i], reason)
			} else {
				_, err = s.CancelSession(ctx, SystemActor(expired[i].ProjectID), &expired[i])
			}
			if err != nil {
				slog.Error("media: sweep end session failed", "session_id", expired[i].ID, "error", err)
			}
		}
	} else {
		slog.Error("media: sweep duration failed", "error", err)
	}
}

// EndAllForShutdown ends every live session (graceful shutdown).
func (s *MediaServices) EndAllForShutdown(ctx context.Context) {
	ids, err := s.store.ListActiveSessionIDs(ctx)
	if err != nil {
		return
	}
	for id := range ids {
		if sess, err := s.store.GetSession(ctx, id); err == nil && sess.Status == model.SessionStatusLive {
			if _, err := s.EndSession(ctx, SystemActor(sess.ProjectID), sess, model.EndedReasonSystemShutdown); err != nil {
				slog.Error("media: shutdown end session failed", "session_id", sess.ID, "error", err)
			}
		}
	}
	// Ending a session stores its recording in the background; wait for it.
	s.saving.Wait()
}

// checkPassword verifies a join password.
func checkPassword(sess *model.LiveSession, password string) bool {
	if sess.PasswordHash == nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(*sess.PasswordHash), []byte(password)) == nil
}
