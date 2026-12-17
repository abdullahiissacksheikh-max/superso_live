package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// RtmpState is the lifecycle state of an RTMP ingest source.
type RtmpState string

const (
	RtmpStateIdle       RtmpState = "idle"
	RtmpStateConnecting RtmpState = "connecting"
	RtmpStateLive       RtmpState = "live"
	RtmpStateEnded      RtmpState = "ended"
	RtmpStateError      RtmpState = "error"
)

// LiveRtmpSource is a registered external RTMP ingest source for a session.
// StreamKeyHash is SHA-256 of the plaintext key; the plaintext is never stored.
type LiveRtmpSource struct {
	ID              uuid.UUID       `db:"id"               json:"id"`
	SessionID       uuid.UUID       `db:"session_id"       json:"session_id"`
	ProjectID       uuid.UUID       `db:"project_id"       json:"project_id"`
	Name            string          `db:"name"             json:"name"`
	StreamKeyHash   string          `db:"stream_key_hash"  json:"-"`
	StreamKeyPrefix string          `db:"stream_key_prefix" json:"stream_key_prefix"`
	State           RtmpState       `db:"state"            json:"state"`
	IngestURL       *string         `db:"ingest_url"       json:"ingest_url,omitempty"`
	Metadata        json.RawMessage `db:"metadata"         json:"metadata"`
	CreatedAt       time.Time       `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at"       json:"updated_at"`
}
