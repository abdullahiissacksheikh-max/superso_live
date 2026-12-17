package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const participantCols = `id, session_id, project_id, user_id, role, status,
	is_publisher, connection_state, network_quality,
	display_name, guest_id, ip_address, user_agent, email, is_guest, country,
	browser, browser_version, os, device_type, platform, network_type, sdk_version, app_version,
	ice_state, dtls_state,
	had_camera, had_microphone, had_screen, was_muted,
	bitrate_kbps, packet_loss_pct, rtt_ms, jitter_ms, connection_score,
	disconnect_reason, reconnect_count,
	voice_role, is_muted, is_speaking, audio_level, last_spoke_at, hand_raised_at, total_spoke_sec,
	camera_enabled, microphone_enabled, screen_share_active,
	video_hidden, is_pinned, is_spotlighted, last_activity_at,
	participant_state, camera_permission, microphone_permission, screen_permission, publish_permission,
	can_unmute, force_muted, classroom_role,
	stage_requested_at, stage_promoted_at, stage_demoted_at, stage_expires_at, screen_requested_at, screen_started_at,
	approved_by, last_permission_change, invited_at, accepted_at, permission_updated_by,
	request_reason, request_type, camera_requested_at, mic_requested_at,
	joined_at, left_at, last_seen_at, duration_sec,
	succession_offered`

func scanParticipant(sc scanner, p *model.LiveParticipant) error {
	return sc.Scan(
		&p.ID, &p.SessionID, &p.ProjectID, &p.UserID, &p.Role, &p.Status,
		&p.IsPublisher, &p.ConnectionState, &p.NetworkQuality,
		&p.DisplayName, &p.GuestID, &p.IPAddress, &p.UserAgent, &p.Email, &p.IsGuest, &p.Country,
		&p.Browser, &p.BrowserVersion, &p.OS, &p.DeviceType, &p.Platform, &p.NetworkType, &p.SDKVersion, &p.AppVersion,
		&p.ICEState, &p.DTLSState,
		&p.HadCamera, &p.HadMicrophone, &p.HadScreen, &p.WasMuted,
		&p.BitrateKbps, &p.PacketLossPct, &p.RttMs, &p.JitterMs, &p.ConnectionScore,
		&p.DisconnectReason, &p.ReconnectCount,
		&p.VoiceRole, &p.IsMuted, &p.IsSpeaking, &p.AudioLevel, &p.LastSpokeAt, &p.HandRaisedAt, &p.TotalSpokeSec,
		&p.CameraEnabled, &p.MicrophoneEnabled, &p.ScreenShareActive,
		&p.VideoHidden, &p.IsPinned, &p.IsSpotlighted, &p.LastActivityAt,
		&p.ParticipantState, &p.CameraPermission, &p.MicrophonePermission, &p.ScreenPermission, &p.PublishPermission,
		&p.CanUnmute, &p.ForceMuted, &p.ClassroomRole,
		&p.StageRequestedAt, &p.StagePromotedAt, &p.StageDemotedAt, &p.StageExpiresAt, &p.ScreenRequestedAt, &p.ScreenStartedAt,
		&p.ApprovedBy, &p.LastPermissionChange, &p.InvitedAt, &p.AcceptedAt, &p.PermissionUpdatedBy,
		&p.RequestReason, &p.RequestType, &p.CameraRequestedAt, &p.MicRequestedAt,
		&p.JoinedAt, &p.LeftAt, &p.LastSeenAt, &p.DurationSec,
		&p.SuccessionOffered,
	)
}

