package model

import (
	"time"

	"github.com/google/uuid"
)

// LiveUsage aggregates per-project daily media usage.
type LiveUsage struct {
	ID        uuid.UUID `db:"id"         json:"id"`
	ProjectID uuid.UUID `db:"project_id" json:"project_id"`
	Date      time.Time `db:"date"       json:"date"`

	// Session-level totals
	TotalSessions    int64 `db:"total_sessions"     json:"total_sessions"`
	TotalDurationSec int64 `db:"total_duration_sec" json:"total_duration_sec"`

	// Publisher / participant model (replaces broadcaster/viewer)
	TotalPublishers            int64 `db:"total_publishers"              json:"total_publishers"`
	TotalParticipants          int64 `db:"total_participants"            json:"total_participants"`
	PeakConcurrentPublishers   int   `db:"peak_concurrent_publishers"    json:"peak_concurrent_publishers"`
	PeakConcurrentParticipants int   `db:"peak_concurrent_participants"  json:"peak_concurrent_participants"`

	// Network
	TotalBandwidthBytes int64 `db:"total_bandwidth_bytes" json:"total_bandwidth_bytes"`

	// Health
	TotalErrors          int64 `db:"total_errors"           json:"total_errors"`
	TotalDroppedPackets  int64 `db:"total_dropped_packets"  json:"total_dropped_packets"` // F03/F07

	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
