package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/dto"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

func defaultSettings(projectID uuid.UUID) *model.MediaSettings {
	return &model.MediaSettings{
		ProjectID: projectID, Enabled: true,
		MaxSessions: 0, MaxPublishersPerSession: 25, MaxParticipantsPerSession: 1000,
		MaxSessionDurationSec: 0, ConnectionTimeoutSec: 45,
		VoiceRoomsEnabled: true, WebRTCEnabled: true,
		STUNURLs:            []string{"stun:stun.l.google.com:19302"},
		MaxVideoBitrateKbps: 2500, MaxAudioBitrateKbps: 64, DefaultResolution: "720p", DefaultFPS: 30,
		NoiseSuppression: true, EchoCancellation: true,
		WaitingRoomDefault: false, ScreenShareDefault: true,
		ModerationEnabled: true, AnalyticsEnabled: true, AuditEnabled: true,
	}
}

// Settings returns a project's settings, creating the defaults on first use.
func (s *MediaServices) Settings(ctx context.Context, projectID uuid.UUID) (*model.MediaSettings, error) {
	st, err := s.store.GetSettings(ctx, projectID)
	if err == nil {
		return st, nil
	}
	if err != repository.ErrNotFound {
		return nil, internal(err, "load settings")
	}
	st, err = s.store.UpsertSettings(ctx, defaultSettings(projectID))
	return st, internal(err, "create settings")
}

var validResolutions = map[string]bool{"180p": true, "360p": true, "480p": true, "540p": true, "720p": true, "1080p": true, "1440p": true, "2160p": true}

// UpdateSettings applies and validates a partial settings update.
func (s *MediaServices) UpdateSettings(ctx context.Context, actor Actor, req *dto.UpdateSettingsRequest) (*model.MediaSettings, error) {
	cur, err := s.Settings(ctx, actor.ProjectID)
	if err != nil {
		return nil, err
	}
	invalid := func(msg string) error { return mediaerr.New(mediaerr.CodeValidationFailed, msg) }
	nonNeg := func(name string, v *int, dst *int) error {
		if v == nil {
			return nil
		}
		if *v < 0 {
			return invalid(name + " must be >= 0")
		}
		*dst = *v
		return nil
	}
	setB := func(v *bool, dst *bool) {
		if v != nil {
			*dst = *v
		}
	}
	setB(req.Enabled, &cur.Enabled)
	for _, f := range []struct {
		n   string
		v   *int
		dst *int
	}{{"max_sessions", req.MaxSessions, &cur.MaxSessions},
		{"max_publishers_per_session", req.MaxPublishersPerSession, &cur.MaxPublishersPerSession},
		{"max_participants_per_session", req.MaxParticipantsPerSession, &cur.MaxParticipantsPerSession},
		{"max_session_duration_sec", req.MaxSessionDurationSec, &cur.MaxSessionDurationSec},
		{"max_video_bitrate_kbps", req.MaxVideoBitrateKbps, &cur.MaxVideoBitrateKbps},
		{"max_audio_bitrate_kbps", req.MaxAudioBitrateKbps, &cur.MaxAudioBitrateKbps},
		{"default_fps", req.DefaultFPS, &cur.DefaultFPS}} {
		if err := nonNeg(f.n, f.v, f.dst); err != nil {
			return nil, err
		}
	}
	if req.ConnectionTimeoutSec != nil {
		if *req.ConnectionTimeoutSec < 15 || *req.ConnectionTimeoutSec > 600 {
			return nil, invalid("connection_timeout_sec must be between 15 and 600")
		}
		cur.ConnectionTimeoutSec = *req.ConnectionTimeoutSec
	}
	if req.DefaultResolution != nil {
		if !validResolutions[*req.DefaultResolution] {
			return nil, invalid("default_resolution must be one of 180p, 360p, 480p, 540p, 720p, 1080p, 1440p, 2160p")
		}
		cur.DefaultResolution = *req.DefaultResolution
	}
	if req.STUNURLs != nil {
		for _, u := range *req.STUNURLs {
			if !strings.HasPrefix(u, "stun:") && !strings.HasPrefix(u, "stuns:") {
				return nil, invalid("stun_urls entries must start with stun: or stuns:")
			}
		}
		cur.STUNURLs = *req.STUNURLs
	}
	if req.TURNUrl != nil {
		if *req.TURNUrl != "" && !strings.HasPrefix(*req.TURNUrl, "turn:") && !strings.HasPrefix(*req.TURNUrl, "turns:") {
			return nil, invalid("turn_url must start with turn: or turns:")
		}
		cur.TURNUrl = req.TURNUrl
	}
	if req.TURNUsername != nil {
		cur.TURNUsername = req.TURNUsername
	}
	if req.TURNCredential != nil {
		cur.TURNCredential = req.TURNCredential
	}
	if req.TURNSecret != nil {
		cur.TURNSecret = req.TURNSecret
	}
	setB(req.TURNEnabled, &cur.TURNEnabled)
	if cur.TURNEnabled && (cur.TURNUrl == nil || *cur.TURNUrl == "") {
		return nil, invalid("turn_url is required when turn_enabled is true")
	}
	setB(req.VoiceRoomsEnabled, &cur.VoiceRoomsEnabled)
	setB(req.WebRTCEnabled, &cur.WebRTCEnabled)
	setB(req.NoiseSuppression, &cur.NoiseSuppression)
	setB(req.EchoCancellation, &cur.EchoCancellation)
	setB(req.WaitingRoomDefault, &cur.WaitingRoomDefault)
	setB(req.ScreenShareDefault, &cur.ScreenShareDefault)
	setB(req.ModerationEnabled, &cur.ModerationEnabled)
	setB(req.AnalyticsEnabled, &cur.AnalyticsEnabled)
	setB(req.AuditEnabled, &cur.AuditEnabled)
	setB(req.E2EEEnabled, &cur.E2EEEnabled)
	if req.MaxMinutesPerMonth != nil {
		if *req.MaxMinutesPerMonth < 0 {
			return nil, invalid("max_minutes_per_month must be >= 0")
		}
		cur.MaxMinutesPerMonth = *req.MaxMinutesPerMonth
	}

	out, err := s.store.UpsertSettings(ctx, cur)
	if err != nil {
		return nil, internal(err, "save settings")
	}
	s.audit(ctx, auditEntry{ProjectID: actor.ProjectID, Event: "settings.updated", Actor: actor})
	return out, nil
}