func collectParticipants(rows interface {
	Next() bool
	Err() error
	Close() error
	Scan(...interface{}) error
}) ([]model.LiveParticipant, error) {
	defer rows.Close()
	var out []model.LiveParticipant
	for rows.Next() {
		var p model.LiveParticipant
		if err := scanParticipant(rows, &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// NewParticipant is the insert payload for CreateParticipant.
type NewParticipant struct {
	SessionID, ProjectID                              uuid.UUID
	UserID                                            *uuid.UUID
	Role                                              model.ParticipantRole
	Status                                            model.ParticipantStatus
	DisplayName                                       *string
	GuestID                                           *string
	IsGuest                                           bool
	IPAddress, UserAgent                              *string
	Browser, BrowserVersion, OS, DeviceType, Platform *string
	NetworkType, SDKVersion, AppVersion               *string
	ClassroomRole                                     model.ClassroomRole
	VoiceRole                                         *model.VoiceRole
	IsMuted                                           bool
	ParticipantState                                  model.ParticipantState
	PublishPermission                                 bool
	ScreenPermission                                  bool
}

// CreateParticipant inserts a participant. Returns ErrUniqueViolation if the
// (session_id, user_id) row already exists (concurrent join race).
func (s *Store) CreateParticipant(ctx context.Context, n NewParticipant) (*model.LiveParticipant, error) {
	if n.ClassroomRole == "" {
		n.ClassroomRole = model.ClassroomRoleViewer
	}
	if n.ParticipantState == "" {
		n.ParticipantState = model.ParticipantStateViewer
	}
	out := &model.LiveParticipant{}
	err := scanParticipant(s.q.QueryRowContext(ctx, `
		INSERT INTO live_participants (
			session_id, project_id, user_id, role, status, is_publisher, connection_state, network_quality,
			display_name, guest_id, is_guest, ip_address, user_agent,
			browser, browser_version, os, device_type, platform, network_type, sdk_version, app_version,
			classroom_role, voice_role, is_muted, participant_state, publish_permission, screen_permission,
			last_seen_at
		) VALUES ($1,$2,$3,$4,$5,FALSE,'new','unknown',$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,NOW())
		RETURNING `+participantCols,
		n.SessionID, n.ProjectID, n.UserID, n.Role, n.Status,
		n.DisplayName, n.GuestID, n.IsGuest, n.IPAddress, n.UserAgent,
		n.Browser, n.BrowserVersion, n.OS, n.DeviceType, n.Platform, n.NetworkType, n.SDKVersion, n.AppVersion,
		n.ClassroomRole, n.VoiceRole, n.IsMuted, n.ParticipantState, n.PublishPermission, n.ScreenPermission,
	), out)
	if err != nil {
		return nil, wrap("create participant", err)
	}
	return out, nil
}

// GetParticipant returns a participant by id.
func (s *Store) GetParticipant(ctx context.Context, id uuid.UUID) (*model.LiveParticipant, error) {
	out := &model.LiveParticipant{}
	if err := scanParticipant(s.q.QueryRowContext(ctx, `SELECT `+participantCols+` FROM live_participants WHERE id = $1`, id), out); err != nil {
		return nil, wrap("get participant", notFound(err))
	}
	return out, nil
}

// GetParticipantInSession returns a participant only if it belongs to sessionID.
func (s *Store) GetParticipantInSession(ctx context.Context, sessionID, id uuid.UUID) (*model.LiveParticipant, error) {
	out := &model.LiveParticipant{}
	if err := scanParticipant(s.q.QueryRowContext(ctx,
		`SELECT `+participantCols+` FROM live_participants WHERE id = $1 AND session_id = $2`, id, sessionID), out); err != nil {
		return nil, wrap("get participant", notFound(err))
	}
	return out, nil
}

// LockParticipant returns the participant row locked FOR UPDATE (use in Tx).
func (s *Store) LockParticipant(ctx context.Context, sessionID, id uuid.UUID) (*model.LiveParticipant, error) {
	out := &model.LiveParticipant{}
	if err := scanParticipant(s.q.QueryRowContext(ctx,
		`SELECT `+participantCols+` FROM live_participants WHERE id = $1 AND session_id = $2 FOR UPDATE`, id, sessionID), out); err != nil {
		return nil, wrap("lock participant", notFound(err))
	}
	return out, nil
}

// GetParticipantByUser returns the (unique) row of userID in sessionID.
func (s *Store) GetParticipantByUser(ctx context.Context, sessionID, userID uuid.UUID) (*model.LiveParticipant, error) {
	out := &model.LiveParticipant{}
	if err := scanParticipant(s.q.QueryRowContext(ctx,
		`SELECT `+participantCols+` FROM live_participants WHERE session_id = $1 AND user_id = $2`, sessionID, userID), out); err != nil {
		return nil, wrap("get participant by user", notFound(err))
	}
	return out, nil
}

// GetParticipantInProject returns a participant only if it belongs to projectID.
func (s *Store) GetParticipantInProject(ctx context.Context, projectID, id uuid.UUID) (*model.LiveParticipant, error) {
	out := &model.LiveParticipant{}
	if err := scanParticipant(s.q.QueryRowContext(ctx,
		`SELECT `+participantCols+` FROM live_participants WHERE id = $1 AND project_id = $2`, id, projectID), out); err != nil {
		return nil, wrap("get participant", notFound(err))
	}
	return out, nil
}

// ParticipantFilter narrows participant lists.
type ParticipantFilter struct {
	Status         string
	PublishersOnly bool
	IsPublisher    *bool
	VoiceRole      *model.VoiceRole
	OnlyConnected  bool
}

func (f ParticipantFilter) where(args []interface{}) (string, []interface{}) {
	w := ""
	if f.Status != "" {
		args = append(args, f.Status)
		w += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if f.PublishersOnly {
		w += " AND is_publisher = TRUE"
	}
	if f.IsPublisher != nil {
		args = append(args, *f.IsPublisher)
		w += fmt.Sprintf(" AND is_publisher = $%d", len(args))
	}
	if f.VoiceRole != nil {
		args = append(args, *f.VoiceRole)
		w += fmt.Sprintf(" AND voice_role = $%d", len(args))
	}
	if f.OnlyConnected {
		w += " AND status IN ('ready', 'joined')"
	}
	return w, args
}

const participantOrder = ` ORDER BY CASE WHEN status = 'joined' THEN 0 WHEN status = 'ready' THEN 1 WHEN status = 'waiting' THEN 2 ELSE 3 END,
	CASE WHEN is_publisher THEN 0 ELSE 1 END, joined_at DESC, id`

// ListSessionParticipants lists a session's participants (connected first).
func (s *Store) ListSessionParticipants(ctx context.Context, sessionID uuid.UUID, f ParticipantFilter, limit, offset int) ([]model.LiveParticipant, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	w, args := f.where([]interface{}{sessionID})
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_participants WHERE session_id = $1`+w, args...).Scan(&total); err != nil {
		return nil, 0, wrap("count participants", err)
	}
	args = append(args, limit, offset)
	rows, err := s.q.QueryContext(ctx, fmt.Sprintf(`SELECT `+participantCols+` FROM live_participants WHERE session_id = $1`+w+participantOrder+
		` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, wrap("list participants", err)
	}
	out, err := collectParticipants(rows)
	return out, total, wrap("scan participants", err)
}

// ListProjectParticipants lists participants across all sessions of a project.
func (s *Store) ListProjectParticipants(ctx context.Context, projectID uuid.UUID, f ParticipantFilter, limit, offset int) ([]model.LiveParticipant, int64, error) {
	limit, offset = clampPage(limit, offset, 50, 200)
	w, args := f.where([]interface{}{projectID})
	var total int64
	if err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_participants WHERE project_id = $1`+w, args...).Scan(&total); err != nil {
		return nil, 0, wrap("count participants", err)
	}
	args = append(args, limit, offset)
	rows, err := s.q.QueryContext(ctx, fmt.Sprintf(`SELECT `+participantCols+` FROM live_participants WHERE project_id = $1`+w+participantOrder+
		` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, wrap("list participants", err)
	}
	out, err := collectParticipants(rows)
	return out, total, wrap("scan participants", err)
}

// ListActiveSpeakers returns connected participants currently speaking or
// with their camera on, most recent speakers first.
func (s *Store) ListActiveSpeakers(ctx context.Context, sessionID uuid.UUID) ([]model.LiveParticipant, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT `+participantCols+` FROM live_participants
		WHERE session_id = $1 AND status IN ('ready', 'joined') AND (is_speaking = TRUE OR camera_enabled = TRUE)
		ORDER BY is_speaking DESC, last_spoke_at DESC NULLS LAST, joined_at`, sessionID)
	if err != nil {
		return nil, wrap("list active speakers", err)
	}
	out, err := collectParticipants(rows)
	return out, wrap("scan active speakers", err)
}

// CountParticipants counts rows of a session by status set.
func (s *Store) CountParticipants(ctx context.Context, sessionID uuid.UUID, statuses ...model.ParticipantStatus) (int, error) {
	st := make([]string, len(statuses))
	for i, x := range statuses {
		st[i] = string(x)
	}
	var n int
	err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_participants WHERE session_id = $1 AND status = ANY($2)`, sessionID, st).Scan(&n)
	return n, wrap("count participants", err)
}

// PrivilegedSQL is the single SQL definition of a privileged (host-rank)
// participant — kept identical to service.RankOf. $1 must be the session id.
const PrivilegedSQL = `(p.id = (SELECT host_participant_id FROM live_sessions WHERE id = $1)
	OR p.classroom_role IN ('owner','teacher','co_host','assistant_teacher','moderator')
	OR p.voice_role IN ('host','moderator')
	OR p.role = 'moderator')`

// CountConnectedPrivileged counts connected privileged participants.
func (s *Store) CountConnectedPrivileged(ctx context.Context, sessionID uuid.UUID) (int, error) {
	var n int
	err := s.q.QueryRowContext(ctx, `SELECT COUNT(*) FROM live_participants p
		WHERE p.session_id = $1 AND p.status = 'joined' AND `+PrivilegedSQL, sessionID).Scan(&n)
	return n, wrap("count privileged", err)
}

// ListPrivilegedUserIDs returns the user_id strings of currently-joined
// privileged (host-rank) participants in a session. Used for F04 event
// authorization to scope stage-request events to moderators only.
func (s *Store) ListPrivilegedUserIDs(ctx context.Context, sessionID uuid.UUID) ([]string, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT p.user_id FROM live_participants p
		WHERE p.session_id = $1 AND p.status IN ('joined','ready') AND p.user_id IS NOT NULL AND `+PrivilegedSQL, sessionID)
	if err != nil {
		return nil, wrap("list privileged user ids", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, wrap("scan privileged user id", err)
		}
		out = append(out, id.String())
	}
	return out, rows.Err()
}

// ParticipantUpdate is a partial update of a participant's mutable columns.
// Only non-nil fields are written.
type ParticipantUpdate struct {
	ExpectedStay     *time.Time // compare-and-set guard for departure accounting
	Status           *model.ParticipantStatus
	Role             *model.ParticipantRole
	IsPublisher      *bool
	ConnectionState  *string
	DisplayName      *string
	NetworkType      *string
	SDKVersion       *string
	AppVersion       *string
	Platform         *string
	IPAddress        *string
	UserAgent        *string
	Browser          *string
	BrowserVersion   *string
	OS               *string
	DeviceType       *string
	JoinedAt         *time.Time
	LeftAt           *time.Time
	ClearLeftAt      bool
	DurationSec      *int
	AddDurationSec   *int
	DisconnectReason *string
	IncReconnect     bool

	CameraEnabled     *bool
	MicrophoneEnabled *bool
	ScreenShareActive *bool
	VideoHidden       *bool
	IsPinned          *bool
	IsSpotlighted     *bool

	ParticipantState     *model.ParticipantState
	CameraPermission     *bool
	MicrophonePermission *bool
	ScreenPermission     *bool
	PublishPermission    *bool
	CanUnmute            *bool
	ForceMuted           *bool
	IsMuted              *bool
	ClassroomRole        *model.ClassroomRole
	VoiceRole            *model.VoiceRole
	ClearVoiceRole       bool
	HandRaisedAt         *time.Time
	ClearHandRaised      bool

	StageRequestedAt    *time.Time
	StagePromotedAt     *time.Time
	StageDemotedAt      *time.Time
	StageExpiresAt      *time.Time
	ClearStageExpiresAt bool // set stage_expires_at = NULL
	ScreenRequestedAt   *time.Time
	ScreenStartedAt     *time.Time
	ApprovedBy          *uuid.UUID
	InvitedAt           *time.Time
	ClearInvitedAt      bool
	AcceptedAt          *time.Time
	PermissionUpdatedBy *uuid.UUID
	RequestReason       *string
	RequestType         *string
	ClearRequest        bool
	CameraRequestedAt   *time.Time
	MicRequestedAt      *time.Time
	TouchPermission     bool

	IsSpeaking  *bool
	AudioLevel  *float64
	LastSpokeAt *time.Time
	AddSpokeSec *int

	// F05 opt-in succession
	SetSuccessionOffered   bool // set succession_offered = true
	ClearSuccessionOffered bool // set succession_offered = false
}

// UpdateParticipant applies u to the participant (scoped to its session) and
// returns the updated row. ErrNotFound if the id is not in the session.
func (s *Store) UpdateParticipant(ctx context.Context, sessionID, id uuid.UUID, u ParticipantUpdate) (*model.LiveParticipant, error) {
	sets := []string{}
	args := []interface{}{id, sessionID}
	add := func(col string, v interface{}) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	if u.Status != nil {
		if u.ExpectedStay != nil && *u.Status == model.ParticipantStatusLeft {
			sets = append(sets, "status=CASE WHEN status IN ('kicked','banned') THEN status ELSE 'left' END")
		} else {
			add("status", *u.Status)
		}
	}
	if u.Role != nil {
		add("role", *u.Role)
	}
	if u.IsPublisher != nil {
		add("is_publisher", *u.IsPublisher)
	}
	if u.ConnectionState != nil {
		add("connection_state", *u.ConnectionState)
		if *u.ConnectionState == "connected" && u.Status != nil && *u.Status == model.ParticipantStatusJoined {
			sets = append(sets, "transport_seen_at=now()")
		}
	}
	if u.DisplayName != nil {
		add("display_name", *u.DisplayName)
	}
	strs := []struct {
		col string
		v   *string
	}{{"network_type", u.NetworkType}, {"sdk_version", u.SDKVersion}, {"app_version", u.AppVersion},
		{"platform", u.Platform}, {"ip_address", u.IPAddress}, {"user_agent", u.UserAgent},
		{"browser", u.Browser}, {"browser_version", u.BrowserVersion}, {"os", u.OS}, {"device_type", u.DeviceType},
		{"disconnect_reason", u.DisconnectReason}, {"request_reason", u.RequestReason}, {"request_type", u.RequestType}}
	for _, x := range strs {
		if x.v != nil {
			add(x.col, *x.v)
		}
	}
	if u.JoinedAt != nil {
		add("joined_at", *u.JoinedAt)
	}
	if u.ClearLeftAt {
		sets = append(sets, "left_at = NULL")
	} else if u.LeftAt != nil {
		add("left_at", *u.LeftAt)
	}
	if u.DurationSec != nil {
		add("duration_sec", *u.DurationSec)
	}
	if u.AddDurationSec != nil {
		args = append(args, *u.AddDurationSec)
		sets = append(sets, fmt.Sprintf("duration_sec = duration_sec + $%d", len(args)))
	}
	if u.IncReconnect {
		sets = append(sets, "reconnect_count = reconnect_count + 1")
	}
	bools := []struct {
		col string
		v   *bool
	}{{"camera_enabled", u.CameraEnabled}, {"microphone_enabled", u.MicrophoneEnabled},
		{"screen_share_active", u.ScreenShareActive}, {"video_hidden", u.VideoHidden},
		{"is_pinned", u.IsPinned}, {"is_spotlighted", u.IsSpotlighted},
		{"camera_permission", u.CameraPermission}, {"microphone_permission", u.MicrophonePermission},
		{"screen_permission", u.ScreenPermission}, {"publish_permission", u.PublishPermission},
		{"can_unmute", u.CanUnmute}, {"force_muted", u.ForceMuted}, {"is_muted", u.IsMuted},
		{"is_speaking", u.IsSpeaking}}
	for _, x := range bools {
		if x.v != nil {
			add(x.col, *x.v)
		}
	}
	// Sticky history flags follow the live flags.
	if u.CameraEnabled != nil && *u.CameraEnabled {
		sets = append(sets, "had_camera = TRUE")
	}
	if u.MicrophoneEnabled != nil && *u.MicrophoneEnabled {
		sets = append(sets, "had_microphone = TRUE")
	}
	if u.ScreenShareActive != nil && *u.ScreenShareActive {
		sets = append(sets, "had_screen = TRUE")
	}
	if u.IsMuted != nil && *u.IsMuted {
		sets = append(sets, "was_muted = TRUE")
	}
	if u.ParticipantState != nil {
		add("participant_state", *u.ParticipantState)
	}
	if u.ClassroomRole != nil {
		add("classroom_role", *u.ClassroomRole)
	}
	if u.ClearVoiceRole {
		sets = append(sets, "voice_role = NULL")
	} else if u.VoiceRole != nil {
		add("voice_role", *u.VoiceRole)
	}
	if u.ClearHandRaised {
		sets = append(sets, "hand_raised_at = NULL")
	} else if u.HandRaisedAt != nil {
		add("hand_raised_at", *u.HandRaisedAt)
	}
	if u.ClearStageExpiresAt {
		sets = append(sets, "stage_expires_at = NULL")
	} else if u.StageExpiresAt != nil {
		add("stage_expires_at", *u.StageExpiresAt)
	}
	times := []struct {
		col string
		v   *time.Time
	}{{"stage_requested_at", u.StageRequestedAt}, {"stage_promoted_at", u.StagePromotedAt},
		{"stage_demoted_at", u.StageDemotedAt}, {"screen_requested_at", u.ScreenRequestedAt},
		{"screen_started_at", u.ScreenStartedAt}, {"accepted_at", u.AcceptedAt},
		{"camera_requested_at", u.CameraRequestedAt}, {"mic_requested_at", u.MicRequestedAt},
		{"last_spoke_at", u.LastSpokeAt}}
	for _, x := range times {
		if x.v != nil {
			add(x.col, *x.v)
		}
	}
	if u.ClearInvitedAt {
		sets = append(sets, "invited_at = NULL")
	} else if u.InvitedAt != nil {
		add("invited_at", *u.InvitedAt)
	}
	if u.ClearRequest {
		sets = append(sets, "request_reason = NULL", "request_type = NULL")
	}
	if u.ApprovedBy != nil {
		add("approved_by", *u.ApprovedBy)
	}
	if u.PermissionUpdatedBy != nil {
		add("permission_updated_by", *u.PermissionUpdatedBy)
	}
	if u.TouchPermission {
		sets = append(sets, "last_permission_change = NOW()")
	}
	if u.AudioLevel != nil {
		add("audio_level", *u.AudioLevel)
	}
	if u.AddSpokeSec != nil {
		args = append(args, *u.AddSpokeSec)
		sets = append(sets, fmt.Sprintf("total_spoke_sec = total_spoke_sec + $%d", len(args)))
	}
	if u.SetSuccessionOffered {
		sets = append(sets, "succession_offered = TRUE")
	} else if u.ClearSuccessionOffered {
		sets = append(sets, "succession_offered = FALSE")
	}
	sets = append(sets, "last_seen_at = NOW()")

	q := `UPDATE live_participants SET ` + joinComma(sets) + ` WHERE id = $1 AND session_id = $2`
	if u.ExpectedStay != nil {
		args = append(args, *u.ExpectedStay)
		q += fmt.Sprintf(" AND connection_state <> 'disconnected' AND joined_at=$%d", len(args))
	}
	q += " RETURNING " + participantCols
	out := &model.LiveParticipant{}
	if err := scanParticipant(s.q.QueryRowContext(ctx, q, args...), out); err != nil {
		return nil, wrap("update participant", notFound(err))
	}
	return out, nil
}

// Telemetry is a partial client telemetry update.
type Telemetry struct {
	BitrateKbps     *int
	PacketLossPct   *float64
	RttMs           *int
	JitterMs        *float64
	ConnectionScore *int
	NetworkQuality  *string
	NetworkType     *string
	ICEState        *string
	DTLSState       *string
}

// UpdateTelemetry applies telemetry (COALESCE — nil keeps the stored value).
func (s *Store) UpdateTelemetry(ctx context.Context, id uuid.UUID, t Telemetry) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_participants SET
		bitrate_kbps     = COALESCE($2, bitrate_kbps),
		packet_loss_pct  = COALESCE($3, packet_loss_pct),
		rtt_ms           = COALESCE($4, rtt_ms),
		jitter_ms        = COALESCE($5, jitter_ms),
		connection_score = COALESCE($6, connection_score),
		network_quality  = COALESCE($7, network_quality),
		network_type     = COALESCE($8, network_type),
		ice_state        = COALESCE($9, ice_state),
		dtls_state       = COALESCE($10, dtls_state),
		last_seen_at     = NOW()
		WHERE id = $1`, id, t.BitrateKbps, t.PacketLossPct, t.RttMs, t.JitterMs, t.ConnectionScore,
		t.NetworkQuality, t.NetworkType, t.ICEState, t.DTLSState)
	return wrap("update telemetry", err)
}

