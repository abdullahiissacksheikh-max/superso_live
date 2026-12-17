package storagedto

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

// ── Bucket DTOs ───────────────────────────────────────────────────────────────

type CreateBucketRequest struct {
	Name          string   `json:"name"`
	Description   *string  `json:"description"`
	Visibility    string   `json:"visibility"`    // public | private
	MaxFileSize   int64    `json:"max_file_size"` // bytes
	AllowedTypes  []string `json:"allowed_types"` // empty = allow all
	// QuotaBytes is optional. Omit it (or send null) for an Unlimited bucket —
	// this is the default. Send a positive byte count to cap the bucket at a
	// specific size (e.g. 5368709120 for 5 GB).
	QuotaBytes    *int64 `json:"quota_bytes"`
	RetentionDays *int   `json:"retention_days"`
	Provider      string `json:"provider"`
}

type UpdateBucketRequest struct {
	Description  *string  `json:"description"`
	Visibility   *string  `json:"visibility"`
	MaxFileSize  *int64   `json:"max_file_size"`
	AllowedTypes []string `json:"allowed_types"`
	// QuotaBytes: omit to leave the current quota unchanged. Send a positive
	// byte count to set a cap, or 0/a negative number to make the bucket
	// Unlimited.
	QuotaBytes    *int64 `json:"quota_bytes"`
	RetentionDays *int   `json:"retention_days"`
	IsActive      *bool  `json:"is_active"`
}

type BucketResponse struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Visibility  string    `json:"visibility"`
	MaxFileSize int64     `json:"max_file_size"`
	AllowedTypes []string `json:"allowed_types"`
	// QuotaBytes is null when the bucket is Unlimited. When set, it is the
	// hard byte ceiling for the bucket. Always check IsUnlimited rather than
	// inferring from QuotaBytes being null/zero.
	QuotaBytes    *int64    `json:"quota_bytes"`
	IsUnlimited   bool      `json:"is_unlimited"`
	UsedBytes     int64     `json:"used_bytes"`
	UsedPercent   float64   `json:"used_percent"` // 0 and meaningless when IsUnlimited
	FileCount     int64     `json:"file_count"`
	RetentionDays *int      `json:"retention_days,omitempty"`
	Provider      string    `json:"provider"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// BucketToResponse converts a stored bucket into its API representation.
//
// Internally, "unlimited" is represented by QuotaBytes = -1 in the database
// (storagemodel.Bucket.QuotaBytes stays a plain, existing, NOT NULL BIGINT
// column — no schema migration was needed). Externally, that sentinel is
// translated into IsUnlimited=true and QuotaBytes=null, so API consumers
// never need to know about the -1 convention.
func BucketToResponse(b *storagemodel.Bucket) BucketResponse {
	unlimited := b.QuotaBytes < 0
	usedPercent := 0.0
	var quotaPtr *int64
	if !unlimited {
		q := b.QuotaBytes
		quotaPtr = &q
		if b.QuotaBytes > 0 {
			usedPercent = float64(b.UsedBytes) / float64(b.QuotaBytes) * 100
		}
	}
	return BucketResponse{
		ID:            b.ID,
		ProjectID:     b.ProjectID,
		Name:          b.Name,
		Description:   b.Description,
		Visibility:    b.Visibility,
		MaxFileSize:   b.MaxFileSize,
		AllowedTypes:  b.AllowedTypes,
		QuotaBytes:    quotaPtr,
		IsUnlimited:   unlimited,
		UsedBytes:     b.UsedBytes,
		UsedPercent:   usedPercent,
		FileCount:     b.FileCount,
		RetentionDays: b.RetentionDays,
		Provider:      b.Provider,
		IsActive:      b.IsActive,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
}

// ── File DTOs ─────────────────────────────────────────────────────────────────

type UploadFileRequest struct {
	BucketID  uuid.UUID `json:"bucket_id"`
	Path      string    `json:"path"`
	Tags      []string  `json:"tags"`
	Metadata  map[string]interface{} `json:"metadata"`
	IsPublic  bool      `json:"is_public"`
}

type UpdateFileRequest struct {
	Name     *string                 `json:"name"`
	Path     *string                 `json:"path"`
	Tags     []string                `json:"tags"`
	Metadata map[string]interface{}  `json:"metadata"`
	IsPublic *bool                   `json:"is_public"`
}

type FileResponse struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	BucketID     uuid.UUID  `json:"bucket_id"`
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	MimeType     string     `json:"mime_type"`
	SizeBytes    int64      `json:"size_bytes"`
	SizeHuman    string     `json:"size_human"`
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
	Metadata     interface{} `json:"metadata"`
	UploadedBy   *uuid.UUID `json:"uploaded_by,omitempty"`
	SDKUserID    *string    `json:"sdk_user_id,omitempty"`
	IsPublic     bool       `json:"is_public"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func FileToResponse(f *storagemodel.File) FileResponse {
	// File metadata is JSONB. Passing []byte through interface{} encodes base64.
	metadata := json.RawMessage(bytes.TrimSpace(f.Metadata))
	if len(metadata) == 0 || metadata[0] != '{' || !json.Valid(metadata) {
		metadata = json.RawMessage("{}")
	}
	tags := f.Tags
	if tags == nil {
		tags = []string{}
	}
	return FileResponse{
		ID:           f.ID,
		ProjectID:    f.ProjectID,
		BucketID:     f.BucketID,
		Name:         f.Name,
		Path:         f.Path,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		SizeHuman:    formatBytes(f.SizeBytes),
		Checksum:     f.Checksum,
		Provider:     f.Provider,
		ProviderID:   f.ProviderID,
		ProviderURL:  f.ProviderURL,
		CDNURL:       f.CDNURL,
		ThumbnailURL: f.ThumbnailURL,
		Width:        f.Width,
		Height:       f.Height,
		DurationSecs: f.DurationSecs,
		Format:       f.Format,
		Tags:         tags,
		Metadata:     metadata,
		UploadedBy:   f.UploadedBy,
		SDKUserID:    f.SDKUserID,
		IsPublic:     f.IsPublic,
		CreatedAt:    f.CreatedAt,
		UpdatedAt:    f.UpdatedAt,
	}
}