// iceConfig returns the project's ICE servers.
func iceConfig(st *model.MediaSettings) engine.ICEConfig {
	cfg := engine.ICEConfig{STUNURLs: st.STUNURLs, TURNEnabled: st.TURNEnabled}
	if len(cfg.STUNURLs) == 0 {
		cfg.STUNURLs = []string{"stun:stun.l.google.com:19302"}
	}
	if st.TURNUrl != nil {
		cfg.TURNUrl = *st.TURNUrl
	}
	if st.TURNUsername != nil {
		cfg.TURNUsername = *st.TURNUsername
	}
	if st.TURNCredential != nil {
		cfg.TURNCredential = *st.TURNCredential
	}
	return cfg
}

// mediaConstraints returns the client capture hints of a project.
func mediaConstraints(st *model.MediaSettings) engine.MediaConstraints {
	return engine.MediaConstraints{
		MaxVideoBitrateKbps: st.MaxVideoBitrateKbps, MaxAudioBitrateKbps: st.MaxAudioBitrateKbps,
		Resolution: st.DefaultResolution, FPS: st.DefaultFPS,
		NoiseSuppression: st.NoiseSuppression, EchoCancellation: st.EchoCancellation, Simulcast: false,
	}
}

// Capabilities returns the SFU feature set and project-scoped limits (F04).
// The response is deterministic given the same settings and SFU build, so
// callers may cache it for the session duration.
func (s *MediaServices) Capabilities(ctx context.Context, projectID uuid.UUID) (*dto.CapabilitiesResponse, error) {
	st, err := s.Settings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return capabilitiesFromSettings(st)
}

// capabilitySnapshotJSON serialises a CapabilitiesResponse to JSON for
// storage in live_sessions.capability_snapshot.
func (s *MediaServices) capabilitySnapshotJSON(st *model.MediaSettings) ([]byte, error) {
	caps, err := capabilitiesFromSettings(st)
	if err != nil {
		return nil, err
	}
	return json.Marshal(caps)
}

