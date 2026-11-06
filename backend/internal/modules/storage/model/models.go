package storagemodel

import (
	"time"

	"github.com/google/uuid"
)

// ── Bucket ────────────────────────────────────────────────────────────────────

type Bucket struct {
	ID            uuid.UUID `json:"id"`
	ProjectID     uuid.UUID `json:"project_id"`
	Name          string    `json:"name"`
	Description   *string   `json:"description,omitempty"`
	Visibility    string    `json:"visibility"` // public | private
	MaxFileSize   int64     `json:"max_file_size"`
	AllowedTypes  []string  `json:"allowed_types"`
	QuotaBytes    int64     `json:"quota_bytes"`
	UsedBytes     int64     `json:"used_bytes"`
	FileCount     int64     `json:"file_count"`
	RetentionDays *int      `json:"retention_days,omitempty"`
	Provider      string    `json:"provider"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ── File ──────────────────────────────────────────────────────────────────────

type File struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	BucketID     uuid.UUID  `json:"bucket_id"`
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	MimeType     string     `json:"mime_type"`
	SizeBytes    int64      `json:"size_bytes"`
	Checksum     string     `json:"checksum"`
	Provider     string     `json:"provider"`
	ProviderID   string     `json:"provider_id"`
	ProviderURL  string     `json:"provider_url"`
	CDNURL       *string    `json:"cdn_url,omitempty"`
	ThumbnailURL *string    `json:"thumbnail_url,omitempty"`
	Width        *int       `json:"width,omitempty"`
	Height       *int       `json:"height,omitempty"`
	DurationSecs *float64   `json:"duration_secs,omitempty"`
	Format       *string    `json:"format,omitempty"`
	Tags         []string   `json:"tags"`
	Metadata     []byte     `json:"metadata"` // raw JSONB
	UploadedBy   *uuid.UUID `json:"uploaded_by,omitempty"`
	SDKUserID    *string    `json:"sdk_user_id,omitempty"`
	IsPublic     bool       `json:"is_public"`
	IsDeleted    bool       `json:"is_deleted"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ── Upload (chunked / resumable) ──────────────────────────────────────────────

type Upload struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	BucketID       uuid.UUID  `json:"bucket_id"`
	FileName       string     `json:"file_name"`
	MimeType       string     `json:"mime_type"`
	TotalSize      int64      `json:"total_size"`
	ChunkSize      int64      `json:"chunk_size"`
	TotalChunks    int        `json:"total_chunks"`
	UploadedChunks int        `json:"uploaded_chunks"`
	ReceivedBytes  int64      `json:"received_bytes"`
	Status         string     `json:"status"` // pending|in_progress|complete|failed|expired
	Provider       string     `json:"provider"`
	UploadID       *string    `json:"upload_id,omitempty"`
	FileID         *uuid.UUID `json:"file_id,omitempty"`
	Path           string     `json:"path"`
	Tags           []string   `json:"tags"`
	Metadata       []byte     `json:"metadata"`
	SDKUserID      *string    `json:"sdk_user_id,omitempty"`
	ErrorMessage   *string    `json:"error_message,omitempty"`
	ExpiresAt      time.Time  `json:"expires_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// ── ProviderConfig ────────────────────────────────────────────────────────────

type ProviderConfig struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`
	Provider  string    `json:"provider"`
	IsEnabled bool      `json:"is_enabled"`
	IsDefault bool      `json:"is_default"`
	Config    []byte    `json:"config"` // raw JSONB — caller marshals/unmarshals
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ── AccessToken ───────────────────────────────────────────────────────────────

type AccessToken struct {
	ID            uuid.UUID  `json:"id"`
	ProjectID     uuid.UUID  `json:"project_id"`
	FileID        uuid.UUID  `json:"file_id"`
	Token         string     `json:"token"`
	MaxDownloads  *int       `json:"max_downloads,omitempty"`
	DownloadCount int        `json:"download_count"`
	IPWhitelist   []string   `json:"ip_whitelist"`
	ExpiresAt     time.Time  `json:"expires_at"`
	CreatedBy     *uuid.UUID `json:"created_by,omitempty"`
	SDKUserID     *string    `json:"sdk_user_id,omitempty"`
	IsRevoked     bool       `json:"is_revoked"`
	LastUsedAt    *time.Time `json:"last_used_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ── DailyUsage ────────────────────────────────────────────────────────────────

type DailyUsage struct {
	ID              uuid.UUID `json:"id"`
	ProjectID       uuid.UUID `json:"project_id"`
	Date            time.Time `json:"date"`
	UploadsCount    int64     `json:"uploads_count"`
	DeletesCount    int64     `json:"deletes_count"`
	BytesUploaded   int64     `json:"bytes_uploaded"`
	BytesDeleted    int64     `json:"bytes_deleted"`
	BandwidthBytes  int64     `json:"bandwidth_bytes"`
	Transformations int64     `json:"transformations"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ── ActivityLog ───────────────────────────────────────────────────────────────

type ActivityLog struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	BucketID     *uuid.UUID `json:"bucket_id,omitempty"`
	FileID       *uuid.UUID `json:"file_id,omitempty"`
	ActorType    string     `json:"actor_type"` // admin|sdk_user|system
	ActorID      *string    `json:"actor_id,omitempty"`
	Action       string     `json:"action"`
	ResourceType string     `json:"resource_type"`
	ResourceID   *string    `json:"resource_id,omitempty"`
	OldState     []byte     `json:"old_state,omitempty"`
	NewState     []byte     `json:"new_state,omitempty"`
	IPAddress    *string    `json:"ip_address,omitempty"`
	UserAgent    *string    `json:"user_agent,omitempty"`
	Status       string     `json:"status"` // success|failure
	ErrorMessage *string    `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ── Webhook ───────────────────────────────────────────────────────────────────

type Webhook struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	Name         string     `json:"name"`
	URL          string     `json:"url"`
	Secret       string     `json:"-"` // never serialise
	Events       []string   `json:"events"`
	IsActive     bool       `json:"is_active"`
	FailureCount int        `json:"failure_count"`
	LastFiredAt  *time.Time `json:"last_fired_at,omitempty"`
	LastStatus   *string    `json:"last_status,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
