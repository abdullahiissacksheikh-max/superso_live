package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// ── Tracks ────────────────────────────────────────────────────────────────────

const trackCols = `id, session_id, project_id, participant_id, track_id, kind, source,
	codec, ssrc, rid, mid, muted, enabled, bitrate_kbps, width, height, fps,
	keyframe_count, packets_sent, bytes_sent, started_at, ended_at, duration_sec, created_at`

func scanTrack(sc scanner, t *model.LiveTrack) error {
	return sc.Scan(&t.ID, &t.SessionID, &t.ProjectID, &t.ParticipantID, &t.TrackID, &t.Kind, &t.Source,
		&t.Codec, &t.SSRC, &t.RID, &t.MID, &t.Muted, &t.Enabled, &t.BitrateKbps, &t.Width, &t.Height, &t.FPS,
		&t.KeyframeCount, &t.PacketsSent, &t.BytesSent, &t.StartedAt, &t.EndedAt, &t.DurationSec, &t.CreatedAt)
}

// StartTrack persists a newly received publisher track.
func (s *Store) StartTrack(ctx context.Context, t *model.LiveTrack) (*model.LiveTrack, error) {
	out := &model.LiveTrack{}
	err := scanTrack(s.q.QueryRowContext(ctx, `INSERT INTO live_tracks
		(session_id, project_id, participant_id, track_id, kind, source, codec, ssrc, rid, mid, enabled, started_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,TRUE,$11) RETURNING `+trackCols,
		t.SessionID, t.ProjectID, t.ParticipantID, t.TrackID, t.Kind, t.Source, t.Codec, t.SSRC, t.RID, t.MID, t.StartedAt), out)
	return out, wrap("start track", err)
}

// SetTrackSource updates the source label of a live track.
func (s *Store) SetTrackSource(ctx context.Context, id uuid.UUID, source model.TrackSource) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_tracks SET source = $2 WHERE id = $1`, id, source)
	return wrap("set track source", err)
}

// EndTrack closes a track with its final counters.
func (s *Store) EndTrack(ctx context.Context, id uuid.UUID, endedAt time.Time, packets, bytes int64, keyframes int, dropped ...int64) error {
	var droppedCount int64
	if len(dropped) > 0 {
		droppedCount = dropped[0]
	}
	_, err := s.q.ExecContext(ctx, `UPDATE live_tracks SET ended_at = $2::timestamptz, packets_sent = $3::bigint,
		bytes_sent = $4::bigint, keyframe_count = $5::int, packets_dropped = $6::bigint, enabled = FALSE,
		duration_sec = GREATEST(0, EXTRACT(EPOCH FROM ($2::timestamptz - started_at))::INT),
		bitrate_kbps = CASE WHEN EXTRACT(EPOCH FROM ($2::timestamptz - started_at)) > 0
		                    THEN ($4::bigint * 8 / 1000 / EXTRACT(EPOCH FROM ($2::timestamptz - started_at)))::INT ELSE NULL END
		WHERE id = $1 AND ended_at IS NULL`, id, endedAt, packets, bytes, keyframes, droppedCount)
	return wrap("end track", err)
}

// CountLiveTracks returns how many still-open tracks a participant has for
// the given sources (e.g. camera+unknown). Used so a late "track ended" from
// a superseded connection does not clear a media flag that a newer
// connection's live track still backs.
func (s *Store) CountLiveTracks(ctx context.Context, sessionID, participantID uuid.UUID, sources ...model.TrackSource) (int, error) {
	if len(sources) == 0 {
		return 0, nil
	}
	args := []interface{}{sessionID, participantID}
	ph := ""
	for i, src := range sources {
		if i > 0 {
			ph += ","
		}
		args = append(args, src)
		ph += fmt.Sprintf("$%d", i+3)
	}
	var n int
	err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_tracks
		WHERE session_id = $1 AND participant_id = $2 AND ended_at IS NULL AND source IN (`+ph+`)`, args...).Scan(&n)
	return n, wrap("count live tracks", err)
}

