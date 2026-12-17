package engine

import (
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestLeaseEpochFencesDelayedPeers(t *testing.T) {
	var s SFU
	s.RequireLeases()
	sid := uuid.New()
	room := newRoom(&s, RoomKey{SessionID: sid}, uuid.New())
	join := func(epoch int64, want bool) {
		t.Helper()
		closed := false
		c := &Conn{ID: uuid.New(), ParticipantID: uuid.New(), Epoch: epoch, Role: RoleSubscriber}
		got := room.Join(c, func(code, _ string) { closed = code == "MEDIA_OWNER_CHANGED" })
		if got != want || closed == want {
			t.Fatalf("epoch %d got %v closed=%v", epoch, got, closed)
		}
	}
	join(1, false)
	s.RenewForwarding(sid, 1, time.Now().Add(time.Minute))
	join(1, true)
	s.Fence(sid)
	join(1, false)
	s.RenewForwarding(sid, 2, time.Now().Add(time.Minute))
	if s.forwardingEpoch(sid, 1) {
		t.Fatal("old publisher resumed")
	}
	join(1, false)
	join(2, false) // previous subscriber has not left
	room.conns = map[uuid.UUID]*Conn{}
	join(2, true)
	s.RenewForwarding(sid, 2, time.Now().Add(-time.Second))
	join(2, false)
}
