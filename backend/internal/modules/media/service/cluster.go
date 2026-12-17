package service

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
)

// ConfigureNode runs before serving requests. Empty node ID retains embedded
// mode. Affinity routing must deliver all requests of a session to its owner.
func (s *MediaServices) ConfigureNode(ctx context.Context) error {
	name := strings.TrimSpace(os.Getenv("MEDIA_NODE_ID"))
	routes, routeErr := parseNodeRoutes(name, os.Getenv("MEDIA_NODE_ROUTES"), os.Getenv("MEDIA_NODE_TLS_CA") != "")
	if routeErr != nil {
		return routeErr
	}
	mesh, err := loadMesh(name, routes)
	if err != nil {
		return err
	}
	issuer, err := loadMemberIssuer(os.Getenv("MEDIA_MEMBERSHIP_SIGNER_FILE"))
	if err != nil {
		return err
	}
	s.atControl, err = loadATControl()
	if err != nil {
		return err
	}
	s.issuer = issuer
	if name == "" {
		return s.configureInbound()
	}
	region := strings.TrimSpace(os.Getenv("MEDIA_NODE_REGION"))
	capacity, err := strconv.Atoi(os.Getenv("MEDIA_NODE_CAPACITY"))
	if region == "" || err != nil || capacity < 1 || capacity > 100000 {
		return errors.New("invalid media node region or capacity")
	}
	node, err := s.store.RegisterInstance(ctx, name, region, capacity)
	if err != nil {
		return err
	}
	s.node = node.ID
	s.routes = routes
	s.mesh = mesh
	s.sfu.RequireLeases()
	return s.configureInbound()
}
func (s *MediaServices) Clustered() bool { return s.node != uuid.Nil }

func (s *MediaServices) BeginShutdown() { s.stopping.Store(true) }

func (s *MediaServices) localEpoch(ctx context.Context, id uuid.UUID) (int64, error) {
	if s.stopping.Load() {
		return 0, mediaerr.New(mediaerr.CodeConflict, "node shutting down")
	}
	if !s.Clustered() {
		return 0, nil
	}
	owner, err := s.EnsurePlacement(ctx, id)
	if err != nil || owner.Node.ID != s.node {
		return 0, mediaerr.New(mediaerr.CodeConflict, "room is unavailable on this node, refresh placement")
	}
	// Serialize admission with retirement. A same-node successor can start
	// only after the heartbeat has disconnected the old generation.
	lock := &s.epochLocks[id[0]%64]
	lock.Lock()
	defer lock.Unlock()
	if previous, ok := s.owned.Load(id); s.stopping.Load() || ok && previous != owner.Epoch {
		return 0, mediaerr.New(mediaerr.CodeConflict, "room ownership changing")
	}
	before := time.Now()
	ms, err := s.store.RemainingLease(ctx, id, s.node, owner.Epoch)
	until := before.Add(time.Duration(ms)*time.Millisecond - time.Second)
	if err != nil || !time.Now().Before(until) {
		return 0, mediaerr.New(mediaerr.CodeConflict, "placement renewal required")
	}
	s.owned.Store(id, owner.Epoch)
	s.sfu.RenewForwarding(id, owner.Epoch, until)
	return owner.Epoch, nil
}

// On database loss stop forwarding locally well before another process may
// acquire a timed-out lease. A drain refuses new rooms but keeps existing ones.
func (s *MediaServices) RunNode(ctx context.Context) {
	var listeners sync.WaitGroup
	defer listeners.Wait()
	if s.atControl != nil {
		listeners.Add(1)
		go func() { defer listeners.Done(); s.serveATControl(ctx) }()
	}
	if s.inbound != nil {
		listeners.Add(1)
		go func() { defer listeners.Done(); s.serveInbound(ctx) }()
	}
	if !s.Clustered() {
		return
	}
	var saves sync.WaitGroup
	defer saves.Wait()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			before := time.Now()
			pulse, stop := context.WithTimeout(ctx, 2*time.Second)
			owned, err := s.store.RenewInstance(pulse, s.node)
			stop()
			s.owned.Range(func(k, v any) bool {
				sid := k.(uuid.UUID)
				lock := &s.epochLocks[sid[0]%64]
				lock.Lock()
				defer lock.Unlock()
				if current, ok := s.owned.Load(sid); !ok || current != v || s.stopping.Load() {
					return true
				}
				if err == nil && owned[sid] == v.(int64) {
					s.sfu.RenewForwarding(sid, v.(int64), before.Add(14*time.Second))
				} else {
					// Ignore an assignment that raced the heartbeat snapshot.
					check, cancel := context.WithTimeout(ctx, time.Second)
					valid := err == nil && s.store.OwnsPlacement(check, sid, s.node, v.(int64))
					cancel()
					if !valid && s.owned.CompareAndDelete(k, v) {
						s.sfu.Fence(sid)
						s.connMu.Lock()
						for pid, c := range s.conns {
							if c.sessionID == sid && c.epoch == v.(int64) {
								if c.leaveTimer != nil {
									c.leaveTimer.Stop()
								}
								delete(s.conns, pid)
							}
						}
						s.connMu.Unlock()
						s.stopSessionBridges(sid)
						s.sfu.CloseSession(sid, "MEDIA_OWNER_CHANGED", "refresh room placement")
						snapshot := s.sfu.SessionRecorders(sid)
						for _, r := range snapshot {
							r.Pause(true)
						}
						// The spool remains private if the DB is unavailable.
						if len(snapshot) > 0 {
							saves.Add(1)
							go func() { defer saves.Done(); s.saveFenced(ctx, sid, snapshot) }()
						}
					}
				}
				return true
			})
		}
	}
}
func (s *MediaServices) StopNode(ctx context.Context) {
	s.BeginShutdown()
	if !s.Clustered() {
		return
	}
	s.owned.Range(func(k, v any) bool {
		id := k.(uuid.UUID)
		lock := &s.epochLocks[id[0]%64]
		lock.Lock()
		defer lock.Unlock()
		s.sfu.Fence(id)
		s.stopSessionBridges(id)
		s.sfu.CloseSession(id, "MEDIA_OWNER_CHANGED", "node shutting down")
		if sess, err := s.store.GetSession(ctx, id); err == nil {
			s.saveRecordingOnEnd(sess)
		}
		return true
	})
	s.saving.Wait()
	_ = s.store.SetNodeState(ctx, s.node, model.NodeStateOffline)
}

func (s *MediaServices) saveFenced(ctx context.Context, id uuid.UUID, snapshot map[engine.RoomKey]*engine.Recorder) {
	for {
		if sess, err := s.store.GetSession(ctx, id); err == nil {
			s.saveRecorders(sess, snapshot)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}
