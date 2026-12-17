package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"log/slog"
	"superso.io/core/internal/modules/media/dto"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// requireHost verifies a participant actor is privileged (admins always are).
func (s *MediaServices) requireHost(ctx context.Context, actor Actor, sess *model.LiveSession) error {
	if actor.Kind != ActorParticipant {
		return nil
	}
	if !IsPrivileged(sess, actor.Participant) {
		return mediaerr.New(mediaerr.CodeNotHost, "this action requires host, teacher, co-host or moderator privileges")
	}
	st, err := s.Settings(ctx, sess.ProjectID)
	if err != nil {
		return err
	}
	if !st.ModerationEnabled {
		return mediaerr.New(mediaerr.CodeModerationDisabled, "moderation from the SDK is disabled for this project")
	}
	return nil
}

// ── Waiting room ──────────────────────────────────────────────────────────────

// WaitingQueue returns the waiting queue with participant details.
func (s *MediaServices) WaitingQueue(ctx context.Context, sess *model.LiveSession) ([]dto.WaitingEntry, error) {
	entries, err := s.store.ListWaitingQueue(ctx, sess.ID)
	if err != nil {
		return nil, internal(err, "load waiting queue")
	}
	out := make([]dto.WaitingEntry, 0, len(entries))
	for i := range entries {
		e := dto.ToWaitingEntry(&entries[i])
		if p, err := s.store.GetParticipantInSession(ctx, sess.ID, entries[i].ParticipantID); err == nil {
			s.enrichOne(ctx, p)
			v := dto.ToParticipant(p, sess.HostParticipantID, false)
			e.Participant = &v
		}
		out = append(out, e)
	}
	return out, nil
}

// WaitingEntry returns one entry of the session.
func (s *MediaServices) WaitingEntry(ctx context.Context, sessionID, entryID uuid.UUID) (*model.WaitingRoomEntry, error) {
	e, err := s.store.GetWaitingEntry(ctx, sessionID, entryID)
	if err == repository.ErrNotFound {
		return nil, mediaerr.ErrWaitingNotFound
	}
	return e, internal(err, "load waiting entry")
}

// Waiting-room decisions.
const (
	WaitingAdmit  = "admit"
	WaitingReject = "reject"
	WaitingBan    = "ban"
)

// DecideWaiting admits, rejects or bans one waiting entry.
func (s *MediaServices) DecideWaiting(ctx context.Context, actor Actor, sess *model.LiveSession, entryID uuid.UUID, decision, reason string) (*model.WaitingRoomEntry, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return nil, err
	}
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	var entry *model.WaitingRoomEntry
	var p *model.LiveParticipant
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		e, err := tx.LockWaitingEntry(ctx, sess.ID, entryID)
		if err == repository.ErrNotFound {
			return mediaerr.ErrWaitingNotFound
		}
		if err != nil {
			return err
		}
		if e.Status != model.WaitingRoomStatusWaiting {
			return mediaerr.New(mediaerr.CodeConflict, "entry was already "+string(e.Status))
		}
		status := map[string]model.WaitingRoomStatus{WaitingAdmit: model.WaitingRoomStatusAdmitted,
			WaitingReject: model.WaitingRoomStatusRejected, WaitingBan: model.WaitingRoomStatusBanned}[decision]
		if status == "" {
			return mediaerr.New(mediaerr.CodeNotFound, "unknown decision")
		}
		if _, err := tx.ResolveWaitingEntry(ctx, sess.ID, e.ID, status, actor.participantID(), strPtr(reason), nil); err != nil {
			return err
		}
		ps := map[string]model.ParticipantStatus{WaitingAdmit: model.ParticipantStatusReady,
			WaitingReject: model.ParticipantStatusLeft, WaitingBan: model.ParticipantStatusBanned}[decision]
		u := repository.ParticipantUpdate{Status: &ps}
		if decision != WaitingAdmit {
			u.DisconnectReason = strPtr("waiting_room_" + decision)
		}
		if p, err = tx.UpdateParticipant(ctx, sess.ID, e.ParticipantID, u); err != nil {
			return err
		}
		if err := tx.ReorderWaitingQueue(ctx, sess.ID); err != nil {
			return err
		}
		entry, err = tx.GetWaitingEntry(ctx, sess.ID, e.ID)
		return err
	})
	if err != nil {
		return nil, internal(err, "update waiting entry")
	}
	ev := map[string]string{WaitingAdmit: EvWaitingAdmitted, WaitingReject: EvWaitingRejected, WaitingBan: EvWaitingBanned}[decision]
	s.emitParticipant(sess, p, ev, &actor, map[string]interface{}{"entry_id": entry.ID, "entry": dto.ToWaitingEntry(entry)})
	if decision == WaitingBan {
		s.emitParticipant(sess, p, EvParticipantBanned, &actor, map[string]interface{}{"reason": reason})
	}
	s.auditSession(ctx, sess, p, "waiting."+decision, actor, reason, map[string]interface{}{"entry_id": entry.ID})
	return entry, nil
}

