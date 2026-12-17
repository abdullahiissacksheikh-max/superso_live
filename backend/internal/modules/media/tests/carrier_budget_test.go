package tests

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// This is a direct repository rehearsal. It never invokes DialOut, loads
// credentials or makes an outbound carrier request.
func TestCarrierBudgetAtomic(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	other := createLiveSession(t, e, b, newUser(t, e, b, "Other"), nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	create := func(project, session uuid.UUID) (*model.LiveSipLeg, error) {
		return repository.New(e.db).CreateSipLeg(ctx, &model.LiveSipLeg{ProjectID: project, SessionID: session, CarrierProvider: "africastalking", Direction: model.SipDirectionOutbound, State: model.SipLegStateDialing, PhoneNumber: "+12025550111"})
	}
	if _, err := create(a.ProjectID, other.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal("cross-project leg", err)
	}
	session := createLiveSession(t, e, a, host, nil)
	race := func(ids []uuid.UUID, n, want int) []*model.LiveSipLeg {
		t.Helper()
		start := make(chan struct{})
		out := make(chan *model.LiveSipLeg, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(sid uuid.UUID) {
				defer wg.Done()
				<-start
				leg, err := create(a.ProjectID, sid)
				if err == nil {
					out <- leg
				} else if !errors.Is(err, repository.ErrCarrierBudget) {
					t.Errorf("reservation error %v", err)
				}
			}(ids[i%len(ids)])
		}
		close(start)
		wg.Wait()
		close(out)
		if len(out) != want {
			t.Fatalf("reserved %d want %d", len(out), want)
		}
		var legs []*model.LiveSipLeg
		for leg := range out {
			legs = append(legs, leg)
		}
		return legs
	}
	first := race([]uuid.UUID{session.ID}, 16, 5)[0]
	repo := repository.New(e.db)
	ref := uuid.NewString()
	if err := repo.SetSipLegCarrierRef(ctx, first.ID, ref); err != nil {
		t.Fatal(err)
	}
	event := func(kind, reference string) {
		t.Helper()
		if err := e.svcs.HandleSipWebhook(ctx, first.ID, kind, reference); err != nil {
			t.Fatal(err)
		}
	}
	event("ringing", ref)
	ringing, err := repo.GetSipLeg(ctx, first.ID)
	if err != nil || ringing.State != model.SipLegStateRinging {
		t.Fatal("ringing", err)
	}
	event("ringing", ref)
	event("ended", uuid.NewString())
	same, err := repo.GetSipLeg(ctx, first.ID)
	if err != nil || !same.UpdatedAt.Equal(ringing.UpdatedAt) {
		t.Fatal("duplicate or foreign callback modified leg", err)
	}
	event("answered", ref)
	// Carrier metadata refreshes must not restart or extend a connected call.
	mustExec(t, e, `UPDATE live_sip_legs SET updated_at=clock_timestamp()-interval '2 hours',
 metadata=metadata||jsonb_build_object('connected_at',clock_timestamp()-interval '2 seconds') WHERE id=$1`, first.ID)
	event("ended", ref)
	var ms int64
	if err := e.db.QueryRowContext(ctx, `SELECT (metadata->>'connected_ms')::bigint FROM live_sip_legs WHERE id=$1`, first.ID).Scan(&ms); err != nil || ms < 1900 || ms > 60000 {
		t.Fatal("connected call duration", ms, err)
	}
	end, err := repo.GetSipLeg(ctx, first.ID)
	if err != nil || end.State != model.SipLegStateEnded {
		t.Fatal("terminal", err)
	}
	event("answered", ref)
	event("failed", ref)
	if err = repo.SetSipLegCarrierRef(ctx, first.ID, uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	same, err = repo.GetSipLeg(ctx, first.ID)
	if err != nil || same.State != end.State || !same.UpdatedAt.Equal(end.UpdatedAt) || same.CarrierRef == nil || *same.CarrierRef != ref {
		t.Fatal("late callback changed terminal leg", err)
	}
	race([]uuid.UUID{session.ID}, 4, 0)
	ids := []uuid.UUID{}
	for i := 0; i < 7; i++ {
		ids = append(ids, createLiveSession(t, e, a, host, nil).ID)
	}
	race(ids, 42, 25)
	foreign, err := create(b.ProjectID, other.ID)
	if err != nil {
		t.Fatal("independent tenant", err)
	}
	if err = repo.SetSipLegCarrierRef(ctx, foreign.ID, ref); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.GetSipLegByCarrierRef(ctx, ref); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal("ambiguous carrier reference resolved", err)
	}
	winners := make(chan model.SipLegState, 12)
	var callbacks sync.WaitGroup
	for i := 0; i < 12; i++ {
		callbacks.Add(1)
		go func(n int) {
			defer callbacks.Done()
			state := model.SipLegStateEnded
			if n%2 != 0 {
				state = model.SipLegStateFailed
			}
			if _, e := repo.UpdateSipLegState(ctx, foreign.ID, state, &ref); e == nil {
				winners <- state
			} else if !errors.Is(e, repository.ErrNotFound) {
				t.Errorf("terminal error %v", e)
			}
		}(i)
	}
	callbacks.Wait()
	if len(winners) != 1 {
		t.Fatalf("terminal transitions %d", len(winners))
	}
	mustExec(t, e, "UPDATE live_sip_legs SET created_at=clock_timestamp()-interval '61 minutes' WHERE id=$1", first.ID)
	race([]uuid.UUID{session.ID}, 8, 1)
	per, total, err := repo.CountCarrierLegs(ctx, a.ProjectID, session.ID, time.Now().Add(-time.Hour))
	if err != nil || per != 5 || total != 30 {
		t.Fatal("rolling caps", per, total, err)
	}
}
