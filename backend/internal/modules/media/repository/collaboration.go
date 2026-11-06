package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// ── Permission requests ──────────────────────────────────────────────────────

const requestCols = `id, session_id, participant_id, project_id, request_type, status, reason,
	reviewed_by, reviewed_at, expires_at, created_at, updated_at`

func scanRequest(sc scanner, r *model.PermissionRequest) error {
	return sc.Scan(&r.ID, &r.SessionID, &r.ParticipantID, &r.ProjectID, &r.RequestType, &r.Status, &r.Reason,
		&r.ReviewedBy, &r.ReviewedAt, &r.ExpiresAt, &r.CreatedAt, &r.UpdatedAt)
}

// UpsertPendingRequest creates a pending request, or returns the existing
// pending request of the same type (unique partial index idx_pr_one_pending_per_type).
func (s *Store) UpsertPendingRequest(ctx context.Context, sessionID, projectID, participantID uuid.UUID, t model.RequestType, reason *string) (*model.PermissionRequest, error) {
	out := &model.PermissionRequest{}
	err := scanRequest(s.q.QueryRowContext(ctx, `INSERT INTO permission_requests
		(session_id, participant_id, project_id, request_type, status, reason)
		VALUES ($1,$2,$3,$4,'pending',$5)
		ON CONFLICT (session_id, participant_id, request_type) WHERE status = 'pending'
		DO UPDATE SET reason = EXCLUDED.reason, updated_at = NOW()
		RETURNING `+requestCols, sessionID, participantID, projectID, t, reason), out)
	return out, wrap("upsert pending request", err)
}

// ResolvePendingRequests moves pending requests of the given types to status.
// reviewedBy is informational (participant id of the reviewer or nil).
func (s *Store) ResolvePendingRequests(ctx context.Context, sessionID, participantID uuid.UUID, types []model.RequestType, status model.RequestStatus, reviewedBy *uuid.UUID) (int64, error) {
	ts := make([]string, len(types))
	for i, t := range types {
		ts[i] = string(t)
	}
	res, err := s.q.ExecContext(ctx, `UPDATE permission_requests SET status = $4, reviewed_by = $5, reviewed_at = NOW(), updated_at = NOW()
		WHERE session_id = $1 AND participant_id = $2 AND request_type = ANY($3) AND status = 'pending'`,
		sessionID, participantID, ts, status, reviewedBy)
	if err != nil {
		return 0, wrap("resolve requests", err)
	}
	return res.RowsAffected()
}

// ListPendingRequests returns a session's pending requests, oldest first.
func (s *Store) ListPendingRequests(ctx context.Context, sessionID uuid.UUID) ([]model.PermissionRequest, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+requestCols+` FROM permission_requests
		WHERE session_id = $1 AND status = 'pending' ORDER BY created_at, id`, sessionID)
	if err != nil {
		return nil, wrap("list pending requests", err)
	}
	defer rows.Close()
	var out []model.PermissionRequest
	for rows.Next() {
		var r model.PermissionRequest
		if err := scanRequest(rows, &r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// AddPermissionAudit appends a permission audit row.
func (s *Store) AddPermissionAudit(ctx context.Context, a *model.PermissionAudit) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO permission_audit_log
		(session_id, participant_id, project_id, changed_by, action, previous_state, new_state, reason)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		a.SessionID, a.ParticipantID, a.ProjectID, a.ChangedBy, a.Action, a.PreviousState, a.NewState, a.Reason)
	return wrap("add permission audit", err)
}

