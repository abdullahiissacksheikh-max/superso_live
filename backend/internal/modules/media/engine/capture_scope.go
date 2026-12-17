package engine

import (
	"encoding/json"
	"errors"
	"time"
)

// CaptureScope uses distinct bits so camera permission never implies screen.
type CaptureScope uint8

const (
	CaptureAudio CaptureScope = 1 << iota
	CaptureCamera
	CaptureScreen
)

func ParseCaptureScope(raw json.RawMessage) (CaptureScope, error) {
	var names []string
	if err := json.Unmarshal(raw, &names); err != nil || names == nil {
		return 0, errors.New("scope must be an array")
	}
	// Existing clients grant standard audio/video with an empty array.
	// Sharing a screen always requires an explicit grant.
	if len(names) == 0 {
		return CaptureAudio | CaptureCamera, nil
	}
	var mask CaptureScope
	for _, name := range names {
		switch name {
		case "live_audio", "live_camera", "sip_audio", "rtmp_push", "sip_inbound":
			continue // distribution is separate from recording
		case "audio":
			mask |= CaptureAudio
		case "video", "camera":
			mask |= CaptureCamera
		case "screen":
			mask |= CaptureScreen
		default:
			return 0, errors.New("unknown recording scope")
		}
	}
	return mask, nil
}

func captureBit(kind, source string) CaptureScope {
	switch {
	case kind == "audio" && source == SourceMicrophone:
		return CaptureAudio
	case kind == "video" && source == SourceCamera:
		return CaptureCamera
	case kind == "video" && source == SourceScreen:
		return CaptureScreen
	}
	return 0
}

// Pause is idempotent. Close all open sinks before acknowledging a pause.
// New segments retain original wall-clock offsets, including the gap.
func (rec *Recorder) Pause(paused bool) bool {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if rec.stopped {
		return false
	}
	if rec.paused == paused {
		return true
	}
	rec.paused = paused
	if paused {
		for t, sink := range rec.sinks {
			delete(rec.sinks, t)
			rec.finishLocked(sink)
		}
	} else {
		for _, c := range rec.consent {
			c.checked = time.Time{}
			c.scope = 0
			c.revision++
			c.checking = false
		}
	}
	return true
}
func (rec *Recorder) Status() (paused, partial bool) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return rec.paused, rec.partial
}