// UnpinOthers clears is_pinned for every participant of the session except id.
func (s *Store) UnpinOthers(ctx context.Context, sessionID, id uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_participants SET is_pinned = FALSE WHERE session_id = $1 AND id <> $2 AND is_pinned`, sessionID, id)
	return wrap("unpin others", err)
}

// DemoteSessionOwners clears voice host role of every participant except keep.
func (s *Store) ClearVoiceHosts(ctx context.Context, sessionID, keep uuid.UUID) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_participants SET voice_role = 'speaker'
		WHERE session_id = $1 AND id <> $2 AND voice_role = 'host'`, sessionID, keep)
	return wrap("clear voice hosts", err)
}

// FindSuccessionCandidate returns the most-eligible active participant to
// receive a host-succession offer (F05): co_host > moderator > teacher >
// longest-joined. Returns nil when no eligible participant exists.
func (s *Store) FindSuccessionCandidate(ctx context.Context, sessionID uuid.UUID) (*model.LiveParticipant, error) {
	out := &model.LiveParticipant{}
	err := scanParticipant(s.q.QueryRowContext(ctx, `
		SELECT `+participantCols+` FROM live_participants
		WHERE session_id = $1 AND status IN ('ready', 'joined') AND is_guest = FALSE AND succession_offered = FALSE
		ORDER BY
			CASE classroom_role
				WHEN 'co_host'   THEN 1
				WHEN 'moderator' THEN 2
				WHEN 'teacher'   THEN 3
				ELSE 4
			END, joined_at ASC
		LIMIT 1`, sessionID), out)
	if err != nil {
		if notFound(err) == ErrNotFound {
			return nil, nil
		}
		return nil, wrap("find succession candidate", err)
	}
	return out, nil
}

