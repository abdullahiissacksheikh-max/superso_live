// Package service is the Media Engine's business layer.
//
// One MediaServices value is the module's dependency-injection root. It owns
// the Media repository (Store), the Pion SFU, the event publisher (Realtime
// Hub adapter), the Auth identity directory, the participant-token signer and
// the in-memory connection registry. Admin and SDK handlers call the SAME
// service methods; the only difference between the two surfaces is how the
// Actor is resolved.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	realtimeEngine "superso.io/core/internal/modules/realtime/engine"
)

// MediaServices is the Media Engine service container.
type MediaServices struct {
	inbound        *inboundSIP
	atControl      *atControl
	issuer         *memberIssuer
	mesh           *ownerMesh
	routes         map[string]string
	node           uuid.UUID
	epochLocks     [64]sync.Mutex
	owned          sync.Map       // session UUID to placement epoch
	bridges        sync.Map       // connector ID to active bridge
	recordingLocks [64]sync.Mutex // serialize scope changes and capture lifecycle per session
	store          *repository.Store
	sfu            *engine.SFU
	// saving counts recordings of ended sessions still being stored.
	saving      sync.WaitGroup
	savingRooms sync.Map
	stopping    atomic.Bool
	events      Publisher
	bus         *bus
	users       UserDirectory
	tokens      *TokenSigner
	notif       NotificationSender  // F06 optional ring delivery
	aiSvc       aiservice.AIService // optional AI Gateway (per-project, nil = no AI)
	recordings  *MediaStorageIntegration

	// conns counts live signaling connections per participant (this process).
	connMu sync.Mutex
	conns  map[uuid.UUID]*connState

	// speaking start times, for total_spoke_sec accounting.
	speakMu    sync.Mutex
	speakSince map[uuid.UUID]time.Time

	now func() time.Time
}

type connState struct {
	epoch        int64
	sessionID    uuid.UUID
	total        int
	publishers   int
	pendingLeave bool        // last connection dropped; leave recorded when leaveTimer fires
	leaveTimer   *time.Timer // grace timer (see LeaveGrace)

	// Capacity reservations taken by PrepareConnection and consumed by
	// ConnectionOpened, so concurrent connects cannot overshoot the limits.
	reservedUntil    time.Time
	pubReservedUntil time.Time
}

// reservationTTL bounds a capacity reservation whose WebSocket upgrade
// never completes.
const reservationTTL = 15 * time.Second

// occupiesSeat reports whether the participant counts against the session's
// participant capacity (connected, reconnecting within grace, or reserved).
func (c *connState) occupiesSeat(now time.Time) bool {
	return c.total > 0 || c.pendingLeave || now.Before(c.reservedUntil)
}

// occupiesPublisherSlot reports whether the participant counts against the
// session's publisher capacity.
func (c *connState) occupiesPublisherSlot(now time.Time) bool {
	return c.publishers > 0 || now.Before(c.pubReservedUntil)
}

// sessionLoadLocked counts participants and publishers occupying capacity in
// a session. It also drops expired, connection-less reservations.
// Caller holds connMu.
func (s *MediaServices) sessionLoadLocked(sessionID uuid.UUID, now time.Time) (participants, publishers int) {
	for id, c := range s.conns {
		if c.sessionID != sessionID {
			continue
		}
		if !c.occupiesSeat(now) {
			if c.total <= 0 && c.leaveTimer == nil {
				delete(s.conns, id)
			}
			continue
		}
		participants++
		if c.occupiesPublisherSlot(now) {
			publishers++
		}
	}
	return participants, publishers
}

// NewMediaServices builds the Media Engine. secret is the platform JWT secret;
// participant tokens are signed with a key derived from it (domain separated).
// network configures the SFU's ICE transport.
func NewMediaServices(db *database.DB, secret string, network engine.NetworkConfig) (*MediaServices, error) {
	s := &MediaServices{
		store:      repository.New(db),
		events:     noopPublisher{},
		bus:        newBus(),
		tokens:     NewTokenSigner(secret),
		conns:      map[uuid.UUID]*connState{},
		speakSince: map[uuid.UUID]time.Time{},
		now:        func() time.Time { return time.Now().UTC() },
	}
	sfu, err := engine.NewSFU(nil, network)
	if err != nil {
		return nil, fmt.Errorf("media: sfu: %w", err)
	}
	s.sfu = sfu
	sfu.SetHooks(&sfuHooks{s: s})
	return s, nil
}

