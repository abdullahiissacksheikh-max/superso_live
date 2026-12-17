package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const sessionCols = `id, project_id, title, description, type, status, visibility, password_hash,
	voice_room, room_type, allow_listeners_to_speak, require_hand_raise, host_participant_id,
	max_publishers, max_participants, waiting_room, room_locked, screen_share_enabled,
	join_token, guest_allowed, metadata, scheduled_at, started_at, ended_at, expires_at,
	ended_reason, archived_at, host_left_at, host_leave_timeout_sec, last_activity_at,
	peak_publishers, peak_participants, total_participants, duration_sec,
	session_mode, attendance_enabled, allow_self_unmute, topic,
	capability_snapshot, opt_in_succession, preferred_region,
	created_by, created_at, updated_at`

func scanSession(sc scanner, s *model.LiveSession) error {
	return sc.Scan(
		&s.ID, &s.ProjectID, &s.Title, &s.Description, &s.Type, &s.Status, &s.Visibility, &s.PasswordHash,
		&s.VoiceRoom, &s.RoomType, &s.AllowListenersToSpeak, &s.RequireHandRaise, &s.HostParticipantID,
		&s.MaxPublishers, &s.MaxParticipants, &s.WaitingRoom, &s.RoomLocked, &s.ScreenShareEnabled,
		&s.JoinToken, &s.GuestAllowed, &s.Metadata, &s.ScheduledAt, &s.StartedAt, &s.EndedAt, &s.ExpiresAt,
		&s.EndedReason, &s.ArchivedAt, &s.HostLeftAt, &s.HostLeaveTimeoutSec, &s.LastActivityAt,
		&s.PeakPublishers, &s.PeakParticipants, &s.TotalParticipants, &s.DurationSec,
		&s.SessionMode, &s.AttendanceEnabled, &s.AllowSelfUnmute, &s.Topic,
		&s.CapabilitySnapshot, &s.OptInSuccession, &s.PreferredRegion,
		&s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
	)
}

func (s *Store) collectSessions(rows interface {
	Next() bool
	Err() error
	Close() error
	Scan(...interface{}) error
}) ([]model.LiveSession, error) {
	defer rows.Close()
	var out []model.LiveSession
	for rows.Next() {
		var ss model.LiveSession
		if err := scanSession(rows, &ss); err != nil {
			return nil, err
		}
		out = append(out, ss)
	}
	return out, rows.Err()
}

// CreateSession inserts a session and returns the full stored row
// (including database defaults such as join_token).
func (s *Store) CreateSession(ctx context.Context, in *model.LiveSession) (*model.LiveSession, error) {
	meta := in.Metadata
	if len(meta) == 0 {
		meta = []byte(`{}`)
	}
	if in.RoomType == "" {
		in.RoomType = model.VoiceRoomTypeOpen
	}
	if in.SessionMode == "" {
		in.SessionMode = model.SessionModeConference
	}
	var capSnap interface{}
	if len(in.CapabilitySnapshot) > 0 {
		capSnap = in.CapabilitySnapshot
	}
	q := `INSERT INTO live_sessions (
			project_id, title, description, type, status, visibility, password_hash,
			voice_room, room_type, allow_listeners_to_speak, require_hand_raise,
			max_publishers, max_participants, waiting_room, room_locked, screen_share_enabled,
			guest_allowed, metadata, scheduled_at, expires_at, host_leave_timeout_sec,
			session_mode, attendance_enabled, allow_self_unmute, topic, capability_snapshot,
			opt_in_succession, preferred_region, created_by
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29)
		RETURNING ` + sessionCols
	out := &model.LiveSession{}
	err := scanSession(s.q.QueryRowContext(ctx, q,
		in.ProjectID, in.Title, in.Description, in.Type, in.Status, in.Visibility, in.PasswordHash,
		in.VoiceRoom, in.RoomType, in.AllowListenersToSpeak, in.RequireHandRaise,
		in.MaxPublishers, in.MaxParticipants, in.WaitingRoom, in.RoomLocked, in.ScreenShareEnabled,
		in.GuestAllowed, meta, in.ScheduledAt, in.ExpiresAt, in.HostLeaveTimeoutSec,
		in.SessionMode, in.AttendanceEnabled, in.AllowSelfUnmute, in.Topic, capSnap,
		in.OptInSuccession, in.PreferredRegion, in.CreatedBy,
	), out)
	return out, wrap("create session", err)
}

