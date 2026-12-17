package service

import (
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"testing"
)

func TestDeferredRecordingOwnership(t *testing.T) {
	sfu, err := engine.NewSFU(nil, engine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	s := &MediaServices{sfu: sfu}
	session := &model.LiveSession{ID: uuid.New()}
	key := engine.RoomKey{SessionID: session.ID}
	start := func() *engine.Recorder {
		r, e := sfu.StartRecording(key, t.TempDir(), func(uuid.UUID) (engine.CaptureScope, error) { return 0, nil })
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	start()
	snapshot := sfu.SessionRecorders(session.ID)
	sfu.StopRecording(key)
	current := start()
	defer sfu.StopRecording(key)
	s.saveRecorders(session, snapshot)
	s.saving.Wait()
	if sfu.Recording(key) != current {
		t.Fatal("delayed cleanup consumed successor recording")
	}
}