// capabilitiesFromSettings is the pure, context-free part of Capabilities().
func capabilitiesFromSettings(st *model.MediaSettings) (*dto.CapabilitiesResponse, error) {
	turnConfigured := st.TURNEnabled && st.TURNUrl != nil && *st.TURNUrl != ""
	expiringCreds := turnConfigured && st.TURNSecret != nil && *st.TURNSecret != ""
	return &dto.CapabilitiesResponse{
		SFUMode:     "forwarding",
		AudioCodecs: []string{"audio/opus", "audio/PCMU", "audio/PCMA", "audio/G722"},
		VideoCodecs: []string{"video/VP8", "video/VP9", "video/H264", "video/AV1"},
		Extensions:  []string{engine.AudioLevelURI},
		Features: dto.CapabilityFeatures{
			TURN: turnConfigured, ExpiringTURNCredentials: expiringCreds,
			WaitingRoom: true, BreakoutRooms: true, SpeakerQueue: true,
			E2EE: st.E2EEEnabled, ReceiverStats: true,
		},
		Limits: dto.CapabilityLimits{
			MaxSessions:               st.MaxSessions,
			MaxPublishersPerSession:   st.MaxPublishersPerSession,
			MaxParticipantsPerSession: st.MaxParticipantsPerSession,
			MaxSessionDurationSec:     st.MaxSessionDurationSec,
		},
	}, nil
}

// ── Overview / usage / audit reads ───────────────────────────────────────────

// Overview returns the live dashboard summary of a project.
func (s *MediaServices) Overview(ctx context.Context, projectID uuid.UUID) (*dto.Overview, error) {
	st, err := s.Settings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	u, err := s.store.UsageToday(ctx, projectID)
	if err != nil {
		return nil, internal(err, "load usage")
	}
	live, err := s.store.CountLiveSessions(ctx, projectID)
	if err != nil {
		return nil, internal(err, "count live sessions")
	}
	perm, err := s.store.PermissionStats(ctx, projectID)
	if err != nil {
		return nil, internal(err, "load permission stats")
	}
	monthlyUsed, err := s.store.MonthlyMinutesUsed(ctx, projectID)
	if err != nil {
		return nil, internal(err, "load monthly usage")
	}
	sfu := s.sfu.ProjectStats(projectID)
	return &dto.Overview{
		ActiveSessions: sfu.Sessions, ActivePublishers: sfu.Publishers, ActiveSubscribers: sfu.Subscribers,
		LiveSessions: live, TodaySessions: u.TotalSessions, TodayPublishers: u.TotalPublishers,
		TodayParticipants: u.TotalParticipants, TodayDurationSec: u.TotalDurationSec,
		TodayBandwidthBytes: u.TotalBandwidthBytes, TodayDroppedPackets: u.TotalDroppedPackets,
		PeakConcurrentParticipants: u.PeakConcurrentParticipants,
		PeakConcurrentPublishers: u.PeakConcurrentPublishers, MediaEnabled: st.Enabled,
		MinutesUsedThisMonth: monthlyUsed,
		MaxMinutesPerMonth:   st.MaxMinutesPerMonth,
		BudgetExhausted:      st.MaxMinutesPerMonth > 0 && monthlyUsed >= st.MaxMinutesPerMonth,
		PermissionStats:      perm, UpdatedAt: s.now(),
	}, nil
}

// Usage returns the last `days` days of usage (1..90).
func (s *MediaServices) Usage(ctx context.Context, projectID uuid.UUID, days int) ([]model.LiveUsage, error) {
	if days <= 0 || days > 90 {
		days = 30
	}
	out, err := s.store.UsageDays(ctx, projectID, days)
	return out, internal(err, "load usage")
}

// AuditLogs returns a page of a project's audit log.
func (s *MediaServices) AuditLogs(ctx context.Context, projectID uuid.UUID, f repository.LogFilter, limit, offset int) ([]model.LiveLog, int64, error) {
	out, total, err := s.store.ListLogs(ctx, projectID, f, limit, offset)
	return out, total, internal(err, "load audit log")
}

// track usage in the background (never fails the caller).
func (s *MediaServices) usage(projectID uuid.UUID, f repository.UsageField, delta int64) {
	if delta == 0 {
		return
	}
	go func() { warn("IncrementUsage", s.store.IncrementUsage(bg(), projectID, f, delta)) }()
}

// ICEServersFor returns the ICE servers clients must use (wire form).
func ICEServersFor(st *model.MediaSettings) []engine.ICEServerConfig {
	return iceConfig(st).ClientServers()
}

// ConstraintsFor returns the client capture hints of a project.
func ConstraintsFor(st *model.MediaSettings) engine.MediaConstraints { return mediaConstraints(st) }
