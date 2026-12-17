package service

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

type pushTarget struct {
	port     uint16
	lifetime time.Duration
}

// This restricted connector supports one operator-selected project and
// session per process. Do not parse URLs, paths or destinations from clients.
func pushDestination(project, session uuid.UUID) (pushTarget, bool) {
	if os.Getenv("MEDIA_RTMP_PUSH_PROJECT") != project.String() || os.Getenv("MEDIA_RTMP_PUSH_SESSION") != session.String() {
		return pushTarget{}, false
	}
	port, err := strconv.ParseUint(os.Getenv("MEDIA_RTMP_PUSH_PORT"), 10, 16)
	pull, _ := strconv.ParseUint(os.Getenv("MEDIA_RTMP_PULL_PORT"), 10, 16)
	if err != nil || port < 1024 || port == pull {
		return pushTarget{}, false
	}
	ttl, err := strconv.ParseUint(os.Getenv("MEDIA_RTMP_PUSH_TTL_SEC"), 10, 16)
	if err != nil || ttl < 1 || ttl > 3600 {
		return pushTarget{}, false
	}
	return pushTarget{uint16(port), time.Duration(ttl) * time.Second}, true
}

func RequestsPush(scope json.RawMessage) bool {
	var names []string
	return json.Unmarshal(scope, &names) == nil && slices.Contains(names, "rtmp_push")
}
func pushConsent(scope json.RawMessage) bool {
	var names []string
	return json.Unmarshal(scope, &names) == nil && slices.Contains(names, "rtmp_push") && slices.Contains(names, "live_camera") && slices.Contains(names, "live_audio")
}

func (s *MediaServices) startPush(ctx context.Context, c *model.LiveRecordingConsent, user uuid.UUID, target pushTarget) error {
	project, session, host, revision := c.ProjectID, c.SessionID, *c.ParticipantID, c.UpdatedAt
	permitted := func(check context.Context) bool {
		dst, ok := pushDestination(project, session)
		if !ok || dst != target || s.stopping.Load() || !s.store.PushHostAllowed(check, project, session, host, user) {
			return false
		}
		current, err := s.store.GetConsent(check, session, &host)
		return err == nil && current.ProjectID == project && current.ConsentState == model.ConsentGranted && current.UpdatedAt.Equal(revision) && pushConsent(current.Scope)
	}
	if !permitted(ctx) {
		return ErrLiveDenied
	}
	return s.sfu.StartPush(session, project, host, revision, target.port, target.lifetime, permitted)
}