// AdmitAll admits every waiting entry. Returns the number admitted.
func (s *MediaServices) AdmitAll(ctx context.Context, actor Actor, sess *model.LiveSession) (int, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return 0, err
	}
	entries, err := s.store.ListWaitingQueue(ctx, sess.ID)
	if err != nil {
		return 0, internal(err, "load waiting queue")
	}
	n := 0
	for _, e := range entries {
		if _, err := s.DecideWaiting(ctx, actor, sess, e.ID, WaitingAdmit, ""); err == nil {
			n++
		}
	}
	return n, nil
}

// ── Breakout rooms ────────────────────────────────────────────────────────────

// BreakoutRooms lists a session's rooms with their members.
func (s *MediaServices) BreakoutRooms(ctx context.Context, sessionID uuid.UUID) ([]dto.BreakoutRoom, error) {
	rooms, err := s.store.ListBreakoutRooms(ctx, sessionID)
	if err != nil {
		return nil, internal(err, "list breakout rooms")
	}
	out := make([]dto.BreakoutRoom, 0, len(rooms))
	for i := range rooms {
		br, err := s.withMembers(ctx, &rooms[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *br)
	}
	return out, nil
}

// BreakoutRoom returns one room of the session with its members.
func (s *MediaServices) BreakoutRoom(ctx context.Context, sessionID, roomID uuid.UUID) (*dto.BreakoutRoom, error) {
	r, err := s.store.GetBreakoutRoom(ctx, sessionID, roomID)
	if err == repository.ErrNotFound {
		return nil, mediaerr.ErrBreakoutNotFound
	}
	if err != nil {
		return nil, internal(err, "load breakout room")
	}
	return s.withMembers(ctx, r)
}

func (s *MediaServices) withMembers(ctx context.Context, r *model.BreakoutRoom) (*dto.BreakoutRoom, error) {
	as, err := s.store.ListRoomAssignments(ctx, r.SessionID, r.ID)
	if err != nil {
		return nil, internal(err, "load breakout members")
	}
	ids := make([]uuid.UUID, 0, len(as))
	for _, a := range as {
		ids = append(ids, a.ParticipantID)
	}
	return &dto.BreakoutRoom{BreakoutRoom: *r, ParticipantIDs: ids}, nil
}

func validTitle(t string) (string, error) {
	t = strings.TrimSpace(t)
	if t == "" || len(t) > 100 {
		return "", mediaerr.New(mediaerr.CodeValidationFailed, "title must be 1-100 characters")
	}
	return t, nil
}

// CreateBreakoutRoom creates an open breakout room.
func (s *MediaServices) CreateBreakoutRoom(ctx context.Context, actor Actor, sess *model.LiveSession, title string) (*dto.BreakoutRoom, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return nil, err
	}
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if sess.VoiceRoom {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "voice rooms do not support breakout rooms")
	}
	t, err := validTitle(title)
	if err != nil {
		return nil, err
	}
	r, err := s.store.CreateBreakoutRoom(ctx, sess.ID, sess.ProjectID, t, actor.participantID())
	if err != nil {
		return nil, internal(err, "create breakout room")
	}
	s.emit(sess.ProjectID, sess.ID, EvBreakoutCreated, map[string]interface{}{"room": r})
	s.auditSession(ctx, sess, nil, "breakout.created", actor, t, map[string]interface{}{"room_id": r.ID})
	return &dto.BreakoutRoom{BreakoutRoom: *r, ParticipantIDs: []uuid.UUID{}}, nil
}