// SetHub wires the platform Realtime Hub as the event transport.
func (s *MediaServices) SetHub(hub *realtimeEngine.Hub) {
	if hub == nil {
		s.events = noopPublisher{}
		return
	}
	s.events = &hubPublisher{hub: hub}
}

// SetPublisher replaces the event transport (tests use a recorder).
func (s *MediaServices) SetPublisher(p Publisher) {
	if p == nil {
		p = noopPublisher{}
	}
	s.events = p
}

// SetRecordingStorage enables playback of recordings held by the Storage Engine.
func (s *MediaServices) SetRecordingStorage(m *MediaStorageIntegration) { s.recordings = m }

// Recordings returns the recording storage, or nil when none is wired.
func (s *MediaServices) Recordings() *MediaStorageIntegration { return s.recordings }

// SetAIService wires the platform AI Gateway for per-project AI processing.
// When nil, AI job processing falls back to the stub error path.
func (s *MediaServices) SetAIService(svc aiservice.AIService) { s.aiSvc = svc }

// SetUserDirectory wires the Auth module as the identity source of truth.
func (s *MediaServices) SetUserDirectory(dir UserDirectory) { s.users = dir }

// SFU exposes the engine to the signaling transport.
func (s *MediaServices) SFU() *engine.SFU { return s.sfu }

// Tokens exposes the participant token signer.
func (s *MediaServices) Tokens() *TokenSigner { return s.tokens }

// Reconcile repairs state after a process start: SFU state lived in memory,
// so no participant can still be connected and no track still flowing.
func (s *MediaServices) Reconcile(ctx context.Context) error {
	if err := s.store.ReconcileConnectors(ctx, uuid.Nil); err != nil {
		return err
	}
	n, err := s.store.MarkAllConnectedLeft(ctx)
	if err != nil {
		return err
	}
	if err := s.store.CloseOpenTracks(ctx); err != nil {
		return err
	}
	if n > 0 {
		slog.Info("media: startup reconciliation — stale connections marked left", "participants", n)
	}
	return nil
}

// ── lookups used by the transport layer (tenant scoping) ─────────────────────

// SessionInProject returns a session only if it belongs to projectID;
// otherwise MEDIA_SESSION_NOT_FOUND (never a 403 existence oracle).
func (s *MediaServices) SessionInProject(ctx context.Context, projectID, sessionID uuid.UUID) (*model.LiveSession, error) {
	sess, err := s.store.GetSessionInProject(ctx, sessionID, projectID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.ErrSessionNotFound
		}
		return nil, mediaerr.Wrap(err, "load session")
	}
	return sess, nil
}

// ParticipantInSession returns a participant only if it belongs to sessionID.
func (s *MediaServices) ParticipantInSession(ctx context.Context, sessionID, participantID uuid.UUID) (*model.LiveParticipant, error) {
	p, err := s.store.GetParticipantInSession(ctx, sessionID, participantID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, mediaerr.ErrParticipantNotFound
		}
		return nil, mediaerr.Wrap(err, "load participant")
	}
	return p, nil
}

// ParticipantByUser returns a user's participant row in a session (nil if none).
func (s *MediaServices) ParticipantByUser(ctx context.Context, sessionID, userID uuid.UUID) (*model.LiveParticipant, error) {
	p, err := s.store.GetParticipantByUser(ctx, sessionID, userID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, nil
		}
		return nil, mediaerr.Wrap(err, "load participant")
	}
	return p, nil
}

// internal wraps a repository error as MEDIA_INTERNAL (or maps not-found).
func internal(err error, msg string) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*mediaerr.Error); ok {
		return err
	}
	return mediaerr.Wrap(err, msg)
}

// warn logs a failed best-effort write (observability rows, counters,
// telemetry). These never fail the user-facing operation, but are never
// silently dropped either.
func warn(op string, err error) {
	if err != nil {
		slog.Warn("media: background write failed", "op", op, "error", err)
	}
}

// bg returns a context for background work that must outlive a request.
func bg() context.Context { return context.Background() }

func strPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func boolPtr(v bool) *bool { return &v }

func timePtr(t time.Time) *time.Time { return &t }
