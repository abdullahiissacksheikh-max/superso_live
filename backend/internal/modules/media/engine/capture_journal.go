package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// SegmentJournal labels a private scratch file. Recovery always constructs
// the actual file name from the journal entry's name, never from JSON.
type SegmentJournal struct {
	RecordedTrack
	Opened time.Time
}

func (rec *Recorder) journal(track RecordedTrack) error {
	now := time.Now()
	path := track.Path + ".json"
	track.Path = ""
	track.Offset = now.Sub(rec.started)
	data, err := json.Marshal(SegmentJournal{track, now})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".journal-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (s CaptureScope) Permits(t RecordedTrack) bool { return s&captureBit(t.Kind, t.Source) != 0 }