// FindExpiredStageGrants returns all currently on-stage participants whose
// stage_expires_at is in the past. Used by the stage-grant sweeper (F05).
func (s *Store) FindExpiredStageGrants(ctx context.Context) ([]model.LiveParticipant, error) {
	rows, err := s.q.QueryContext(ctx, `
		SELECT `+participantCols+` FROM live_participants
		WHERE stage_expires_at IS NOT NULL
		  AND stage_expires_at <= NOW()
		  AND participant_state IN ('publisher', 'presenter', 'stage')
		  AND status IN ('ready', 'joined')`)
	if err != nil {
		return nil, wrap("find expired stage grants", err)
	}
	return collectParticipants(rows)
}

// CancelSuccessionOffers clears succession_offered on all participants in
// the session who currently have it set. Called when the host returns so the
// pending offer no longer triggers an unintended host transfer.
func (s *Store) CancelSuccessionOffers(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.q.ExecContext(ctx,
		`UPDATE live_participants SET succession_offered = FALSE
		 WHERE session_id = $1 AND succession_offered = TRUE`, sessionID)
	return wrap("cancel succession offers", err)
}

// MarkAllConnectedLeft marks every `joined` participant as left. Called at
// startup: SFU state lives in memory, so no connection survives a restart.
func (s *Store) MarkAllConnectedLeft(ctx context.Context) (int64, error) {
	return s.closeStaleStays(ctx, uuid.Nil)
}

