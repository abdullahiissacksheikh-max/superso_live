package storageprovider

import (
	"context"
	"io"
	"time"
)

// UploadRequest contains everything a provider needs to store a file.
type UploadRequest struct {
	// FileName is the original file name (used as fallback for provider ID).
	FileName string
	// MimeType is the MIME content type of the file.
	MimeType string
	// Size is the byte length of the content.
	Size int64
	// Body is the raw file data stream.
	Body io.Reader
	// Folder is the logical folder path within the provider storage namespace.
	Folder string
	// Tags are optional labels attached to the asset.
	Tags []string
	// IsPublic controls whether the asset should be publicly accessible.
	IsPublic bool
	// UploadPreset is an optional provider-specific upload preset name.
	UploadPreset string
}

// UploadResult contains the canonical identifiers returned after a successful upload.
type UploadResult struct {
	// ProviderID is the unique identifier within the provider (e.g. Cloudinary public_id).
	ProviderID string
	// ProviderURL is the raw provider-native URL.
	ProviderURL string
	// CDNURL is the CDN delivery URL (may equal ProviderURL when CDN is not separate).
	CDNURL string
	// ThumbnailURL is the auto-generated thumbnail URL for images/videos, or empty.
	ThumbnailURL string
	// Width and Height are image/video dimensions in pixels (0 when not applicable).
	Width  int
	Height int
	// DurationSecs is the duration for audio/video assets (0 when not applicable).
	DurationSecs float64
	// Format is the detected file format string (e.g. "jpg", "mp4").
	Format string
	// Bytes is the stored file size in bytes (may differ from upload size after processing).
	Bytes int64
}

// SignedURLOptions configures a temporary/signed URL.
type SignedURLOptions struct {
	// Expiry is how long the signed URL should remain valid.
	Expiry time.Duration
	// Transformations is an optional provider-specific transformation string.
	Transformations string
}

// Provider defines the interface every storage backend must implement.
// All implementations are provider-agnostic — callers never import
// a concrete provider package directly; they use this interface.
type Provider interface {
	// Name returns the canonical provider identifier string.
	Name() string

	// Upload stores a file and returns provider-assigned identifiers.
	Upload(ctx context.Context, req UploadRequest) (*UploadResult, error)

	// Delete permanently removes a file from the provider by provider-assigned ID.
	Delete(ctx context.Context, providerID string) error

	// GetURL returns the canonical delivery URL for a stored asset.
	// opts may include transformation parameters.
	GetURL(providerID string, opts ...string) string

	// GenerateSignedURL creates a time-limited signed URL for private assets.
	GenerateSignedURL(ctx context.Context, providerID string, opts SignedURLOptions) (string, error)

	// ValidateConfig verifies that the provider configuration is complete
	// and syntactically correct. Returns an error with a descriptive message
	// if any required field is missing.
	ValidateConfig() error

	// IsConfigured reports whether this provider has been initialised with
	// valid credentials. Upload and Delete will fail if this returns false.
	IsConfigured() bool
}

// Opener is implemented by providers whose stored objects the API can read back
// itself, for delivery or server-side processing.
type Opener interface {
	Open(ctx context.Context, providerID string) (io.ReadCloser, error)
}
