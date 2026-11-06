package service

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// Event is a published Media event (as delivered to local subscribers).
type Event struct {
	ProjectID uuid.UUID              `json:"project_id"`
	SessionID uuid.UUID              `json:"session_id"`
	Event     string                 `json:"event"`
	Data      map[string]interface{} `json:"data"`
	At        time.Time              `json:"at"`
}

// bus fans Media events out to in-process subscribers (the dashboard's
// Server-Sent Events stream). The Realtime Hub remains the transport for
// SDK clients; the bus only serves admin streams of this instance.
type bus struct {
	mu   sync.RWMutex
	subs map[*subscription]struct{}
}

type subscription struct {
	projectID uuid.UUID
	sessionID uuid.UUID // uuid.Nil = every session of the project
	ch        chan Event
}

func newBus() *bus { return &bus{subs: map[*subscription]struct{}{}} }

func (b *bus) publish(e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for s := range b.subs {
		if s.projectID != e.ProjectID || (s.sessionID != uuid.Nil && s.sessionID != e.SessionID) {
			continue
		}
		select {
		case s.ch <- e:
		default: // slow consumer: drop rather than block publishers
		}
	}
}

// Subscribe streams a project's (or one session's) events. cancel must be
// called when the consumer goes away.
func (s *MediaServices) Subscribe(projectID, sessionID uuid.UUID) (<-chan Event, func()) {
	sub := &subscription{projectID: projectID, sessionID: sessionID, ch: make(chan Event, 256)}
	s.bus.mu.Lock()
	s.bus.subs[sub] = struct{}{}
	s.bus.mu.Unlock()
	var once sync.Once
	return sub.ch, func() {
		once.Do(func() {
			s.bus.mu.Lock()
			delete(s.bus.subs, sub)
			s.bus.mu.Unlock()
		})
	}
}
