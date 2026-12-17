package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

var ErrLiveDenied = errors.New("live stream unavailable")

func (s *MediaServices) liveHost(ctx context.Context, session, project uuid.UUID) (uuid.UUID, time.Time, bool) {
	sess, err := s.store.GetSessionInProject(ctx, session, project)
	if err != nil || sess.Status != model.SessionStatusLive || sess.HostParticipantID == nil {
		return uuid.Nil, time.Time{}, false
	}
	host := *sess.HostParticipantID
	speaker, err := s.ParticipantInSession(ctx, session, host)
	if err != nil || speaker.Status != model.ParticipantStatusJoined {
		return uuid.Nil, time.Time{}, false
	}
	keys, err := s.store.ListE2EEKeys(ctx, session)
	if err != nil || len(keys) != 0 {
		return uuid.Nil, time.Time{}, false
	}
	consent, err := s.store.GetConsent(ctx, session, &host)
	var scopes []string
	if err != nil || consent.ConsentState != model.ConsentGranted || json.Unmarshal(consent.Scope, &scopes) != nil ||
		!slices.Contains(scopes, "live_audio") || !slices.Contains(scopes, "live_camera") {
		return uuid.Nil, time.Time{}, false
	}
	return host, consent.UpdatedAt, true
}

// LiveStream accepts only a freshly validated participant-bound HLS lease.
func (s *MediaServices) LiveStream(ctx context.Context, l *model.LiveViewerLease, file string) ([]byte, error) {
	if l.JobID != nil || l.ParticipantID == nil || l.DeliveryType != model.DeliveryHLS || l.State != model.ViewerLeaseActive || !l.ExpiresAt.After(time.Now()) {
		return nil, ErrLiveDenied
	}
	session, project := l.SessionID, l.ProjectID
	if _, err := s.localEpoch(ctx, session); err != nil || !s.sfu.ForwardingAllowed(session) {
		return nil, ErrLiveDenied
	}
	viewer, err := s.ParticipantInSession(ctx, session, *l.ParticipantID)
	if err != nil || (viewer.Status != model.ParticipantStatusJoined && viewer.Status != model.ParticipantStatusReady) {
		return nil, ErrLiveDenied
	}
	host, revision, ok := s.liveHost(ctx, session, project)
	if !ok {
		return nil, ErrLiveDenied
	}
	return s.sfu.LiveHLS(engine.RoomKey{SessionID: session}, project, host, revision, file, func(check context.Context) bool {
		current, rev, valid := s.liveHost(check, session, project)
		return valid && current == host && rev.Equal(revision)
	})
}

// AccountLivePayload counts bytes admitted at the origin. Transport retries,
// protocol overhead and playback completion are not inferred from this metric.
func (s *MediaServices) AccountLivePayload(ctx context.Context, project uuid.UUID, size int) error {
	if size <= 0 {
		return nil
	}
	check, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.store.IncrementUsage(check, project, repository.UsageBandwidth, int64(size))
}