// RenameBreakoutRoom renames a room.
func (s *MediaServices) RenameBreakoutRoom(ctx context.Context, actor Actor, sess *model.LiveSession, roomID uuid.UUID, title string) (*dto.BreakoutRoom, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return nil, err
	}
	t, err := validTitle(title)
	if err != nil {
		return nil, err
	}
	if _, err := s.BreakoutRoom(ctx, sess.ID, roomID); err != nil {
		return nil, err
	}
	if err := s.store.RenameBreakoutRoom(ctx, sess.ID, roomID, t); err != nil {
		return nil, internal(err, "rename breakout room")
	}
	br, err := s.BreakoutRoom(ctx, sess.ID, roomID)
	if err != nil {
		return nil, err
	}
	s.emit(sess.ProjectID, sess.ID, EvBreakoutUpdated, map[string]interface{}{"room": br.BreakoutRoom})
	s.auditSession(ctx, sess, nil, "breakout.updated", actor, t, map[string]interface{}{"room_id": roomID})
	return br, nil
}

// MoveToBreakout assigns a participant to an open room (atomically ending any
// previous assignment) and reconnects their media to that room.
func (s *MediaServices) MoveToBreakout(ctx context.Context, actor Actor, sess *model.LiveSession, roomID uuid.UUID, target *model.LiveParticipant) (*model.BreakoutRoomParticipant, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return nil, err
	}
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if target.Status.IsRemoved() || target.Status == model.ParticipantStatusWaiting {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is not an admitted member of the session")
	}
	var a *model.BreakoutRoomParticipant
	var prev *uuid.UUID
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		room, err := tx.LockBreakoutRoom(ctx, sess.ID, roomID)
		if err == repository.ErrNotFound {
			return mediaerr.ErrBreakoutNotFound
		}
		if err != nil {
			return err
		}
		if room.Status != model.BreakoutRoomStatusOpen {
			return mediaerr.New(mediaerr.CodeInvalidState, "breakout room is closed")
		}
		if _, err := tx.LockParticipant(ctx, sess.ID, target.ID); err != nil {
			return err
		}
		cur, err := tx.ActiveAssignment(ctx, sess.ID, target.ID)
		if err != nil {
			return err
		}
		if cur != nil {
			if cur.BreakoutRoomID == roomID {
				a = cur
				return nil
			}
			prev = &cur.BreakoutRoomID
			if _, err := tx.EndAssignments(ctx, sess.ID, nil, &target.ID); err != nil {
				return err
			}
		}
		a, err = tx.AssignBreakout(ctx, sess.ID, sess.ProjectID, roomID, target.ID, actor.participantID())
		return err
	})
	if err != nil {
		return nil, internal(err, "move participant")
	}
	if prev != nil {
		s.emit(sess.ProjectID, sess.ID, EvBreakoutParticipantLeft, map[string]interface{}{"room_id": *prev, "participant_id": target.ID})
	}
	s.sfu.DisconnectParticipant(sess.ID, target.ID, "MEDIA_BREAKOUT_MOVED", roomID.String())
	s.emit(sess.ProjectID, sess.ID, EvBreakoutParticipantJoined, map[string]interface{}{"room_id": roomID, "participant_id": target.ID})
	s.auditSession(ctx, sess, target, "breakout.moved", actor, "", map[string]interface{}{"room_id": roomID})
	return a, nil
}

// ReturnFromBreakout ends a participant's breakout assignment (back to main).
func (s *MediaServices) ReturnFromBreakout(ctx context.Context, actor Actor, sess *model.LiveSession, target *model.LiveParticipant) error {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return err
	}
	ended, err := s.store.EndAssignments(ctx, sess.ID, nil, &target.ID)
	if err != nil {
		return internal(err, "end assignment")
	}
	if len(ended) == 0 {
		return mediaerr.New(mediaerr.CodeInvalidState, "participant is not in a breakout room")
	}
	s.sfu.DisconnectParticipant(sess.ID, target.ID, "MEDIA_BREAKOUT_CLOSED", "returned to the main session")
	s.emit(sess.ProjectID, sess.ID, EvBreakoutParticipantLeft, map[string]interface{}{"participant_id": target.ID, "returned": true})
	s.auditSession(ctx, sess, target, "breakout.returned", actor, "", nil)
	return nil
}

// CloseBreakoutRoom closes a room; its members return to the main session.
func (s *MediaServices) CloseBreakoutRoom(ctx context.Context, actor Actor, sess *model.LiveSession, roomID uuid.UUID) error {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return err
	}
	return s.closeRoom(ctx, actor, sess, roomID)
}

