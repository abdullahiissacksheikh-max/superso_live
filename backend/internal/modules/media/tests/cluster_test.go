package tests

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	"superso.io/core/internal/modules/media/service"
	"sync"
	"testing"
	"time"
)

func TestRegionalOwnerAdmissionAndFailover(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	ctx := context.Background()
	region := "test-" + uuid.NewString()
	t.Setenv("MEDIA_NODE_CAPACITY", "1")
	node := func(name, location string) *service.MediaServices {
		s, err := service.NewMediaServices(e.db, testJWTSecret, engine.NetworkConfig{IncludeLoopback: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("MEDIA_NODE_ID", name)
		t.Setenv("MEDIA_NODE_REGION", location)
		if err := s.ConfigureNode(ctx); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.StopNode(ctx) })
		return s
	}
	first := node("one", region)
	second := node("two", region)
	_ = node("foreign", region+"-other")
	makeSession := func() uuid.UUID {
		s := createLiveSession(t, e, a, host, nil)
		if _, err := e.db.ExecContext(ctx, "UPDATE live_sessions SET preferred_region=$1 WHERE id=$2", region, s.ID); err != nil {
			t.Fatal(err)
		}
		return s.ID
	}
	id := makeSession()
	joined := mustJoin(t, e, a, id, host, nil)
	var group sync.WaitGroup
	for i := 0; i < 10; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			res, err := second.EnsurePlacement(ctx, id)
			if err != nil || res.Epoch != 1 || res.Node.Region != region {
				t.Errorf("concurrent assignment: %v %v", res, err)
			}
		}()
	}
	group.Wait()
	orig, err := first.EnsurePlacement(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	input := service.ConnectInput{ProjectID: a.ProjectID, SessionID: id, Role: engine.RoleSubscriber, ParticipantToken: joined.Token}
	plan, err := first.PrepareConnection(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.PrepareConnection(ctx, input); err == nil {
		t.Fatal("non-owner admitted")
	}
	other := makeSession()
	busy, err := second.EnsurePlacement(ctx, other)
	if err != nil || busy.Node.ID == orig.Node.ID {
		t.Fatal("capacity not accounted", err)
	}
	if _, err := first.EnsurePlacement(ctx, makeSession()); !errors.Is(err, repository.ErrNoAvailableNode) {
		t.Fatal("cross-region fallback or capacity overrun", err)
	}
	if err := second.ActiveRepository().EndPlacement(ctx, other); err != nil {
		t.Fatal(err)
	}
	if err := first.ConnectionOpened(ctx, plan, engine.RoleSubscriber); err != nil {
		t.Fatal(err)
	}
	source, key, err := first.CreateRtmpSource(ctx, id, a.ProjectID, "failover")
	if err != nil {
		t.Fatal(err)
	}
	old := uuid.New()
	hash := first.HashStreamKey(key)
	if err = first.ActiveRepository().ClaimRtmpPublisher(ctx, source.ID, old, hash); err != nil {
		t.Fatal(err)
	}
	// Model a dead owner without waiting on wall time.
	if _, err := e.db.ExecContext(ctx, "UPDATE media_nodes SET last_seen_at=NOW()-interval '1 minute' WHERE id=$1", orig.Node.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.ExecContext(ctx, "UPDATE live_placements SET lease_expires_at=NOW()-interval '1 second' WHERE id=$1", orig.Placement.ID); err != nil {
		t.Fatal(err)
	}
	next, err := second.EnsurePlacement(ctx, id)
	if err != nil || next.Epoch != 2 || next.Node.ID != busy.Node.ID {
		t.Fatalf("failover: %+v %v", next, err)
	}
	if p, err := second.ParticipantInSession(ctx, id, joined.Participant.ID); err != nil || p.Status != model.ParticipantStatusLeft {
		t.Fatal("old participant still joined", err)
	}
	if err := first.ConnectionOpened(ctx, plan, engine.RoleSubscriber); err == nil {
		t.Fatal("stale upgrade admitted")
	}
	if err = second.ActiveRepository().ClaimRtmpPublisher(ctx, source.ID, uuid.New(), hash); err != nil {
		t.Fatal("stale publisher blocked reconnect", err)
	}
	if err = first.ActiveRepository().PublisherTransition(ctx, source.ID, old, model.RtmpStateEnded); err == nil {
		t.Fatal("old publisher closed new attempt")
	}
	fresh, err := second.PrepareConnection(ctx, input)
	if err != nil || fresh.Epoch != 2 {
		t.Fatal("new owner refused", err)
	}
	if err := second.ConnectionOpened(ctx, fresh, engine.RoleSubscriber); err != nil {
		t.Fatal(err)
	}
	first.ConnectionClosed(id, joined.Participant.ID, engine.RoleSubscriber, "MEDIA_OWNER_CHANGED", plan.Epoch)
	left := model.ParticipantStatusLeft
	if _, err := first.ActiveRepository().UpdateConnection(ctx, id, joined.Participant.ID, orig.Node.ID, orig.Epoch, repository.ParticipantUpdate{Status: &left}); err == nil {
		t.Fatal("stale grace callback accepted")
	}
	if p, err := second.ParticipantInSession(ctx, id, joined.Participant.ID); err != nil || p.Status != model.ParticipantStatusJoined {
		t.Fatal("successor stay closed", err)
	}
	if err := second.ActiveRepository().SetNodeState(ctx, next.Node.ID, model.NodeStateDraining); err != nil {
		t.Fatal(err)
	}
	held, err := second.EnsurePlacement(ctx, id)
	if err != nil || held.Epoch != 2 {
		t.Fatal("drain displaced live room", err)
	}
}

func TestStayReplayAccounting(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "host")
	s := createLiveSession(t, e, a, host, nil)
	j := mustJoin(t, e, a, s.ID, host, nil)
	ctx := context.Background()
	store := e.svcs.ActiveRepository()
	seed := func() {
		if _, err := e.db.ExecContext(ctx, `UPDATE live_participants SET status='joined',connection_state='connected',joined_at=now()-interval '90 seconds',transport_seen_at=now()-interval '30 seconds',last_seen_at=now() WHERE id=$1`, j.Participant.ID); err != nil {
			t.Fatal(err)
		}
	}
	seed()
	p, err := store.GetParticipantInSession(ctx, s.ID, j.Participant.ID)
	if err != nil {
		t.Fatal(err)
	}
	disconnected := "disconnected"
	duration := 90
	left := model.ParticipantStatusLeft
	update := repository.ParticipantUpdate{Status: &left, ConnectionState: &disconnected, AddDurationSec: &duration}
	results := make(chan error, 12)
	for range 12 {
		go func() { _, err := store.FinishStay(ctx, p, uuid.Nil, 0, update); results <- err }()
	}
	wins := 0
	for range 12 {
		if err := <-results; err == nil {
			wins++
		} else if !errors.Is(err, repository.ErrNotFound) {
			t.Fatal(err)
		}
	}
	if wins != 1 {
		t.Fatal("incorrect departure count", wins)
	}
	seed()
	if _, err = store.FinishStay(ctx, p, uuid.Nil, 0, update); err == nil {
		t.Fatal("replayed old stay")
	}
	muted := false
	if _, err := store.UpdateParticipant(ctx, s.ID, p.ID, repository.ParticipantUpdate{MicrophoneEnabled: &muted}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := e.svcs.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var total int
	if err := e.db.QueryRowContext(ctx, "SELECT sum(total_duration_sec) FROM live_usage WHERE project_id=$1", a.ProjectID).Scan(&total); err != nil || total != 150 {
		t.Fatal("expected 90 seconds plus 60 observed seconds", total, err)
	}
}

func TestTransportObservation(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "host")
	s := createLiveSession(t, e, a, host, nil)
	j := mustJoin(t, e, a, s.ID, host, nil)
	peer := dialSignal(t, e, a, s.ID, "subscriber", j.Token)
	defer peer.close()
	if _, err := e.db.Exec("UPDATE live_participants SET transport_seen_at=NULL WHERE id=$1", j.Participant.ID); err != nil {
		t.Fatal(err)
	}
	peer.send(map[string]any{"type": "ping"})
	waitFor(t, 3*time.Second, "transport observation", func() bool {
		var seen bool
		return e.db.QueryRow("SELECT transport_seen_at IS NOT NULL FROM live_participants WHERE id=$1", j.Participant.ID).Scan(&seen) == nil && seen
	})
}

// A paused instance can lose its lease and then be selected again. The
// predecessor's delayed close must not consume a successor's live seat.
func TestRegionalSameProcessReadmission(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	sess := createLiveSession(t, e, a, host, nil)
	joined := mustJoin(t, e, a, sess.ID, host, nil)
	region := "recovery-" + uuid.NewString()
	t.Setenv("MEDIA_NODE_ID", "returning")
	t.Setenv("MEDIA_NODE_REGION", region)
	t.Setenv("MEDIA_NODE_CAPACITY", "1")
	ctx := context.Background()
	svc, err := service.NewMediaServices(e.db, testJWTSecret, engine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.ConfigureNode(ctx); err != nil {
		t.Fatal(err)
	}
	defer svc.StopNode(ctx)
	if _, err = e.db.Exec("UPDATE live_sessions SET preferred_region=$1 WHERE id=$2", region, sess.ID); err != nil {
		t.Fatal(err)
	}
	input := service.ConnectInput{ProjectID: a.ProjectID, SessionID: sess.ID, Role: engine.RoleSubscriber, ParticipantToken: joined.Token}
	first, err := svc.PrepareConnection(ctx, input)
	if err != nil || first.Epoch != 1 {
		t.Fatal("initial placement", err)
	}
	if err = svc.ConnectionOpened(ctx, first, input.Role); err != nil {
		t.Fatal(err)
	}
	if _, err = e.db.Exec("UPDATE live_placements SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE session_id=$1", sess.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.PrepareConnection(ctx, input); err == nil {
		t.Fatal("reused stale generation")
	}
	pulse, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); svc.RunNode(pulse) }()
	defer func() { cancel(); <-done }()
	waitFor(t, 5*time.Second, "heartbeat fenced expired generation", func() bool { return !svc.SFU().ForwardingAllowed(sess.ID) })
	second, err := svc.PrepareConnection(ctx, input)
	if err != nil || second.Epoch != 2 {
		t.Fatal("new lease", err)
	}
	if err = svc.ConnectionOpened(ctx, second, input.Role); err != nil {
		t.Fatal(err)
	}
	svc.ConnectionClosed(sess.ID, joined.Participant.ID, input.Role, "MEDIA_LEFT", first.Epoch)
	if p, err := svc.ParticipantInSession(ctx, sess.ID, joined.Participant.ID); err != nil || p.Status != model.ParticipantStatusJoined {
		t.Fatal("late close ended successor", err)
	}
	svc.ConnectionClosed(sess.ID, joined.Participant.ID, input.Role, "MEDIA_LEFT", second.Epoch)
	if p, err := svc.ParticipantInSession(ctx, sess.ID, joined.Participant.ID); err != nil || p.Status != model.ParticipantStatusLeft {
		t.Fatal("current close lost", err)
	}
}
