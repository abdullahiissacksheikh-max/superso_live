package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// sfuHooks receives SFU callbacks and turns them into durable state + events.
type sfuHooks struct{ s *MediaServices }

func sourceFlags(source string, on bool) repository.ParticipantUpdate {
	u := repository.ParticipantUpdate{}
	switch source {
	case engine.SourceMicrophone:
		u.MicrophoneEnabled = &on
	case engine.SourceScreen:
		u.ScreenShareActive = &on
	case engine.SourceCamera, engine.SourceUnknown:
		u.CameraEnabled = &on
	}
	return u
}

func (h *sfuHooks) TrackStarted(info engine.TrackInfo) uuid.UUID {
	s := h.s
	ctx := bg()
	t := &model.LiveTrack{
		SessionID: info.SessionID, ProjectID: info.ProjectID, ParticipantID: info.ParticipantID,
		TrackID: info.TrackID, Kind: model.TrackKind(info.Kind), Source: model.TrackSource(info.Source),
		StartedAt: s.now(),
	}
	if info.Codec != "" {
		t.Codec = &info.Codec
	}
	if info.SSRC != 0 {
		v := int64(info.SSRC)
		t.SSRC = &v
	}
	if info.RID != "" {
		t.RID = &info.RID
	}
	created, err := s.store.StartTrack(ctx, t)
	if err != nil {
		warn("StartTrack", err)
		return uuid.Nil
	}
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, info.SessionID, info.ProjectID, &info.ParticipantID, model.SessionEventTrackStarted,
		map[string]string{"track_id": info.TrackID, "kind": info.Kind, "source": info.Source}))
	h.sourceChanged(ctx, info, true)
	return created.ID
}

func (h *sfuHooks) TrackSourceChanged(info engine.TrackInfo, dbID uuid.UUID) {
	ctx := bg()
	if dbID != uuid.Nil {
		warn("SetTrackSource", h.s.store.SetTrackSource(ctx, dbID, model.TrackSource(info.Source)))
	}
	// The unlabelled track was counted as a camera; move the flag.
	if info.Kind == "video" && info.Source == engine.SourceScreen {
		if sess, err := h.s.store.GetSession(ctx, info.SessionID); err == nil {
			if p, err := h.s.store.UpdateParticipant(ctx, info.SessionID, info.ParticipantID, repository.ParticipantUpdate{CameraEnabled: boolPtr(false)}); err == nil {
				h.s.emitParticipant(sess, p, EvParticipantMediaState, nil, nil)
			}
		}
	}
	h.sourceChanged(ctx, info, true)
}

func (h *sfuHooks) TrackEnded(info engine.TrackInfo, dbID uuid.UUID, st engine.TrackStats) {
	s := h.s
	ctx := bg()
	if dbID != uuid.Nil {
		warn("EndTrack", s.store.EndTrack(ctx, dbID, s.now(), st.Packets, st.Bytes, st.Keyframes, st.Dropped))
	}
	s.usage(info.ProjectID, repository.UsageBandwidth, st.Bytes)
	if st.Dropped > 0 {
		s.usage(info.ProjectID, repository.UsageDroppedPackets, st.Dropped)
	}
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, info.SessionID, info.ProjectID, &info.ParticipantID, model.SessionEventTrackEnded,
		map[string]interface{}{"track_id": info.TrackID, "kind": info.Kind, "source": info.Source, "bytes": st.Bytes, "packets": st.Packets}))
	h.sourceChanged(ctx, info, false)
}

// sourceChanged mirrors a real track start/stop into participant state.
func (h *sfuHooks) sourceChanged(ctx context.Context, info engine.TrackInfo, on bool) {
	s := h.s
	sess, err := s.store.GetSession(ctx, info.SessionID)
	if err != nil {
		return
	}
	if !on {
		// Another live track of the same source (typically on the connection
		// that superseded this one) still backs the flag: leave it on.
		srcs := []model.TrackSource{model.TrackSource(info.Source)}
		if info.Source == engine.SourceCamera || info.Source == engine.SourceUnknown {
			srcs = []model.TrackSource{model.TrackSource(engine.SourceCamera), model.TrackSource(engine.SourceUnknown)}
		}
		if n, err := s.store.CountLiveTracks(ctx, info.SessionID, info.ParticipantID, srcs...); err == nil && n > 0 {
			return
		}
	}
	u := sourceFlags(info.Source, on)
	if info.Source == engine.SourceScreen && on {
		u.ScreenStartedAt = timePtr(s.now())
	}
	p, err := s.store.UpdateParticipant(ctx, info.SessionID, info.ParticipantID, u)
	if err != nil {
		return
	}
	s.emitParticipant(sess, p, EvParticipantMediaState, nil, nil)
	if info.Source == engine.SourceScreen {
		ev := EvScreenShareStopped
		if on {
			ev = EvScreenShareStarted
		}
		s.emitParticipant(sess, p, ev, nil, nil)
	}
}

func (h *sfuHooks) SpeakingChanged(sessionID, projectID, participantID uuid.UUID, speaking bool, level float64) {
	s := h.s
	ctx := bg()
	sess, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return
	}
	now := s.now()
	u := repository.ParticipantUpdate{IsSpeaking: &speaking, AudioLevel: &level}
	s.speakMu.Lock()
	if speaking {
		s.speakSince[participantID] = now
		u.LastSpokeAt = &now
	} else if since, ok := s.speakSince[participantID]; ok {
		secs := int(now.Sub(since).Round(time.Second).Seconds())
		u.AddSpokeSec = &secs
		u.LastSpokeAt = &now
		delete(s.speakSince, participantID)
	}
	s.speakMu.Unlock()
	p, err := s.store.UpdateParticipant(ctx, sessionID, participantID, u)
	if err != nil {
		return
	}
	s.emit(sess.ProjectID, sessionID, EvParticipantSpeaking, map[string]interface{}{
		"participant_id": participantID, "is_speaking": speaking, "audio_level": level, "last_spoke_at": p.LastSpokeAt,
	})
}

// stopSpeaking closes an open speaking interval (participant leaving).
func (s *MediaServices) stopSpeaking(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant) {
	s.speakMu.Lock()
	since, ok := s.speakSince[p.ID]
	delete(s.speakSince, p.ID)
	s.speakMu.Unlock()
	if ok {
		secs := int(s.now().Sub(since).Seconds())
		if _, err := s.store.UpdateParticipant(ctx, sess.ID, p.ID, repository.ParticipantUpdate{AddSpokeSec: &secs, IsSpeaking: boolPtr(false)}); err != nil {
			warn("UpdateParticipant", err)
		}
	}
}

// applyPolicy pushes a participant's current server policy to the SFU.
func (s *MediaServices) applyPolicy(sess *model.LiveSession, p *model.LiveParticipant) {
	s.sfu.SetPolicy(sess.ID, p.ID, MediaPolicy(sess, p))
}