func (s *MediaServices) closeRoom(ctx context.Context, actor Actor, sess *model.LiveSession, roomID uuid.UUID) error {
	var members []uuid.UUID
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		room, err := tx.LockBreakoutRoom(ctx, sess.ID, roomID)
		if err == repository.ErrNotFound {
			return mediaerr.ErrBreakoutNotFound
		}
		if err != nil {
			return err
		}
		if room.Status != model.BreakoutRoomStatusOpen {
			return nil
		}
		if members, err = tx.EndAssignments(ctx, sess.ID, &roomID, nil); err != nil {
			return err
		}
		return tx.CloseBreakoutRoom(ctx, sess.ID, roomID)
	})
	if err != nil {
		return internal(err, "close breakout room")
	}
	lock := &s.recordingLocks[sess.ID[0]%64]
	lock.Lock()
	if rec := s.sfu.Recording(engine.RoomKey{SessionID: sess.ID, BreakoutID: roomID}); rec != nil {
		rec.Pause(true)
		copied := *sess
		s.saving.Add(1)
		go func() {
			defer s.saving.Done()
			if _, err := s.StopRoomRecording(context.Background(), &copied, roomID); err != nil {
				slog.Error("breakout recording finalization", "error", err)
			}
		}()
	}
	lock.Unlock()
	for _, pid := range members {
		s.sfu.DisconnectParticipant(sess.ID, pid, "MEDIA_BREAKOUT_CLOSED", "breakout room closed")
		s.emit(sess.ProjectID, sess.ID, EvBreakoutParticipantLeft, map[string]interface{}{"room_id": roomID, "participant_id": pid})
	}
	s.emit(sess.ProjectID, sess.ID, EvBreakoutClosed, map[string]interface{}{"room_id": roomID})
	s.auditSession(ctx, sess, nil, "breakout.closed", actor, "", map[string]interface{}{"room_id": roomID})
	return nil
}

// CloseAllBreakoutRooms closes every open room.
func (s *MediaServices) CloseAllBreakoutRooms(ctx context.Context, actor Actor, sess *model.LiveSession) (int, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return 0, err
	}
	rooms, err := s.store.ListBreakoutRooms(ctx, sess.ID)
	if err != nil {
		return 0, internal(err, "list breakout rooms")
	}
	n := 0
	for _, r := range rooms {
		if r.Status == model.BreakoutRoomStatusOpen {
			if err := s.closeRoom(ctx, actor, sess, r.ID); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// DeleteBreakoutRoom deletes a room that has no members.
func (s *MediaServices) DeleteBreakoutRoom(ctx context.Context, actor Actor, sess *model.LiveSession, roomID uuid.UUID) error {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return err
	}
	br, err := s.BreakoutRoom(ctx, sess.ID, roomID)
	if err != nil {
		return err
	}
	lock := &s.recordingLocks[sess.ID[0]%64]
	lock.Lock()
	defer lock.Unlock()
	if s.sfu.Recording(engine.RoomKey{SessionID: sess.ID, BreakoutID: roomID}) != nil {
		return mediaerr.New(mediaerr.CodeConflict, "stop breakout recording before deletion")
	}
	if len(br.ParticipantIDs) > 0 {
		return mediaerr.New(mediaerr.CodeConflict, "breakout room has participants; close it first")
	}
	if err := s.store.DeleteBreakoutRoom(ctx, sess.ID, roomID); err != nil {
		return internal(err, "delete breakout room")
	}
	s.emit(sess.ProjectID, sess.ID, EvBreakoutDeleted, map[string]interface{}{"room_id": roomID})
	s.auditSession(ctx, sess, nil, "breakout.deleted", actor, "", map[string]interface{}{"room_id": roomID})
	return nil
}

// ── Speaker queue ─────────────────────────────────────────────────────────────

// SpeakerQueue returns the active queue.
func (s *MediaServices) SpeakerQueue(ctx context.Context, sessionID uuid.UUID) ([]model.SpeakerQueueEntry, error) {
	out, err := s.store.ListSpeakerQueue(ctx, sessionID)
	if out == nil {
		out = []model.SpeakerQueueEntry{}
	}
	return out, internal(err, "load speaker queue")
}

func (s *MediaServices) emitSpeakerQueue(ctx context.Context, sess *model.LiveSession) {
	q, err := s.SpeakerQueue(ctx, sess.ID)
	if err != nil {
		return
	}
	s.emit(sess.ProjectID, sess.ID, EvSpeakerQueueUpdated, map[string]interface{}{"queue": q})
}

// JoinSpeakerQueue enqueues a participant (idempotent per active entry).
func (s *MediaServices) JoinSpeakerQueue(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant, reason string) (*model.SpeakerQueueEntry, error) {
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if p.Status.IsRemoved() || p.Status == model.ParticipantStatusWaiting {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is not an admitted member of the session")
	}
	if len(reason) > 500 {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "reason must be at most 500 characters")
	}
	var e *model.SpeakerQueueEntry
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.LockSpeakerQueue(ctx, sess.ID); err != nil {
			return err
		}
		cur, err := tx.ActiveSpeakerEntry(ctx, sess.ID, p.ID)
		if err != nil {
			return err
		}
		if cur != nil {
			e = cur
			return nil
		}
		e, err = tx.EnqueueSpeaker(ctx, sess.ID, sess.ProjectID, p.ID, strPtr(reason))
		if err != nil {
			return err
		}
		return tx.ReorderSpeakerQueue(ctx, sess.ID)
	})
	if err != nil {
		return nil, internal(err, "join speaker queue")
	}
	s.auditSession(ctx, sess, p, "speaker_queue.joined", ParticipantActor(sess.ProjectID, p), reason, nil)
	s.emitSpeakerQueue(ctx, sess)
	return e, nil
}

