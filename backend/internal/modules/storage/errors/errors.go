package storageerrors

import "errors"

var (
	// Bucket errors
	ErrBucketNotFound      = errors.New("storage bucket not found")
	ErrBucketNameTaken     = errors.New("bucket name already exists in this project")
	ErrBucketQuotaExceeded = errors.New("storage bucket quota exceeded")
	ErrBucketInactive      = errors.New("storage bucket is inactive")

	// File errors
	ErrFileNotFound        = errors.New("storage file not found")
	ErrFileTypeNotAllowed  = errors.New("file type not allowed in this bucket")
	ErrFileSizeExceeded    = errors.New("file size exceeds bucket limit")
	ErrFileAlreadyDeleted  = errors.New("file has already been deleted")
	ErrInvalidPath         = errors.New("invalid file path or name")

	// Upload errors
	ErrUploadNotFound      = errors.New("upload session not found")
	ErrUploadExpired       = errors.New("upload session has expired")
	ErrUploadComplete      = errors.New("upload session already completed")
	ErrInvalidChunkIndex   = errors.New("invalid chunk index")
	ErrChunkSizeMismatch   = errors.New("chunk size does not match session")

	// Provider errors
	ErrProviderNotFound      = errors.New("provider configuration not found")
	ErrProviderNotConfigured = errors.New("storage provider is not configured")
	ErrProviderNotEnabled    = errors.New("storage provider is not enabled")
	ErrProviderUploadFailed  = errors.New("provider upload failed")
	ErrProviderDeleteFailed  = errors.New("provider delete failed")
	ErrProviderNotReadable   = errors.New("storage provider cannot serve recordings")
	ErrLocalStorageDisabled  = errors.New("local storage is not enabled for this path on this server")
	// ErrProviderSecretRequired: a blank secret may keep the stored one only
	// while the endpoint and key identity it was issued for are unchanged.
	ErrProviderSecretRequired = errors.New("secret required when the endpoint or access key changes")

	// Access token errors
	ErrAccessTokenNotFound   = errors.New("access token not found")
	ErrAccessTokenExpired    = errors.New("access token has expired")
	ErrAccessTokenRevoked    = errors.New("access token has been revoked")
	ErrAccessTokenExhausted  = errors.New("access token download limit reached")
	ErrIPNotWhitelisted      = errors.New("client IP is not whitelisted for this token")

	// Webhook errors
	ErrWebhookNotFound = errors.New("storage webhook not found")
)