// ListPermissionAudit returns a page of a session's permission audit trail.
func (s *Store) ListPermissionAudit(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.PermissionAudit, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM permission_audit_log WHERE session_id = $1`, sessionID).Scan(&total); err != nil {
		return nil, 0, wrap("count permission audit", err)
	}
	rows, err := s.q.QueryContext(ctx, `SELECT id, session_id, participant_id, project_id, changed_by, action,
		previous_state, new_state, reason, created_at FROM permission_audit_log
		WHERE session_id = $1 ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`, sessionID, limit, offset)
	if err != nil {
		return nil, 0, wrap("list permission audit", err)
	}
	defer rows.Close()
	var out []model.PermissionAudit
	for rows.Next() {
		var a model.PermissionAudit
		if err := rows.Scan(&a.ID, &a.SessionID, &a.ParticipantID, &a.ProjectID, &a.ChangedBy, &a.Action,
			&a.PreviousState, &a.NewState, &a.Reason, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

// ── Breakout rooms ───────────────────────────────────────────────────────────

// participant_count is derived from active assignments on every read, so it
// can never drift from reality.
const breakoutCols = `r.id, r.session_id, r.project_id, r.title, r.status, r.created_by,
	(SELECT COUNT(*) FROM breakout_room_participants a WHERE a.breakout_room_id = r.id AND a.left_at IS NULL)::INT,
	r.created_at, r.ended_at, r.updated_at`

func scanBreakout(sc scanner, b *model.BreakoutRoom) error {
	return sc.Scan(&b.ID, &b.SessionID, &b.ProjectID, &b.Title, &b.Status, &b.CreatedBy, &b.ParticipantCount,
		&b.CreatedAt, &b.EndedAt, &b.UpdatedAt)
}

// CreateBreakoutRoom inserts an open room.
func (s *Store) CreateBreakoutRoom(ctx context.Context, sessionID, projectID uuid.UUID, title string, createdBy *uuid.UUID) (*model.BreakoutRoom, error) {
	var id uuid.UUID
	if err := s.q.QueryRowContext(ctx, `INSERT INTO breakout_rooms (session_id, project_id, title, status, created_by)
		VALUES ($1,$2,$3,'open',$4) RETURNING id`, sessionID, projectID, title, createdBy).Scan(&id); err != nil {
		return nil, wrap("create breakout room", err)
	}
	return s.GetBreakoutRoom(ctx, sessionID, id)
}

// GetBreakoutRoom returns a room only if it belongs to sessionID.
func (s *Store) GetBreakoutRoom(ctx context.Context, sessionID, id uuid.UUID) (*model.BreakoutRoom, error) {
	b := &model.BreakoutRoom{}
	if err := scanBreakout(s.q.QueryRowContext(ctx, `SELECT `+breakoutCols+` FROM breakout_rooms r WHERE r.id = $1 AND r.session_id = $2`, id, sessionID), b); err != nil {
		return nil, wrap("get breakout room", notFound(err))
	}
	return b, nil
}

// LockBreakoutRoom locks a room row FOR UPDATE (use in Tx).
func (s *Store) LockBreakoutRoom(ctx context.Context, sessionID, id uuid.UUID) (*model.BreakoutRoom, error) {
	var status model.BreakoutRoomStatus
	if err := s.q.QueryRowContext(ctx, `SELECT status FROM breakout_rooms WHERE id = $1 AND session_id = $2 FOR UPDATE`, id, sessionID).Scan(&status); err != nil {
		return nil, wrap("lock breakout room", notFound(err))
	}
	return s.GetBreakoutRoom(ctx, sessionID, id)
}

// ListBreakoutRooms lists a session's rooms (open first).
func (s *Store) ListBreakoutRooms(ctx context.Context, sessionID uuid.UUID) ([]model.BreakoutRoom, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+breakoutCols+` FROM breakout_rooms r WHERE r.session_id = $1
		ORDER BY CASE WHEN r.status = 'open' THEN 0 ELSE 1 END, r.created_at, r.id`, sessionID)
	if err != nil {
		return nil, wrap("list breakout rooms", err)
	}
	defer rows.Close()
	var out []model.BreakoutRoom
	for rows.Next() {
		var b model.BreakoutRoom
		if err := scanBreakout(rows, &b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// RenameBreakoutRoom updates a room's title.
func (s *Store) RenameBreakoutRoom(ctx context.Context, sessionID, id uuid.UUID, title string) error {
	_, err := s.q.ExecContext(ctx, `UPDATE breakout_rooms SET title = $3, updated_at = NOW() WHERE id = $1 AND session_id = $2`, id, sessionID, title)
	return wrap("rename breakout room", err)
}

// CloseBreakoutRoom marks a room closed.
func (s *Store) CloseBreakoutRoom(ctx context.Context, sessionID, id uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `UPDATE breakout_rooms SET status = 'closed', ended_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND session_id = $2 AND status = 'open'`, id, sessionID)
	return wrap("close breakout room", err)
}

// DeleteBreakoutRoom removes a room.
func (s *Store) DeleteBreakoutRoom(ctx context.Context, sessionID, id uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `DELETE FROM breakout_rooms WHERE id = $1 AND session_id = $2`, id, sessionID)
	return wrap("delete breakout room", err)
}

// ActiveAssignment returns the participant's active breakout assignment (nil if none).
func (s *Store) ActiveAssignment(ctx context.Context, sessionID, participantID uuid.UUID) (*model.BreakoutRoomParticipant, error) {
	a := &model.BreakoutRoomParticipant{}
	err := s.q.QueryRowContext(ctx, `SELECT id, breakout_room_id, session_id, participant_id, project_id, moved_by, joined_at, left_at
		FROM breakout_room_participants WHERE session_id = $1 AND participant_id = $2 AND left_at IS NULL`, sessionID, participantID).Scan(
		&a.ID, &a.BreakoutRoomID, &a.SessionID, &a.ParticipantID, &a.ProjectID, &a.MovedBy, &a.JoinedAt, &a.LeftAt)
	if err != nil {
		if notFound(err) == ErrNotFound {
			return nil, nil
		}
		return nil, wrap("active assignment", err)
	}
	return a, nil
}

// EndAssignments ends every active assignment of the given room (roomID != nil)
// or of the given participant (participantID != nil). Returns ended participant ids.
func (s *Store) EndAssignments(ctx context.Context, sessionID uuid.UUID, roomID, participantID *uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.q.QueryContext(ctx, `UPDATE breakout_room_participants SET left_at = NOW()
		WHERE session_id = $1 AND left_at IS NULL
		  AND ($2::uuid IS NULL OR breakout_room_id = $2)
		  AND ($3::uuid IS NULL OR participant_id = $3)
		RETURNING participant_id`, sessionID, roomID, participantID)
	if err != nil {
		return nil, wrap("end assignments", err)
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// AssignBreakout creates an active assignment.
func (s *Store) AssignBreakout(ctx context.Context, sessionID, projectID, roomID, participantID uuid.UUID, movedBy *uuid.UUID) (*model.BreakoutRoomParticipant, error) {
	a := &model.BreakoutRoomParticipant{}
	err := s.q.QueryRowContext(ctx, `INSERT INTO breakout_room_participants (breakout_room_id, session_id, participant_id, project_id, moved_by)
		VALUES ($1,$2,$3,$4,$5) RETURNING id, breakout_room_id, session_id, participant_id, project_id, moved_by, joined_at, left_at`,
		roomID, sessionID, participantID, projectID, movedBy).Scan(
		&a.ID, &a.BreakoutRoomID, &a.SessionID, &a.ParticipantID, &a.ProjectID, &a.MovedBy, &a.JoinedAt, &a.LeftAt)
	return a, wrap("assign breakout", err)
}

// ListRoomAssignments returns active assignments of a room.
func (s *Store) ListRoomAssignments(ctx context.Context, sessionID, roomID uuid.UUID) ([]model.BreakoutRoomParticipant, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT id, breakout_room_id, session_id, participant_id, project_id, moved_by, joined_at, left_at
		FROM breakout_room_participants WHERE session_id = $1 AND breakout_room_id = $2 AND left_at IS NULL ORDER BY joined_at`, sessionID, roomID)
	if err != nil {
		return nil, wrap("list room assignments", err)
	}
	defer rows.Close()
	var out []model.BreakoutRoomParticipant
	for rows.Next() {
		var a model.BreakoutRoomParticipant
		if err := rows.Scan(&a.ID, &a.BreakoutRoomID, &a.SessionID, &a.ParticipantID, &a.ProjectID, &a.MovedBy, &a.JoinedAt, &a.LeftAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ── Waiting room ─────────────────────────────────────────────────────────────

const waitingCols = `id, session_id, participant_id, project_id, status, position, reviewed_by, reviewed_at,
	ban_reason, ban_expires_at, created_at, updated_at`

func scanWaiting(sc scanner, e *model.WaitingRoomEntry) error {
	return sc.Scan(&e.ID, &e.SessionID, &e.ParticipantID, &e.ProjectID, &e.Status, &e.Position, &e.ReviewedBy,
		&e.ReviewedAt, &e.BanReason, &e.BanExpiresAt, &e.CreatedAt, &e.UpdatedAt)
}

// EnsureWaitingEntry returns the participant's active waiting entry, creating
// it at the end of the queue if none exists. Must run inside Tx with the
// session row locked so positions are assigned without races.
func (s *Store) EnsureWaitingEntry(ctx context.Context, sessionID, projectID, participantID uuid.UUID) (*model.WaitingRoomEntry, bool, error) {
	e := &model.WaitingRoomEntry{}
	err := scanWaiting(s.q.QueryRowContext(ctx, `SELECT `+waitingCols+` FROM waiting_room_queue
		WHERE session_id = $1 AND participant_id = $2 AND status = 'waiting'`, sessionID, participantID), e)
	if err == nil {
		return e, false, nil
	}
	if notFound(err) != ErrNotFound {
		return nil, false, wrap("get waiting entry", err)
	}
	err = scanWaiting(s.q.QueryRowContext(ctx, `INSERT INTO waiting_room_queue (session_id, participant_id, project_id, status, position)
		VALUES ($1,$2,$3,'waiting', COALESCE((SELECT MAX(position) FROM waiting_room_queue WHERE session_id = $1 AND status = 'waiting'),0)+1)
		RETURNING `+waitingCols, sessionID, participantID, projectID), e)
	if err != nil {
		return nil, false, wrap("create waiting entry", err)
	}
	return e, true, nil
}

// GetWaitingEntry returns an entry only if it belongs to sessionID.
func (s *Store) GetWaitingEntry(ctx context.Context, sessionID, id uuid.UUID) (*model.WaitingRoomEntry, error) {
	e := &model.WaitingRoomEntry{}
	if err := scanWaiting(s.q.QueryRowContext(ctx, `SELECT `+waitingCols+` FROM waiting_room_queue WHERE id = $1 AND session_id = $2`, id, sessionID), e); err != nil {
		return nil, wrap("get waiting entry", notFound(err))
	}
	return e, nil
}

// LockWaitingEntry locks an entry FOR UPDATE (use in Tx).
func (s *Store) LockWaitingEntry(ctx context.Context, sessionID, id uuid.UUID) (*model.WaitingRoomEntry, error) {
	e := &model.WaitingRoomEntry{}
	if err := scanWaiting(s.q.QueryRowContext(ctx, `SELECT `+waitingCols+` FROM waiting_room_queue WHERE id = $1 AND session_id = $2 FOR UPDATE`, id, sessionID), e); err != nil {
		return nil, wrap("lock waiting entry", notFound(err))
	}
	return e, nil
}

// ListWaitingQueue returns the waiting queue in order.
func (s *Store) ListWaitingQueue(ctx context.Context, sessionID uuid.UUID) ([]model.WaitingRoomEntry, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+waitingCols+` FROM waiting_room_queue WHERE session_id = $1 AND status = 'waiting'
		ORDER BY position, created_at, id`, sessionID)
	if err != nil {
		return nil, wrap("list waiting queue", err)
	}
	defer rows.Close()
	var out []model.WaitingRoomEntry
	for rows.Next() {
		var e model.WaitingRoomEntry
		if err := scanWaiting(rows, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ResolveWaitingEntry transitions a `waiting` entry to status. Returns false
// if the entry was no longer waiting (lost race / already handled).
func (s *Store) ResolveWaitingEntry(ctx context.Context, sessionID, id uuid.UUID, status model.WaitingRoomStatus, reviewedBy *uuid.UUID, banReason *string, banExpires *time.Time) (bool, error) {
	res, err := s.q.ExecContext(ctx, `UPDATE waiting_room_queue SET status = $3, reviewed_by = $4, reviewed_at = NOW(),
		ban_reason = COALESCE($5, ban_reason), ban_expires_at = COALESCE($6, ban_expires_at), updated_at = NOW()
		WHERE id = $1 AND session_id = $2 AND status = 'waiting'`, id, sessionID, status, reviewedBy, banReason, banExpires)
	if err != nil {
		return false, wrap("resolve waiting entry", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// ReorderWaitingQueue renumbers waiting positions 1..n by arrival.
func (s *Store) ReorderWaitingQueue(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `WITH r AS (
			SELECT id, ROW_NUMBER() OVER (ORDER BY position, created_at, id) AS rn
			FROM waiting_room_queue WHERE session_id = $1 AND status = 'waiting')
		UPDATE waiting_room_queue q SET position = r.rn, updated_at = NOW() FROM r WHERE q.id = r.id AND q.position <> r.rn`, sessionID)
	return wrap("reorder waiting queue", err)
}

// ── Speaker queue ────────────────────────────────────────────────────────────

const speakerCols = `id, session_id, participant_id, project_id, position, status, reason, priority,
	started_at, ended_at, duration_sec, created_at, updated_at`

func scanSpeaker(sc scanner, e *model.SpeakerQueueEntry) error {
	return sc.Scan(&e.ID, &e.SessionID, &e.ParticipantID, &e.ProjectID, &e.Position, &e.Status, &e.Reason, &e.Priority,
		&e.StartedAt, &e.EndedAt, &e.DurationSec, &e.CreatedAt, &e.UpdatedAt)
}

// EnqueueSpeaker inserts a waiting entry (ErrUniqueViolation if already queued).
func (s *Store) EnqueueSpeaker(ctx context.Context, sessionID, projectID, participantID uuid.UUID, reason *string) (*model.SpeakerQueueEntry, error) {
	e := &model.SpeakerQueueEntry{}
	err := scanSpeaker(s.q.QueryRowContext(ctx, `INSERT INTO speaker_queue_entries (session_id, participant_id, project_id, position, status, reason)
		VALUES ($1,$2,$3, COALESCE((SELECT MAX(position) FROM speaker_queue_entries WHERE session_id = $1 AND status = 'waiting'),0)+1, 'waiting', $4)
		RETURNING `+speakerCols, sessionID, participantID, projectID, reason), e)
	return e, wrap("enqueue speaker", err)
}

// GetSpeakerEntry returns an entry only if it belongs to sessionID.
func (s *Store) GetSpeakerEntry(ctx context.Context, sessionID, id uuid.UUID) (*model.SpeakerQueueEntry, error) {
	e := &model.SpeakerQueueEntry{}
	if err := scanSpeaker(s.q.QueryRowContext(ctx, `SELECT `+speakerCols+` FROM speaker_queue_entries WHERE id = $1 AND session_id = $2`, id, sessionID), e); err != nil {
		return nil, wrap("get speaker entry", notFound(err))
	}
	return e, nil
}

// ActiveSpeakerEntry returns the participant's waiting/speaking entry (nil if none).
func (s *Store) ActiveSpeakerEntry(ctx context.Context, sessionID, participantID uuid.UUID) (*model.SpeakerQueueEntry, error) {
	e := &model.SpeakerQueueEntry{}
	err := scanSpeaker(s.q.QueryRowContext(ctx, `SELECT `+speakerCols+` FROM speaker_queue_entries
		WHERE session_id = $1 AND participant_id = $2 AND status IN ('waiting','speaking')`, sessionID, participantID), e)
	if err != nil {
		if notFound(err) == ErrNotFound {
			return nil, nil
		}
		return nil, wrap("active speaker entry", err)
	}
	return e, nil
}

// ListSpeakerQueue returns active entries: speaking first, then by priority/position.
func (s *Store) ListSpeakerQueue(ctx context.Context, sessionID uuid.UUID) ([]model.SpeakerQueueEntry, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+speakerCols+` FROM speaker_queue_entries
		WHERE session_id = $1 AND status IN ('waiting','speaking')
		ORDER BY CASE WHEN status = 'speaking' THEN 0 ELSE 1 END, position, created_at, id`, sessionID)
	if err != nil {
		return nil, wrap("list speaker queue", err)
	}
	defer rows.Close()
	var out []model.SpeakerQueueEntry
	for rows.Next() {
		var e model.SpeakerQueueEntry
		if err := scanSpeaker(rows, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SetSpeakerStatus transitions an entry (from one of `from`). Returns false if
// the entry was not in an allowed state.
func (s *Store) SetSpeakerStatus(ctx context.Context, sessionID, id uuid.UUID, from []model.SpeakerQueueStatus, to model.SpeakerQueueStatus) (bool, error) {
	fs := make([]string, len(from))
	for i, f := range from {
		fs[i] = string(f)
	}
	res, err := s.q.ExecContext(ctx, `UPDATE speaker_queue_entries SET status = $3,
		started_at = CASE WHEN $3 = 'speaking' THEN NOW() ELSE started_at END,
		ended_at   = CASE WHEN $3 IN ('done','removed') THEN NOW() ELSE ended_at END,
		duration_sec = CASE WHEN $3 IN ('done','removed') AND started_at IS NOT NULL
		                    THEN GREATEST(0, EXTRACT(EPOCH FROM (NOW() - started_at))::INT) ELSE duration_sec END,
		updated_at = NOW()
		WHERE id = $1 AND session_id = $2 AND status = ANY($4)`, id, sessionID, string(to), fs)
	if err != nil {
		return false, wrap("set speaker status", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// SetSpeakerPriority updates an entry's priority.
func (s *Store) SetSpeakerPriority(ctx context.Context, sessionID, id uuid.UUID, priority int) error {
	_, err := s.q.ExecContext(ctx, `UPDATE speaker_queue_entries SET priority = $3, updated_at = NOW() WHERE id = $1 AND session_id = $2`, id, sessionID, priority)
	return wrap("set speaker priority", err)
}

// ReorderSpeakerQueue renumbers waiting positions: higher priority first, then arrival.
func (s *Store) ReorderSpeakerQueue(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `WITH r AS (
			SELECT id, ROW_NUMBER() OVER (ORDER BY priority DESC, created_at, id) AS rn
			FROM speaker_queue_entries WHERE session_id = $1 AND status = 'waiting')
		UPDATE speaker_queue_entries q SET position = r.rn, updated_at = NOW() FROM r WHERE q.id = r.id AND q.position <> r.rn`, sessionID)
	return wrap("reorder speaker queue", err)
}

// LockSpeakerQueue serialises queue mutations of one session (use in Tx).
func (s *Store) LockSpeakerQueue(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('media_speaker_queue:' || $1::text, 0))`, sessionID)
	return wrap("lock speaker queue", err)
}

// ── Attendance ───────────────────────────────────────────────────────────────

// AddAttendance appends an attendance event.
func (s *Store) AddAttendance(ctx context.Context, sessionID, projectID, participantID uuid.UUID, userID *uuid.UUID, ev model.AttendanceEvent, durationSec *int) error {
	var uid *string
	if userID != nil {
		v := userID.String()
		uid = &v
	}
	_, err := s.q.ExecContext(ctx, `INSERT INTO attendance_records (session_id, participant_id, project_id, user_id, event, duration_sec)
		VALUES ($1,$2,$3,$4,$5,$6)`, sessionID, participantID, projectID, uid, ev, durationSec)
	return wrap("add attendance", err)
}

// ListAttendance returns a session's raw attendance events.
func (s *Store) ListAttendance(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.AttendanceRecord, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM attendance_records WHERE session_id = $1`, sessionID).Scan(&total); err != nil {
		return nil, 0, wrap("count attendance", err)
	}
	rows, err := s.q.QueryContext(ctx, `SELECT id, session_id, participant_id, project_id, user_id, event, duration_sec, created_at
		FROM attendance_records WHERE session_id = $1 ORDER BY created_at, id LIMIT $2 OFFSET $3`, sessionID, limit, offset)
	if err != nil {
		return nil, 0, wrap("list attendance", err)
	}
	defer rows.Close()
	var out []model.AttendanceRecord
	for rows.Next() {
		var r model.AttendanceRecord
		if err := rows.Scan(&r.ID, &r.SessionID, &r.ParticipantID, &r.ProjectID, &r.UserID, &r.Event, &r.DurationSec, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

// AttendanceSummary aggregates attendance per participant.
func (s *Store) AttendanceSummary(ctx context.Context, sessionID uuid.UUID) ([]model.ParticipantAttendanceSummary, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT a.participant_id, MAX(a.user_id),
			COUNT(*) FILTER (WHERE a.event IN ('joined','rejoined'))::INT,
			COALESCE(SUM(a.duration_sec) FILTER (WHERE a.event IN ('left','kicked','timeout')), 0)::INT,
			MIN(a.created_at) FILTER (WHERE a.event IN ('joined','rejoined')),
			MAX(a.created_at) FILTER (WHERE a.event IN ('left','kicked','timeout')),
			BOOL_OR(p.status = 'joined')
		FROM attendance_records a JOIN live_participants p ON p.id = a.participant_id
		WHERE a.session_id = $1 GROUP BY a.participant_id ORDER BY MIN(a.created_at)`, sessionID)
	if err != nil {
		return nil, wrap("attendance summary", err)
	}
	defer rows.Close()
	var out []model.ParticipantAttendanceSummary
	for rows.Next() {
		var r model.ParticipantAttendanceSummary
		if err := rows.Scan(&r.ParticipantID, &r.UserID, &r.JoinCount, &r.TotalDurationSec, &r.FirstJoinedAt, &r.LastLeftAt, &r.Present); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// WasAdmitted reports whether a participant ever passed the waiting room.
func (s *Store) WasAdmitted(ctx context.Context, sessionID, participantID uuid.UUID) (bool, error) {
	var ok bool
	err := s.q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM waiting_room_queue
		WHERE session_id = $1 AND participant_id = $2 AND status = 'admitted')`, sessionID, participantID).Scan(&ok)
	return ok, wrap("was admitted", err)
}