// LeaveSpeakerQueue removes a participant's active entry.
func (s *MediaServices) LeaveSpeakerQueue(ctx context.Context, actor Actor, sess *model.LiveSession, p *model.LiveParticipant) error {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.LockSpeakerQueue(ctx, sess.ID); err != nil {
			return err
		}
		cur, err := tx.ActiveSpeakerEntry(ctx, sess.ID, p.ID)
		if err != nil {
			return err
		}
		if cur == nil {
			return mediaerr.ErrSpeakerNotFound
		}
		if _, err := tx.SetSpeakerStatus(ctx, sess.ID, cur.ID, []model.SpeakerQueueStatus{model.SpeakerQueueStatusWaiting, model.SpeakerQueueStatusSpeaking}, model.SpeakerQueueStatusRemoved); err != nil {
			return err
		}
		return tx.ReorderSpeakerQueue(ctx, sess.ID)
	})
	if err != nil {
		return internal(err, "leave speaker queue")
	}
	s.auditSession(ctx, sess, p, "speaker_queue.left", actor, "", nil)
	s.emitSpeakerQueue(ctx, sess)
	return nil
}

// PromoteNextSpeaker makes an entry (or the next one) speak; the current
// speaker's turn ends.
func (s *MediaServices) PromoteNextSpeaker(ctx context.Context, actor Actor, sess *model.LiveSession, entryID *uuid.UUID) (*model.SpeakerQueueEntry, error) {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return nil, err
	}
	var promoted *model.SpeakerQueueEntry
	var done *model.SpeakerQueueEntry
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.LockSpeakerQueue(ctx, sess.ID); err != nil {
			return err
		}
		q, err := tx.ListSpeakerQueue(ctx, sess.ID)
		if err != nil {
			return err
		}
		var next *model.SpeakerQueueEntry
		for i := range q {
			if q[i].Status == model.SpeakerQueueStatusSpeaking {
				c := q[i]
				done = &c
				continue
			}
			if entryID != nil && q[i].ID == *entryID || entryID == nil && next == nil {
				c := q[i]
				next = &c
			}
		}
		if next == nil {
			if entryID != nil {
				return mediaerr.ErrSpeakerNotFound
			}
			return mediaerr.New(mediaerr.CodeInvalidState, "the speaker queue is empty")
		}
		if done != nil {
			if _, err := tx.SetSpeakerStatus(ctx, sess.ID, done.ID, []model.SpeakerQueueStatus{model.SpeakerQueueStatusSpeaking}, model.SpeakerQueueStatusDone); err != nil {
				return err
			}
		}
		if _, err := tx.SetSpeakerStatus(ctx, sess.ID, next.ID, []model.SpeakerQueueStatus{model.SpeakerQueueStatusWaiting}, model.SpeakerQueueStatusSpeaking); err != nil {
			return err
		}
		if err := tx.ReorderSpeakerQueue(ctx, sess.ID); err != nil {
			return err
		}
		promoted, err = tx.GetSpeakerEntry(ctx, sess.ID, next.ID)
		return err
	})
	if err != nil {
		return nil, internal(err, "promote speaker")
	}
	if done != nil {
		s.emit(sess.ProjectID, sess.ID, EvSpeakerQueueDone, map[string]interface{}{"entry_id": done.ID, "participant_id": done.ParticipantID})
	}
	s.emit(sess.ProjectID, sess.ID, EvSpeakerQueuePromoted, map[string]interface{}{"entry_id": promoted.ID, "participant_id": promoted.ParticipantID})
	s.auditSession(ctx, sess, nil, "speaker_queue.promoted", actor, "", map[string]interface{}{"entry_id": promoted.ID})
	s.emitSpeakerQueue(ctx, sess)
	return promoted, nil
}

