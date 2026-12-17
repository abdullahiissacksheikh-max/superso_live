package service

import (
	"context"
	"log/slog"
	"strconv"
	realtime "superso.io/core/internal/modules/realtime/engine"
	"time"

	"superso.io/core/internal/modules/media/repository"
)

// RunWorkerEvents connects the durable worker queue to dashboard and session
// transports. Receivers refresh job details via scoped REST.
func (s *MediaServices) RunWorkerEvents(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			poll, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := s.store.DrainWorkerEvents(poll, s.node, func(e repository.WorkerEvent) error {
				event := EvJobStateChanged
				data := map[string]any{"event_id": "worker:" + strconv.FormatInt(e.Sequence, 10), "job_id": e.Job, "job_type": e.Kind, "state": e.State, "retry_count": e.Retry, "progress_pct": nil}
				switch e.State {
				case "done":
					event = EvJobDone
					data["result_ref"] = nil
				case "failed":
					event = EvJobFailed
					data["error_message"] = nil
				}
				if h, ok := s.events.(*hubPublisher); ok {
					data["session_id"] = e.Session
					if err := h.hub.BroadcastMediaAndWait(poll, realtime.BroadcastRequest{ProjectID: e.Project, Channel: Channel(e.Session), Event: event, Data: data}); err != nil {
						return err
					}
					s.bus.publish(Event{ProjectID: e.Project, SessionID: e.Session, Event: event, Data: data, At: s.now()})
				} else {
					s.emit(e.Project, e.Session, event, data)
				}
				return nil
			})
			cancel()
			if err != nil && ctx.Err() == nil {
				slog.Warn("media: worker event dispatch failed", "error", err)
			}
		}
	}
}