// CloseOpenTracks ends every still-open track (startup reconciliation).
func (s *Store) CloseOpenTracks(ctx context.Context) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_tracks SET ended_at = NOW(), enabled = FALSE,
		duration_sec = GREATEST(0, EXTRACT(EPOCH FROM (NOW() - started_at))::INT) WHERE ended_at IS NULL`)
	return wrap("close open tracks", err)
}

// ListSessionTracks returns a page of a session's tracks.
func (s *Store) ListSessionTracks(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.LiveTrack, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_tracks WHERE session_id = $1`, sessionID).Scan(&total); err != nil {
		return nil, 0, wrap("count tracks", err)
	}
	rows, err := s.q.QueryContext(ctx, `SELECT `+trackCols+` FROM live_tracks WHERE session_id = $1
		ORDER BY started_at DESC, id LIMIT $2 OFFSET $3`, sessionID, limit, offset)
	if err != nil {
		return nil, 0, wrap("list tracks", err)
	}
	defer rows.Close()
	var out []model.LiveTrack
	for rows.Next() {
		var t model.LiveTrack
		if err := scanTrack(rows, &t); err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

// ListParticipantTracks returns every track of one participant.
func (s *Store) ListParticipantTracks(ctx context.Context, participantID uuid.UUID) ([]model.LiveTrack, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+trackCols+` FROM live_tracks WHERE participant_id = $1 ORDER BY started_at`, participantID)
	if err != nil {
		return nil, wrap("list participant tracks", err)
	}
	defer rows.Close()
	var out []model.LiveTrack
	for rows.Next() {
		var t model.LiveTrack
		if err := scanTrack(rows, &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ── Session timeline ─────────────────────────────────────────────────────────

// AddSessionEvent appends a timeline entry.
func (s *Store) AddSessionEvent(ctx context.Context, sessionID, projectID uuid.UUID, participantID *uuid.UUID, eventType model.SessionEventType, data interface{}) error {
	raw := []byte(`{}`)
	if data != nil {
		if b, err := json.Marshal(data); err == nil {
			raw = b
		}
	}
	_, err := s.q.ExecContext(ctx, `INSERT INTO live_session_events (session_id, project_id, participant_id, event_type, data)
		VALUES ($1,$2,$3,$4,$5)`, sessionID, projectID, participantID, eventType, raw)
	return wrap("add session event", err)
}

// ListSessionEvents returns a page of a session's timeline, oldest first.
func (s *Store) ListSessionEvents(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.LiveSessionEvent, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_session_events WHERE session_id = $1`, sessionID).Scan(&total); err != nil {
		return nil, 0, wrap("count timeline", err)
	}
	rows, err := s.q.QueryContext(ctx, `SELECT id, session_id, project_id, participant_id, event_type, data, created_at
		FROM live_session_events WHERE session_id = $1 ORDER BY created_at, id LIMIT $2 OFFSET $3`, sessionID, limit, offset)
	if err != nil {
		return nil, 0, wrap("list timeline", err)
	}
	defer rows.Close()
	var out []model.LiveSessionEvent
	for rows.Next() {
		var e model.LiveSessionEvent
		if err := rows.Scan(&e.ID, &e.SessionID, &e.ProjectID, &e.ParticipantID, &e.EventType, &e.Data, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

// ── Usage ─────────────────────────────────────────────────────────────────────

const usageCols = `id, project_id, date, total_sessions, total_duration_sec, total_publishers, total_participants,
	peak_concurrent_publishers, peak_concurrent_participants, total_bandwidth_bytes, total_errors,
	total_dropped_packets, updated_at`

func scanUsage(sc scanner, u *model.LiveUsage) error {
	return sc.Scan(&u.ID, &u.ProjectID, &u.Date, &u.TotalSessions, &u.TotalDurationSec, &u.TotalPublishers,
		&u.TotalParticipants, &u.PeakConcurrentPublishers, &u.PeakConcurrentParticipants,
		&u.TotalBandwidthBytes, &u.TotalErrors, &u.TotalDroppedPackets, &u.UpdatedAt)
}

// UsageToday returns today's usage row (zero values when none exists yet).
func (s *Store) UsageToday(ctx context.Context, projectID uuid.UUID) (*model.LiveUsage, error) {
	u := &model.LiveUsage{}
	err := scanUsage(s.q.QueryRowContext(ctx, `SELECT `+usageCols+` FROM live_usage WHERE project_id = $1 AND date = CURRENT_DATE`, projectID), u)
	if notFound(err) == ErrNotFound {
		return &model.LiveUsage{ProjectID: projectID, Date: time.Now().UTC()}, nil
	}
	return u, wrap("usage today", err)
}

// UsageDays returns the last `days` days of usage, newest first.
func (s *Store) UsageDays(ctx context.Context, projectID uuid.UUID, days int) ([]model.LiveUsage, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+usageCols+` FROM live_usage
		WHERE project_id = $1 AND date >= CURRENT_DATE - ($2::int - 1) ORDER BY date DESC`, projectID, days)
	if err != nil {
		return nil, wrap("usage days", err)
	}
	defer rows.Close()
	var out []model.LiveUsage
	for rows.Next() {
		var u model.LiveUsage
		if err := scanUsage(rows, &u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UsageField is an allow-listed live_usage counter column.
type UsageField string

const (
	UsageSessions        UsageField = "total_sessions"
	UsageDurationSec     UsageField = "total_duration_sec"
	UsagePublishers      UsageField = "total_publishers"
	UsageParticipants    UsageField = "total_participants"
	UsageBandwidth       UsageField = "total_bandwidth_bytes"
	UsageErrors          UsageField = "total_errors"
	UsageDroppedPackets  UsageField = "total_dropped_packets" // F03/F07
)

var usageAllowed = map[UsageField]bool{
	UsageSessions: true, UsageDurationSec: true, UsagePublishers: true,
	UsageParticipants: true, UsageBandwidth: true, UsageErrors: true,
	UsageDroppedPackets: true,
}

// IncrementUsage adds delta to today's counter.
func (s *Store) IncrementUsage(ctx context.Context, projectID uuid.UUID, field UsageField, delta int64) error {
	if !usageAllowed[field] {
		return fmt.Errorf("media: unknown usage field %q", field)
	}
	f := string(field)
	_, err := s.q.ExecContext(ctx, fmt.Sprintf(`INSERT INTO live_usage (project_id, %s) VALUES ($1, $2)
		ON CONFLICT (project_id, date) DO UPDATE SET %s = live_usage.%s + EXCLUDED.%s, updated_at = NOW()`, f, f, f, f),
		projectID, delta)
	return wrap("increment usage", err)
}

// RatchetPeaks raises today's concurrent peaks (never lowers them).
func (s *Store) RatchetPeaks(ctx context.Context, projectID uuid.UUID, participants, publishers int) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO live_usage (project_id, peak_concurrent_participants, peak_concurrent_publishers)
		VALUES ($1, $2, $3)
		ON CONFLICT (project_id, date) DO UPDATE SET
			peak_concurrent_participants = GREATEST(live_usage.peak_concurrent_participants, EXCLUDED.peak_concurrent_participants),
			peak_concurrent_publishers   = GREATEST(live_usage.peak_concurrent_publishers, EXCLUDED.peak_concurrent_publishers),
			updated_at = NOW()`, projectID, participants, publishers)
	return wrap("ratchet peaks", err)
}

// ── Audit log ─────────────────────────────────────────────────────────────────

// AddLog appends an audit log row.
func (s *Store) AddLog(ctx context.Context, l *model.LiveLog) error {
	meta := l.Metadata
	if len(meta) == 0 {
		meta = []byte(`{}`)
	}
	_, err := s.q.ExecContext(ctx, `INSERT INTO live_logs
		(project_id, session_id, event_type, actor_id, actor_type, participant_id, ip_address, result, message, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		l.ProjectID, l.SessionID, l.EventType, l.ActorID, l.ActorType, l.ParticipantID, l.IPAddress, l.Result, l.Message, meta)
	return wrap("add log", err)
}

// LogFilter narrows ListLogs.
type LogFilter struct {
	SessionID *uuid.UUID
	EventType string
}

// ListLogs returns a page of a project's audit log, newest first.
func (s *Store) ListLogs(ctx context.Context, projectID uuid.UUID, f LogFilter, limit, offset int) ([]model.LiveLog, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	where := "WHERE project_id = $1"
	args := []interface{}{projectID}
	if f.SessionID != nil {
		args = append(args, *f.SessionID)
		where += fmt.Sprintf(" AND session_id = $%d", len(args))
	}
	if f.EventType != "" {
		args = append(args, f.EventType)
		where += fmt.Sprintf(" AND event_type = $%d", len(args))
	}
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_logs `+where, args...).Scan(&total); err != nil {
		return nil, 0, wrap("count logs", err)
	}
	args = append(args, limit, offset)
	rows, err := s.q.QueryContext(ctx, fmt.Sprintf(`SELECT id, project_id, session_id, event_type, actor_id, actor_type,
		participant_id, ip_address, result, message, metadata, created_at FROM live_logs %s
		ORDER BY created_at DESC, id LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, wrap("list logs", err)
	}
	defer rows.Close()
	var out []model.LiveLog
	for rows.Next() {
		var l model.LiveLog
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.SessionID, &l.EventType, &l.ActorID, &l.ActorType,
			&l.ParticipantID, &l.IPAddress, &l.Result, &l.Message, &l.Metadata, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, l)
	}
	return out, total, rows.Err()
}

// ── Settings ──────────────────────────────────────────────────────────────────

const settingsCols = `id, project_id, enabled, max_sessions, max_publishers_per_session, max_participants_per_session,
	max_session_duration_sec, connection_timeout_sec, voice_rooms_enabled, webrtc_enabled,
	stun_urls, turn_enabled, turn_url, turn_username, turn_credential, turn_secret,
	max_video_bitrate_kbps, max_audio_bitrate_kbps, default_resolution, default_fps,
	noise_suppression, echo_cancellation, waiting_room_default, screen_share_default,
	moderation_enabled, analytics_enabled, audit_enabled, max_minutes_per_month, e2ee_enabled, created_at, updated_at`

func scanSettings(sc scanner, m *model.MediaSettings) error {
	var stun []byte
	if err := sc.Scan(&m.ID, &m.ProjectID, &m.Enabled, &m.MaxSessions, &m.MaxPublishersPerSession, &m.MaxParticipantsPerSession,
		&m.MaxSessionDurationSec, &m.ConnectionTimeoutSec, &m.VoiceRoomsEnabled, &m.WebRTCEnabled,
		&stun, &m.TURNEnabled, &m.TURNUrl, &m.TURNUsername, &m.TURNCredential, &m.TURNSecret,
		&m.MaxVideoBitrateKbps, &m.MaxAudioBitrateKbps, &m.DefaultResolution, &m.DefaultFPS,
		&m.NoiseSuppression, &m.EchoCancellation, &m.WaitingRoomDefault, &m.ScreenShareDefault,
		&m.ModerationEnabled, &m.AnalyticsEnabled, &m.AuditEnabled, &m.MaxMinutesPerMonth, &m.E2EEEnabled,
		&m.CreatedAt, &m.UpdatedAt); err != nil {
		return err
	}
	if len(stun) > 0 {
		_ = json.Unmarshal(stun, &m.STUNURLs)
	}
	return nil
}

// GetSettings returns a project's settings (ErrNotFound when not created yet).
func (s *Store) GetSettings(ctx context.Context, projectID uuid.UUID) (*model.MediaSettings, error) {
	m := &model.MediaSettings{}
	if err := scanSettings(s.q.QueryRowContext(ctx, `SELECT `+settingsCols+` FROM media_settings WHERE project_id = $1`, projectID), m); err != nil {
		return nil, wrap("get settings", notFound(err))
	}
	return m, nil
}

// UpsertSettings writes the full settings row.
func (s *Store) UpsertSettings(ctx context.Context, m *model.MediaSettings) (*model.MediaSettings, error) {
	stun, err := json.Marshal(m.STUNURLs)
	if err != nil || m.STUNURLs == nil {
		stun = []byte(`[]`)
	}
	out := &model.MediaSettings{}
	err = scanSettings(s.q.QueryRowContext(ctx, `INSERT INTO media_settings (
			project_id, enabled, max_sessions, max_publishers_per_session, max_participants_per_session,
			max_session_duration_sec, connection_timeout_sec, voice_rooms_enabled, webrtc_enabled,
			stun_urls, turn_enabled, turn_url, turn_username, turn_credential, turn_secret,
			max_video_bitrate_kbps, max_audio_bitrate_kbps, default_resolution, default_fps,
			noise_suppression, echo_cancellation, waiting_room_default, screen_share_default,
			moderation_enabled, analytics_enabled, audit_enabled, max_minutes_per_month, e2ee_enabled, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,NOW())
		ON CONFLICT (project_id) DO UPDATE SET
			enabled = EXCLUDED.enabled, max_sessions = EXCLUDED.max_sessions,
			max_publishers_per_session = EXCLUDED.max_publishers_per_session,
			max_participants_per_session = EXCLUDED.max_participants_per_session,
			max_session_duration_sec = EXCLUDED.max_session_duration_sec,
			connection_timeout_sec = EXCLUDED.connection_timeout_sec,
			voice_rooms_enabled = EXCLUDED.voice_rooms_enabled, webrtc_enabled = EXCLUDED.webrtc_enabled,
			stun_urls = EXCLUDED.stun_urls, turn_enabled = EXCLUDED.turn_enabled, turn_url = EXCLUDED.turn_url,
			turn_username = EXCLUDED.turn_username, turn_credential = EXCLUDED.turn_credential,
			turn_secret = EXCLUDED.turn_secret,
			max_video_bitrate_kbps = EXCLUDED.max_video_bitrate_kbps, max_audio_bitrate_kbps = EXCLUDED.max_audio_bitrate_kbps,
			default_resolution = EXCLUDED.default_resolution, default_fps = EXCLUDED.default_fps,
			noise_suppression = EXCLUDED.noise_suppression, echo_cancellation = EXCLUDED.echo_cancellation,
			waiting_room_default = EXCLUDED.waiting_room_default, screen_share_default = EXCLUDED.screen_share_default,
			moderation_enabled = EXCLUDED.moderation_enabled, analytics_enabled = EXCLUDED.analytics_enabled,
			audit_enabled = EXCLUDED.audit_enabled, max_minutes_per_month = EXCLUDED.max_minutes_per_month,
			e2ee_enabled = EXCLUDED.e2ee_enabled,
			updated_at = NOW()
		RETURNING `+settingsCols,
		m.ProjectID, m.Enabled, m.MaxSessions, m.MaxPublishersPerSession, m.MaxParticipantsPerSession,
		m.MaxSessionDurationSec, m.ConnectionTimeoutSec, m.VoiceRoomsEnabled, m.WebRTCEnabled,
		stun, m.TURNEnabled, m.TURNUrl, m.TURNUsername, m.TURNCredential, m.TURNSecret,
		m.MaxVideoBitrateKbps, m.MaxAudioBitrateKbps, m.DefaultResolution, m.DefaultFPS,
		m.NoiseSuppression, m.EchoCancellation, m.WaitingRoomDefault, m.ScreenShareDefault,
		m.ModerationEnabled, m.AnalyticsEnabled, m.AuditEnabled, m.MaxMinutesPerMonth, m.E2EEEnabled), out)
	return out, wrap("upsert settings", err)
}

// MonthlyMinutesUsed returns the total participant-minutes used this calendar
// month for the given project. Used for budget enforcement at join time (F07).
func (s *Store) MonthlyMinutesUsed(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var secs int64
	err := s.q.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_duration_sec), 0)
		FROM live_usage
		WHERE project_id = $1
		  AND date >= date_trunc('month', CURRENT_DATE)`, projectID).Scan(&secs)
	if err != nil {
		return 0, wrap("monthly minutes used", err)
	}
	return secs / 60, nil
}