// EndSpeakerTurn ends a speaking entry (done) or removes a waiting one.
func (s *MediaServices) EndSpeakerTurn(ctx context.Context, actor Actor, sess *model.LiveSession, entryID uuid.UUID, remove bool) error {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return err
	}
	var e *model.SpeakerQueueEntry
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.LockSpeakerQueue(ctx, sess.ID); err != nil {
			return err
		}
		var err error
		if e, err = tx.GetSpeakerEntry(ctx, sess.ID, entryID); err == repository.ErrNotFound {
			return mediaerr.ErrSpeakerNotFound
		} else if err != nil {
			return err
		}
		from := []model.SpeakerQueueStatus{model.SpeakerQueueStatusSpeaking}
		to := model.SpeakerQueueStatusDone
		if remove {
			from = append(from, model.SpeakerQueueStatusWaiting)
			to = model.SpeakerQueueStatusRemoved
		}
		ok, err := tx.SetSpeakerStatus(ctx, sess.ID, entryID, from, to)
		if err != nil {
			return err
		}
		if !ok {
			return mediaerr.New(mediaerr.CodeInvalidState, "entry is not in a state that allows this action")
		}
		return tx.ReorderSpeakerQueue(ctx, sess.ID)
	})
	if err != nil {
		return internal(err, "update speaker entry")
	}
	if !remove {
		s.emit(sess.ProjectID, sess.ID, EvSpeakerQueueDone, map[string]interface{}{"entry_id": e.ID, "participant_id": e.ParticipantID})
	}
	ev := "speaker_queue.turn_ended"
	if remove {
		ev = "speaker_queue.removed"
	}
	s.auditSession(ctx, sess, nil, ev, actor, "", map[string]interface{}{"entry_id": entryID})
	s.emitSpeakerQueue(ctx, sess)
	return nil
}

// SetSpeakerPriority changes an entry's priority (-100..100) and reorders.
func (s *MediaServices) SetSpeakerPriority(ctx context.Context, actor Actor, sess *model.LiveSession, entryID uuid.UUID, priority int) error {
	if err := s.requireHost(ctx, actor, sess); err != nil {
		return err
	}
	if priority < -100 || priority > 100 {
		return mediaerr.New(mediaerr.CodeValidationFailed, "priority must be between -100 and 100")
	}
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.LockSpeakerQueue(ctx, sess.ID); err != nil {
			return err
		}
		e, err := tx.GetSpeakerEntry(ctx, sess.ID, entryID)
		if err == repository.ErrNotFound {
			return mediaerr.ErrSpeakerNotFound
		}
		if err != nil {
			return err
		}
		if e.Status != model.SpeakerQueueStatusWaiting {
			return mediaerr.New(mediaerr.CodeInvalidState, "only waiting entries can be reprioritised")
		}
		if err := tx.SetSpeakerPriority(ctx, sess.ID, entryID, priority); err != nil {
			return err
		}
		return tx.ReorderSpeakerQueue(ctx, sess.ID)
	})
	if err != nil {
		return internal(err, "set speaker priority")
	}
	s.auditSession(ctx, sess, nil, "speaker_queue.priority", actor, "", map[string]interface{}{"entry_id": entryID, "priority": priority})
	s.emitSpeakerQueue(ctx, sess)
	return nil
}

// ── Attendance ────────────────────────────────────────────────────────────────

// AttendanceSummary aggregates attendance per participant.
func (s *MediaServices) AttendanceSummary(ctx context.Context, sessionID uuid.UUID) ([]model.ParticipantAttendanceSummary, error) {
	out, err := s.store.AttendanceSummary(ctx, sessionID)
	if out == nil {
		out = []model.ParticipantAttendanceSummary{}
	}
	return out, internal(err, "attendance summary")
}

// AttendanceEvents returns raw attendance events.
func (s *MediaServices) AttendanceEvents(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.AttendanceRecord, int64, error) {
	out, total, err := s.store.ListAttendance(ctx, sessionID, limit, offset)
	if out == nil {
		out = []model.AttendanceRecord{}
	}
	return out, total, internal(err, "attendance events")
}