// A restart can only account through the last persisted observation. Never
// bill the downtime between that observation and the recovery process.
func (s *Store) closeStaleStays(ctx context.Context, sid uuid.UUID) (int64, error) {
	var n int64
	err := s.q.QueryRowContext(ctx, `WITH closed AS (
 UPDATE live_participants SET status='left',is_publisher=false,connection_state='disconnected',
 left_at=greatest(joined_at,least(coalesce(transport_seen_at,joined_at),now())),camera_enabled=false,microphone_enabled=false,
 screen_share_active=false,is_speaking=false,
 duration_sec=duration_sec+greatest(0,floor(extract(epoch from (least(coalesce(transport_seen_at,joined_at),now())-joined_at)))::int)
 WHERE status='joined' AND connection_state='connected' AND ($1::uuid='00000000-0000-0000-0000-000000000000' OR session_id=$1)
 RETURNING project_id,left_at,joined_at
 ), usage AS (
 INSERT INTO live_usage(project_id,date,total_duration_sec)
 SELECT project_id,left_at::date,sum(floor(extract(epoch from(left_at-joined_at))))::bigint FROM closed
 GROUP BY project_id,left_at::date ORDER BY project_id,left_at::date
 ON CONFLICT(project_id,date) DO UPDATE SET total_duration_sec=live_usage.total_duration_sec+EXCLUDED.total_duration_sec,updated_at=now()
 )
 SELECT count(*) FROM closed`, sid).Scan(&n)
	return n, wrap("close stale stays", err)
}

