package engine

import (
	"github.com/google/uuid"
	"testing"
)

func TestCaptureScopeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want CaptureScope
	}{
		{`["audio"]`, CaptureAudio}, {`["video"]`, CaptureCamera}, {`["screen"]`, CaptureScreen}, {`["camera","screen"]`, CaptureCamera | CaptureScreen}, {`[]`, CaptureCamera | CaptureAudio},
	} {
		got, err := ParseCaptureScope([]byte(tc.raw))
		if err != nil || got != tc.want {
			t.Fatalf("%s: %v %v", tc.raw, got, err)
		}
	}
	for _, bad := range []string{"null", `["all"]`, `["audio",1]`, `{}`} {
		if _, err := ParseCaptureScope([]byte(bad)); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	if captureBit("video", "unknown") != 0 || captureBit("audio", "camera") != 0 || captureBit("video", "screen") != CaptureScreen {
		t.Fatal("incorrect source selection")
	}
}
func TestConsentRevisionWinsOverDelayedGrant(t *testing.T) {
	id := uuid.New()
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	rec := &Recorder{consent: map[uuid.UUID]*consentState{}, segments: 3, allowed: func(uuid.UUID) (CaptureScope, error) {
		close(entered)
		<-release
		return CaptureCamera | CaptureAudio, nil
	}}
	go func() { rec.check(id, 0); close(done) }()
	<-entered
	rec.SetConsent(id, CaptureAudio)
	close(release)
	<-done
	c := rec.consent[id]
	if c.scope != CaptureAudio || c.discardUpTo[CaptureAudio] != 0 || c.discardUpTo[CaptureCamera] != 3 {
		t.Fatalf("scope change lost: %+v", c)
	}
	rec.Pause(true)
	rec.SetConsent(id, 0)
	rec.Pause(false)
	rec.SetConsent(id, CaptureAudio)
	if c.discardUpTo[CaptureAudio] != 3 {
		t.Fatal("regrant resurrected old audio")
	}
}
