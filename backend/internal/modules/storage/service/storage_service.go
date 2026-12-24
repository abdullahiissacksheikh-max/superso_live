package storageservice

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	realtimeEngine "superso.io/core/internal/modules/realtime/engine"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storageerrors "superso.io/core/internal/modules/storage/errors"
	storagemodel "superso.io/core/internal/modules/storage/model"
	storageprovider "superso.io/core/internal/modules/storage/provider"
	cloudinaryprovider "superso.io/core/internal/modules/storage/provider/cloudinary"
	localprovider "superso.io/core/internal/modules/storage/provider/local"
	s3provider "superso.io/core/internal/modules/storage/provider/s3"
	storagerepository "superso.io/core/internal/modules/storage/repository"
)

// ── Hub interface (matches realtime engine) ───────────────────────────────────

type hub interface {
	Broadcast(req realtimeEngine.BroadcastRequest)
}

// ── StorageServices ───────────────────────────────────────────────────────────

type StorageServices struct {
	repo storagerepository.StorageRepository
	hub  hub
}

func NewStorageServices(db *database.DB) *StorageServices {
	return &StorageServices{
		repo: storagerepository.NewStorageRepository(db),
	}
}

// SetHub wires the realtime hub so storage events can be broadcast.
func (s *StorageServices) SetHub(h hub) {
	s.hub = h
}

// broadcast emits a storage event to any dashboard clients subscribed to the project channel.
func (s *StorageServices) broadcast(projectID uuid.UUID, event string, data interface{}) {
	if s.hub == nil {
		return
	}
	s.hub.Broadcast(realtimeEngine.BroadcastRequest{
		ProjectID: projectID,
		Channel:   "storage",
		Event:     event,
		Data:      data,
	})
}

// ── Bucket methods ────────────────────────────────────────────────────────────

func (s *StorageServices) CreateBucket(ctx context.Context, projectID uuid.UUID, req storagedto.CreateBucketRequest) (*storagedto.BucketResponse, error) {
	// Validate visibility
	if req.Visibility != "public" && req.Visibility != "private" {
		req.Visibility = "private"
	}
	// Validate provider
	switch req.Provider {
	case "cloudinary", "s3", "local":
	default:
		req.Provider = "cloudinary"
	}
	if req.MaxFileSize <= 0 {
		req.MaxFileSize = 104857600 // 100 MB default
	}

	// Storage Limit is optional. Omitting it (or sending null/0/negative)
	// makes the bucket Unlimited — the default. -1 is the internal sentinel
	// for "no cap"; it lives in the existing NOT NULL BIGINT quota_bytes
	// column, so no schema migration was needed. Only a bucket created with
	// an explicit positive quota gets a real cap.
	quotaBytes := int64(-1)
	if req.QuotaBytes != nil && *req.QuotaBytes > 0 {
		quotaBytes = *req.QuotaBytes
	}

	b := &storagemodel.Bucket{
		ProjectID:     projectID,
		Name:          req.Name,
		Description:   req.Description,
		Visibility:    req.Visibility,
		MaxFileSize:   req.MaxFileSize,
		AllowedTypes:  req.AllowedTypes,
		QuotaBytes:    quotaBytes,
		RetentionDays: req.RetentionDays,
		Provider:      req.Provider,
	}
	if b.AllowedTypes == nil {
		b.AllowedTypes = []string{}
	}

	created, err := s.repo.CreateBucket(ctx, b)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			return nil, storageerrors.ErrBucketNameTaken
		}
		return nil, fmt.Errorf("StorageServices.CreateBucket: %w", err)
	}
	resp := storagedto.BucketToResponse(created)
	s.broadcast(projectID, "bucket.created", resp)
	return &resp, nil
}

func (s *StorageServices) GetBucket(ctx context.Context, id, projectID uuid.UUID) (*storagedto.BucketResponse, error) {
	b, err := s.repo.GetBucketByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrBucketNotFound
	}
	resp := storagedto.BucketToResponse(b)
	return &resp, nil
}

func (s *StorageServices) ListBuckets(ctx context.Context, projectID uuid.UUID) ([]storagedto.BucketResponse, error) {
	buckets, err := s.repo.ListBuckets(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.ListBuckets: %w", err)
	}
	result := make([]storagedto.BucketResponse, len(buckets))
	for i, b := range buckets {
		result[i] = storagedto.BucketToResponse(b)
	}
	return result, nil
}

func (s *StorageServices) UpdateBucket(ctx context.Context, id, projectID uuid.UUID, req storagedto.UpdateBucketRequest) (*storagedto.BucketResponse, error) {
	b, err := s.repo.GetBucketByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrBucketNotFound
	}
	if req.Description != nil {
		b.Description = req.Description
	}
	if req.Visibility != nil {
		b.Visibility = *req.Visibility
	}
	if req.MaxFileSize != nil {
		b.MaxFileSize = *req.MaxFileSize
	}
	if req.AllowedTypes != nil {
		b.AllowedTypes = req.AllowedTypes
	}
	if req.QuotaBytes != nil {
		// A positive value sets an explicit cap; 0/negative means "make this
		// bucket Unlimited", normalized to the internal -1 sentinel.
		if *req.QuotaBytes > 0 {
			b.QuotaBytes = *req.QuotaBytes
		} else {
			b.QuotaBytes = -1
		}
	}
	if req.RetentionDays != nil {
		b.RetentionDays = req.RetentionDays
	}
	if req.IsActive != nil {
		b.IsActive = *req.IsActive
	}
	updated, err := s.repo.UpdateBucket(ctx, b)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.UpdateBucket: %w", err)
	}
	resp := storagedto.BucketToResponse(updated)
	s.broadcast(projectID, "bucket.updated", resp)
	return &resp, nil
}

