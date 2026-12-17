package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// RTMP output has a separate encoder and lifetime from viewer-driven HLS.
// A stale consent revision, a changed track or expired forwarding lease
// terminates the encoder. Never follow a replacement connection.
func (s *SFU) StartPush(session, project, host uuid.UUID, revision time.Time, port uint16, lifetime time.Duration, permitted func(context.Context) bool) error {
	if port < 1024 || lifetime < time.Second || lifetime > time.Hour || !s.ForwardingAllowed(session) {
		return ErrLivePending
	}
	s.mu.RLock()
	room := s.rooms[RoomKey{SessionID: session}]
	s.mu.RUnlock()
	if room == nil || room.projectID != project {
		return ErrLivePending
	}
	tracks := room.liveTracks(host)
	if tracks[0] == nil || tracks[1] == nil {
		return ErrLivePending
	}
	return room.startLive(tracks, host, revision, func(ctx context.Context) bool {
		return s.ForwardingAllowed(session) && permitted(ctx)
	}, port, lifetime)
}

func (s *SFU) Pushing(session uuid.UUID) bool {
	_, ok := s.pushes.Load(session)
	return ok
}

// Callers serialize grants and withdrawals under the session recording lock.
// Wait for the child to exit before acknowledging a local withdrawal.
func (s *SFU) StopPush(session, participant uuid.UUID) {
	if v, ok := s.pushes.Load(session); ok {
		o := v.(*liveOrigin)
		if participant == uuid.Nil || o.host == participant {
			o.cancel()
			<-o.done
		}
	}
}

func pushArgs(port uint16) []string {
	return append(liveInputArgs(), "-map", "0:v:0", "-map", "0:a:0", "-c:v", "libx264", "-threads", "2", "-preset", "veryfast", "-tune", "zerolatency", "-pix_fmt", "yuv420p", "-vf", "scale=w='min(1280,iw)':h=-2", "-r", "25", "-g", "25", "-b:v", "1000k", "-maxrate", "1200k", "-bufsize", "1200k", "-c:a", "aac", "-b:a", "96k", "-rw_timeout", "3000000", "-f", "flv", fmt.Sprintf("rtmp://127.0.0.1:%d/relay/program", port))
}