// FinishStay commits the daily increment with the transition. A concurrent
// replay loses the guarded participant update and cannot add usage twice.
func (s *Store) FinishStay(ctx context.Context, p *model.LiveParticipant, node uuid.UUID, epoch int64, u ParticipantUpdate) (out *model.LiveParticipant, err error) {
	u.ExpectedStay = &p.JoinedAt
	err = s.Tx(ctx, func(tx *Store) error {
		var e error
		out, e = tx.UpdateConnection(ctx, p.SessionID, p.ID, node, epoch, u)
		if e != nil {
			return e
		}
		if u.AddDurationSec != nil && *u.AddDurationSec > 0 {
			return tx.IncrementUsage(ctx, out.ProjectID, UsageDurationSec, int64(*u.AddDurationSec))
		}
		return nil
	})
	return
}

// PermissionStats aggregates live permission state across a project's live sessions.
func (s *Store) PermissionStats(ctx context.Context, projectID uuid.UUID) (*model.PermissionStats, error) {
	st := &model.PermissionStats{}
	err := s.q.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM permission_requests pr JOIN live_sessions ls ON ls.id = pr.session_id
			  WHERE pr.project_id = $1 AND pr.status = 'pending' AND ls.status = 'live'),
			COUNT(*) FILTER (WHERE p.status = 'waiting'),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND p.participant_state = 'viewer'),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND p.participant_state IN ('accepted','stage')),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND p.is_publisher),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND p.screen_share_active),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND (p.is_muted OR p.force_muted)),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND NOT p.camera_permission),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND p.is_pinned),
			COUNT(*) FILTER (WHERE p.status = 'joined' AND p.is_spotlighted)
		FROM live_participants p JOIN live_sessions ls ON ls.id = p.session_id
		WHERE p.project_id = $1 AND ls.status = 'live'`, projectID).Scan(
		&st.PendingRequests, &st.WaitingUsers, &st.Audience, &st.OnStage, &st.Publishing,
		&st.ScreenSharing, &st.Muted, &st.CameraDisabled, &st.Pinned, &st.Spotlighted)
	return st, wrap("permission stats", err)
}

func joinComma(xs []string) string {
	out := ""
	for i, x := range xs {
		if i > 0 {
			out += ", "
		}
		out += x
	}
	return out
}

func (s *Store) ObserveTransport(ctx context.Context, sid, id uuid.UUID, joined time.Time, node uuid.UUID, epoch int64) error {
	_, err := s.q.ExecContext(ctx, `UPDATE live_participants SET transport_seen_at=now()
 WHERE session_id=$1 AND id=$2 AND joined_at=$3 AND status='joined' AND connection_state='connected'
 AND ($4::uuid='00000000-0000-0000-0000-000000000000' OR EXISTS
 (SELECT 1 FROM live_placements WHERE session_id=$1 AND node_id=$4 AND epoch=$5 AND state='active' AND lease_expires_at>clock_timestamp()))`, sid, id, joined, node, epoch)
	return err
}