func (s *StorageServices) DeleteBucket(ctx context.Context, id, projectID uuid.UUID) error {
	if err := s.repo.DeleteBucket(ctx, id, projectID); err != nil {
		return storageerrors.ErrBucketNotFound
	}
	s.broadcast(projectID, "bucket.deleted", map[string]string{"id": id.String()})
	return nil
}

// ── File methods ──────────────────────────────────────────────────────────────

// UploadFile validates the bucket, selects the configured provider, uploads via
// the provider API, and persists the resulting file record.
func (s *StorageServices) UploadFile(ctx context.Context, projectID uuid.UUID, req storagedto.UploadFileRequest, fileName, mimeType string, size int64, body io.Reader, actorID *uuid.UUID) (*storagedto.FileResponse, error) {
	// 1. Validate bucket exists and is active
	bucket, err := s.repo.GetBucketByID(ctx, req.BucketID, projectID)
	if err != nil {
		return nil, storageerrors.ErrBucketNotFound
	}
	if !bucket.IsActive {
		return nil, storageerrors.ErrBucketInactive
	}

	// 2. Validate file size
	if size > bucket.MaxFileSize {
		return nil, storageerrors.ErrFileSizeExceeded
	}

	// 3. Validate MIME type if bucket has restrictions
	if len(bucket.AllowedTypes) > 0 && !mimeAllowed(mimeType, bucket.AllowedTypes) {
		return nil, storageerrors.ErrFileTypeNotAllowed
	}

	// 4. Reject path traversal before anything reaches a provider.
	logicalPath, ok := cleanObjectPath(req.Path)
	if !ok || fileName != path.Base(fileName) || fileName == "." || fileName == ".." || strings.Contains(fileName, `\`) {
		return nil, storageerrors.ErrInvalidPath
	}

	// 5. Build a TeeReader to compute SHA-256 while streaming to provider
	hashBuf := sha256.New()
	tee := io.TeeReader(body, hashBuf)

	// 6. Load provider
	provider, err := s.loadProvider(ctx, projectID, bucket.Provider)
	if err != nil {
		slog.Error("storage: provider resolution failed", "project", projectID, "bucket_provider", bucket.Provider, "error", err)
		return nil, err
	}

	// Object stores key by name, so scope every object to its project, bucket
	// and a fresh ID: equal names must never overwrite or delete each other.
	folder := req.Path
	if provider.Name() == "s3" || provider.Name() == "local" {
		folder = path.Join("projects", projectID.String(), req.BucketID.String(), uuid.NewString(), logicalPath)
	}

	// Claim quota atomically so concurrent uploads cannot both fit into the
	// same remaining space. Released again if the upload does not complete.
	reserved, err := s.repo.ReserveBucketUsage(ctx, req.BucketID, size)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.UploadFile reserve quota: %w", err)
	}
	if !reserved {
		return nil, storageerrors.ErrBucketQuotaExceeded
	}
	committed := false
	defer func() {
		if !committed {
			if err := s.repo.IncrementBucketUsage(context.WithoutCancel(ctx), req.BucketID, -size, -1); err != nil {
				slog.Error("storage: quota release failed", "bucket", req.BucketID, "bytes", size, "error", err)
			}
		}
	}()

	// 7. Upload to provider
	uploadReq := storageprovider.UploadRequest{
		FileName: fileName,
		MimeType: mimeType,
		Size:     size,
		Body:     tee,
		Folder:   folder,
		Tags:     req.Tags,
		IsPublic: req.IsPublic,
	}
	slog.Info("storage: "+provider.Name()+" upload started",
		"project", projectID, "bucket", bucket.ID, "filename", fileName, "size_bytes", size)
	result, err := provider.Upload(ctx, uploadReq)
	if err != nil {
		slog.Error("storage: provider upload failed", "project", projectID, "provider", provider.Name(), "error", err)
		return nil, storageerrors.ErrProviderUploadFailed
	}
	slog.Info("storage: "+provider.Name()+" upload completed",
		"project", projectID, "bucket", bucket.ID, "filename", fileName, "provider_id", result.ProviderID)

	// 8. Build checksum
	checksum := fmt.Sprintf("%x", hashBuf.Sum(nil))

	// 9. Marshal metadata
	var metaJSON []byte
	if req.Metadata != nil {
		metaJSON, _ = json.Marshal(req.Metadata)
	} else {
		metaJSON = []byte("{}")
	}

	// 10. Persist file record
	// Provider records the provider that ACTUALLY handled this upload
	// (provider.Name()), not bucket.Provider. These can differ when
	// loadProvider fell back to the project's default provider because the
	// bucket's own assigned provider had no usable config — recording the
	// real provider keeps DeleteFile/GetURL/GenerateSignedURL consistent
	// with where the asset actually lives.
	f := &storagemodel.File{
		ProjectID:   projectID,
		BucketID:    req.BucketID,
		Name:        fileName,
		Path:        req.Path,
		MimeType:    mimeType,
		SizeBytes:   result.Bytes,
		Checksum:    checksum,
		Provider:    provider.Name(),
		ProviderID:  result.ProviderID,
		ProviderURL: result.ProviderURL,
		Tags:        req.Tags,
		Metadata:    metaJSON,
		IsPublic:    req.IsPublic,
		UploadedBy:  actorID,
	}
	if result.CDNURL != "" {
		f.CDNURL = &result.CDNURL
	}
	if result.ThumbnailURL != "" {
		f.ThumbnailURL = &result.ThumbnailURL
	}
	if result.Width > 0 {
		f.Width = &result.Width
	}
	if result.Height > 0 {
		f.Height = &result.Height
	}
	if result.DurationSecs > 0 {
		f.DurationSecs = &result.DurationSecs
	}
	if result.Format != "" {
		f.Format = &result.Format
	}

	created, err := s.repo.CreateFile(ctx, f)
	if err != nil {
		if delErr := provider.Delete(context.WithoutCancel(ctx), result.ProviderID); delErr != nil {
			slog.Error("storage: orphaned object after failed persist", "provider_id", result.ProviderID, "error", delErr)
		}
		return nil, fmt.Errorf("StorageServices.UploadFile persist: %w", err)
	}
	committed = true
	slog.Info("storage: database metadata stored", "project", projectID, "file", created.ID, "provider", created.Provider)

	// 11. Reconcile the reservation with the size the provider stored
	if result.Bytes != size {
		if err := s.repo.IncrementBucketUsage(ctx, req.BucketID, result.Bytes-size, 0); err != nil {
			slog.Error("storage: quota reconcile failed", "bucket", req.BucketID, "error", err)
		}
	}

	// 12. Log activity
	s.logActivity(ctx, projectID, &req.BucketID, &created.ID, "admin", actorID, "upload", "file")

	// 13. Update daily usage
	_ = s.repo.UpsertDailyUsage(ctx, projectID, time.Now().UTC().Truncate(24*time.Hour), 1, 0, result.Bytes, 0, 0, 0)

	resp := storagedto.FileToResponse(created)
	s.broadcast(projectID, "file.uploaded", resp)
	slog.Info("storage: upload completed successfully", "project", projectID, "file", created.ID)
	return &resp, nil
}

func (s *StorageServices) GetFile(ctx context.Context, id, projectID uuid.UUID) (*storagedto.FileResponse, error) {
	f, err := s.repo.GetFileByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrFileNotFound
	}
	resp := storagedto.FileToResponse(f)
	return &resp, nil
}

func (s *StorageServices) ListFiles(ctx context.Context, projectID, bucketID uuid.UUID, limit, offset int) ([]storagedto.FileResponse, int64, error) {
	files, total, err := s.repo.ListFiles(ctx, projectID, bucketID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("StorageServices.ListFiles: %w", err)
	}
	result := make([]storagedto.FileResponse, len(files))
	for i, f := range files {
		result[i] = storagedto.FileToResponse(f)
	}
	return result, total, nil
}

func (s *StorageServices) UpdateFile(ctx context.Context, id, projectID uuid.UUID, req storagedto.UpdateFileRequest) (*storagedto.FileResponse, error) {
	f, err := s.repo.GetFileByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrFileNotFound
	}
	if req.Name != nil {
		f.Name = *req.Name
	}
	if req.Path != nil {
		f.Path = *req.Path
	}
	if req.Tags != nil {
		f.Tags = req.Tags
	}
	if req.IsPublic != nil {
		f.IsPublic = *req.IsPublic
	}
	if req.Metadata != nil {
		meta, _ := json.Marshal(req.Metadata)
		f.Metadata = meta
	}
	updated, err := s.repo.UpdateFile(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.UpdateFile: %w", err)
	}
	resp := storagedto.FileToResponse(updated)
	s.broadcast(projectID, "file.updated", resp)
	return &resp, nil
}

func (s *StorageServices) DeleteFile(ctx context.Context, id, projectID uuid.UUID, actorID *uuid.UUID) error {
	f, err := s.repo.GetFileByID(ctx, id, projectID)
	if err != nil {
		return storageerrors.ErrFileNotFound
	}

	// Delete from provider. A failed delete keeps the record so it can be
	// retried instead of leaving an untracked object behind.
	provider, provErr := s.loadProvider(ctx, projectID, f.Provider)
	switch {
	case provErr == nil && provider.Name() == f.Provider:
		if delErr := provider.Delete(ctx, f.ProviderID); delErr != nil {
			slog.Error("storage: provider delete failed", "file", id, "error", delErr)
			return storageerrors.ErrProviderDeleteFailed
		}
	default:
		slog.Warn("storage: file's provider is no longer configured; object not removed",
			"file", id, "provider", f.Provider, "provider_id", f.ProviderID)
		return storageerrors.ErrProviderDeleteFailed
	}

	// Soft-delete in DB
	if err := s.repo.SoftDeleteFile(ctx, id, projectID); err != nil {
		return storageerrors.ErrFileNotFound
	}

	// Log + usage
	s.logActivity(ctx, projectID, &f.BucketID, &f.ID, "admin", actorID, "delete", "file")
	_ = s.repo.UpsertDailyUsage(ctx, projectID, time.Now().UTC().Truncate(24*time.Hour), 0, 1, 0, f.SizeBytes, 0, 0)

	s.broadcast(projectID, "file.deleted", map[string]string{"id": id.String()})
	return nil
}

// ── Upload (chunked) methods ──────────────────────────────────────────────────

func (s *StorageServices) InitiateUpload(ctx context.Context, projectID uuid.UUID, req storagedto.InitiateUploadRequest, sdkUserID *string) (*storagedto.UploadResponse, error) {
	tx, err := s.MetadataDatabase().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	bucket, err := storagerepository.LockBucket(ctx, tx, projectID, req.BucketID)
	if err != nil {
		return nil, storageerrors.ErrBucketNotFound
	}
	if err = validateSession(bucket, req.FileName, req.MimeType, req.Path, req.TotalSize); err != nil {
		return nil, err
	}
	chunkSize := req.ChunkSize
	if chunkSize < 0 {
		return nil, storageerrors.ErrChunkSizeMismatch
	}
	if chunkSize == 0 || chunkSize > maxPart {
		chunkSize = maxPart
	}
	totalChunks := int(1 + (req.TotalSize-1)/chunkSize)
	if totalChunks > 10000 {
		return nil, storageerrors.ErrChunkSizeMismatch
	}
	res, err := tx.ExecContext(ctx, "UPDATE storage_buckets SET reserved_bytes=reserved_bytes+$1 WHERE id=$2 AND (quota_bytes<0 OR used_bytes+reserved_bytes+$1<=quota_bytes)", req.TotalSize, req.BucketID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, storageerrors.ErrBucketQuotaExceeded
	}
	var meta []byte
	if req.Metadata != nil {
		meta, _ = json.Marshal(req.Metadata)
	} else {
		meta = []byte("{}")
	}

	u := &storagemodel.Upload{
		ProjectID:   projectID,
		BucketID:    req.BucketID,
		FileName:    req.FileName,
		MimeType:    req.MimeType,
		TotalSize:   req.TotalSize,
		ChunkSize:   chunkSize,
		TotalChunks: totalChunks,
		Provider:    bucket.Provider,
		Path:        req.Path,
		Tags:        req.Tags,
		Metadata:    meta,
		SDKUserID:   sdkUserID,
	}

	created, err := storagerepository.CreateUploadTx(ctx, tx, u)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.InitiateUpload: %w", err)
	}
	if _, err = tx.ExecContext(ctx, "UPDATE storage_uploads SET resumable=true WHERE id=$1", created.ID); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	resp := storagedto.UploadToResponse(created)
	return &resp, nil
}

func (s *StorageServices) GetUpload(ctx context.Context, id, projectID uuid.UUID) (*storagedto.UploadResponse, error) {
	u, err := s.repo.GetUploadByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrUploadNotFound
	}
	resp := storagedto.UploadToResponse(u)
	return &resp, nil
}

func (s *StorageServices) ListUploads(ctx context.Context, projectID uuid.UUID, status string, limit, offset int) ([]storagedto.UploadResponse, int64, error) {
	uploads, total, err := s.repo.ListUploads(ctx, projectID, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("StorageServices.ListUploads: %w", err)
	}
	result := make([]storagedto.UploadResponse, len(uploads))
	for i, u := range uploads {
		result[i] = storagedto.UploadToResponse(u)
	}
	return result, total, nil
}

// ── Provider config methods ───────────────────────────────────────────────────

func (s *StorageServices) UpsertProviderConfig(ctx context.Context, projectID uuid.UUID, req storagedto.UpsertProviderConfigRequest) (*storagedto.ProviderConfigResponse, error) {
	// Responses never return secrets (providerConfigToResponse), so a form
	// re-saved after loading sends them empty. Keep the stored secret then,
	// instead of silently breaking the provider.
	// Any lookup failure other than "no row" aborts: falling through would
	// overwrite the stored secret with the blank one.
	existing, err := s.repo.GetProviderConfig(ctx, projectID, req.Provider)
	switch {
	case err == nil:
		var stored map[string]interface{}
		if err := json.Unmarshal(existing.Config, &stored); err != nil {
			return nil, fmt.Errorf("StorageServices.UpsertProviderConfig stored config: %w", err)
		}
		cfg, err := keepStoredSecrets(stored, req.Config)
		if err != nil {
			return nil, err
		}
		req.Config = cfg
	case errors.Is(err, sql.ErrNoRows):
	default:
		return nil, fmt.Errorf("StorageServices.UpsertProviderConfig load: %w", err)
	}
	cfgJSON, err := json.Marshal(req.Config)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.UpsertProviderConfig marshal: %w", err)
	}

	pc := &storagemodel.ProviderConfig{
		ProjectID: projectID,
		Provider:  req.Provider,
		IsEnabled: req.IsEnabled,
		IsDefault: req.IsDefault,
		Config:    cfgJSON,
	}

	saved, err := s.repo.UpsertProviderConfig(ctx, pc)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.UpsertProviderConfig: %w", err)
	}

	return providerConfigToResponse(saved), nil
}

func (s *StorageServices) ListProviderConfigs(ctx context.Context, projectID uuid.UUID) ([]storagedto.ProviderConfigResponse, error) {
	configs, err := s.repo.ListProviderConfigs(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.ListProviderConfigs: %w", err)
	}
	result := make([]storagedto.ProviderConfigResponse, len(configs))
	for i, pc := range configs {
		result[i] = *providerConfigToResponse(pc)
	}
	return result, nil
}

// ── Access token methods ──────────────────────────────────────────────────────

func (s *StorageServices) CreateAccessToken(ctx context.Context, projectID uuid.UUID, req storagedto.CreateAccessTokenRequest, actorID *uuid.UUID) (*storagedto.AccessTokenResponse, error) {
	// Verify file exists
	if _, err := s.repo.GetFileByID(ctx, req.FileID, projectID); err != nil {
		return nil, storageerrors.ErrFileNotFound
	}

	token, err := generateToken(32)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.CreateAccessToken token gen: %w", err)
	}

	expiresAt := time.Now().Add(time.Duration(req.ExpiresIn) * time.Second)
	if req.ExpiresIn <= 0 {
		expiresAt = time.Now().Add(24 * time.Hour)
	}

	t := &storagemodel.AccessToken{
		ProjectID:    projectID,
		FileID:       req.FileID,
		Token:        token,
		MaxDownloads: req.MaxDownloads,
		IPWhitelist:  req.IPWhitelist,
		ExpiresAt:    expiresAt,
		CreatedBy:    actorID,
	}
	if t.IPWhitelist == nil {
		t.IPWhitelist = []string{}
	}

	created, err := s.repo.CreateAccessToken(ctx, t)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.CreateAccessToken: %w", err)
	}

	return tokenToResponse(created, ""), nil
}

func (s *StorageServices) ListAccessTokens(ctx context.Context, projectID, fileID uuid.UUID) ([]storagedto.AccessTokenResponse, error) {
	tokens, err := s.repo.ListAccessTokens(ctx, projectID, fileID)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.ListAccessTokens: %w", err)
	}
	result := make([]storagedto.AccessTokenResponse, len(tokens))
	for i, t := range tokens {
		result[i] = *tokenToResponse(t, "")
	}
	return result, nil
}

func (s *StorageServices) RevokeAccessToken(ctx context.Context, id, projectID uuid.UUID) error {
	return s.repo.RevokeAccessToken(ctx, id, projectID)
}

// ── Overview ──────────────────────────────────────────────────────────────────

func (s *StorageServices) GetOverview(ctx context.Context, projectID uuid.UUID) (*storagedto.OverviewResponse, error) {
	totalFiles, _ := s.repo.CountFiles(ctx, projectID)
	totalBytes, _ := s.repo.SumFileSizes(ctx, projectID)
	buckets, _ := s.repo.ListBuckets(ctx, projectID)
	recentFiles, _ := s.repo.ListRecentFiles(ctx, projectID, 10)
	configs, _ := s.repo.ListProviderConfigs(ctx, projectID)

	var activeBuckets int64
	topBuckets := make([]storagedto.BucketResponse, 0, len(buckets))
	for _, b := range buckets {
		if b.IsActive {
			activeBuckets++
		}
		topBuckets = append(topBuckets, storagedto.BucketToResponse(b))
	}

	recentResp := make([]storagedto.FileResponse, len(recentFiles))
	for i, f := range recentFiles {
		recentResp[i] = storagedto.FileToResponse(f)
	}

	providerStatuses := make([]storagedto.ProviderStatus, 0, len(configs))
	for _, pc := range configs {
		providerStatuses = append(providerStatuses, storagedto.ProviderStatus{
			Provider:  pc.Provider,
			IsEnabled: pc.IsEnabled,
			IsDefault: pc.IsDefault,
			IsHealthy: pc.IsEnabled,
		})
	}

	return &storagedto.OverviewResponse{
		TotalFiles:      totalFiles,
		TotalBytes:      totalBytes,
		TotalBytesHuman: formatBytes(totalBytes),
		TotalBuckets:    int64(len(buckets)),
		ActiveBuckets:   activeBuckets,
		RecentFiles:     recentResp,
		TopBuckets:      topBuckets,
		ProviderStatus:  providerStatuses,
	}, nil
}

// ── Usage methods ─────────────────────────────────────────────────────────────

func (s *StorageServices) GetUsageSummary(ctx context.Context, projectID uuid.UUID, days int) (*storagedto.UsageSummaryResponse, error) {
	daily, err := s.repo.GetUsageSummary(ctx, projectID, days)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.GetUsageSummary: %w", err)
	}
	totalFiles, _ := s.repo.CountFiles(ctx, projectID)
	totalBytes, _ := s.repo.SumFileSizes(ctx, projectID)
	buckets, _ := s.repo.ListBuckets(ctx, projectID)

	// Unlimited buckets (QuotaBytes < 0) contribute no capacity to sum and
	// make a blended "quota used %" meaningless across the whole project —
	// there's no real ceiling to divide by once even one bucket has none.
	var totalQuota int64
	hasUnlimitedBucket := false
	for _, b := range buckets {
		if b.QuotaBytes < 0 {
			hasUnlimitedBucket = true
			continue
		}
		totalQuota += b.QuotaBytes
	}
	quotaPercent := 0.0
	if !hasUnlimitedBucket && totalQuota > 0 {
		quotaPercent = float64(totalBytes) / float64(totalQuota) * 100
	}

	var uploadsToday, bytesToday int64
	today := time.Now().UTC().Truncate(24 * time.Hour)
	dailyResp := make([]storagedto.DailyUsageResponse, len(daily))
	for i, d := range daily {
		if d.Date.Truncate(24 * time.Hour).Equal(today) {
			uploadsToday = d.UploadsCount
			bytesToday = d.BytesUploaded
		}
		dailyResp[i] = storagedto.DailyUsageResponse{
			Date:            d.Date.Format("2006-01-02"),
			UploadsCount:    d.UploadsCount,
			DeletesCount:    d.DeletesCount,
			BytesUploaded:   d.BytesUploaded,
			BytesDeleted:    d.BytesDeleted,
			BandwidthBytes:  d.BandwidthBytes,
			Transformations: d.Transformations,
		}
	}

	return &storagedto.UsageSummaryResponse{
		TotalFiles:         totalFiles,
		TotalBytes:         totalBytes,
		TotalBytesHuman:    formatBytes(totalBytes),
		TotalBuckets:       int64(len(buckets)),
		UploadsToday:       uploadsToday,
		BytesUploadedToday: bytesToday,
		QuotaUsedPercent:   quotaPercent,
		HasUnlimitedBucket: hasUnlimitedBucket,
		Daily:              dailyResp,
	}, nil
}

// ── Activity log methods ──────────────────────────────────────────────────────

func (s *StorageServices) ListActivityLogs(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]storagedto.ActivityLogResponse, int64, error) {
	logs, total, err := s.repo.ListActivityLogs(ctx, projectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("StorageServices.ListActivityLogs: %w", err)
	}
	result := make([]storagedto.ActivityLogResponse, len(logs))
	for i, l := range logs {
		result[i] = storagedto.ActivityLogResponse{
			ID:           l.ID,
			ProjectID:    l.ProjectID,
			BucketID:     l.BucketID,
			FileID:       l.FileID,
			ActorType:    l.ActorType,
			ActorID:      l.ActorID,
			Action:       l.Action,
			ResourceType: l.ResourceType,
			ResourceID:   l.ResourceID,
			IPAddress:    l.IPAddress,
			Status:       l.Status,
			ErrorMessage: l.ErrorMessage,
			CreatedAt:    l.CreatedAt,
		}
	}
	return result, total, nil
}

// ── Webhook methods ───────────────────────────────────────────────────────────

func (s *StorageServices) CreateWebhook(ctx context.Context, projectID uuid.UUID, req storagedto.CreateWebhookRequest) (*storagedto.WebhookResponse, error) {
	secret, err := generateToken(32)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.CreateWebhook secret gen: %w", err)
	}
	w := &storagemodel.Webhook{
		ProjectID: projectID,
		Name:      req.Name,
		URL:       req.URL,
		Secret:    secret,
		Events:    req.Events,
	}
	created, err := s.repo.CreateWebhook(ctx, w)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.CreateWebhook: %w", err)
	}
	resp := storagedto.WebhookToResponse(created)
	return &resp, nil
}

func (s *StorageServices) GetWebhook(ctx context.Context, id, projectID uuid.UUID) (*storagedto.WebhookResponse, error) {
	w, err := s.repo.GetWebhookByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrWebhookNotFound
	}
	resp := storagedto.WebhookToResponse(w)
	return &resp, nil
}

func (s *StorageServices) ListWebhooks(ctx context.Context, projectID uuid.UUID) ([]storagedto.WebhookResponse, error) {
	webhooks, err := s.repo.ListWebhooks(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.ListWebhooks: %w", err)
	}
	result := make([]storagedto.WebhookResponse, len(webhooks))
	for i, w := range webhooks {
		result[i] = storagedto.WebhookToResponse(w)
	}
	return result, nil
}

func (s *StorageServices) UpdateWebhook(ctx context.Context, id, projectID uuid.UUID, req storagedto.UpdateWebhookRequest) (*storagedto.WebhookResponse, error) {
	w, err := s.repo.GetWebhookByID(ctx, id, projectID)
	if err != nil {
		return nil, storageerrors.ErrWebhookNotFound
	}
	if req.Name != nil {
		w.Name = *req.Name
	}
	if req.URL != nil {
		w.URL = *req.URL
	}
	if req.Events != nil {
		w.Events = req.Events
	}
	if req.IsActive != nil {
		w.IsActive = *req.IsActive
	}
	updated, err := s.repo.UpdateWebhook(ctx, w)
	if err != nil {
		return nil, fmt.Errorf("StorageServices.UpdateWebhook: %w", err)
	}
	resp := storagedto.WebhookToResponse(updated)
	return &resp, nil
}

func (s *StorageServices) DeleteWebhook(ctx context.Context, id, projectID uuid.UUID) error {
	if err := s.repo.DeleteWebhook(ctx, id, projectID); err != nil {
		return storageerrors.ErrWebhookNotFound
	}
	return nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// loadProvider retrieves the configured provider for a project/bucket.
//
// Resolution order (Project → Storage Settings → Default Provider → Provider
// Registry):
//
//  1. Try the bucket's own assigned provider (bucket.Provider — set once at
//     bucket-creation time and never changed afterward).
//  2. If that provider has no saved config row, or the row exists but is
//     disabled, fall back to the project's designated *default* provider
//     (storage_provider_configs.is_default=TRUE AND is_enabled=TRUE).
//  3. If neither resolves to a usable config, the provider is genuinely not
//     configured for this project.
//
// Why step 2 matters: a bucket's `provider` column is frozen the moment the
// bucket is created and nothing ever updates it — not Save Configuration on
// the Providers dashboard, not switching which provider is marked "default".
// Before this fallback existed, a bucket created against one provider (or
// created before any provider was configured at all) would permanently fail
// every upload with "storage provider is not configured" even after the
// admin correctly configured, enabled, and defaulted Cloudinary — because
// the lookup was keyed on the bucket's stale provider name, which never had
// (or no longer has) a matching enabled config row. Falling back to the
// project's live default provider fixes this without ever touching the
// bucket's own provider field, the upload API contract, or the SDK.
//
// Nothing here is cached — every call reads storage_provider_configs fresh
// from Postgres, so a Save Configuration change on the dashboard takes
// effect on the very next upload with no server restart required.
func (s *StorageServices) loadProvider(ctx context.Context, projectID uuid.UUID, providerName string) (storageprovider.Provider, error) {
	pc, err := s.repo.GetProviderConfig(ctx, projectID, providerName)
	usedFallback := false

	if err != nil || !pc.IsEnabled {
		if err != nil {
			slog.Info("storage: bucket-assigned provider has no saved configuration — checking project default",
				"project", projectID, "bucket_provider", providerName)
		} else {
			slog.Info("storage: bucket-assigned provider is disabled — checking project default",
				"project", projectID, "bucket_provider", providerName)
		}

		defaultPC, defErr := s.repo.GetDefaultProviderConfig(ctx, projectID)
		if defErr != nil {
			if err != nil {
				return nil, storageerrors.ErrProviderNotConfigured
			}
			return nil, storageerrors.ErrProviderNotEnabled
		}

		pc = defaultPC
		providerName = defaultPC.Provider
		usedFallback = true
	}

	slog.Info("storage: settings loaded",
		"project", projectID, "provider", providerName,
		"is_enabled", pc.IsEnabled, "is_default", pc.IsDefault, "used_default_fallback", usedFallback)

	var rawConfig map[string]interface{}
	if err := json.Unmarshal(pc.Config, &rawConfig); err != nil {
		return nil, fmt.Errorf("storage: corrupt provider config: %w", err)
	}

	provider, err := buildProvider(providerName, rawConfig)
	if err != nil {
		return nil, err
	}

	slog.Info("storage: provider resolved", "project", projectID, "provider", providerName)
	slog.Info("storage: using provider: " + providerName)

	return provider, nil
}

// buildProvider constructs a concrete Provider implementation from a
// provider name and its raw (already-unmarshalled) JSONB config. This is the
// single place a provider name string is translated into a live Provider
// instance — both the bucket-assigned path and the project-default fallback
// path in loadProvider funnel through it, so registering a future provider
// only requires one new case here.
func buildProvider(providerName string, rawConfig map[string]interface{}) (storageprovider.Provider, error) {
	switch providerName {
	case "cloudinary":
		cfg := cloudinaryprovider.Config{
			CloudName:    strVal(rawConfig, "cloud_name"),
			APIKey:       strVal(rawConfig, "api_key"),
			APISecret:    strVal(rawConfig, "api_secret"),
			Folder:       strVal(rawConfig, "folder"),
			UploadPreset: strVal(rawConfig, "upload_preset"),
		}
		return cloudinaryprovider.New(cfg), nil
	case "s3":
		cfg := s3provider.Config{
			Region:          strVal(rawConfig, "region"),
			Bucket:          strVal(rawConfig, "bucket"),
			AccessKeyID:     strVal(rawConfig, "access_key_id"),
			SecretAccessKey: strVal(rawConfig, "secret_access_key"),
			Endpoint:        strVal(rawConfig, "endpoint"),
			UsePathStyle:    boolVal(rawConfig, "use_path_style"),
			// The endpoint is tenant-supplied: only the operator may let it
			// point inside the server's own network.
			AllowPrivateEndpoint: os.Getenv("STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS") == "true",
		}
		return s3provider.New(cfg), nil
	case "local":
		basePath, err := localBasePath(strVal(rawConfig, "base_path"))
		if err != nil {
			return nil, err
		}
		cfg := localprovider.Config{
			BasePath: basePath,
			BaseURL:  strVal(rawConfig, "base_url"),
		}
		return localprovider.New(cfg), nil
	default:
		return nil, storageerrors.ErrProviderNotFound
	}
}

func (s *StorageServices) logActivity(ctx context.Context, projectID uuid.UUID, bucketID *uuid.UUID, fileID *uuid.UUID, actorType string, actorID *uuid.UUID, action, resource string) {
	l := &storagemodel.ActivityLog{
		ProjectID:    projectID,
		BucketID:     bucketID,
		FileID:       fileID,
		ActorType:    actorType,
		Action:       action,
		ResourceType: resource,
		Status:       "success",
	}
	if actorID != nil {
		s := actorID.String()
		l.ActorID = &s
	}
	if err := s.repo.CreateActivityLog(ctx, l); err != nil {
		slog.Warn("storage: activity log write failed", "error", err)
	}
}

// localBasePath confines a tenant's local-provider directory to the operator's
// STORAGE_LOCAL_ROOT. Without that setting the local provider is unavailable.
func localBasePath(requested string) (string, error) {
	root := os.Getenv("STORAGE_LOCAL_ROOT")
	if root == "" {
		return "", storageerrors.ErrLocalStorageDisabled
	}
	if requested == "" {
		return root, nil
	}
	rel, err := filepath.Rel(root, requested)
	if err != nil || (rel != "." && !filepath.IsLocal(rel)) {
		return "", storageerrors.ErrLocalStorageDisabled
	}
	return filepath.Join(root, rel), nil
}

// ── Utility functions ─────────────────────────────────────────────────────────

func generateToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func strVal(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func boolVal(m map[string]interface{}, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func mimeAllowed(mime string, allowed []string) bool {
	for _, a := range allowed {
		if a == mime || a == strings.Split(mime, "/")[0]+"/*" || a == "*/*" {
			return true
		}
	}
	return false
}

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

// providerSecretFields are scrubbed from every provider config response.
var providerSecretFields = []string{"api_secret", "secret_access_key"}

// providerSecretIdentity are the fields a secret is bound to: the endpoint it
// is sent to and the key ID it belongs to (S3), or the account and key
// (Cloudinary). Reusing a stored secret after any of them changes would sign
// requests for an attacker-chosen endpoint or pair a new key with an old secret.
var providerSecretIdentity = []string{"endpoint", "access_key_id", "cloud_name", "api_key"}

// keepStoredSecrets returns incoming with each secret field that is absent or
// empty filled from stored, but only while the secret's identity fields are
// unchanged; otherwise it returns ErrProviderSecretRequired. A non-empty
// incoming secret always wins (rotation). A secret cannot be cleared by an
// upsert; deleting the provider configuration is the way to remove it.
func keepStoredSecrets(stored, incoming map[string]interface{}) (map[string]interface{}, error) {
	out := make(map[string]interface{}, len(incoming)+len(providerSecretFields))
	for k, v := range incoming {
		out[k] = v
	}
	sameIdentity := true
	for _, field := range providerSecretIdentity {
		if strVal(out, field) != strVal(stored, field) {
			sameIdentity = false
		}
	}
	for _, field := range providerSecretFields {
		if strVal(out, field) != "" {
			continue
		}
		if old := strVal(stored, field); old != "" {
			if !sameIdentity {
				return nil, storageerrors.ErrProviderSecretRequired
			}
			out[field] = old
		}
	}
	return out, nil
}

func providerConfigToResponse(pc *storagemodel.ProviderConfig) *storagedto.ProviderConfigResponse {
	var cfgMap map[string]interface{}
	_ = json.Unmarshal(pc.Config, &cfgMap)
	// Scrub secrets before sending to client
	for _, field := range providerSecretFields {
		delete(cfgMap, field)
	}
	return &storagedto.ProviderConfigResponse{
		ID:        pc.ID,
		ProjectID: pc.ProjectID,
		Provider:  pc.Provider,
		IsEnabled: pc.IsEnabled,
		IsDefault: pc.IsDefault,
		Config:    cfgMap,
		CreatedAt: pc.CreatedAt,
		UpdatedAt: pc.UpdatedAt,
	}
}

func tokenToResponse(t *storagemodel.AccessToken, baseURL string) *storagedto.AccessTokenResponse {
	signedURL := baseURL + DownloadPath + "?token=" + t.Token
	return &storagedto.AccessTokenResponse{
		ID:            t.ID,
		FileID:        t.FileID,
		Token:         t.Token,
		SignedURL:     signedURL,
		MaxDownloads:  t.MaxDownloads,
		DownloadCount: t.DownloadCount,
		IPWhitelist:   t.IPWhitelist,
		ExpiresAt:     t.ExpiresAt,
		IsRevoked:     t.IsRevoked,
		LastUsedAt:    t.LastUsedAt,
		CreatedAt:     t.CreatedAt,
	}
}