// GetSession returns a session by id (ErrNotFound when absent).
func (s *Store) GetSession(ctx context.Context, id uuid.UUID) (*model.LiveSession, error) {
	out := &model.LiveSession{}
	err := scanSession(s.q.QueryRowContext(ctx, `SELECT `+sessionCols+` FROM live_sessions WHERE id = $1`, id), out)
	if err != nil {
		return nil, wrap("get session", notFound(err))
	}
	return out, nil
}

// GetSessionInProject returns a session only if it belongs to projectID.
func (s *Store) GetSessionInProject(ctx context.Context, id, projectID uuid.UUID) (*model.LiveSession, error) {
	out := &model.LiveSession{}
	err := scanSession(s.q.QueryRowContext(ctx,
		`SELECT `+sessionCols+` FROM live_sessions WHERE id = $1 AND project_id = $2`, id, projectID), out)
	if err != nil {
		return nil, wrap("get session", notFound(err))
	}
	return out, nil
}

// LockSession returns the session row locked FOR UPDATE (use inside Tx).
func (s *Store) LockSession(ctx context.Context, id uuid.UUID) (*model.LiveSession, error) {
	out := &model.LiveSession{}
	err := scanSession(s.q.QueryRowContext(ctx, `SELECT `+sessionCols+` FROM live_sessions WHERE id = $1 FOR UPDATE`, id), out)
	if err != nil {
		return nil, wrap("lock session", notFound(err))
	}
	return out, nil
}

// GetSessionByJoinToken resolves a session by its join token within a project.
func (s *Store) GetSessionByJoinToken(ctx context.Context, projectID uuid.UUID, token string) (*model.LiveSession, error) {
	out := &model.LiveSession{}
	err := scanSession(s.q.QueryRowContext(ctx,
		`SELECT `+sessionCols+` FROM live_sessions WHERE join_token = $1 AND project_id = $2`, token, projectID), out)
	if err != nil {
		return nil, wrap("get session by join token", notFound(err))
	}
	return out, nil
}

// SessionFilter narrows ListSessions.
type SessionFilter struct {
	Status    string
	VoiceRoom *bool
}

