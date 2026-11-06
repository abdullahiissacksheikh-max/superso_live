package dto

// UpdateSettingsRequest updates per-project database configuration.
type UpdateSettingsRequest struct {
	DefaultIDType        *string `json:"default_id_type,omitempty"`        // "uuid"|"nanoid"|"slug"|"sequential"
	MaxDocumentSizeKB    *int    `json:"max_document_size_kb,omitempty"`
	MaxCollectionSize    *int    `json:"max_collection_size,omitempty"`
	AuditEnabled         *bool   `json:"audit_enabled,omitempty"`
	HistoryEnabled       *bool   `json:"history_enabled,omitempty"`
	HistoryMaxVersions   *int    `json:"history_max_versions,omitempty"`
	RealtimeEnabled      *bool   `json:"realtime_enabled,omitempty"`
	OfflineEnabled       *bool   `json:"offline_enabled,omitempty"`
}

// SettingsResponse is the API response for database settings.
type SettingsResponse struct {
	DefaultIDType        string `json:"default_id_type"`
	MaxDocumentSizeKB    int    `json:"max_document_size_kb"`
	MaxCollectionSize    int    `json:"max_collection_size"`
	AuditEnabled         bool   `json:"audit_enabled"`
	HistoryEnabled       bool   `json:"history_enabled"`
	HistoryMaxVersions   int    `json:"history_max_versions"`
	RealtimeEnabled      bool   `json:"realtime_enabled"`
	OfflineEnabled       bool   `json:"offline_enabled"`
	UpdatedAt            string `json:"updated_at"`
}

// AuditLogResponse is the API response for a single audit log entry.
// Field names match docs/database.md §16 Audit Logs (ip_address, duration_ms,
// read_bytes, write_bytes).
type AuditLogResponse struct {
	ID           string                 `json:"id"`
	Collection   string                 `json:"collection"`
	DocumentID   *string                `json:"document_id,omitempty"`
	Operation    string                 `json:"operation"`
	ActorID      *string                `json:"actor_id,omitempty"`
	ActorType    string                 `json:"actor_type"`
	SDKName      *string                `json:"sdk_name,omitempty"`
	IP           *string                `json:"ip_address,omitempty"`
	ExecutionMs  int                    `json:"duration_ms"`
	DocsAffected int                    `json:"docs_affected"`
	BytesRead    int                    `json:"read_bytes"`
	WriteBytes   int                    `json:"write_bytes"`
	Result       string                 `json:"result"`
	ErrorCode    *string                `json:"error_code,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    string                 `json:"created_at"`
}

// OverviewResponse is the API payload for the Database Overview page.
type OverviewResponse struct {
	CollectionCount  int64         `json:"collection_count"`
	DocumentCount    int64         `json:"document_count"`
	IndexCount       int64         `json:"index_count"`
	ActiveIndexCount int64         `json:"active_index_count"`
	StorageBytes     int64         `json:"storage_bytes"`
	ReadsToday       int64         `json:"reads_today"`
	WritesToday      int64         `json:"writes_today"`
	DeletesToday     int64         `json:"deletes_today"`
	RequestsToday    int64         `json:"requests_today"`
	BandwidthToday   int64         `json:"bandwidth_today"`
	ErrorsToday      int64         `json:"errors_today"`
	AvgQueryMs       int64         `json:"avg_query_ms"`
	TopCollections   []CollStat    `json:"top_collections"`
	DailyTrend       []DailyPt     `json:"daily_trend"`
}

// CollStat is a summarized collection for the overview.
type CollStat struct {
	Path          string `json:"path"`
	Name          string `json:"name"`
	DocumentCount int64  `json:"document_count"`
	SizeBytes     int64  `json:"size_bytes"`
}

// DailyPt is one point in the 30-day trend.
type DailyPt struct {
	Date    string `json:"date"`
	Reads   int64  `json:"reads"`
	Writes  int64  `json:"writes"`
	Deletes int64  `json:"deletes"`
	Errors  int64  `json:"errors"`
}
