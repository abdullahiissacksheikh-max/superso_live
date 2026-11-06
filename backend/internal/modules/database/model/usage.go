package model

import (
	"time"

	"github.com/google/uuid"
)

// UsageDaily tracks aggregated database usage metrics per project per day.
type UsageDaily struct {
	ID             uuid.UUID `json:"id"`
	ProjectID      uuid.UUID `json:"project_id"`
	Date           time.Time `json:"date"`
	Reads          int64     `json:"reads"`
	Writes         int64     `json:"writes"`
	Deletes        int64     `json:"deletes"`
	Queries        int64     `json:"queries"`
	BandwidthBytes int64     `json:"bandwidth_bytes"`
	StorageBytes   int64     `json:"storage_bytes"`
	Requests       int64     `json:"requests"`
	Errors         int64     `json:"errors"`
	TotalMs        int64     `json:"total_ms"`
	SDKRequests    int64     `json:"sdk_requests"`
	RESTRequests   int64     `json:"rest_requests"`
}

// AvgResponseMs computes average response time in milliseconds.
// Returns 0 if no requests have been recorded.
func (u *UsageDaily) AvgResponseMs() int64 {
	if u.Requests == 0 {
		return 0
	}
	return u.TotalMs / u.Requests
}

// Settings holds per-project database configuration.
type Settings struct {
	ID                   uuid.UUID `json:"id"`
	ProjectID            uuid.UUID `json:"project_id"`
	DefaultIDType        IDType    `json:"default_id_type"`
	MaxDocumentSizeKB    int       `json:"max_document_size_kb"`
	MaxCollectionSize    int       `json:"max_collection_size"`
	AuditEnabled         bool      `json:"audit_enabled"`
	HistoryEnabled       bool      `json:"history_enabled"`
	HistoryMaxVersions   int       `json:"history_max_versions"`
	RealtimeEnabled      bool      `json:"realtime_enabled"`
	OfflineEnabled       bool      `json:"offline_enabled"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// IDType controls how new document IDs are auto-generated.
type IDType string

const (
	IDTypeUUID       IDType = "uuid"
	IDTypeNanoID     IDType = "nanoid"
	IDTypeSlug       IDType = "slug"
	IDTypeSequential IDType = "sequential"
	IDTypeCustom     IDType = "custom"
)

// OverviewStats is the aggregate view returned by the Overview endpoint.
type OverviewStats struct {
	// Counts
	CollectionCount  int64 `json:"collection_count"`
	DocumentCount    int64 `json:"document_count"`
	IndexCount       int64 `json:"index_count"`
	ActiveIndexCount int64 `json:"active_index_count"`

	// Storage
	StorageBytes int64 `json:"storage_bytes"`

	// Today's activity
	ReadsToday     int64 `json:"reads_today"`
	WritesToday    int64 `json:"writes_today"`
	DeletesToday   int64 `json:"deletes_today"`
	RequestsToday  int64 `json:"requests_today"`
	BandwidthToday int64 `json:"bandwidth_today"`
	ErrorsToday    int64 `json:"errors_today"`

	// Performance
	AvgQueryMs   int64 `json:"avg_query_ms"`

	// Top collections (by document count)
	TopCollections []CollectionStat `json:"top_collections"`

	// 30-day trend
	DailyTrend []DailyPoint `json:"daily_trend"`
}

// CollectionStat is a summarised view of a single collection for the overview.
type CollectionStat struct {
	Path          string `json:"path"`
	Name          string `json:"name"`
	DocumentCount int64  `json:"document_count"`
	SizeBytes     int64  `json:"size_bytes"`
}

// DailyPoint is a single data point in the 30-day trend graph.
type DailyPoint struct {
	Date    string `json:"date"`    // "2024-01-15"
	Reads   int64  `json:"reads"`
	Writes  int64  `json:"writes"`
	Deletes int64  `json:"deletes"`
	Errors  int64  `json:"errors"`
}
