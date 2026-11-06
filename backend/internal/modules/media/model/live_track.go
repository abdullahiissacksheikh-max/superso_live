package model

import (
	"time"

	"github.com/google/uuid"
)

// TrackKind is the media type of a track.
type TrackKind string

const (
	TrackKindAudio TrackKind = "audio"
	TrackKindVideo TrackKind = "video"
)

// TrackSource is the capture origin of a track.
type TrackSource string

const (
	TrackSourceCamera     TrackSource = "camera"
	TrackSourceMicrophone TrackSource = "microphone"
	TrackSourceScreen     TrackSource = "screen"
	TrackSourceUnknown    TrackSource = "unknown"
)

// LiveTrack records metadata for one published media track.
// Rows are created at leave time (derived from publisher flags) or via
// the telemetry push endpoint for real-time accuracy.
type LiveTrack struct {
	ID            uuid.UUID `db:"id"             json:"id"`
	SessionID     uuid.UUID `db:"session_id"     json:"session_id"`
	ProjectID     uuid.UUID `db:"project_id"     json:"project_id"`
	ParticipantID uuid.UUID `db:"participant_id" json:"participant_id"`

	// Track identity
	TrackID string      `db:"track_id" json:"track_id"`
	Kind    TrackKind   `db:"kind"     json:"kind"`
	Source  TrackSource `db:"source"   json:"source"`

	// Codec & encoding
	Codec *string `db:"codec" json:"codec,omitempty"` // VP8, VP9, H264, AV1, OPUS, G711
	SSRC  *int64  `db:"ssrc"  json:"ssrc,omitempty"`
	RID   *string `db:"rid"   json:"rid,omitempty"`
	MID   *string `db:"mid"   json:"mid,omitempty"`

	// State
	Muted   bool `db:"muted"   json:"muted"`
	Enabled bool `db:"enabled" json:"enabled"`

	// Metrics (last known values)
	BitrateKbps   *int  `db:"bitrate_kbps"   json:"bitrate_kbps,omitempty"`
	Width         *int  `db:"width"          json:"width,omitempty"`
	Height        *int  `db:"height"         json:"height,omitempty"`
	FPS           *int  `db:"fps"            json:"fps,omitempty"`
	KeyframeCount int   `db:"keyframe_count" json:"keyframe_count"`
	PacketsSent   int64 `db:"packets_sent"  json:"packets_sent"`
	BytesSent     int64 `db:"bytes_sent"    json:"bytes_sent"`

	// Lifetime
	StartedAt   time.Time  `db:"started_at"  json:"started_at"`
	EndedAt     *time.Time `db:"ended_at"    json:"ended_at,omitempty"`
	DurationSec int        `db:"duration_sec" json:"duration_sec"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