// ListSessions returns a page of a project's sessions, newest first.
func (s *Store) ListSessions(ctx context.Context, projectID uuid.UUID, f SessionFilter, limit, offset int) ([]model.LiveSession, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	where := "WHERE project_id = $1"
	args := []interface{}{projectID}
	if f.Status != "" {
		args = append(args, f.Status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if f.VoiceRoom != nil {
		args = append(args, *f.VoiceRoom)
		where += fmt.Sprintf(" AND voice_room = $%d", len(args))
	}
	var total int64
	if err := s.q.QueryRowContext(ctx, "SELECT COUNT(*) FROM live_sessions "+where, args...).Scan(&total); err != nil {
		return nil, 0, wrap("count sessions", err)
	}
	args = append(args, limit, offset)
	rows, err := s.q.QueryContext(ctx, fmt.Sprintf(`SELECT `+sessionCols+` FROM live_sessions %s
		ORDER BY created_at DESC, id LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, wrap("list sessions", err)
	}
	out, err := s.collectSessions(rows)
	return out, total, wrap("scan sessions", err)
}

// SessionPatch is a partial update of mutable session configuration. It never
// touches lifecycle columns, so it cannot lose a concurrent transition.
type SessionPatch struct {
	Title                 *string
	Description           *string
	Topic                 *string
	RoomLocked            *bool
	WaitingRoom           *bool
	GuestAllowed          *bool
	ScreenShareEnabled    *bool
	AllowSelfUnmute       *bool
	MaxPublishers         *int
	MaxParticipants       *int
	RoomType              *model.VoiceRoomType
	AllowListenersToSpeak *bool
	RequireHandRaise      *bool
	HostLeaveTimeoutSec   *int
}

// PatchSession applies a partial configuration update.
func (s *Store) PatchSession(ctx context.Context, id uuid.UUID, p SessionPatch) error {
	_, err := s.q.ExecContext(ctx, `
		UPDATE live_sessions SET
			title                    = COALESCE($2, title),
			description              = COALESCE($3, description),
			topic                    = COALESCE($4, topic),
			room_locked              = COALESCE($5, room_locked),
			waiting_room             = COALESCE($6, waiting_room),
			guest_allowed            = COALESCE($7, guest_allowed),
			screen_share_enabled     = COALESCE($8, screen_share_enabled),
			allow_self_unmute        = COALESCE($9, allow_self_unmute),
			max_publishers           = COALESCE($10, max_publishers),
			max_participants         = COALESCE($11, max_participants),
			room_type                = COALESCE($12, room_type),
			allow_listeners_to_speak = COALESCE($13, allow_listeners_to_speak),
			require_hand_raise       = COALESCE($14, require_hand_raise),
			host_leave_timeout_sec   = COALESCE($15, host_leave_timeout_sec),
			updated_at               = NOW()
		WHERE id = $1`,
		id, p.Title, p.Description, p.Topic, p.RoomLocked, p.WaitingRoom, p.GuestAllowed,
		p.ScreenShareEnabled, p.AllowSelfUnmute, p.MaxPublishers, p.MaxParticipants,
		p.RoomType, p.AllowListenersToSpeak, p.RequireHandRaise, p.HostLeaveTimeoutSec)
	return wrap("patch session", err)
}

// TransitionSession moves a session from one of `from` to `to` atomically.
// Returns rows affected (0 = the row was no longer in an allowed state).
func (s *Store) TransitionSession(ctx context.Context, id uuid.UUID, from []model.SessionStatus, to model.SessionStatus, reason *model.EndedReason, at time.Time) (int64, error) {
	fromStr := make([]string, len(from))
	for i, f := range from {
		fromStr[i] = string(f)
	}
	var q string
	var args []interface{}
	switch to {
	case model.SessionStatusLive:
		q = `UPDATE live_sessions SET status = $2, started_at = COALESCE(started_at, $3), last_activity_at = $3,
				host_left_at = NULL, updated_at = NOW()
			 WHERE id = $1 AND status = ANY($4)`
		args = []interface{}{id, to, at, fromStr}
	case model.SessionStatusEnded, model.SessionStatusCancelled:
		q = `UPDATE live_sessions SET status = $2, ended_reason = $3, ended_at = $4, host_left_at = NULL,
				last_activity_at = $4,
				duration_sec = CASE WHEN started_at IS NOT NULL
				                    THEN GREATEST(0, EXTRACT(EPOCH FROM ($4 - started_at))::INT) ELSE 0 END,
				updated_at = NOW()
			 WHERE id = $1 AND status = ANY($5)`
		args = []interface{}{id, to, reason, at, fromStr}
	case model.SessionStatusArchived:
		q = `UPDATE live_sessions SET status = $2, archived_at = $3, updated_at = NOW()
			 WHERE id = $1 AND status = ANY($4)`
		args = []interface{}{id, to, at, fromStr}
	default:
		q = `UPDATE live_sessions SET status = $2, updated_at = NOW() WHERE id = $1 AND status = ANY($3)`
		args = []interface{}{id, to, fromStr}
	}
	res, err := s.q.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, wrap("transition session", err)
	}
	return res.RowsAffected()
}

// DeleteSession hard-deletes a session (and, via ON DELETE CASCADE, every
// Media runtime row it owns). live_logs keep their rows with session_id NULL.
func (s *Store) DeleteSession(ctx context.Context, id, projectID uuid.UUID) (int64, error) {
	res, err := s.q.ExecContext(ctx, `DELETE FROM live_sessions WHERE id = $1 AND project_id = $2`, id, projectID)
	if err != nil {
		return 0, wrap("delete session", err)
	}
	return res.RowsAffected()
}

// SetSessionHost sets (or clears) host_participant_id.
func (s *Store) SetSessionHost(ctx context.Context, id uuid.UUID, participantID *uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_sessions SET host_participant_id = $2, updated_at = NOW() WHERE id = $1`, id, participantID)
	return wrap("set session host", err)
}

// SetHostLeftAt stamps or clears the host-absence anchor.
func (s *Store) SetHostLeftAt(ctx context.Context, id uuid.UUID, at *time.Time) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_sessions SET host_left_at = $2, last_activity_at = NOW(), updated_at = NOW() WHERE id = $1`, id, at)
	return wrap("set host_left_at", err)
}

// TouchSession refreshes last_activity_at.
func (s *Store) TouchSession(ctx context.Context, id uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_sessions SET last_activity_at = NOW() WHERE id = $1`, id)
	return wrap("touch session", err)
}

// BumpSessionCounters records a join: total_participants += 1 and the peak
// gauges ratchet up to the supplied concurrent counts.
func (s *Store) BumpSessionCounters(ctx context.Context, id uuid.UUID, newParticipant bool, concurrentParticipants, concurrentPublishers int) error {
	inc := 0
	if newParticipant {
		inc = 1
	}
	_, err := s.q.ExecContext(ctx, `
		UPDATE live_sessions SET
			total_participants = total_participants + $2,
			peak_participants  = GREATEST(peak_participants, $3),
			peak_publishers    = GREATEST(peak_publishers, $4)
		WHERE id = $1`, id, inc, concurrentParticipants, concurrentPublishers)
	return wrap("bump session counters", err)
}

// CountLiveSessions counts a project's live sessions.
func (s *Store) CountLiveSessions(ctx context.Context, projectID uuid.UUID) (int, error) {
	var n int
	err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_sessions WHERE project_id = $1 AND status = 'live'`, projectID).Scan(&n)
	return n, wrap("count live sessions", err)
}

// ListHostLeaveExpired returns live sessions whose host grace period elapsed.
func (s *Store) ListHostLeaveExpired(ctx context.Context, limit int) ([]model.LiveSession, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+sessionCols+` FROM live_sessions
		WHERE status = 'live' AND host_left_at IS NOT NULL AND host_leave_timeout_sec > 0
		  AND host_left_at + (host_leave_timeout_sec * INTERVAL '1 second') <= NOW()
		ORDER BY host_left_at LIMIT $1`, limit)
	if err != nil {
		return nil, wrap("list host-leave expired", err)
	}
	out, err := s.collectSessions(rows)
	return out, wrap("scan host-leave expired", err)
}

// ListDurationExpired returns live sessions that exceeded their project's
// max_session_duration_sec (0 = unlimited) or passed expires_at.
func (s *Store) ListDurationExpired(ctx context.Context, limit int) ([]model.LiveSession, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+prefixed("ls", sessionCols)+`
		  FROM live_sessions ls
		  LEFT JOIN media_settings ms ON ms.project_id = ls.project_id
		 WHERE ls.status IN ('scheduled','live','waiting')
		   AND (
		        (ms.max_session_duration_sec > 0 AND ls.started_at IS NOT NULL AND ls.status <> 'scheduled'
		         AND ls.started_at + (ms.max_session_duration_sec * INTERVAL '1 second') <= NOW())
		     OR (ls.expires_at IS NOT NULL AND ls.expires_at <= NOW())
		   )
		 LIMIT $1`, limit)
	if err != nil {
		return nil, wrap("list duration expired", err)
	}
	out, err := s.collectSessions(rows)
	return out, wrap("scan duration expired", err)
}

// ListActiveSessionIDs returns ids of every live/waiting session (all projects).
func (s *Store) ListActiveSessionIDs(ctx context.Context) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT id, project_id FROM live_sessions WHERE status IN ('live','waiting')`)
	if err != nil {
		return nil, wrap("list active sessions", err)
	}
	defer rows.Close()
	out := map[uuid.UUID]uuid.UUID{}
	for rows.Next() {
		var id, pid uuid.UUID
		if err := rows.Scan(&id, &pid); err != nil {
			return nil, err
		}
		out[id] = pid
	}
	return out, rows.Err()
}

// MetadataJSON marshals arbitrary metadata for storage.
func MetadataJSON(m map[string]interface{}) []byte {
	if m == nil {
		return []byte(`{}`)
	}
	b, err := json.Marshal(m)
	if err != nil {
		return []byte(`{}`)
	}
	return b
}

// prefixed qualifies every column in a comma-separated list with alias.
func prefixed(alias, cols string) string {
	out := make([]byte, 0, len(cols)+64)
	field := make([]byte, 0, 32)
	flush := func() {
		f := trimSpace(string(field))
		if f != "" {
			if len(out) > 0 {
				out = append(out, ", "...)
			}
			out = append(out, alias...)
			out = append(out, '.')
			out = append(out, f...)
		}
		field = field[:0]
	}
	for i := 0; i < len(cols); i++ {
		if cols[i] == ',' {
			flush()
			continue
		}
		field = append(field, cols[i])
	}
	flush()
	return string(out)
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\n' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\n' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