// ── Upload DTOs ───────────────────────────────────────────────────────────────

type InitiateUploadRequest struct {
	BucketID  uuid.UUID              `json:"bucket_id"`
	FileName  string                 `json:"file_name"`
	MimeType  string                 `json:"mime_type"`
	TotalSize int64                  `json:"total_size"`
	ChunkSize int64                  `json:"chunk_size"`
	Path      string                 `json:"path"`
	Tags      []string               `json:"tags"`
	Metadata  map[string]interface{} `json:"metadata"`
}

type UploadResponse struct {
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
	Progress       float64    `json:"progress"`
	Status         string     `json:"status"`
	FileID         *uuid.UUID `json:"file_id"`
	ExpiresAt      time.Time  `json:"expires_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func UploadToResponse(u *storagemodel.Upload) UploadResponse {
	progress := 0.0
	if u.TotalSize > 0 {
		progress = float64(u.ReceivedBytes) / float64(u.TotalSize) * 100
	}
	return UploadResponse{
		ID:             u.ID,
		ProjectID:      u.ProjectID,
		BucketID:       u.BucketID,
		FileName:       u.FileName,
		MimeType:       u.MimeType,
		TotalSize:      u.TotalSize,
		ChunkSize:      u.ChunkSize,
		TotalChunks:    u.TotalChunks,
		UploadedChunks: u.UploadedChunks,
		ReceivedBytes:  u.ReceivedBytes,
		Progress:       progress,
		Status:         u.Status,
		FileID:         u.FileID,
		ExpiresAt:      u.ExpiresAt,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
}

// ── Provider Config DTOs ──────────────────────────────────────────────────────

type CloudinaryConfig struct {
	CloudName  string `json:"cloud_name"`
	APIKey     string `json:"api_key"`
	APISecret  string `json:"-"` // never send back to client
	UploadPreset string `json:"upload_preset,omitempty"`
	Folder     string `json:"folder,omitempty"`
}

type S3Config struct {
	Region          string `json:"region"`
	Bucket          string `json:"bucket"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"-"`
	Endpoint        string `json:"endpoint,omitempty"` // for S3-compatible providers
}

type LocalConfig struct {
	BasePath    string `json:"base_path"`
	BaseURL     string `json:"base_url"`
	MaxDiskBytes int64 `json:"max_disk_bytes"`
}

type UpsertProviderConfigRequest struct {
	Provider  string                 `json:"provider"`
	IsEnabled bool                   `json:"is_enabled"`
	IsDefault bool                   `json:"is_default"`
	Config    map[string]interface{} `json:"config"` // provider-specific fields
}

type ProviderConfigResponse struct {
	ID        uuid.UUID              `json:"id"`
	ProjectID uuid.UUID              `json:"project_id"`
	Provider  string                 `json:"provider"`
	IsEnabled bool                   `json:"is_enabled"`
	IsDefault bool                   `json:"is_default"`
	Config    map[string]interface{} `json:"config"` // sanitised — no secrets
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// ── Access Token DTOs ─────────────────────────────────────────────────────────

type CreateAccessTokenRequest struct {
	FileID       uuid.UUID `json:"file_id"`
	MaxDownloads *int      `json:"max_downloads"`
	IPWhitelist  []string  `json:"ip_whitelist"`
	ExpiresIn    int64     `json:"expires_in"` // seconds
}

type AccessTokenResponse struct {
	ID            uuid.UUID  `json:"id"`
	FileID        uuid.UUID  `json:"file_id"`
	Token         string     `json:"token"`
	SignedURL     string     `json:"signed_url"`
	MaxDownloads  *int       `json:"max_downloads,omitempty"`
	DownloadCount int        `json:"download_count"`
	IPWhitelist   []string   `json:"ip_whitelist"`
	ExpiresAt     time.Time  `json:"expires_at"`
	IsRevoked     bool       `json:"is_revoked"`
	LastUsedAt    *time.Time `json:"last_used_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ── Webhook DTOs ──────────────────────────────────────────────────────────────

type CreateWebhookRequest struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

type UpdateWebhookRequest struct {
	Name     *string  `json:"name"`
	URL      *string  `json:"url"`
	Events   []string `json:"events"`
	IsActive *bool    `json:"is_active"`
}

type WebhookResponse struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	Name         string     `json:"name"`
	URL          string     `json:"url"`
	Events       []string   `json:"events"`
	IsActive     bool       `json:"is_active"`
	FailureCount int        `json:"failure_count"`
	LastFiredAt  *time.Time `json:"last_fired_at,omitempty"`
	LastStatus   *string    `json:"last_status,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func WebhookToResponse(w *storagemodel.Webhook) WebhookResponse {
	return WebhookResponse{
		ID:           w.ID,
		ProjectID:    w.ProjectID,
		Name:         w.Name,
		URL:          w.URL,
		Events:       w.Events,
		IsActive:     w.IsActive,
		FailureCount: w.FailureCount,
		LastFiredAt:  w.LastFiredAt,
		LastStatus:   w.LastStatus,
		CreatedAt:    w.CreatedAt,
		UpdatedAt:    w.UpdatedAt,
	}
}

// ── Usage / Activity DTOs ─────────────────────────────────────────────────────

type UsageSummaryResponse struct {
	TotalFiles      int64   `json:"total_files"`
	TotalBytes      int64   `json:"total_bytes"`
	TotalBytesHuman string  `json:"total_bytes_human"`
	TotalBuckets    int64   `json:"total_buckets"`
	TotalBandwidth  int64   `json:"total_bandwidth"`
	UploadsToday    int64   `json:"uploads_today"`
	BytesUploadedToday int64 `json:"bytes_uploaded_today"`
	// QuotaUsedPercent is computed only from buckets that have an explicit
	// quota. It is meaningless (and not shown by the dashboard) whenever
	// HasUnlimitedBucket is true, since an unlimited bucket has no capacity
	// to divide by.
	QuotaUsedPercent    float64              `json:"quota_used_percent"`
	HasUnlimitedBucket  bool                 `json:"has_unlimited_bucket"`
	Daily               []DailyUsageResponse `json:"daily"`
}

type DailyUsageResponse struct {
	Date            string  `json:"date"`
	UploadsCount    int64   `json:"uploads_count"`
	DeletesCount    int64   `json:"deletes_count"`
	BytesUploaded   int64   `json:"bytes_uploaded"`
	BytesDeleted    int64   `json:"bytes_deleted"`
	BandwidthBytes  int64   `json:"bandwidth_bytes"`
	Transformations int64   `json:"transformations"`
}

type ActivityLogResponse struct {
	ID           uuid.UUID  `json:"id"`
	ProjectID    uuid.UUID  `json:"project_id"`
	BucketID     *uuid.UUID `json:"bucket_id,omitempty"`
	FileID       *uuid.UUID `json:"file_id,omitempty"`
	ActorType    string     `json:"actor_type"`
	ActorID      *string    `json:"actor_id,omitempty"`
	Action       string     `json:"action"`
	ResourceType string     `json:"resource_type"`
	ResourceID   *string    `json:"resource_id,omitempty"`
	IPAddress    *string    `json:"ip_address,omitempty"`
	Status       string     `json:"status"`
	ErrorMessage *string    `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ── Overview ──────────────────────────────────────────────────────────────────

type OverviewResponse struct {
	TotalFiles      int64            `json:"total_files"`
	TotalBytes      int64            `json:"total_bytes"`
	TotalBytesHuman string           `json:"total_bytes_human"`
	TotalBuckets    int64            `json:"total_buckets"`
	ActiveBuckets   int64            `json:"active_buckets"`
	TotalBandwidth  int64            `json:"total_bandwidth"`
	RecentFiles     []FileResponse   `json:"recent_files"`
	TopBuckets      []BucketResponse `json:"top_buckets"`
	ProviderStatus  []ProviderStatus `json:"provider_status"`
}

type ProviderStatus struct {
	Provider  string `json:"provider"`
	IsEnabled bool   `json:"is_enabled"`
	IsDefault bool   `json:"is_default"`
	IsHealthy bool   `json:"is_healthy"`
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
